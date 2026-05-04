package exit

import (
	"errors"
	"testing"
)

func TestErrExit_ImplementsError(t *testing.T) {
	t.Run("ErrExit implements error interface", func(t *testing.T) {
		var err error = ErrExit(1)
		if err == nil {
			t.Error("expected non-nil error")
		}
	})

	t.Run("ErrExit(0) returns 'exit 0'", func(t *testing.T) {
		err := ErrExit(0)
		if err.Error() != "exit 0" {
			t.Errorf("expected 'exit 0', got %q", err.Error())
		}
	})

	t.Run("ErrExit(1) returns 'exit 1'", func(t *testing.T) {
		err := ErrExit(1)
		if err.Error() != "exit 1" {
			t.Errorf("expected 'exit 1', got %q", err.Error())
		}
	})

	t.Run("ErrExit(124) returns 'exit 124'", func(t *testing.T) {
		err := ErrExit(124)
		if err.Error() != "exit 124" {
			t.Errorf("expected 'exit 124', got %q", err.Error())
		}
	})
}

func TestErrExit_ErrorsAs(t *testing.T) {
	t.Run("errors.As works with ErrExit", func(t *testing.T) {
		err := ErrExit(1)
		var exitErr ErrExit
		if !errors.As(err, &exitErr) {
			t.Error("expected errors.As to match ErrExit")
		}
		if exitErr != 1 {
			t.Errorf("expected exit code 1, got %d", exitErr)
		}
	})

	t.Run("errors.As with different exit codes", func(t *testing.T) {
		err := ErrExit(124)
		var exitErr ErrExit
		if !errors.As(err, &exitErr) {
			t.Error("expected errors.As to match ErrExit")
		}
		if exitErr != 124 {
			t.Errorf("expected exit code 124, got %d", exitErr)
		}
	})

	t.Run("errors.As does not match non-ErrExit errors", func(t *testing.T) {
		err := errors.New("some other error")
		var exitErr ErrExit
		if errors.As(err, &exitErr) {
			t.Error("expected errors.As not to match non-ErrExit error")
		}
	})
}

func TestErrExit_Constants(t *testing.T) {
	t.Run("StatusTimeout is 124", func(t *testing.T) {
		if StatusTimeout != 124 {
			t.Errorf("expected StatusTimeout=124, got %d", StatusTimeout)
		}
	})

	t.Run("StatusAborted is 130", func(t *testing.T) {
		if StatusAborted != 130 {
			t.Errorf("expected StatusAborted=130, got %d", StatusAborted)
		}
	})

	t.Run("ErrExit(StatusTimeout) returns correct message", func(t *testing.T) {
		err := ErrExit(StatusTimeout)
		if err.Error() != "exit 124" {
			t.Errorf("expected 'exit 124', got %q", err.Error())
		}
	})

	t.Run("ErrExit(StatusAborted) returns correct message", func(t *testing.T) {
		err := ErrExit(StatusAborted)
		if err.Error() != "exit 130" {
			t.Errorf("expected 'exit 130', got %q", err.Error())
		}
	})
}

func TestErrExit_Comparison(t *testing.T) {
	t.Run("ErrExit values can be compared", func(t *testing.T) {
		err1 := ErrExit(1)
		err2 := ErrExit(1)
		err3 := ErrExit(2)

		if err1 != err2 {
			t.Error("expected ErrExit(1) == ErrExit(1)")
		}

		if err1 == err3 {
			t.Error("expected ErrExit(1) != ErrExit(2)")
		}
	})

	t.Run("ErrExit can be used in switch", func(t *testing.T) {
		err := ErrExit(1)
		var result string

		switch err {
		case ErrExit(0):
			result = "success"
		case ErrExit(1):
			result = "failure"
		case ErrExit(124):
			result = "timeout"
		default:
			result = "unknown"
		}

		if result != "failure" {
			t.Errorf("expected 'failure', got %q", result)
		}
	})
}

func TestErrExit_NotSwallowed(t *testing.T) {
	t.Run("wrapped ErrExit can be unwrapped", func(t *testing.T) {
		originalErr := ErrExit(1)
		wrappedErr := error(originalErr)

		var exitErr ErrExit
		if !errors.As(wrappedErr, &exitErr) {
			t.Error("expected errors.As to find wrapped ErrExit")
		}
		if exitErr != 1 {
			t.Errorf("expected exit code 1, got %d", exitErr)
		}
	})

	t.Run("ErrExit type is preserved", func(t *testing.T) {
		err := ErrExit(1)

		var exitErr ErrExit
		ok := errors.As(err, &exitErr)
		if !ok {
			t.Error("expected errors.As to match")
		}
		if exitErr != 1 {
			t.Errorf("expected exit code 1, got %d", exitErr)
		}
	})
}
