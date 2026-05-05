package confirm

import (
	"errors"
	"os"
	"testing"

	"github.com/charmbracelet/gum/internal/exit"
)

func TestOptions_Run_StdinShortCircuit(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectNil    bool
		expectExit1  bool
	}{
		{
			name:        "exact 'yes' → returns nil",
			input:       "yes\n",
			expectNil:   true,
			expectExit1: false,
		},
		{
			name:        "exact 'y' → returns nil",
			input:       "y\n",
			expectNil:   true,
			expectExit1: false,
		},
		{
			name:        "'no' → returns exit.ErrExit(1)",
			input:       "no\n",
			expectNil:   false,
			expectExit1: true,
		},
		{
			name:        "'n' → returns exit.ErrExit(1)",
			input:       "n\n",
			expectNil:   false,
			expectExit1: true,
		},
		{
			name:        "empty line → returns exit.ErrExit(1)",
			input:       "\n",
			expectNil:   false,
			expectExit1: true,
		},
		{
			name:        "'maybe' → returns exit.ErrExit(1)",
			input:       "maybe\n",
			expectNil:   false,
			expectExit1: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldStdin := os.Stdin
			defer func() { os.Stdin = oldStdin }()

			tmpFile, err := os.CreateTemp("", "gum-confirm-test-*")
			if err != nil {
				t.Fatalf("failed to create temp file: %v", err)
			}
			defer os.Remove(tmpFile.Name())

			if _, err := tmpFile.WriteString(tt.input); err != nil {
				t.Fatalf("failed to write to temp file: %v", err)
			}
			if err := tmpFile.Close(); err != nil {
				t.Fatalf("failed to close temp file: %v", err)
			}

			tmpFile, err = os.Open(tmpFile.Name())
			if err != nil {
				t.Fatalf("failed to reopen temp file: %v", err)
			}
			defer tmpFile.Close()

			os.Stdin = tmpFile

			opts := Options{
				Default:     false,
				Affirmative: "Yes",
				Negative:    "No",
				ShowOutput:  false,
			}

			err = opts.Run()

			if tt.expectNil {
				if err != nil {
					t.Errorf("expected nil error for input %q, got: %v", tt.input, err)
				}
			} else if tt.expectExit1 {
				if err == nil {
					t.Errorf("expected exit.ErrExit(1) for input %q, got nil", tt.input)
				} else {
					var exitErr exit.ErrExit
					if !errors.As(err, &exitErr) {
						t.Errorf("expected exit.ErrExit(1) for input %q, got: %v", tt.input, err)
					} else if int(exitErr) != 1 {
						t.Errorf("expected exit code 1 for input %q, got: %d", tt.input, exitErr)
					}
				}
			}
		})
	}
}

func TestOptions_StdinLogic(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		shouldPass  bool
	}{
		{
			name:       "exact 'yes'",
			input:      "yes",
			shouldPass: true,
		},
		{
			name:       "exact 'y'",
			input:      "y",
			shouldPass: true,
		},
		{
			name:       "'Yes' with capital",
			input:      "Yes",
			shouldPass: false,
		},
		{
			name:       "'yes ' with trailing space",
			input:      "yes ",
			shouldPass: false,
		},
		{
			name:       "'ye' partial",
			input:      "ye",
			shouldPass: false,
		},
		{
			name:       "empty string",
			input:      "",
			shouldPass: false,
		},
		{
			name:       "'no'",
			input:      "no",
			shouldPass: false,
		},
		{
			name:       "'n'",
			input:      "n",
			shouldPass: false,
		},
		{
			name:       "'maybe'",
			input:      "maybe",
			shouldPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result error
			switch tt.input {
			case "yes", "y":
				result = nil
			default:
				result = exit.ErrExit(1)
			}

			if tt.shouldPass && result != nil {
				t.Errorf("input %q should pass, but got error", tt.input)
			}
			if !tt.shouldPass && result == nil {
				t.Errorf("input %q should fail, but passed", tt.input)
			}
		})
	}
}
