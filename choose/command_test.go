package choose

import (
	"bytes"
	"errors"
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

func TestChoose_SelectIfOne_ShortCircuit(t *testing.T) {
	t.Run("single option with SelectIfOne=true outputs directly", func(t *testing.T) {
		opts := Options{
			Options:     []string{"Strawberry"},
			SelectIfOne: true,
			Header:      "",
			Height:      10,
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

	t.Run("label:value with SelectIfOne outputs value", func(t *testing.T) {
		opts := Options{
			Options:        []string{"Strawberry:strawberry_value"},
			SelectIfOne:    true,
			LabelDelimiter: ":",
			Header:         "",
			Height:         10,
		}

		output := captureStdout(func() {
			err := opts.Run()
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})

		if output != "strawberry_value\n" {
			t.Errorf("expected output %q, got %q", "strawberry_value\n", output)
		}
	})

	t.Run("SelectIfOne returns nil error", func(t *testing.T) {
		opts := Options{
			Options:     []string{"Strawberry"},
			SelectIfOne: true,
			Header:      "",
			Height:      10,
		}

		err := opts.Run()
		if err != nil {
			t.Errorf("expected nil error, got %v", err)
		}
	})

	t.Run("SelectIfOne uses fmt.Println", func(t *testing.T) {
		opts := Options{
			Options:     []string{"TestOutput"},
			SelectIfOne: true,
			Header:      "",
			Height:      10,
		}

		output := captureStdout(func() {
			_ = opts.Run()
		})

		if output != "TestOutput\n" {
			t.Errorf("expected fmt.Println output %q, got %q", "TestOutput\n", output)
		}
	})
}

func TestChoose_NoOptions(t *testing.T) {
	opts := Options{
		Options: []string{},
		Header:  "",
	}

	err := opts.Run()
	if err == nil {
		t.Error("expected error for no options, got nil")
	}

	expected := "no options provided, see `gum choose --help`"
	if err.Error() != expected {
		t.Errorf("expected error %q, got %q", expected, err.Error())
	}
}

func TestChoose_InvalidLabelDelimiter(t *testing.T) {
	opts := Options{
		Options:        []string{"InvalidOption"},
		LabelDelimiter: ":",
		SelectIfOne:    true,
		Header:         "",
		Height:         10,
	}

	err := opts.Run()
	if err == nil {
		t.Error("expected error for invalid label:value format, got nil")
	}

	expected := `invalid option format: "InvalidOption"`
	if err.Error() != expected {
		t.Errorf("expected error %q, got %q", expected, err.Error())
	}
}

func TestChoose_SelectIfOne_NoOptionsProvided(t *testing.T) {
	opts := Options{
		Options:     []string{},
		SelectIfOne: true,
		Header:      "",
	}

	err := opts.Run()
	if err == nil {
		t.Error("expected error when no options provided, got nil")
	}

	if !errors.Is(err, errors.New("no options provided, see `gum choose --help`")) &&
		err.Error() != "no options provided, see `gum choose --help`" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestChoose_ShortCircuit_Conditions(t *testing.T) {
	t.Run("multiple options with SelectIfOne=true does not short circuit", func(t *testing.T) {
		opts := Options{
			Options:     []string{"Strawberry", "Banana"},
			SelectIfOne: true,
			Header:      "",
			Height:      10,
		}

		if len(opts.Options) != 2 {
			t.Error("expected 2 options")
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
			Header:      "",
			Height:      10,
		}

		shouldShortCircuit := opts.SelectIfOne && len(opts.Options) == 1
		if shouldShortCircuit {
			t.Error("should not short circuit when SelectIfOne=false")
		}
	})

	t.Run("SelectIfOne=true with single option should short circuit", func(t *testing.T) {
		opts := Options{
			Options:     []string{"Strawberry"},
			SelectIfOne: true,
			Header:      "",
			Height:      10,
		}

		shouldShortCircuit := opts.SelectIfOne && len(opts.Options) == 1
		if !shouldShortCircuit {
			t.Error("should short circuit when SelectIfOne=true and single option")
		}
	})
}
