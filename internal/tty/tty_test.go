package tty

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func captureStdout(f func()) string {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return ""
	}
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

func TestPrintln(t *testing.T) {
	t.Run("Println outputs to stdout", func(t *testing.T) {
		output := captureStdout(func() {
			Println("test message")
		})

		if output != "test message\n" {
			t.Errorf("expected 'test message\\n', got %q", output)
		}
	})

	t.Run("Println with empty string", func(t *testing.T) {
		output := captureStdout(func() {
			Println("")
		})

		if output != "\n" {
			t.Errorf("expected '\\n', got %q", output)
		}
	})

	t.Run("Println with special characters", func(t *testing.T) {
		output := captureStdout(func() {
			Println("line1\nline2")
		})

		expected := "line1\nline2\n"
		if output != expected {
			t.Errorf("expected %q, got %q", expected, output)
		}
	})
}

func TestPrintln_ANSI_Stripping(t *testing.T) {
	t.Run("ANSI sequences may be stripped in non-TTY environment", func(t *testing.T) {
		output := captureStdout(func() {
			Println("\x1b[31mred text\x1b[0m")
		})

		if len(output) == 0 {
			t.Error("expected some output")
		}

		t.Logf("output: %q", output)
	})
}

func TestPrintln_MultipleCalls(t *testing.T) {
	t.Run("multiple Println calls append to stdout", func(t *testing.T) {
		output := captureStdout(func() {
			Println("first")
			Println("second")
		})

		expected := "first\nsecond\n"
		if output != expected {
			t.Errorf("expected %q, got %q", expected, output)
		}
	})
}
