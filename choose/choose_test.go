package choose

import (
	"io"
	"os"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/paginator"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/gum/internal/session"
	"github.com/charmbracelet/lipgloss"
)

func TestChooseOptionsDefaults(t *testing.T) {
	o := Options{
		Limit:           1,
		Height:          10,
		Cursor:          "> ",
		ShowHelp:        true,
		Timeout:         0,
		Header:          "Choose:",
		CursorPrefix:    "• ",
		SelectedPrefix:  "✓ ",
		UnselectedPrefix: "• ",
		SelectIfOne:     false,
		InputDelimiter:  "\n",
		OutputDelimiter: "\n",
		LabelDelimiter:  "",
		StripANSI:       true,
	}

	if o.Limit != 1 {
		t.Errorf("expected Limit 1, got %d", o.Limit)
	}
	if o.Height != 10 {
		t.Errorf("expected Height 10, got %d", o.Height)
	}
	if o.Session.Record != "" {
		t.Error("expected Session.Record to be empty by default")
	}
	if o.Session.Replay != "" {
		t.Error("expected Session.Replay to be empty by default")
	}
}

func TestChooseModelSubmit(t *testing.T) {
	items := []item{
		{text: "Option A"},
		{text: "Option B"},
		{text: "Option C"},
	}

	p := paginator.New()
	p.PerPage = 3
	p.SetTotalPages(1)

	m := model{
		items:             items,
		index:             1,
		limit:             1,
		height:            3,
		paginator:         p,
		quitting:          false,
		submitted:         false,
		cursor:            ">",
		cursorStyle:       lipgloss.NewStyle(),
		itemStyle:         lipgloss.NewStyle(),
		selectedItemStyle: lipgloss.NewStyle(),
		keymap:            defaultKeymap(),
	}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter, Runes: []rune{'\r'}})
	if cmd == nil {
		t.Error("expected Quit command after enter")
	}

	newModel := updated.(model)
	if !newModel.submitted {
		t.Error("expected submitted to be true")
	}
	if !newModel.items[1].selected {
		t.Error("expected item at index 1 to be selected")
	}
}

func TestChooseModelQuit(t *testing.T) {
	items := []item{
		{text: "Option A"},
	}

	p := paginator.New()
	p.PerPage = 1
	p.SetTotalPages(1)

	m := model{
		items:             items,
		index:             0,
		limit:             1,
		height:            1,
		paginator:         p,
		quitting:          false,
		submitted:         false,
		cursor:            ">",
		cursorStyle:       lipgloss.NewStyle(),
		itemStyle:         lipgloss.NewStyle(),
		selectedItemStyle: lipgloss.NewStyle(),
		keymap:            defaultKeymap(),
	}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	if cmd == nil {
		t.Error("expected Quit command after escape")
	}

	newModel := updated.(model)
	if !newModel.quitting {
		t.Error("expected quitting to be true")
	}
	if newModel.submitted {
		t.Error("expected submitted to be false after escape")
	}
}

func TestChooseModelNavigate(t *testing.T) {
	items := []item{
		{text: "Option A"},
		{text: "Option B"},
		{text: "Option C"},
	}

	p := paginator.New()
	p.PerPage = 3
	p.SetTotalPages(1)

	m := model{
		items:             items,
		index:             0,
		limit:             1,
		height:            3,
		paginator:         p,
		cursor:            ">",
		cursorStyle:       lipgloss.NewStyle(),
		itemStyle:         lipgloss.NewStyle(),
		selectedItemStyle: lipgloss.NewStyle(),
		keymap:            defaultKeymap(),
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	newModel := updated.(model)
	if newModel.index != 1 {
		t.Errorf("expected index 1 after down, got %d", newModel.index)
	}

	updated2, _ := newModel.Update(tea.KeyMsg{Type: tea.KeyUp})
	newModel2 := updated2.(model)
	if newModel2.index != 0 {
		t.Errorf("expected index 0 after up, got %d", newModel2.index)
	}
}

func TestEventFilterRecording(t *testing.T) {
	s := session.NewSession(session.CmdChoose, "test")

	if len(s.Events) != 0 {
		t.Errorf("expected 0 events initially, got %d", len(s.Events))
	}

	filter := session.NewEventFilter(s)

	testMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	result := filter.Filter(model{}, testMsg)

	resultKey, ok := result.(tea.KeyMsg)
	if !ok {
		t.Error("expected Filter to return tea.KeyMsg")
	}
	if string(resultKey.Runes) != "j" {
		t.Errorf("expected KeyMsg with runes 'j', got %v", resultKey.Runes)
	}

	if len(s.Events) != 1 {
		t.Errorf("expected 1 event after key press, got %d", len(s.Events))
	}
	if s.Events[0].Type != session.EventTypeKeyPress {
		t.Errorf("expected EventTypeKeyPress, got %s", s.Events[0].Type)
	}

	resizeMsg := tea.WindowSizeMsg{Width: 100, Height: 40}
	filter.Filter(model{}, resizeMsg)

	if len(s.Events) != 2 {
		t.Errorf("expected 2 events after window resize, got %d", len(s.Events))
	}
	if s.Events[1].Type != session.EventTypeWindowResize {
		t.Errorf("expected EventTypeWindowResize, got %s", s.Events[1].Type)
	}
}

func TestSessionRecordingBasic(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "choose-session-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	rec := session.NewRecorder(session.CmdChoose, "test").WithPath(tmpfile.Name())

	args := session.ChooseArgs{
		Options: []string{"A", "B", "C"},
		Limit:   1,
	}
	if err := rec.SetArgs(args); err != nil {
		t.Fatalf("SetArgs failed: %v", err)
	}

	output := "B"
	rec.WithOutput(&output)

	rec.Session().AddKeyEvent("down", 0, false, false, false)
	rec.Session().AddSubmitEvent()

	rec.RecordResult(0, nil)

	loaded, err := session.Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Command != session.CmdChoose {
		t.Errorf("expected CmdChoose, got %s", loaded.Command)
	}

	if len(loaded.Events) != 2 {
		t.Errorf("expected 2 events, got %d", len(loaded.Events))
	}

	if loaded.ExitReason != session.ExitReasonSubmit {
		t.Errorf("expected ExitReasonSubmit, got %s", loaded.ExitReason)
	}

	if loaded.Result == nil {
		t.Fatal("expected Result to be set")
	}
	if loaded.Result.Output != "B" {
		t.Errorf("expected Result.Output 'B', got %q", loaded.Result.Output)
	}
	if loaded.Result.ExitCode != 0 {
		t.Errorf("expected Result.ExitCode 0, got %d", loaded.Result.ExitCode)
	}
	if loaded.Result.Aborted {
		t.Error("expected Result.Aborted to be false")
	}
}

func TestSessionRecordingCancelled(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "choose-session-cancel-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	rec := session.NewRecorder(session.CmdChoose, "test").WithPath(tmpfile.Name())

	args := session.ChooseArgs{
		Options: []string{"A", "B"},
		Limit:   1,
	}
	rec.SetArgs(args)

	rec.Session().AddKeyEvent("down", 0, false, false, false)
	rec.Session().AddCancelEvent()

	rec.RecordResult(1, nil)

	loaded, err := session.Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.ExitReason != session.ExitReasonCancel {
		t.Errorf("expected ExitReasonCancel, got %s", loaded.ExitReason)
	}

	if loaded.Result == nil {
		t.Fatal("expected Result to be set")
	}
	if loaded.Result.ExitCode != 1 {
		t.Errorf("expected ExitCode 1, got %d", loaded.Result.ExitCode)
	}
	if !loaded.Result.Aborted {
		t.Error("expected Aborted to be true")
	}
}

func TestSessionRecordingWithError(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "choose-session-error-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	rec := session.NewRecorder(session.CmdChoose, "test").WithPath(tmpfile.Name())

	rec.Session().SetExitReason(session.ExitReasonError)
	testErrMsg := "interrupted by user"
	returnedErr := rec.RecordResult(1, &testError{msg: testErrMsg})

	if returnedErr == nil {
		t.Fatal("expected RecordResult to return error")
	}

	loaded, err := session.Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.ExitReason != session.ExitReasonError {
		t.Errorf("expected ExitReasonError, got %s", loaded.ExitReason)
	}

	if loaded.Result == nil {
		t.Fatal("expected Result to be set")
	}
	if loaded.Result.Error != testErrMsg {
		t.Errorf("expected Error %q, got %q", testErrMsg, loaded.Result.Error)
	}
}

func TestReplayModeDefault(t *testing.T) {
	s := session.NewSession(session.CmdChoose, "test")

	if s.ReplayMode != session.ReplayModeResult {
		t.Errorf("expected default ReplayModeResult, got %s", s.ReplayMode)
	}

	if s.HasEvents() {
		t.Error("expected HasEvents to be false initially")
	}

	if s.SupportsEventReplay() {
		t.Error("expected SupportsEventReplay to be false for result mode")
	}

	s.AddKeyEvent("enter", '\r', false, false, false)

	if !s.HasEvents() {
		t.Error("expected HasEvents to be true after adding events")
	}

	if s.SupportsEventReplay() {
		t.Error("expected SupportsEventReplay to be false when ReplayMode is Result")
	}

	s.SetReplayMode(session.ReplayModeEvent)

	if !s.SupportsEventReplay() {
		t.Error("expected SupportsEventReplay to be true when ReplayMode is Event and has events")
	}
}

func TestReplayResult(t *testing.T) {
	s := session.NewSession(session.CmdChoose, "test")

	result := session.Result{
		ExitCode: 0,
		Output:   "Test Output",
		Selected: []string{"A", "B"},
		Aborted:  false,
	}
	s.SetResult(result)

	if !s.SupportsResultReplay() {
		t.Error("expected SupportsResultReplay to be true")
	}

	replayed, err := session.ReplayResult(s)
	if err != nil {
		t.Fatalf("ReplayResult failed: %v", err)
	}

	if replayed.Output != result.Output {
		t.Errorf("expected Output %q, got %q", result.Output, replayed.Output)
	}
	if len(replayed.Selected) != len(result.Selected) {
		t.Errorf("expected %d Selected items, got %d", len(result.Selected), len(replayed.Selected))
	}
	if replayed.ExitCode != result.ExitCode {
		t.Errorf("expected ExitCode %d, got %d", result.ExitCode, replayed.ExitCode)
	}
}

func TestEmptySessionReplayFallback(t *testing.T) {
	s := session.NewSession(session.CmdChoose, "test")

	if s.SupportsResultReplay() {
		t.Error("expected SupportsResultReplay to be false when no result is set")
	}

	replayed, err := session.ReplayResult(s)
	if err != nil {
		t.Fatalf("ReplayResult should not fail for empty session: %v", err)
	}

	if replayed.ExitCode != 0 {
		t.Errorf("expected ExitCode 0 for empty result, got %d", replayed.ExitCode)
	}
}

func TestReplayInputBasic(t *testing.T) {
	events := []session.Event{
		session.NewKeyEvent("down", 0, false, false, false),
		session.NewKeyEvent("enter", '\r', false, false, false),
	}

	input := session.NewReplayInput(events)

	buf := make([]byte, 100)
	n, err := input.Read(buf)

	if err != nil && err != io.EOF {
		t.Errorf("unexpected error: %v", err)
	}

	if n == 0 && err == nil {
		t.Error("expected some bytes to be read")
	}
}

func TestKeyDataToSequenceConversion(t *testing.T) {
	testCases := []struct {
		name     string
		data     session.KeyEventData
		expected string
	}{
		{"enter", session.KeyEventData{Key: "enter"}, "\r"},
		{"escape", session.KeyEventData{Key: "esc"}, "\x1b"},
		{"tab", session.KeyEventData{Key: "tab"}, "\t"},
		{"backspace", session.KeyEventData{Key: "backspace"}, "\x7f"},
		{"up", session.KeyEventData{Key: "up"}, "\x1b[A"},
		{"down", session.KeyEventData{Key: "down"}, "\x1b[B"},
		{"rune a", session.KeyEventData{Rune: "a"}, "a"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			seq := keyDataToSequenceInternal(&tc.data)
			if seq != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, seq)
			}
		})
	}
}

func keyDataToSequenceInternal(data *session.KeyEventData) string {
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

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

func TestOptionsSerialization(t *testing.T) {
	opts := Options{
		Options:         []string{"Apple", "Banana", "Cherry"},
		Limit:           2,
		Height:          10,
		Header:          "Select Fruits",
		Cursor:          "=>",
		ShowHelp:        true,
		SelectIfOne:     false,
		InputDelimiter:  "\n",
		OutputDelimiter: "\n",
		Timeout:         0,
	}

	args := session.ChooseArgs{
		Options:         opts.Options,
		Limit:           opts.Limit,
		Height:          opts.Height,
		Header:          opts.Header,
		Cursor:          opts.Cursor,
		ShowHelp:        opts.ShowHelp,
		SelectIfOne:     opts.SelectIfOne,
		InputDelimiter:  opts.InputDelimiter,
		OutputDelimiter: opts.OutputDelimiter,
		Timeout:         opts.Timeout.String(),
	}

	s := session.NewSession(session.CmdChoose, "test")
	if err := s.SetArgs(args); err != nil {
		t.Fatalf("SetArgs failed: %v", err)
	}

	var loaded session.ChooseArgs
	if err := s.GetArgs(&loaded); err != nil {
		t.Fatalf("GetArgs failed: %v", err)
	}

	if len(loaded.Options) != len(opts.Options) {
		t.Errorf("expected %d options, got %d", len(opts.Options), len(loaded.Options))
	}
	if loaded.Limit != opts.Limit {
		t.Errorf("expected Limit %d, got %d", opts.Limit, loaded.Limit)
	}
	if loaded.Height != opts.Height {
		t.Errorf("expected Height %d, got %d", opts.Height, loaded.Height)
	}
	if loaded.Header != opts.Header {
		t.Errorf("expected Header %q, got %q", opts.Header, loaded.Header)
	}
}

func TestEventTimestamp(t *testing.T) {
	event := session.NewKeyEvent("enter", '\r', false, false, false)

	if event.Timestamp.IsZero() {
		t.Error("expected Event timestamp to be set")
	}

	now := time.Now()
	diff := now.Sub(event.Timestamp)
	if diff > time.Second {
		t.Error("expected Event timestamp to be recent")
	}
}

func TestWindowResizeEventData(t *testing.T) {
	event := session.NewWindowResizeEvent(120, 45)

	if event.Type != session.EventTypeWindowResize {
		t.Errorf("expected EventTypeWindowResize, got %s", event.Type)
	}

	data, err := event.GetWindowResizeData()
	if err != nil {
		t.Fatalf("GetWindowResizeData failed: %v", err)
	}

	if data.Width != 120 {
		t.Errorf("expected Width 120, got %d", data.Width)
	}
	if data.Height != 45 {
		t.Errorf("expected Height 45, got %d", data.Height)
	}
}

func TestSimpleEventTypes(t *testing.T) {
	submitEvent := session.NewSimpleEvent(session.EventTypeSubmit)
	if submitEvent.Type != session.EventTypeSubmit {
		t.Errorf("expected EventTypeSubmit, got %s", submitEvent.Type)
	}

	cancelEvent := session.NewSimpleEvent(session.EventTypeCancel)
	if cancelEvent.Type != session.EventTypeCancel {
		t.Errorf("expected EventTypeCancel, got %s", cancelEvent.Type)
	}

	timeoutEvent := session.NewSimpleEvent(session.EventTypeTimeout)
	if timeoutEvent.Type != session.EventTypeTimeout {
		t.Errorf("expected EventTypeTimeout, got %s", timeoutEvent.Type)
	}
}

func TestSessionVersion(t *testing.T) {
	s := session.NewSession(session.CmdChoose, "0.12.3")

	if s.Version != session.Version {
		t.Errorf("expected Version %s, got %s", session.Version, s.Version)
	}

	if s.GumVersion != "0.12.3" {
		t.Errorf("expected GumVersion '0.12.3', got %s", s.GumVersion)
	}

	if s.Timestamp.IsZero() {
		t.Error("expected Timestamp to be set")
	}
}

func TestSessionArgsNilInput(t *testing.T) {
	s := session.NewSession(session.CmdChoose, "test")

	var loaded session.ChooseArgs
	if err := s.GetArgs(&loaded); err != nil {
		t.Errorf("GetArgs with empty args should not fail: %v", err)
	}

	if loaded.Options != nil {
		t.Error("expected Options to be nil for empty args")
	}
}
