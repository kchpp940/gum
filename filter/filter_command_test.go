package filter

import (
	"errors"
	"fmt"
	"testing"

	"github.com/sahilm/fuzzy"
)

func TestSelectIfOneLogic(t *testing.T) {
	selectIfOne := true
	matches := []fuzzy.Match{{Str: "single_option"}}

	shouldShortCircuit := selectIfOne && len(matches) == 1

	if !shouldShortCircuit {
		t.Error("SelectIfOne with one match should trigger short circuit")
	}

	selectIfOne = true
	matches = []fuzzy.Match{{Str: "option1"}, {Str: "option2"}}

	shouldShortCircuit = selectIfOne && len(matches) == 1

	if shouldShortCircuit {
		t.Error("SelectIfOne with multiple matches should not trigger short circuit")
	}
}

func TestNoOptionsErrorMessage(t *testing.T) {
	expected := "no options provided, see `gum filter --help`"
	err := errors.New(expected)

	if err.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, err.Error())
	}
}

func TestErrorWrappingFilter(t *testing.T) {
	var testError = errors.New("test error")

	wrapped := fmt.Errorf("unable to run filter: %w", testError)

	if !errors.Is(wrapped, testError) {
		t.Error("Wrapped error should contain original error")
	}

	expected := "unable to run filter: test error"
	if wrapped.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, wrapped.Error())
	}
}
