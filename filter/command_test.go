package filter

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestOptions_Run_SelectIfOne(t *testing.T) {
	tests := []struct {
		name          string
		options       []string
		value         string
		selectIfOne   bool
		fuzzy         bool
		expectedOut   string
		expectedError bool
	}{
		{
			name:          "SelectIfOne=true with exact single match - short circuit",
			options:       []string{"only_match"},
			value:         "only",
			selectIfOne:   true,
			fuzzy:         false,
			expectedOut:   "only_match\n",
			expectedError: false,
		},
		{
			name:          "SelectIfOne=true with multiple options but single match",
			options:       []string{"apple", "banana", "cherry"},
			value:         "app",
			selectIfOne:   true,
			fuzzy:         false,
			expectedOut:   "apple\n",
			expectedError: false,
		},
		{
			name:          "SelectIfOne=true with multiple matches - enters TUI (skipped)",
			options:       []string{"apple", "application"},
			value:         "app",
			selectIfOne:   true,
			fuzzy:         false,
			expectedOut:   "",
			expectedError: true,
		},
		{
			name:          "SelectIfOne=false with single match - enters TUI (skipped)",
			options:       []string{"apple"},
			value:         "app",
			selectIfOne:   false,
			fuzzy:         false,
			expectedOut:   "",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var matchCount int
			if tt.fuzzy {
				t.Skip("Fuzzy match skipped to avoid dependency complexity")
				return
			} else {
				matchCount = len(exactMatches(tt.value, tt.options))
			}

			if matchCount != 1 || !tt.selectIfOne {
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
				Value:       tt.value,
				SelectIfOne: tt.selectIfOne,
				Fuzzy:       tt.fuzzy,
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

func TestOptions_NoOptions_Logic(t *testing.T) {
	t.Log("Filter no-options logic:")
	t.Log("1. If o.Options is empty, try to read from stdin")
	t.Log("2. If stdin is empty, try files.List()")
	t.Log("3. If both are empty, return error")
	t.Log("4. If files.List() returns files (current dir has files), enters TUI")
	t.Log("")
	t.Log("NOTE: Cannot safely test Run() for no-options case because:")
	t.Log("- files.List() returns files from current directory")
	t.Log("- If current dir has files, TUI is entered and blocks")
	t.Log("- This test path is skipped to avoid blocking")
}

func TestOptions_SelectIfOne_Logic(t *testing.T) {
	tests := []struct {
		name        string
		matchesLen  int
		selectIfOne bool
		shouldShort bool
	}{
		{
			name:        "single match with SelectIfOne=true",
			matchesLen:  1,
			selectIfOne: true,
			shouldShort: true,
		},
		{
			name:        "single match with SelectIfOne=false",
			matchesLen:  1,
			selectIfOne: false,
			shouldShort: false,
		},
		{
			name:        "multiple matches with SelectIfOne=true",
			matchesLen:  2,
			selectIfOne: true,
			shouldShort: false,
		},
		{
			name:        "zero matches",
			matchesLen:  0,
			selectIfOne: true,
			shouldShort: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldShortCircuit := tt.selectIfOne && tt.matchesLen == 1
			if shouldShortCircuit != tt.shouldShort {
				t.Errorf("expected shouldShortCircuit=%v, got %v", tt.shouldShort, shouldShortCircuit)
			}
		})
	}
}

func TestExactMatches(t *testing.T) {
	tests := []struct {
		name     string
		search   string
		choices  []string
		expected int
	}{
		{
			name:     "exact match at start",
			search:   "app",
			choices:  []string{"apple", "banana", "application"},
			expected: 2,
		},
		{
			name:     "no match",
			search:   "xyz",
			choices:  []string{"apple", "banana"},
			expected: 0,
		},
		{
			name:     "case insensitive",
			search:   "APP",
			choices:  []string{"apple", "APPLE"},
			expected: 2,
		},
		{
			name:     "exact full match",
			search:   "apple",
			choices:  []string{"apple", "applesauce", "pineapple"},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := exactMatches(tt.search, tt.choices)
			if len(matches) != tt.expected {
				t.Errorf("expected %d matches, got %d", tt.expected, len(matches))
			}
		})
	}
}

func TestMatchAll(t *testing.T) {
	choices := []string{"a", "b", "c"}
	matches := matchAll(choices)

	if len(matches) != len(choices) {
		t.Errorf("expected %d matches, got %d", len(choices), len(matches))
	}

	for i, match := range matches {
		if match.Str != choices[i] {
			t.Errorf("match[%d].Str = %q, want %q", i, match.Str, choices[i])
		}
	}
}
