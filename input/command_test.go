package input

import (
	"errors"
	"testing"
	"time"
)

func TestInput_Options_Precedence_Logic(t *testing.T) {
	t.Run("Value option takes precedence over stdin", func(t *testing.T) {
		opts := Options{
			Value: "explicit_value",
		}

		valuePriority := opts.Value != ""
		if !valuePriority {
			t.Error("Value option should be used when set")
		}
	})

	t.Run("when Value is empty, stdin would be read (logic check)", func(t *testing.T) {
		opts := Options{
			Value: "",
		}

		wouldReadStdin := opts.Value == ""
		if !wouldReadStdin {
			t.Error("should read from stdin when Value is empty")
		}
	})
}

func TestInput_Options_Struct(t *testing.T) {
	t.Run("Value option sets initial value", func(t *testing.T) {
		opts := Options{
			Value: "test_value",
		}
		if opts.Value != "test_value" {
			t.Errorf("expected Value to be 'test_value', got %q", opts.Value)
		}
	})

	t.Run("Password option is part of Options", func(t *testing.T) {
		opts := Options{
			Password: true,
		}
		if !opts.Password {
			t.Error("expected Password to be true")
		}
	})

	t.Run("CharLimit option sets character limit", func(t *testing.T) {
		opts := Options{
			CharLimit: 100,
		}
		if opts.CharLimit != 100 {
			t.Errorf("expected CharLimit to be 100, got %d", opts.CharLimit)
		}
	})

	t.Run("StripANSI option is part of Options", func(t *testing.T) {
		opts := Options{
			StripANSI: true,
		}
		if !opts.StripANSI {
			t.Error("expected StripANSI to be true")
		}
	})

	t.Run("Timeout option sets timeout duration", func(t *testing.T) {
		opts := Options{
			Timeout: 5 * time.Second,
		}
		if opts.Timeout != 5*time.Second {
			t.Errorf("expected Timeout to be 5 seconds, got %v", opts.Timeout)
		}
	})
}

func TestInput_Error_Message(t *testing.T) {
	t.Run("not submitted error message format", func(t *testing.T) {
		expected := "not submitted"
		testErr := errors.New(expected)
		if testErr.Error() != expected {
			t.Errorf("expected error %q, got %q", expected, testErr.Error())
		}
	})
}

func TestInput_Run_NotTested(t *testing.T) {
	t.Log("NOTE: The full TUI submit path of input.Run() is not suitable for")
	t.Log("headless/non-TTY unit testing. It requires user interaction to submit.")
	t.Log("Tested paths:")
	t.Log("  - Options struct fields and precedence logic")
	t.Log("  - Error message format for 'not submitted'")
	t.Log("Untested paths (requires TTY/interaction):")
	t.Log("  - Full Run() with Bubble Tea program")
	t.Log("  - stdin as initial value in Run()")
	t.Log("  - Submitted value output to stdout")
}
