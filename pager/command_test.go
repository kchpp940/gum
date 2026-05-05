package pager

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

func TestPager_WithContentExitsCleanly(t *testing.T) {
	restore := program.SetRunner(&program.TestRunner{
		RunFunc: func(model tea.Model, opts ...tea.ProgramOption) (tea.Model, error) {
			return model, nil
		},
	})
	defer restore()

	opts := Options{
		Content: "line 1\nline 2\nline 3",
	}

	output := captureStdout(func() {
		err := opts.Run()
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	if output != "" {
		t.Errorf("expected empty stdout for pager, got %q", output)
	}
}

func TestPager_WithContentAbortReturnsError(t *testing.T) {
	restore := program.SetRunner(&program.TestRunner{
		RunFunc: func(model tea.Model, opts ...tea.ProgramOption) (tea.Model, error) {
			return model, tea.ErrInterrupted
		},
	})
	defer restore()

	opts := Options{
		Content: "test content",
	}

	output := captureStdout(func() {
		err := opts.Run()
		if err == nil {
			t.Error("expected error when aborted, got nil")
		}
	})

	if output != "" {
		t.Errorf("expected empty stdout when pager aborted, got %q", output)
	}
}
