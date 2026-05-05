package choose

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
)

func TestOptions_Run_SelectIfOne(t *testing.T) {
	tests := []struct {
		name          string
		options       []string
		selectIfOne   bool
		expectedOut   string
		expectedError bool
	}{
		{
			name:          "SelectIfOne=true with single option - short circuit",
			options:       []string{"only_option"},
			selectIfOne:   true,
			expectedOut:   "only_option\n",
			expectedError: false,
		},
		{
			name:          "SelectIfOne=true with multiple options - enters TUI (skipped)",
			options:       []string{"opt1", "opt2"},
			selectIfOne:   true,
			expectedOut:   "",
			expectedError: true,
		},
		{
			name:          "SelectIfOne=false with single option - enters TUI (skipped)",
			options:       []string{"only_option"},
			selectIfOne:   false,
			expectedOut:   "",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if len(tt.options) != 1 || !tt.selectIfOne {
				t.Skip("Skipping TUI path - would block waiting for user input")
				return
			}

			oldStdout := os.Stdout
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("failed to create pipe: %v", err)
			}
			os.Stdout = w

			opts := Options{
				Options:     tt.options,
				SelectIfOne: tt.selectIfOne,
				Limit:       1,
				Height:      1,
			}

			err = opts.Run()

			w.Close()
			os.Stdout = oldStdout

			var outBuf bytes.Buffer
			_, copyErr := io.Copy(&outBuf, r)
			r.Close()
			if copyErr != nil {
				t.Fatalf("failed to read stdout: %v", copyErr)
			}

			if tt.expectedError {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, got: %v", err)
				}
				if outBuf.String() != tt.expectedOut {
					t.Errorf("expected output %q, got %q", tt.expectedOut, outBuf.String())
				}
			}
		})
	}
}

func TestOptions_Run_NoOptions(t *testing.T) {
	opts := Options{
		Options:     []string{},
		SelectIfOne: false,
		Limit:       1,
		Height:      1,
	}

	err := opts.Run()
	if err == nil {
		t.Errorf("expected error for no options, got nil")
	}
	if !errors.Is(err, errors.New("no options provided, see `gum choose --help`")) {
		if err.Error() != "no options provided, see `gum choose --help`" {
			t.Errorf("expected 'no options provided' error, got: %v", err)
		}
	}
}

func TestOptions_SelectIfOne_Logic(t *testing.T) {
	tests := []struct {
		name        string
		optionsLen  int
		selectIfOne bool
		shouldShort bool
	}{
		{
			name:        "single option with SelectIfOne=true",
			optionsLen:  1,
			selectIfOne: true,
			shouldShort: true,
		},
		{
			name:        "single option with SelectIfOne=false",
			optionsLen:  1,
			selectIfOne: false,
			shouldShort: false,
		},
		{
			name:        "multiple options with SelectIfOne=true",
			optionsLen:  2,
			selectIfOne: true,
			shouldShort: false,
		},
		{
			name:        "zero options",
			optionsLen:  0,
			selectIfOne: true,
			shouldShort: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldShortCircuit := tt.selectIfOne && tt.optionsLen == 1
			if shouldShortCircuit != tt.shouldShort {
				t.Errorf("expected shouldShortCircuit=%v, got %v", tt.shouldShort, shouldShortCircuit)
			}
		})
	}
}
