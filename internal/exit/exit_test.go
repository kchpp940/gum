package exit

import (
	"errors"
	"testing"
)

func TestErrExit_Error(t *testing.T) {
	tests := []struct {
		name     string
		code     ErrExit
		expected string
	}{
		{"exit code 0", ErrExit(0), "exit 0"},
		{"exit code 1", ErrExit(1), "exit 1"},
		{"exit code 124 (timeout)", StatusTimeout, "exit 124"},
		{"exit code 130 (aborted)", StatusAborted, "exit 130"},
		{"exit code 255", ErrExit(255), "exit 255"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.code.Error(); got != tt.expected {
				t.Errorf("ErrExit(%d).Error() = %q, want %q", tt.code, got, tt.expected)
			}
		})
	}
}

func TestErrExit_Is(t *testing.T) {
	err := ErrExit(1)
	target := ErrExit(1)

	if !errors.Is(err, target) {
		t.Errorf("errors.Is(%v, %v) = false, want true", err, target)
	}

	if errors.Is(err, ErrExit(2)) {
		t.Errorf("errors.Is(%v, ErrExit(2)) = true, want false", err)
	}
}

func TestErrExit_As(t *testing.T) {
	err := ErrExit(42)
	var target ErrExit

	if !errors.As(err, &target) {
		t.Error("errors.As() returned false, want true")
	}

	if target != ErrExit(42) {
		t.Errorf("target = %v, want ErrExit(42)", target)
	}
}
