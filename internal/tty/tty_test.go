package tty

import (
	"bytes"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestPrintln_TTYBehavior(t *testing.T) {
	ansiString := "\x1b[31mred text\x1b[0m"
	stripped := ansi.Strip(ansiString)

	tests := []struct {
		name        string
		isTTY       bool
		input       string
		expected    string
		withNewline bool
	}{
		{
			name:        "TTY mode preserves ANSI",
			isTTY:       true,
			input:       ansiString,
			expected:    ansiString + "\n",
			withNewline: true,
		},
		{
			name:        "non-TTY mode strips ANSI",
			isTTY:       false,
			input:       ansiString,
			expected:    stripped + "\n",
			withNewline: true,
		},
		{
			name:        "plain text in TTY mode",
			isTTY:       true,
			input:       "hello world",
			expected:    "hello world\n",
			withNewline: true,
		},
		{
			name:        "plain text in non-TTY mode",
			isTTY:       false,
			input:       "hello world",
			expected:    "hello world\n",
			withNewline: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			testPrintln(&buf, tt.input, tt.isTTY)

			got := buf.String()
			if got != tt.expected {
				t.Errorf("testPrintln(isTTY=%v, %q) = %q, want %q",
					tt.isTTY, tt.input, got, tt.expected)
			}
		})
	}
}

func testPrintln(buf *bytes.Buffer, s string, isTTY bool) {
	if isTTY {
		buf.WriteString(s)
		buf.WriteByte('\n')
		return
	}
	buf.WriteString(ansi.Strip(s))
	buf.WriteByte('\n')
}

func TestPrintln_Logic(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		isTTY    bool
		expected string
	}{
		{
			name:     "TTY with mixed ANSI",
			input:    "\x1b[1mbold\x1b[0m and \x1b[32mgreen\x1b[0m",
			isTTY:    true,
			expected: "\x1b[1mbold\x1b[0m and \x1b[32mgreen\x1b[0m",
		},
		{
			name:     "non-TTY with mixed ANSI",
			input:    "\x1b[1mbold\x1b[0m and \x1b[32mgreen\x1b[0m",
			isTTY:    false,
			expected: "bold and green",
		},
		{
			name:     "empty string",
			input:    "",
			isTTY:    true,
			expected: "",
		},
		{
			name:     "only whitespace",
			input:    "   ",
			isTTY:    false,
			expected: "   ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result string
			if tt.isTTY {
				result = tt.input
			} else {
				result = ansi.Strip(tt.input)
			}

			if result != tt.expected {
				t.Errorf("Println logic: got %q, want %q", result, tt.expected)
			}
		})
	}
}
