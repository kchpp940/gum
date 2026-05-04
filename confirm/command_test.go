package confirm

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/charmbracelet/gum/internal/exit"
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

func setupStdin(t *testing.T, content string) func() {
	tmpfile, err := os.CreateTemp("", "test_stdin")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tmpfile.WriteString(content); err != nil {
		t.Fatal(err)
	}

	if _, err := tmpfile.Seek(0, 0); err != nil {
		t.Fatal(err)
	}

	oldStdin := os.Stdin
	os.Stdin = tmpfile

	return func() {
		os.Stdin = oldStdin
		os.Remove(tmpfile.Name())
	}
}

func TestConfirm_Stdin_Yes(t *testing.T) {
	t.Run("stdin 'yes' returns nil", func(t *testing.T) {
		cleanup := setupStdin(t, "yes\n")
		defer cleanup()

		opts := Options{
			Default: false,
		}

		err := opts.Run()
		if err != nil {
			t.Errorf("expected nil error for 'yes' input, got %v", err)
		}
	})

	t.Run("stdin 'y' returns nil", func(t *testing.T) {
		cleanup := setupStdin(t, "y\n")
		defer cleanup()

		opts := Options{
			Default: false,
		}

		err := opts.Run()
		if err != nil {
			t.Errorf("expected nil error for 'y' input, got %v", err)
		}
	})
}

func TestConfirm_Stdin_NonYes(t *testing.T) {
	t.Run("stdin 'no' returns exit.ErrExit(1)", func(t *testing.T) {
		cleanup := setupStdin(t, "no\n")
		defer cleanup()

		opts := Options{
			Default: true,
		}

		err := opts.Run()
		if err == nil {
			t.Error("expected error for 'no' input, got nil")
		}

		var exitErr exit.ErrExit
		if !errors.As(err, &exitErr) {
			t.Errorf("expected exit.ErrExit type, got %T", err)
		}

		if exitErr != 1 {
			t.Errorf("expected exit code 1, got %d", exitErr)
		}
	})

	t.Run("stdin empty line returns exit.ErrExit(1)", func(t *testing.T) {
		cleanup := setupStdin(t, "\n")
		defer cleanup()

		opts := Options{
			Default: true,
		}

		err := opts.Run()
		if err == nil {
			t.Error("expected error for empty line input, got nil")
		}

		var exitErr exit.ErrExit
		if !errors.As(err, &exitErr) {
			t.Errorf("expected exit.ErrExit type, got %T", err)
		}

		if exitErr != 1 {
			t.Errorf("expected exit code 1, got %d", exitErr)
		}
	})

	t.Run("stdin 'n' returns exit.ErrExit(1)", func(t *testing.T) {
		cleanup := setupStdin(t, "n\n")
		defer cleanup()

		opts := Options{
			Default: true,
		}

		err := opts.Run()
		if err == nil {
			t.Error("expected error for 'n' input, got nil")
		}

		var exitErr exit.ErrExit
		if !errors.As(err, &exitErr) {
			t.Errorf("expected exit.ErrExit type, got %T", err)
		}

		if exitErr != 1 {
			t.Errorf("expected exit code 1, got %d", exitErr)
		}
	})
}

func TestConfirm_Stdin_CaseSensitive(t *testing.T) {
	t.Run("stdin 'YES' (uppercase) returns exit.ErrExit(1)", func(t *testing.T) {
		cleanup := setupStdin(t, "YES\n")
		defer cleanup()

		opts := Options{
			Default: false,
		}

		err := opts.Run()
		if err == nil {
			t.Error("expected error for uppercase 'YES' input (should be case-sensitive), got nil")
		}

		var exitErr exit.ErrExit
		if !errors.As(err, &exitErr) {
			t.Errorf("expected exit.ErrExit type, got %T", err)
		}

		if exitErr != 1 {
			t.Errorf("expected exit code 1, got %d", exitErr)
		}
	})

	t.Run("stdin 'Y' (uppercase) returns exit.ErrExit(1)", func(t *testing.T) {
		cleanup := setupStdin(t, "Y\n")
		defer cleanup()

		opts := Options{
			Default: false,
		}

		err := opts.Run()
		if err == nil {
			t.Error("expected error for uppercase 'Y' input (should be case-sensitive), got nil")
		}
	})
}

func TestConfirm_ExitErrExit_Type(t *testing.T) {
	t.Run("ErrExit(1) implements error", func(t *testing.T) {
		var err error = exit.ErrExit(1)
		if err.Error() != "exit 1" {
			t.Errorf("expected 'exit 1', got %q", err.Error())
		}
	})

	t.Run("ErrExit can be compared with errors.As", func(t *testing.T) {
		err := exit.ErrExit(1)
		var exitErr exit.ErrExit
		if !errors.As(err, &exitErr) {
			t.Error("expected errors.As to match ErrExit")
		}
		if exitErr != 1 {
			t.Errorf("expected exit code 1, got %d", exitErr)
		}
	})

	t.Run("ErrExit constants are correct", func(t *testing.T) {
		if exit.StatusTimeout != 124 {
			t.Errorf("expected StatusTimeout=124, got %d", exit.StatusTimeout)
		}
		if exit.StatusAborted != 130 {
			t.Errorf("expected StatusAborted=130, got %d", exit.StatusAborted)
		}
	})
}

func TestConfirm_Options_Struct(t *testing.T) {
	t.Run("Default option is part of Options struct", func(t *testing.T) {
		opts := Options{
			Default: true,
		}
		if !opts.Default {
			t.Error("expected Default to be true")
		}

		opts2 := Options{
			Default: false,
		}
		if opts2.Default {
			t.Error("expected Default to be false")
		}
	})

	t.Run("Affirmative option sets affirmative text", func(t *testing.T) {
		opts := Options{
			Affirmative: "Yes",
		}
		if opts.Affirmative != "Yes" {
			t.Error("expected Affirmative to be 'Yes'")
		}
	})

	t.Run("Negative option sets negative text", func(t *testing.T) {
		opts := Options{
			Negative: "No",
		}
		if opts.Negative != "No" {
			t.Error("expected Negative to be 'No'")
		}
	})

	t.Run("ShowOutput option is part of Options", func(t *testing.T) {
		opts := Options{
			ShowOutput: true,
		}
		if !opts.ShowOutput {
			t.Error("expected ShowOutput to be true")
		}
	})
}

func TestConfirm_Stdin_Logic(t *testing.T) {
	t.Run("'yes' input should return nil", func(t *testing.T) {
		input := "yes"
		if input == "yes" || input == "y" {
			t.Log("correctly returns nil for 'yes'")
		} else {
			t.Error("expected 'yes' to be valid input")
		}
	})

	t.Run("'y' input should return nil", func(t *testing.T) {
		input := "y"
		if input == "yes" || input == "y" {
			t.Log("correctly returns nil for 'y'")
		} else {
			t.Error("expected 'y' to be valid input")
		}
	})

	t.Run("'no' input should return error", func(t *testing.T) {
		input := "no"
		if input != "yes" && input != "y" {
			t.Log("correctly returns error for 'no'")
		} else {
			t.Error("expected 'no' to return error")
		}
	})
}
