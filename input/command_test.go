package input

import (
	"bytes"
	"io"
	"os"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/gum/internal/program"
)

func captureStdout(f func()) string {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	done := make(chan string)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		done <- buf.String()
	}()

	f()

	w.Close()
	os.Stdout = oldStdout
	return <-done
}

func TestInput_SubmittedWithInitialValue(t *testing.T) {
	restore := program.SetRunner(&program.TestRunner{
		RunFunc: func(mdl tea.Model, opts ...tea.ProgramOption) (tea.Model, error) {
			m := mdl.(model)
			m.submitted = true
			return m, nil
		},
	})
	defer restore()

	opts := Options{
		Value: "test-initial-value",
	}

	output := captureStdout(func() {
		err := opts.Run()
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	expected := "test-initial-value\n"
	if output != expected {
		t.Errorf("expected stdout %q, got %q", expected, output)
	}
}

func TestInput_NotSubmittedReturnsError(t *testing.T) {
	restore := program.SetRunner(&program.TestRunner{
		RunFunc: func(mdl tea.Model, opts ...tea.ProgramOption) (tea.Model, error) {
			m := mdl.(model)
			m.submitted = false
			return m, nil
		},
	})
	defer restore()

	opts := Options{
		Value: "test-value",
	}

	output := captureStdout(func() {
		err := opts.Run()
		if err == nil {
			t.Error("expected error when not submitted, got nil")
		}
		if err != nil && err.Error() != "not submitted" {
			t.Errorf("expected error 'not submitted', got: %v", err)
		}
	})

	if output != "" {
		t.Errorf("expected empty stdout when not submitted, got %q", output)
	}
}

func TestInput_AbortReturnsError(t *testing.T) {
	restore := program.SetRunner(&program.TestRunner{
		RunFunc: func(model tea.Model, opts ...tea.ProgramOption) (tea.Model, error) {
			return model, tea.ErrInterrupted
		},
	})
	defer restore()

	opts := Options{
		Value: "test-value",
	}

	output := captureStdout(func() {
		err := opts.Run()
		if err == nil {
			t.Error("expected error when aborted, got nil")
		}
	})

	if output != "" {
		t.Errorf("expected empty stdout when aborted, got %q", output)
	}
}
