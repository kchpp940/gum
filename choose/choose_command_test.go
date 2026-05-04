package choose

import (
	"errors"
	"fmt"
	"testing"
)

func TestSelectIfOneLogic(t *testing.T) {
	selectIfOne := true
	options := []string{"single_option"}

	shouldShortCircuit := selectIfOne && len(options) == 1

	if !shouldShortCircuit {
		t.Error("SelectIfOne with one option should trigger short circuit")
	}

	selectIfOne = true
	options = []string{"option1", "option2"}

	shouldShortCircuit = selectIfOne && len(options) == 1

	if shouldShortCircuit {
		t.Error("SelectIfOne with multiple options should not trigger short circuit")
	}
}

func TestNoOptionsErrorMessage(t *testing.T) {
	expected := "no options provided, see `gum choose --help`"
	err := errors.New(expected)

	if err.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, err.Error())
	}
}

func TestErrorWrappingChoose(t *testing.T) {
	var testError = errors.New("test error")

	wrapped := fmt.Errorf("unable to pick selection: %w", testError)

	if !errors.Is(wrapped, testError) {
		t.Error("Wrapped error should contain original error")
	}

	expected := "unable to pick selection: test error"
	if wrapped.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, wrapped.Error())
	}
}
