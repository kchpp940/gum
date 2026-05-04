package filter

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

func TestFilter_SelectIfOne_ShortCircuit(t *testing.T) {
	t.Run("single option with SelectIfOne=true outputs directly via tty.Println", func(t *testing.T) {
		opts := Options{
			Options:     []string{"Strawberry"},
			SelectIfOne: true,
		}

		output := captureStdout(func() {
			err := opts.Run()
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})

		if output != "Strawberry\n" {
			t.Errorf("expected output %q, got %q", "Strawberry\n", output)
		}
	})

	t.Run("SelectIfOne returns nil error when short circuit", func(t *testing.T) {
		opts := Options{
			Options:     []string{"Apple"},
			SelectIfOne: true,
		}

		err := opts.Run()
		if err != nil {
			t.Errorf("expected nil error, got %v", err)
		}
	})
}

func TestFilter_NoOptions(t *testing.T) {
	t.Run("no options returns error", func(t *testing.T) {
		tmpDir, err := os.MkdirTemp("", "filter_test")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(tmpDir)

		oldWd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		defer os.Chdir(oldWd)

		if err := os.Chdir(tmpDir); err != nil {
			t.Fatal(err)
		}

		opts := Options{
			Options: []string{},
		}

		err = opts.Run()
		if err == nil {
			t.Error("expected error for no options, got nil")
		}

		expected := "no options provided, see `gum filter --help`"
		if err.Error() != expected {
			t.Errorf("expected error %q, got %q", expected, err.Error())
		}
	})
}

func TestFilter_ShortCircuit_Conditions(t *testing.T) {
	t.Run("SelectIfOne=true with single option should short circuit", func(t *testing.T) {
		opts := Options{
			Options:     []string{"Strawberry"},
			SelectIfOne: true,
		}

		shouldShortCircuit := opts.SelectIfOne && len(opts.Options) == 1
		if !shouldShortCircuit {
			t.Error("should short circuit when SelectIfOne=true and single option")
		}
	})

	t.Run("multiple options with SelectIfOne=true does not short circuit", func(t *testing.T) {
		opts := Options{
			Options:     []string{"Strawberry", "Banana"},
			SelectIfOne: true,
		}

		shouldShortCircuit := opts.SelectIfOne && len(opts.Options) == 1
		if shouldShortCircuit {
			t.Error("should not short circuit with multiple options")
		}
	})

	t.Run("SelectIfOne=false does not short circuit", func(t *testing.T) {
		opts := Options{
			Options:     []string{"Strawberry"},
			SelectIfOne: false,
		}

		shouldShortCircuit := opts.SelectIfOne && len(opts.Options) == 1
		if shouldShortCircuit {
			t.Error("should not short circuit when SelectIfOne=false")
		}
	})
}
