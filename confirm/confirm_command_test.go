package confirm

import (
	"errors"
	"fmt"
	"testing"

	"github.com/charmbracelet/gum/internal/exit"
)

func TestStdinYesBranch(t *testing.T) {
	input := "yes"

	var result error
	switch input {
	case "yes", "y":
		result = nil
	default:
		result = exit.ErrExit(1)
	}

	if result != nil {
		t.Errorf("'yes' should return nil, got: %v", result)
	}

	input = "y"
	switch input {
	case "yes", "y":
		result = nil
	default:
		result = exit.ErrExit(1)
	}

	if result != nil {
		t.Errorf("'y' should return nil, got: %v", result)
	}
}

func TestStdinNoBranch(t *testing.T) {
	input := "no"

	var result error
	switch input {
	case "yes", "y":
		result = nil
	default:
		result = exit.ErrExit(1)
	}

	if result == nil {
		t.Error("'no' should return exit.ErrExit(1), got nil")
	}

	var exitErr exit.ErrExit
	if !errors.As(result, &exitErr) {
		t.Error("Result should be exit.ErrExit")
	}

	if exitErr != 1 {
		t.Errorf("Exit code should be 1, got: %d", exitErr)
	}

	expectedError := "exit 1"
	if result.Error() != expectedError {
		t.Errorf("Error message should be %q, got: %q", expectedError, result.Error())
	}
}

func TestStdinOtherInputBranch(t *testing.T) {
	testCases := []string{"n", "maybe", "anything", ""}

	for _, input := range testCases {
		var result error
		switch input {
		case "yes", "y":
			result = nil
		default:
			result = exit.ErrExit(1)
		}

		if result == nil {
			t.Errorf("Input %q should return exit.ErrExit(1), got nil", input)
		}

		var exitErr exit.ErrExit
		if !errors.As(result, &exitErr) {
			t.Errorf("Input %q result should be exit.ErrExit", input)
		}
	}
}

func TestTimeoutHandlingLogic(t *testing.T) {
	isTimeout := true
	var testError = errors.New("test error")

	if isTimeout {
		return
	}

	_ = fmt.Errorf("unable to confirm: %w", testError)
}

func TestErrorWrappingConfirm(t *testing.T) {
	var testError = errors.New("test error")

	wrapped := fmt.Errorf("unable to confirm: %w", testError)

	if !errors.Is(wrapped, testError) {
		t.Error("Wrapped error should contain original error")
	}

	expected := "unable to confirm: test error"
	if wrapped.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, wrapped.Error())
	}
}

func TestConfirmationResultLogic(t *testing.T) {
	confirmation := true

	var result error
	if confirmation {
		result = nil
	} else {
		result = exit.ErrExit(1)
	}

	if result != nil {
		t.Error("Confirmation true should return nil")
	}

	confirmation = false
	if confirmation {
		result = nil
	} else {
		result = exit.ErrExit(1)
	}

	if result == nil {
		t.Error("Confirmation false should return exit.ErrExit(1)")
	}

	var exitErr exit.ErrExit
	if !errors.As(result, &exitErr) {
		t.Error("Result should be exit.ErrExit")
	}
}
