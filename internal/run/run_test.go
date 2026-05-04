package run

import (
	"errors"
	"fmt"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type testModel struct {
	submitted bool
	value     string
}

func (m testModel) Init() tea.Cmd { return nil }

func (m testModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "enter" {
			m.submitted = true
			return m, tea.Quit
		}
		if msg.String() == "a" {
			m.value = "pressed_a"
		}
	}
	return m, nil
}

func (m testModel) View() string { return "test" }

func (m testModel) Submitted() bool { return m.submitted }

func TestProgramOptions(t *testing.T) {
	opts := DefaultProgramOptions()
	if opts.Output == nil {
		t.Error("DefaultProgramOptions should have Output set")
	}

	WithAltScreen()(&opts)
	if !opts.AltScreen {
		t.Error("WithAltScreen should set AltScreen to true")
	}

	WithReportFocus()(&opts)
	if !opts.ReportFocus {
		t.Error("WithReportFocus should set ReportFocus to true")
	}
}

func TestRunnerWithTimeout(t *testing.T) {
	r := New(DefaultProgramOptions())
	r.WithTimeout(5 * time.Second)
	r.WithAltScreen(true)
	r.WithReportFocus(true)
}

func TestCheckSubmitted(t *testing.T) {
	m := testModel{submitted: true}
	err := CheckSubmitted(m, "not submitted")
	if err != nil {
		t.Errorf("CheckSubmitted should return nil when submitted is true, got: %v", err)
	}

	m2 := testModel{submitted: false}
	err = CheckSubmitted(m2, "not submitted")
	if err == nil {
		t.Error("CheckSubmitted should return error when submitted is false")
	}
	if err.Error() != "not submitted" {
		t.Errorf("CheckSubmitted error message should be 'not submitted', got: %v", err.Error())
	}
}

func TestErrorWrapping(t *testing.T) {
	var testError = errors.New("test error")

	wrapped1 := fmt.Errorf("unable to pick selection: %w", testError)
	if !errors.Is(wrapped1, testError) {
		t.Error("wrapped error should contain original error")
	}
	if wrapped1.Error() != "unable to pick selection: test error" {
		t.Errorf("error message should be 'unable to pick selection: test error', got: %v", wrapped1.Error())
	}

	wrapped2 := fmt.Errorf("failed to run input: %w", testError)
	if wrapped2.Error() != "failed to run input: test error" {
		t.Errorf("error message should be 'failed to run input: test error', got: %v", wrapped2.Error())
	}

	wrapped3 := fmt.Errorf("unable to confirm: %w", testError)
	if wrapped3.Error() != "unable to confirm: test error" {
		t.Errorf("error message should be 'unable to confirm: test error', got: %v", wrapped3.Error())
	}

	wrapped4 := fmt.Errorf("unable to run filter: %w", testError)
	if wrapped4.Error() != "unable to run filter: test error" {
		t.Errorf("error message should be 'unable to run filter: test error', got: %v", wrapped4.Error())
	}

	wrapped5 := fmt.Errorf("unable to start program: %w", testError)
	if wrapped5.Error() != "unable to start program: test error" {
		t.Errorf("error message should be 'unable to start program: test error', got: %v", wrapped5.Error())
	}
}
