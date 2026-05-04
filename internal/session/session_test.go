package session

import (
	"os"
	"testing"
)

func TestNewSession(t *testing.T) {
	s := NewSession(CmdChoose, "0.1.0")

	if s.Version != Version {
		t.Errorf("expected Version %s, got %s", Version, s.Version)
	}
	if s.GumVersion != "0.1.0" {
		t.Errorf("expected GumVersion 0.1.0, got %s", s.GumVersion)
	}
	if s.Command != CmdChoose {
		t.Errorf("expected Command %s, got %s", CmdChoose, s.Command)
	}
	if s.Timestamp.IsZero() {
		t.Error("expected Timestamp to be set")
	}
}

func TestSessionArgs(t *testing.T) {
	s := NewSession(CmdInput, "0.1.0")

	args := InputArgs{
		Placeholder: "Test placeholder",
		Prompt:      "> ",
		Value:       "initial value",
		CharLimit:   100,
		Width:       50,
		Password:    false,
		Header:      "Test Header",
		ShowHelp:    true,
		Timeout:     "10s",
	}

	if err := s.SetArgs(args); err != nil {
		t.Fatalf("SetArgs failed: %v", err)
	}

	var loaded InputArgs
	if err := s.GetArgs(&loaded); err != nil {
		t.Fatalf("GetArgs failed: %v", err)
	}

	if loaded.Placeholder != args.Placeholder {
		t.Errorf("expected Placeholder %s, got %s", args.Placeholder, loaded.Placeholder)
	}
	if loaded.Prompt != args.Prompt {
		t.Errorf("expected Prompt %s, got %s", args.Prompt, loaded.Prompt)
	}
}

func TestSessionSaveAndLoad(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "session-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	s := NewSession(CmdChoose, "0.1.0")
	s.Description = "Test session"

	args := ChooseArgs{
		Options:         []string{"Option 1", "Option 2", "Option 3"},
		Limit:           1,
		Height:          10,
		Header:          "Choose one:",
		ShowHelp:        true,
		SelectIfOne:     false,
		InputDelimiter:  "\n",
		OutputDelimiter: "\n",
		Timeout:         "30s",
	}
	if err := s.SetArgs(args); err != nil {
		t.Fatalf("SetArgs failed: %v", err)
	}

	result := Result{
		ExitCode: 0,
		Output:   "Option 2",
		Selected: []string{"Option 2"},
		Aborted:  false,
	}
	s.SetResult(result)

	if err := s.Save(tmpfile.Name()); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Command != CmdChoose {
		t.Errorf("expected Command %s, got %s", CmdChoose, loaded.Command)
	}
	if loaded.Description != "Test session" {
		t.Errorf("expected Description 'Test session', got %s", loaded.Description)
	}
	if loaded.Result == nil {
		t.Fatal("expected Result to be set")
	}
	if loaded.Result.Output != "Option 2" {
		t.Errorf("expected Result.Output 'Option 2', got %s", loaded.Result.Output)
	}
	if loaded.Result.ExitCode != 0 {
		t.Errorf("expected Result.ExitCode 0, got %d", loaded.Result.ExitCode)
	}
}

func TestRecorder(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "recorder-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	rec := NewRecorder(CmdConfirm, "0.1.0").WithPath(tmpfile.Name())
	rec.Session().Description = "Test recorder"

	confirmed := true
	output := "Test output"
	selected := []string{"Choice A", "Choice B"}

	rec.WithConfirmed(&confirmed)
	rec.WithOutput(&output)
	rec.WithSelected(&selected)

	args := ConfirmArgs{
		Prompt:      "Are you sure?",
		Default:     true,
		ShowOutput:  false,
		Affirmative: "Yes",
		Negative:    "No",
		ShowHelp:    true,
		Timeout:     "10s",
	}
	if err := rec.SetArgs(args); err != nil {
		t.Fatalf("SetArgs failed: %v", err)
	}

	if err := rec.RecordResult(0, nil); err != nil {
		t.Fatalf("RecordResult failed: %v", err)
	}

	loaded, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Command != CmdConfirm {
		t.Errorf("expected Command %s, got %s", CmdConfirm, loaded.Command)
	}
	if loaded.Result == nil {
		t.Fatal("expected Result to be set")
	}
	if loaded.Result.ExitCode != 0 {
		t.Errorf("expected ExitCode 0, got %d", loaded.Result.ExitCode)
	}
	if loaded.Result.Aborted {
		t.Error("expected Aborted to be false")
	}
}

func TestRecorderError(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "recorder-error-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	rec := NewRecorder(CmdInput, "0.1.0").WithPath(tmpfile.Name())

	testErr := "user cancelled"
	returnedErr := rec.RecordResult(1, &testError{msg: testErr})
	if returnedErr == nil {
		t.Fatal("expected RecordResult to return original error")
	}
	if returnedErr.Error() != testErr {
		t.Errorf("expected RecordResult to return error %q, got %q", testErr, returnedErr.Error())
	}

	loaded, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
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
	if loaded.Result.Error != testErr {
		t.Errorf("expected Error %s, got %s", testErr, loaded.Result.Error)
	}
}

func TestReplayResult(t *testing.T) {
	s := NewSession(CmdFilter, "0.1.0")

	result := Result{
		ExitCode: 0,
		Output:   "filtered result",
		Selected: []string{"result1", "result2"},
		Aborted:  false,
	}
	s.SetResult(result)

	replayed, err := ReplayResult(s)
	if err != nil {
		t.Fatalf("ReplayResult failed: %v", err)
	}

	if replayed.Output != result.Output {
		t.Errorf("expected Output %s, got %s", result.Output, replayed.Output)
	}
	if len(replayed.Selected) != len(result.Selected) {
		t.Errorf("expected %d Selected items, got %d", len(result.Selected), len(replayed.Selected))
	}

	s2 := NewSession(CmdPager, "0.1.0")
	replayed2, err := ReplayResult(s2)
	if err != nil {
		t.Fatalf("ReplayResult for empty session failed: %v", err)
	}
	if replayed2.ExitCode != 0 {
		t.Errorf("expected ExitCode 0 for empty result, got %d", replayed2.ExitCode)
	}
}

func TestPrepareRecording(t *testing.T) {
	recFile, err := os.CreateTemp("", "rec-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(recFile.Name())
	recFile.Close()

	saveSession := NewSession(CmdInput, "0.1.0")
	saveSession.SetResult(Result{
		ExitCode: 0,
		Output:   "test replay",
		Aborted:  false,
	})
	saveSession.Save(recFile.Name())

	state, err := PrepareRecording(RecordOptions{
		Record:    "/tmp/test-record.json",
		Replay:    recFile.Name(),
		GumVersion: "0.1.0",
		Command:   CmdInput,
	})
	if err != nil {
		t.Fatalf("PrepareRecording failed: %v", err)
	}

	if !state.IsRecording {
		t.Error("expected IsRecording to be true")
	}
	if !state.IsReplaying {
		t.Error("expected IsReplaying to be true")
	}
	if state.Session == nil {
		t.Error("expected Session to be set")
	}
	if state.Recorder == nil {
		t.Error("expected Recorder to be set")
	}
}

func TestCommandTypeConstants(t *testing.T) {
	commands := []CommandType{
		CmdChoose,
		CmdInput,
		CmdConfirm,
		CmdFilter,
		CmdPager,
		CmdWrite,
		CmdFile,
		CmdTable,
	}

	expected := []string{
		"choose",
		"input",
		"confirm",
		"filter",
		"pager",
		"write",
		"file",
		"table",
	}

	for i, cmd := range commands {
		if string(cmd) != expected[i] {
			t.Errorf("expected CommandType %d to be %s, got %s", i, expected[i], cmd)
		}
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

func TestEventRecording(t *testing.T) {
	s := NewSession(CmdChoose, "0.1.0")

	if len(s.Events) != 0 {
		t.Errorf("expected 0 events, got %d", len(s.Events))
	}

	s.AddKeyEvent("a", 'a', false, false, false)
	if len(s.Events) != 1 {
		t.Errorf("expected 1 event after AddKeyEvent, got %d", len(s.Events))
	}
	if s.Events[0].Type != EventTypeKeyPress {
		t.Errorf("expected EventTypeKeyPress, got %s", s.Events[0].Type)
	}

	s.AddWindowResizeEvent(120, 40)
	if len(s.Events) != 2 {
		t.Errorf("expected 2 events after AddWindowResizeEvent, got %d", len(s.Events))
	}
	if s.Events[1].Type != EventTypeWindowResize {
		t.Errorf("expected EventTypeWindowResize, got %s", s.Events[1].Type)
	}

	s.AddSubmitEvent()
	if len(s.Events) != 3 {
		t.Errorf("expected 3 events after AddSubmitEvent, got %d", len(s.Events))
	}
	if s.Events[2].Type != EventTypeSubmit {
		t.Errorf("expected EventTypeSubmit, got %s", s.Events[2].Type)
	}
	if s.ExitReason != ExitReasonSubmit {
		t.Errorf("expected ExitReasonSubmit, got %s", s.ExitReason)
	}

	s2 := NewSession(CmdInput, "0.1.0")
	s2.AddCancelEvent()
	if s2.ExitReason != ExitReasonCancel {
		t.Errorf("expected ExitReasonCancel, got %s", s2.ExitReason)
	}

	s3 := NewSession(CmdFilter, "0.1.0")
	s3.AddTimeoutEvent()
	if s3.ExitReason != ExitReasonTimeout {
		t.Errorf("expected ExitReasonTimeout, got %s", s3.ExitReason)
	}
}

func TestEventData(t *testing.T) {
	s := NewSession(CmdInput, "0.1.0")

	s.AddKeyEvent("enter", '\r', false, false, false)
	keyEvent := s.Events[0]
	if keyEvent.Type != EventTypeKeyPress {
		t.Errorf("expected EventTypeKeyPress, got %s", keyEvent.Type)
	}

	data, err := keyEvent.GetKeyData()
	if err != nil {
		t.Fatalf("GetKeyData failed: %v", err)
	}
	if data.Key != "enter" {
		t.Errorf("expected key 'enter', got %s", data.Key)
	}

	s.AddWindowResizeEvent(100, 30)
	resizeEvent := s.Events[1]
	resizeData, err := resizeEvent.GetWindowResizeData()
	if err != nil {
		t.Fatalf("GetWindowResizeData failed: %v", err)
	}
	if resizeData.Width != 100 {
		t.Errorf("expected Width 100, got %d", resizeData.Width)
	}
	if resizeData.Height != 30 {
		t.Errorf("expected Height 30, got %d", resizeData.Height)
	}
}

func TestReplayMode(t *testing.T) {
	s := NewSession(CmdChoose, "0.1.0")

	if s.ReplayMode != ReplayModeResult {
		t.Errorf("expected default ReplayModeResult, got %s", s.ReplayMode)
	}

	if s.SupportsEventReplay() {
		t.Error("expected SupportsEventReplay to be false when ReplayMode is Result")
	}

	s.SetReplayMode(ReplayModeEvent)
	if s.ReplayMode != ReplayModeEvent {
		t.Errorf("expected ReplayModeEvent, got %s", s.ReplayMode)
	}

	if s.SupportsEventReplay() {
		t.Error("expected SupportsEventReplay to be false when no events recorded")
	}

	s.AddKeyEvent("a", 'a', false, false, false)

	if !s.SupportsEventReplay() {
		t.Error("expected SupportsEventReplay to be true when ReplayMode is Event and events exist")
	}

	s.SetReplayMode(ReplayModeResult)
	s.SetResult(Result{ExitCode: 0, Aborted: false})
	if !s.SupportsResultReplay() {
		t.Error("expected SupportsResultReplay to be true")
	}
}

func TestDetermineReplayStrategy(t *testing.T) {
	s1 := NewSession(CmdInput, "0.1.0")
	s1.SetResult(Result{ExitCode: 0, Output: "test"})

	mode := DetermineReplayStrategy(s1, ReplayStrategyAuto)
	if mode != ReplayModeResult {
		t.Errorf("expected ReplayModeResult for auto strategy with only result, got %s", mode)
	}

	s2 := NewSession(CmdChoose, "0.1.0")
	s2.SetReplayMode(ReplayModeEvent)
	s2.AddKeyEvent("down", 0, false, false, false)
	s2.AddKeyEvent("enter", '\r', false, false, false)
	s2.SetResult(Result{ExitCode: 0, Output: "Option 2", Aborted: false})

	mode2 := DetermineReplayStrategy(s2, ReplayStrategyAuto)
	if mode2 != ReplayModeEvent {
		t.Errorf("expected ReplayModeEvent for auto strategy with events, got %s", mode2)
	}

	mode3 := DetermineReplayStrategy(s2, ReplayStrategyResult)
	if mode3 != ReplayModeResult {
		t.Errorf("expected ReplayModeResult for explicit result strategy with result, got %s", mode3)
	}

	s3 := NewSession(CmdFilter, "0.1.0")
	s3.SetReplayMode(ReplayModeEvent)
	s3.AddKeyEvent("a", 'a', false, false, false)

	mode4 := DetermineReplayStrategy(s3, ReplayStrategyResult)
	if mode4 != "" {
		t.Errorf("expected empty mode when result strategy requested but no result exists, got %s", mode4)
	}
}

func TestExitReason(t *testing.T) {
	s := NewSession(CmdConfirm, "0.1.0")

	s.SetExitReason(ExitReasonSubmit)
	if s.ExitReason != ExitReasonSubmit {
		t.Errorf("expected ExitReasonSubmit, got %s", s.ExitReason)
	}

	s.SetExitReason(ExitReasonCancel)
	if s.ExitReason != ExitReasonCancel {
		t.Errorf("expected ExitReasonCancel, got %s", s.ExitReason)
	}

	s.SetExitReason(ExitReasonError)
	if s.ExitReason != ExitReasonError {
		t.Errorf("expected ExitReasonError, got %s", s.ExitReason)
	}
}

func TestSimpleEventCreation(t *testing.T) {
	submitEvent := NewSimpleEvent(EventTypeSubmit)
	if submitEvent.Type != EventTypeSubmit {
		t.Errorf("expected EventTypeSubmit, got %s", submitEvent.Type)
	}
	if submitEvent.Timestamp.IsZero() {
		t.Error("expected Timestamp to be set")
	}

	cancelEvent := NewSimpleEvent(EventTypeCancel)
	if cancelEvent.Type != EventTypeCancel {
		t.Errorf("expected EventTypeCancel, got %s", cancelEvent.Type)
	}

	timeoutEvent := NewSimpleEvent(EventTypeTimeout)
	if timeoutEvent.Type != EventTypeTimeout {
		t.Errorf("expected EventTypeTimeout, got %s", timeoutEvent.Type)
	}
}

func TestKeyDataToSequence(t *testing.T) {
	testCases := []struct {
		name     string
		data     *KeyEventData
		expected string
	}{
		{"enter", &KeyEventData{Key: "enter"}, "\r"},
		{"escape", &KeyEventData{Key: "esc"}, "\x1b"},
		{"backspace", &KeyEventData{Key: "backspace"}, "\x7f"},
		{"tab", &KeyEventData{Key: "tab"}, "\t"},
		{"up", &KeyEventData{Key: "up"}, "\x1b[A"},
		{"down", &KeyEventData{Key: "down"}, "\x1b[B"},
		{"right", &KeyEventData{Key: "right"}, "\x1b[C"},
		{"left", &KeyEventData{Key: "left"}, "\x1b[D"},
		{"rune a", &KeyEventData{Rune: "a"}, "a"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := keyDataToSequence(tc.data)
			if result != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, result)
			}
		})
	}
}

func TestSessionWithEventsSaveLoad(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "session-events-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	s := NewSession(CmdChoose, "0.1.0")
	s.Description = "Session with events"

	s.AddKeyEvent("down", 0, false, false, false)
	s.AddKeyEvent("down", 0, false, false, false)
	s.AddSubmitEvent()

	s.SetReplayMode(ReplayModeEvent)

	args := ChooseArgs{
		Options: []string{"A", "B", "C"},
		Limit:   1,
	}
	s.SetArgs(args)

	result := Result{
		ExitCode: 0,
		Output:   "B",
		Selected: []string{"B"},
		Aborted:  false,
	}
	s.SetResult(result)

	if err := s.Save(tmpfile.Name()); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(loaded.Events) != 3 {
		t.Errorf("expected 3 events, got %d", len(loaded.Events))
	}

	if loaded.ReplayMode != ReplayModeEvent {
		t.Errorf("expected ReplayModeEvent, got %s", loaded.ReplayMode)
	}

	if loaded.ExitReason != ExitReasonSubmit {
		t.Errorf("expected ExitReasonSubmit, got %s", loaded.ExitReason)
	}

	if loaded.Result == nil || loaded.Result.Output != "B" {
		t.Error("expected result to be loaded correctly")
	}
}

func TestHandleResultRecording(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "handle-result-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	state := &RecordingState{
		IsRecording: true,
		Recorder: NewRecorder(CmdInput, "0.1.0").WithPath(tmpfile.Name()),
	}

	output := "test output"
	args := InputArgs{Prompt: "> "}

	err = HandleResultRecording(state, args, &output, nil, nil, true, nil)
	if err != nil {
		t.Fatalf("HandleResultRecording failed: %v", err)
	}

	loaded, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.ExitReason != ExitReasonSubmit {
		t.Errorf("expected ExitReasonSubmit, got %s", loaded.ExitReason)
	}

	if loaded.Result == nil || loaded.Result.Output != "test output" {
		t.Error("expected result to be recorded correctly")
	}
}

func TestHandleResultRecordingCancelled(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "handle-cancelled-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	state := &RecordingState{
		IsRecording: true,
		Recorder: NewRecorder(CmdChoose, "0.1.0").WithPath(tmpfile.Name()),
	}

	err = HandleResultRecording(state, nil, nil, nil, nil, false, nil)
	if err == nil {
		t.Error("expected HandleResultRecording to return error for cancelled")
	}

	loaded, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.ExitReason != ExitReasonCancel {
		t.Errorf("expected ExitReasonCancel, got %s", loaded.ExitReason)
	}

	if loaded.Result == nil || !loaded.Result.Aborted {
		t.Error("expected Aborted to be true")
	}
}

func TestReplayWithFallback_ResultOnly(t *testing.T) {
	s := NewSession(CmdChoose, "test")

	result := Result{
		ExitCode: 0,
		Output:   "Test Output",
		Aborted:  false,
	}
	s.SetResult(result)

	if s.SupportsEventReplay() {
		t.Error("expected SupportsEventReplay to be false for result-only session")
	}
	if !s.SupportsResultReplay() {
		t.Error("expected SupportsResultReplay to be true")
	}

	replayInfo, err := ReplayWithFallback(s)
	if err != nil {
		t.Fatalf("ReplayWithFallback failed: %v", err)
	}

	if replayInfo.Mode != ReplayModeResult {
		t.Errorf("expected ReplayModeResult, got %s", replayInfo.Mode)
	}
	if replayInfo.EventReplayOk {
		t.Error("expected EventReplayOk to be false")
	}
	if replayInfo.Result.Output != "Test Output" {
		t.Errorf("expected Output 'Test Output', got %q", replayInfo.Result.Output)
	}
}

func TestReplayWithFallback_EventAndResult(t *testing.T) {
	s := NewSession(CmdChoose, "test")

	s.SetReplayMode(ReplayModeEvent)
	s.AddKeyEvent("down", 0, false, false, false)
	s.AddKeyEvent("enter", '\r', false, false, false)
	s.AddSubmitEvent()

	result := Result{
		ExitCode: 0,
		Output:   "Option B",
		Aborted:  false,
	}
	s.SetResult(result)

	if !s.SupportsEventReplay() {
		t.Error("expected SupportsEventReplay to be true")
	}
	if !s.SupportsResultReplay() {
		t.Error("expected SupportsResultReplay to be true")
	}

	replayInfo, err := ReplayWithFallback(s)
	if err != nil {
		t.Fatalf("ReplayWithFallback failed: %v", err)
	}

	if replayInfo.Mode != ReplayModeEvent {
		t.Errorf("expected ReplayModeEvent, got %s", replayInfo.Mode)
	}
	if !replayInfo.EventReplayOk {
		t.Error("expected EventReplayOk to be true")
	}
	if replayInfo.Result.Output != "Option B" {
		t.Errorf("expected Output 'Option B', got %q", replayInfo.Result.Output)
	}
}

func TestReplayWithFallback_NoResult(t *testing.T) {
	s := NewSession(CmdChoose, "test")

	s.SetReplayMode(ReplayModeEvent)
	s.AddKeyEvent("down", 0, false, false, false)

	if !s.SupportsEventReplay() {
		t.Error("expected SupportsEventReplay to be true when ReplayMode is Event and has events")
	}
	if s.SupportsResultReplay() {
		t.Error("expected SupportsResultReplay to be false when no result is set")
	}

	_, err := ReplayWithFallback(s)
	if err == nil {
		t.Error("expected ReplayWithFallback to fail when no result exists")
	}
	if err.Error() != "session has no result for replay" {
		t.Errorf("expected error 'session has no result for replay', got %q", err.Error())
	}
}

func TestMustReplayResult(t *testing.T) {
	s := NewSession(CmdInput, "test")

	_, err := MustReplayResult(s)
	if err == nil {
		t.Error("expected MustReplayResult to fail when no result exists")
	}

	result := Result{
		ExitCode: 1,
		Output:   "User cancelled",
		Aborted:  true,
		Error:    "user pressed escape",
	}
	s.SetResult(result)

	replayed, err := MustReplayResult(s)
	if err != nil {
		t.Fatalf("MustReplayResult failed: %v", err)
	}

	if replayed.ExitCode != 1 {
		t.Errorf("expected ExitCode 1, got %d", replayed.ExitCode)
	}
	if !replayed.Aborted {
		t.Error("expected Aborted to be true")
	}
	if replayed.Error != "user pressed escape" {
		t.Errorf("expected Error 'user pressed escape', got %q", replayed.Error)
	}
}

func TestReplayModeToString(t *testing.T) {
	if ReplayModeToString(ReplayModeEvent) != "event" {
		t.Errorf("expected 'event', got %s", ReplayModeToString(ReplayModeEvent))
	}
	if ReplayModeToString(ReplayModeResult) != "result" {
		t.Errorf("expected 'result', got %s", ReplayModeToString(ReplayModeResult))
	}
}

func TestDetermineReplayStrategy_ExplicitResult(t *testing.T) {
	s := NewSession(CmdChoose, "test")
	s.SetReplayMode(ReplayModeEvent)
	s.AddKeyEvent("enter", '\r', false, false, false)
	s.SetResult(Result{ExitCode: 0, Output: "test"})

	mode := DetermineReplayStrategy(s, ReplayStrategyResult)
	if mode != ReplayModeResult {
		t.Errorf("expected ReplayModeResult for explicit result strategy, got %s", mode)
	}
}

func TestDetermineReplayStrategy_ExplicitEvent(t *testing.T) {
	s := NewSession(CmdChoose, "test")
	s.SetReplayMode(ReplayModeEvent)
	s.AddKeyEvent("enter", '\r', false, false, false)
	s.SetResult(Result{ExitCode: 0, Output: "test"})

	mode := DetermineReplayStrategy(s, ReplayStrategyEvent)
	if mode != ReplayModeEvent {
		t.Errorf("expected ReplayModeEvent for explicit event strategy with events, got %s", mode)
	}
}

func TestDetermineReplayStrategy_EventWithoutEvents(t *testing.T) {
	s := NewSession(CmdChoose, "test")
	s.SetResult(Result{ExitCode: 0, Output: "test"})

	mode := DetermineReplayStrategy(s, ReplayStrategyEvent)
	if mode != "" {
		t.Errorf("expected empty mode when event strategy requested but no events, got %s", mode)
	}
}
