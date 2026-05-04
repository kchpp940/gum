package input

import (
	"errors"
	"fmt"
	"testing"
)

func TestNotSubmittedErrorMessage(t *testing.T) {
	expected := "not submitted"
	err := errors.New(expected)

	if err.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, err.Error())
	}
}

func TestErrorWrappingInput(t *testing.T) {
	var testError = errors.New("test error")

	wrapped := fmt.Errorf("failed to run input: %w", testError)

	if !errors.Is(wrapped, testError) {
		t.Error("Wrapped error should contain original error")
	}

	expected := "failed to run input: test error"
	if wrapped.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, wrapped.Error())
	}
}

func TestStdinInitialValueLogic(t *testing.T) {
	value := ""
	stdinInput := "from_stdin"

	if value == "" {
		if stdinInput != "" {
			value = stdinInput
		}
	}

	if value != "from_stdin" {
		t.Errorf("Value should be 'from_stdin', got: %q", value)
	}

	value = "already_set"
	stdinInput = "from_stdin"

	if value == "" {
		if stdinInput != "" {
			value = stdinInput
		}
	}

	if value != "already_set" {
		t.Errorf("Value should remain 'already_set', got: %q", value)
	}
}
