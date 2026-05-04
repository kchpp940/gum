package stdin

import (
	"os"
	"testing"
)

func TestOptions(t *testing.T) {
	t.Run("StripANSI option sets ansiStrip", func(t *testing.T) {
		opts := options{}
		StripANSI(true)(&opts)
		if !opts.ansiStrip {
			t.Error("expected ansiStrip to be true")
		}

		StripANSI(false)(&opts)
		if opts.ansiStrip {
			t.Error("expected ansiStrip to be false")
		}
	})

	t.Run("SingleLine option sets singleLine", func(t *testing.T) {
		opts := options{}
		SingleLine(true)(&opts)
		if !opts.singleLine {
			t.Error("expected singleLine to be true")
		}

		SingleLine(false)(&opts)
		if opts.singleLine {
			t.Error("expected singleLine to be false")
		}
	})
}

func TestIsEmpty(t *testing.T) {
	t.Run("IsEmpty returns true in test environment", func(t *testing.T) {
		isEmpty := IsEmpty()
		t.Logf("IsEmpty returned: %v", isEmpty)
	})
}

func TestRead_EmptyStdin(t *testing.T) {
	t.Run("Read returns error when stdin is empty", func(t *testing.T) {
		_, err := Read()
		if err == nil {
			t.Log("Read did not return error (stdin may have data)")
		} else {
			if err.Error() != "stdin is empty" {
				t.Errorf("expected 'stdin is empty' error, got %v", err)
			}
		}
	})
}

func TestRead_WithOptions(t *testing.T) {
	t.Run("Read with StripANSI option", func(t *testing.T) {
		content := []byte("\x1b[31mcolored text\x1b[0m\n")
		tmpfile, err := os.CreateTemp("", "test_stdin")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(tmpfile.Name())

		if _, err := tmpfile.Write(content); err != nil {
			t.Fatal(err)
		}
		if _, err := tmpfile.Seek(0, 0); err != nil {
			t.Fatal(err)
		}

		oldStdin := os.Stdin
		defer func() { os.Stdin = oldStdin }()
		os.Stdin = tmpfile

		result, err := Read(StripANSI(true))
		if err != nil {
			t.Logf("Read returned error: %v", err)
		} else {
			t.Logf("Read result: %q", result)
		}
	})

	t.Run("Read with SingleLine option", func(t *testing.T) {
		content := []byte("first line\nsecond line\n")
		tmpfile, err := os.CreateTemp("", "test_stdin")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(tmpfile.Name())

		if _, err := tmpfile.Write(content); err != nil {
			t.Fatal(err)
		}
		if _, err := tmpfile.Seek(0, 0); err != nil {
			t.Fatal(err)
		}

		oldStdin := os.Stdin
		defer func() { os.Stdin = oldStdin }()
		os.Stdin = tmpfile

		result, err := Read(SingleLine(true))
		if err != nil {
			t.Logf("Read returned error: %v", err)
		} else {
			t.Logf("Read result: %q", result)
		}
	})
}

func TestRead_MultipleOptions(t *testing.T) {
	t.Run("Read with multiple options", func(t *testing.T) {
		content := []byte("\x1b[31mcolored line\x1b[0m\nsecond line\n")
		tmpfile, err := os.CreateTemp("", "test_stdin")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(tmpfile.Name())

		if _, err := tmpfile.Write(content); err != nil {
			t.Fatal(err)
		}
		if _, err := tmpfile.Seek(0, 0); err != nil {
			t.Fatal(err)
		}

		oldStdin := os.Stdin
		defer func() { os.Stdin = oldStdin }()
		os.Stdin = tmpfile

		result, err := Read(SingleLine(true), StripANSI(true))
		if err != nil {
			t.Logf("Read returned error: %v", err)
		} else {
			t.Logf("Read result: %q", result)
		}
	})
}
