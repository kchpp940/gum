package stdin

import (
	"bufio"
	"io"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestStripANSI_Option(t *testing.T) {
	opts := &options{}
	StripANSI(true)(opts)
	if !opts.ansiStrip {
		t.Error("StripANSI(true) should set ansiStrip to true")
	}

	StripANSI(false)(opts)
	if opts.ansiStrip {
		t.Error("StripANSI(false) should set ansiStrip to false")
	}
}

func TestSingleLine_Option(t *testing.T) {
	opts := &options{}
	SingleLine(true)(opts)
	if !opts.singleLine {
		t.Error("SingleLine(true) should set singleLine to true")
	}

	SingleLine(false)(opts)
	if opts.singleLine {
		t.Error("SingleLine(false) should set singleLine to false")
	}
}

func readFromReader(reader *bufio.Reader, opts options) (string, error) {
	var b strings.Builder

	if opts.singleLine {
		line, _, err := reader.ReadLine()
		if err != nil {
			return "", err
		}
		_, err = b.Write(line)
		if err != nil {
			return "", err
		}
	}

	for !opts.singleLine {
		r, _, err := reader.ReadRune()
		if err != nil && err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		_, err = b.WriteRune(r)
		if err != nil {
			return "", err
		}
	}

	s := strings.TrimSpace(b.String())
	if opts.ansiStrip {
		return ansi.Strip(s), nil
	}
	return s, nil
}

func TestReadFromReader_MultiLine(t *testing.T) {
	input := "line1\nline2\nline3"
	reader := bufio.NewReader(strings.NewReader(input))

	result, err := readFromReader(reader, options{})
	if err != nil {
		t.Fatalf("readFromReader failed: %v", err)
	}

	expected := "line1\nline2\nline3"
	if result != expected {
		t.Errorf("readFromReader() = %q, want %q", result, expected)
	}
}

func TestReadFromReader_SingleLine(t *testing.T) {
	input := "first line\nsecond line\nthird"
	reader := bufio.NewReader(strings.NewReader(input))

	result, err := readFromReader(reader, options{singleLine: true})
	if err != nil {
		t.Fatalf("readFromReader failed: %v", err)
	}

	expected := "first line"
	if result != expected {
		t.Errorf("readFromReader(singleLine=true) = %q, want %q", result, expected)
	}
}

func TestReadFromReader_ANSIStrip(t *testing.T) {
	ansiInput := "\x1b[31mred text\x1b[0m and \x1b[1mbold\x1b[0m"
	stripped := ansi.Strip(ansiInput)

	reader := bufio.NewReader(strings.NewReader(ansiInput))
	result, err := readFromReader(reader, options{ansiStrip: true})
	if err != nil {
		t.Fatalf("readFromReader failed: %v", err)
	}

	if result != stripped {
		t.Errorf("readFromReader(ansiStrip=true) = %q, want %q", result, stripped)
	}
}

func TestReadFromReader_NoANSIStrip(t *testing.T) {
	ansiInput := "\x1b[31mred text\x1b[0m"
	reader := bufio.NewReader(strings.NewReader(ansiInput))

	result, err := readFromReader(reader, options{ansiStrip: false})
	if err != nil {
		t.Fatalf("readFromReader failed: %v", err)
	}

	if result != ansiInput {
		t.Errorf("readFromReader(ansiStrip=false) = %q, want %q", result, ansiInput)
	}
}

func TestReadFromReader_WhitespaceTrimming(t *testing.T) {
	input := "  hello world  \n\n"
	reader := bufio.NewReader(strings.NewReader(input))

	result, err := readFromReader(reader, options{})
	if err != nil {
		t.Fatalf("readFromReader failed: %v", err)
	}

	expected := "hello world"
	if result != expected {
		t.Errorf("readFromReader with whitespace = %q, want %q", result, expected)
	}
}
