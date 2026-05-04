// Package session provides interactive session recording and replay capabilities.
package session

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/x/term"
)

const Version = "2.0"

type CommandType string

const (
	CmdChoose  CommandType = "choose"
	CmdInput   CommandType = "input"
	CmdConfirm CommandType = "confirm"
	CmdFilter  CommandType = "filter"
	CmdPager   CommandType = "pager"
	CmdWrite   CommandType = "write"
	CmdFile    CommandType = "file"
	CmdTable   CommandType = "table"
)

type ReplayMode string

const (
	ReplayModeEvent  ReplayMode = "event"
	ReplayModeResult ReplayMode = "result"
)

type ExitReason string

const (
	ExitReasonSubmit  ExitReason = "submit"
	ExitReasonCancel  ExitReason = "cancel"
	ExitReasonTimeout ExitReason = "timeout"
	ExitReasonError   ExitReason = "error"
)

type Environment struct {
	Term      string `json:"term"`
	Columns   int    `json:"columns"`
	Lines     int    `json:"lines"`
	Lang      string `json:"lang,omitempty"`
	Shell     string `json:"shell,omitempty"`
}

type TerminalSize struct {
	Columns int `json:"columns"`
	Lines   int `json:"lines"`
}

type EventType string

const (
	EventTypeKeyPress    EventType = "key_press"
	EventTypeWindowResize EventType = "window_resize"
	EventTypeSubmit      EventType = "submit"
	EventTypeCancel      EventType = "cancel"
	EventTypeTimeout     EventType = "timeout"
	EventTypeFocus       EventType = "focus"
	EventTypeBlur        EventType = "blur"
)

type KeyEventData struct {
	Key   string `json:"key,omitempty"`
	Rune  string `json:"rune,omitempty"`
	Alt   bool   `json:"alt,omitempty"`
	Ctrl  bool   `json:"ctrl,omitempty"`
	Shift bool   `json:"shift,omitempty"`
}

type WindowResizeData struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Event struct {
	Type      EventType       `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data,omitempty"`
}

type Result struct {
	ExitCode  int        `json:"exit_code"`
	Output    string     `json:"output,omitempty"`
	Selected  []string   `json:"selected,omitempty"`
	Confirmed *bool      `json:"confirmed,omitempty"`
	Aborted   bool       `json:"aborted,omitempty"`
	Error     string     `json:"error,omitempty"`
}

type Session struct {
	Version       string          `json:"version"`
	Timestamp     time.Time       `json:"timestamp"`
	GumVersion    string          `json:"gum_version"`
	Command       CommandType     `json:"command"`
	Description   string          `json:"description,omitempty"`
	Environment   Environment     `json:"environment"`
	TerminalSize  TerminalSize    `json:"terminal_size"`
	Args          json.RawMessage `json:"args"`
	Events        []Event         `json:"events,omitempty"`
	ReplayMode    ReplayMode      `json:"replay_mode"`
	ExitReason    ExitReason      `json:"exit_reason,omitempty"`
	Result        *Result         `json:"result,omitempty"`
}

func NewSession(cmd CommandType, gumVersion string) *Session {
	env := Environment{
		Term:    os.Getenv("TERM"),
		Columns: 80,
		Lines:   24,
		Lang:    os.Getenv("LANG"),
		Shell:   os.Getenv("SHELL"),
	}
	termSize := TerminalSize{Columns: 80, Lines: 24}

	if w, h, err := term.GetSize(os.Stdout.Fd()); err == nil {
		env.Columns = w
		env.Lines = h
		termSize.Columns = w
		termSize.Lines = h
	} else if w, h, err := term.GetSize(os.Stderr.Fd()); err == nil {
		env.Columns = w
		env.Lines = h
		termSize.Columns = w
		termSize.Lines = h
	}

	return &Session{
		Version:      Version,
		Timestamp:    time.Now(),
		GumVersion:   gumVersion,
		Command:      cmd,
		Environment:  env,
		TerminalSize: termSize,
		Events:       []Event{},
		ReplayMode:   ReplayModeResult,
	}
}

func (s *Session) SetArgs(args interface{}) error {
	data, err := json.MarshalIndent(args, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal args: %w", err)
	}
	s.Args = data
	return nil
}

func (s *Session) GetArgs(args interface{}) error {
	if len(s.Args) == 0 {
		return nil
	}
	return json.Unmarshal(s.Args, args)
}

func (s *Session) AddEvent(event Event) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	s.Events = append(s.Events, event)
}

func NewKeyEvent(key string, rune rune, alt, ctrl, shift bool) Event {
	data := KeyEventData{
		Key:   key,
		Alt:   alt,
		Ctrl:  ctrl,
		Shift: shift,
	}
	if rune != 0 {
		data.Rune = string(rune)
	}
	dataJSON, _ := json.Marshal(data)
	return Event{
		Type:      EventTypeKeyPress,
		Timestamp: time.Now(),
		Data:      dataJSON,
	}
}

func NewWindowResizeEvent(width, height int) Event {
	data := WindowResizeData{Width: width, Height: height}
	dataJSON, _ := json.Marshal(data)
	return Event{
		Type:      EventTypeWindowResize,
		Timestamp: time.Now(),
		Data:      dataJSON,
	}
}

func NewSimpleEvent(typ EventType) Event {
	return Event{
		Type:      typ,
		Timestamp: time.Now(),
	}
}

func (s *Session) AddKeyEvent(key string, rune rune, alt, ctrl, shift bool) {
	s.AddEvent(NewKeyEvent(key, rune, alt, ctrl, shift))
}

func (s *Session) AddWindowResizeEvent(width, height int) {
	s.AddEvent(NewWindowResizeEvent(width, height))
}

func (s *Session) AddSubmitEvent() {
	s.AddEvent(NewSimpleEvent(EventTypeSubmit))
	s.ExitReason = ExitReasonSubmit
}

func (s *Session) AddCancelEvent() {
	s.AddEvent(NewSimpleEvent(EventTypeCancel))
	s.ExitReason = ExitReasonCancel
}

func (s *Session) AddTimeoutEvent() {
	s.AddEvent(NewSimpleEvent(EventTypeTimeout))
	s.ExitReason = ExitReasonTimeout
}

func (s *Session) SetResult(result Result) {
	s.Result = &result
}

func (s *Session) SetReplayMode(mode ReplayMode) {
	s.ReplayMode = mode
}

func (s *Session) SetExitReason(reason ExitReason) {
	s.ExitReason = reason
}

func (s *Session) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}
	return nil
}

func Load(path string) (*Session, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read session file: %w", err)
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}
	return &s, nil
}

func (e *Event) GetKeyData() (*KeyEventData, error) {
	if e.Type != EventTypeKeyPress {
		return nil, fmt.Errorf("event type is %s, not key_press", e.Type)
	}
	var data KeyEventData
	if err := json.Unmarshal(e.Data, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (e *Event) GetWindowResizeData() (*WindowResizeData, error) {
	if e.Type != EventTypeWindowResize {
		return nil, fmt.Errorf("event type is %s, not window_resize", e.Type)
	}
	var data WindowResizeData
	if err := json.Unmarshal(e.Data, &data); err != nil {
		return nil, err
	}
	return &data, nil
}
