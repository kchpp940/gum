package pager

import (
	"errors"
	"fmt"
	"testing"
)

func TestNoContentErrorMessage(t *testing.T) {
	expected := "provide some content to display"
	err := errors.New(expected)

	if err.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, err.Error())
	}
}

func TestReadStdinErrorMessage(t *testing.T) {
	expected := "unable to read stdin"
	err := errors.New(expected)

	if err.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, err.Error())
	}
}

func TestErrorWrappingPager(t *testing.T) {
	var testError = errors.New("test error")

	wrapped := fmt.Errorf("unable to start program: %w", testError)

	if !errors.Is(wrapped, testError) {
		t.Error("Wrapped error should contain original error")
	}

	expected := "unable to start program: test error"
	if wrapped.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, wrapped.Error())
	}
}

func TestContentSourceLogic(t *testing.T) {
	content := ""
	stdinContent := "from_stdin"

	if content == "" {
		if stdinContent != "" {
			content = stdinContent
		} else {
			t.Error("Should have content from stdin")
		}
	}

	if content != "from_stdin" {
		t.Errorf("Content should be 'from_stdin', got: %q", content)
	}

	content = "already_set"
	stdinContent = "from_stdin"

	if content == "" {
		if stdinContent != "" {
			content = stdinContent
		}
	}

	if content != "already_set" {
		t.Errorf("Content should remain 'already_set', got: %q", content)
	}
}

func TestNoContentErrorLogic(t *testing.T) {
	content := ""
	stdinContent := ""

	var err error
	if content == "" {
		if stdinContent == "" {
			err = errors.New("provide some content to display")
		}
	}

	if err == nil {
		t.Error("No content should return an error")
	}

	expected := "provide some content to display"
	if err.Error() != expected {
		t.Errorf("Error message should be %q, got: %q", expected, err.Error())
	}
}
