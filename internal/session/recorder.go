package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type Recorder struct {
	session    *Session
	output     *string
	selected   *[]string
	confirmed  *bool
	path       string
	gumVersion string
}

func NewRecorder(cmd CommandType, gumVersion string) *Recorder {
	return &Recorder{
		session:    NewSession(cmd, gumVersion),
		gumVersion: gumVersion,
	}
}

func (r *Recorder) WithPath(path string) *Recorder {
	r.path = path
	return r
}

func (r *Recorder) WithOutput(output *string) *Recorder {
	r.output = output
	return r
}

func (r *Recorder) WithSelected(selected *[]string) *Recorder {
	r.selected = selected
	return r
}

func (r *Recorder) WithConfirmed(confirmed *bool) *Recorder {
	r.confirmed = confirmed
	return r
}

func (r *Recorder) Session() *Session {
	return r.session
}

func (r *Recorder) SetArgs(args interface{}) error {
	return r.session.SetArgs(args)
}

func (r *Recorder) RecordResult(exitCode int, err error) error {
	result := Result{
		ExitCode: exitCode,
		Aborted:  exitCode != 0,
	}

	if r.output != nil {
		result.Output = *r.output
	}
	if r.selected != nil {
		result.Selected = *r.selected
	}
	if r.confirmed != nil {
		result.Confirmed = r.confirmed
	}
	if err != nil {
		result.Error = err.Error()
	}

	r.session.SetResult(result)

	var saveErr error
	if r.path != "" {
		saveErr = r.session.Save(r.path)
	}

	if saveErr != nil {
		return saveErr
	}

	return err
}

type RecordOptions struct {
	Record     string
	Replay     string
	GumVersion string
	Command    CommandType
}

type RecordingState struct {
	IsRecording  bool
	IsReplaying  bool
	Session      *Session
	Recorder     *Recorder
	ReplayEvents []Event
}

func PrepareRecording(opts RecordOptions) (*RecordingState, error) {
	state := &RecordingState{}

	if opts.Replay != "" {
		session, err := Load(opts.Replay)
		if err != nil {
			return nil, err
		}
		state.IsReplaying = true
		state.Session = session
		state.ReplayEvents = session.Events
	}

	if opts.Record != "" {
		recorder := NewRecorder(opts.Command, opts.GumVersion).WithPath(opts.Record)
		state.IsRecording = true
		state.Recorder = recorder
	}

	return state, nil
}

func ReplayResult(session *Session) (Result, error) {
	if session.Result == nil {
		return Result{}, nil
	}
	return *session.Result, nil
}

type EventFilter struct {
	session *Session
}

func NewEventFilter(session *Session) *EventFilter {
	return &EventFilter{session: session}
}

func (ef *EventFilter) Filter(_ tea.Model, msg tea.Msg) tea.Msg {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		keyStr := msg.String()
		var runeVal rune
		if len(keyStr) == 1 {
			runeVal = rune(keyStr[0])
		}
		ef.session.AddKeyEvent(keyStr, runeVal, false, false, false)

	case tea.WindowSizeMsg:
		ef.session.AddWindowResizeEvent(msg.Width, msg.Height)

	case tea.FocusMsg:
		ef.session.AddEvent(NewSimpleEvent(EventTypeFocus))
	case tea.BlurMsg:
		ef.session.AddEvent(NewSimpleEvent(EventTypeBlur))
	}

	return msg
}

type RecordingProgramOptions struct {
	IsRecording bool
	Session     *Session
	BaseOptions []tea.ProgramOption
}

func GetProgramOptions(opts RecordingProgramOptions) []tea.ProgramOption {
	result := opts.BaseOptions

	if opts.IsRecording && opts.Session != nil {
		filter := NewEventFilter(opts.Session)
		result = append(result, tea.WithFilter(filter.Filter))
	}

	return result
}

type ReplayInput struct {
	events  []Event
	current int
	buffer  *bytes.Buffer
}

func NewReplayInput(events []Event) *ReplayInput {
	return &ReplayInput{
		events:  events,
		current: 0,
		buffer:  bytes.NewBuffer(nil),
	}
}

func (ri *ReplayInput) Read(p []byte) (n int, err error) {
	if ri.current >= len(ri.events) {
		return 0, io.EOF
	}

	if ri.buffer.Len() > 0 {
		return ri.buffer.Read(p)
	}

	event := ri.events[ri.current]
	ri.current++

	switch event.Type {
	case EventTypeKeyPress:
		data, err := event.GetKeyData()
		if err != nil {
			return 0, err
		}
		seq := keyDataToSequence(data)
		ri.buffer.WriteString(seq)
	case EventTypeSubmit:
		ri.buffer.WriteString("\r")
	case EventTypeCancel:
		ri.buffer.WriteString("\x1b")
	}

	return ri.buffer.Read(p)
}

func keyDataToSequence(data *KeyEventData) string {
	if data.Key == "enter" {
		return "\r"
	}
	if data.Key == "escape" || data.Key == "esc" {
		return "\x1b"
	}
	if data.Key == "backspace" {
		return "\x7f"
	}
	if data.Key == "tab" {
		return "\t"
	}
	if data.Key == "up" {
		return "\x1b[A"
	}
	if data.Key == "down" {
		return "\x1b[B"
	}
	if data.Key == "right" {
		return "\x1b[C"
	}
	if data.Key == "left" {
		return "\x1b[D"
	}
	if data.Rune != "" {
		return data.Rune
	}
	return ""
}

type ReplayProgramOptions struct {
	IsReplaying bool
	Events      []Event
	BaseOptions []tea.ProgramOption
}

func GetReplayProgramOptions(opts ReplayProgramOptions) []tea.ProgramOption {
	result := opts.BaseOptions

	if opts.IsReplaying && len(opts.Events) > 0 {
		replayInput := NewReplayInput(opts.Events)
		result = append(result, tea.WithInput(replayInput))
		result = append(result, tea.WithoutRenderer())
	}

	return result
}

func IsTTY() bool {
	if fileInfo, err := os.Stdout.Stat(); err == nil {
		return (fileInfo.Mode() & os.ModeCharDevice) != 0
	}
	return false
}

func NonTTYProgramOpts() []tea.ProgramOption {
	return []tea.ProgramOption{
		tea.WithoutRenderer(),
		tea.WithInput(nil),
	}
}

var ErrReplayAborted = errors.New("replay aborted")

func GetResultFromSession(session *Session) (Result, error) {
	if session == nil || session.Result == nil {
		return Result{}, errors.New("no result in session")
	}
	return *session.Result, nil
}

func (s *Session) ToJSON() (string, error) {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *Session) HasEvents() bool {
	return len(s.Events) > 0
}

func (s *Session) SupportsEventReplay() bool {
	return s.ReplayMode == ReplayModeEvent && s.HasEvents()
}

func (s *Session) SupportsResultReplay() bool {
	return s.Result != nil
}

type ReplayStrategy string

const (
	ReplayStrategyAuto   ReplayStrategy = "auto"
	ReplayStrategyEvent  ReplayStrategy = "event"
	ReplayStrategyResult ReplayStrategy = "result"
)

func DetermineReplayStrategy(session *Session, strategy ReplayStrategy) ReplayMode {
	if strategy == ReplayStrategyEvent && session.SupportsEventReplay() {
		return ReplayModeEvent
	}
	if strategy == ReplayStrategyResult && session.SupportsResultReplay() {
		return ReplayModeResult
	}
	if strategy == ReplayStrategyAuto {
		if session.SupportsEventReplay() {
			return ReplayModeEvent
		}
		if session.SupportsResultReplay() {
			return ReplayModeResult
		}
	}
	return ""
}

func BuildExitError(exitCode int) error {
	if exitCode == 0 {
		return nil
	}
	return fmt.Errorf("exit code %d", exitCode)
}

type SimpleHook struct {
	toArgs           func() interface{}
	handleReplay     func(result Result) error
	recordSuccess    func(output string, selected []string)
	recordConfirmed  func(confirmed bool)
	recordError      func(err error, exitCode int)
}

func NewSimpleHook(
	toArgs func() interface{},
	handleReplay func(result Result) error,
) *SimpleHook {
	return &SimpleHook{
		toArgs:       toArgs,
		handleReplay: handleReplay,
	}
}

func (h *SimpleHook) ToArgs() interface{} {
	if h.toArgs != nil {
		return h.toArgs()
	}
	return nil
}

func (h *SimpleHook) HandleReplayResult(result Result) error {
	if h.handleReplay != nil {
		return h.handleReplay(result)
	}
	if result.Aborted {
		if result.Error != "" {
			return errors.New(result.Error)
		}
		return ErrReplayAborted
	}
	return nil
}

func RunProgramWithSession[M tea.Model](
	ctx context.Context,
	state *RecordingState,
	model M,
	baseOpts []tea.ProgramOption,
) (M, error) {
	var opts []tea.ProgramOption

	if state.IsReplaying && len(state.ReplayEvents) > 0 {
		opts = GetReplayProgramOptions(ReplayProgramOptions{
			IsReplaying: true,
			Events:      state.ReplayEvents,
			BaseOptions: baseOpts,
		})
	} else if state.IsRecording && state.Recorder != nil {
		opts = GetProgramOptions(RecordingProgramOptions{
			IsRecording: true,
			Session:     state.Recorder.Session(),
			BaseOptions: baseOpts,
		})
	} else {
		opts = baseOpts
	}

	opts = append(opts, tea.WithContext(ctx))

	tm, err := tea.NewProgram(model, opts...).Run()
	if err != nil {
		var zero M
		return zero, err
	}
	return tm.(M), nil
}

func HandleResultRecording(
	state *RecordingState,
	args interface{},
	output *string,
	selected *[]string,
	confirmed *bool,
	submitted bool,
	runErr error,
) error {
	if state == nil || !state.IsRecording || state.Recorder == nil {
		return runErr
	}

	rec := state.Recorder

	if args != nil {
		if err := rec.SetArgs(args); err != nil {
			return err
		}
	}

	if output != nil {
		rec.WithOutput(output)
	}
	if selected != nil {
		rec.WithSelected(selected)
	}
	if confirmed != nil {
		rec.WithConfirmed(confirmed)
	}

	if runErr != nil {
		rec.Session().SetExitReason(ExitReasonError)
		return rec.RecordResult(1, runErr)
	}

	if !submitted {
		rec.Session().AddCancelEvent()
		return rec.RecordResult(1, errors.New("not submitted"))
	}

	rec.Session().AddSubmitEvent()
	return rec.RecordResult(0, nil)
}

type ReplayInfo struct {
	Mode          ReplayMode
	Result        Result
	EventReplayOk bool
}

func ReplayWithFallback(s *Session) (*ReplayInfo, error) {
	result := &ReplayInfo{}

	if s.SupportsEventReplay() {
		result.Mode = ReplayModeEvent
		result.EventReplayOk = true
	}

	if !s.SupportsResultReplay() {
		return nil, errors.New("session has no result for replay")
	}

	if s.Result != nil {
		result.Result = *s.Result
	}

	if result.Mode == "" {
		if s.SupportsResultReplay() {
			result.Mode = ReplayModeResult
		}
	}

	return result, nil
}

func MustReplayResult(s *Session) (Result, error) {
	if !s.SupportsResultReplay() {
		return Result{}, errors.New("session has no result for replay")
	}
	return *s.Result, nil
}

func ReplayModeToString(mode ReplayMode) string {
	return string(mode)
}
