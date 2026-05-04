package pager

import (
	"strings"
	"testing"
)

func TestPager_NoContent_ReturnsError(t *testing.T) {
	t.Run("no content from stdin returns error", func(t *testing.T) {
		opts := Options{
			Content: "",
		}

		err := opts.Run()
		if err == nil {
			t.Error("expected error when no content provided, got nil")
		}

		expectedErrors := []string{
			"unable to read stdin",
			"provide some content to display",
		}

		found := false
		for _, expected := range expectedErrors {
			if strings.Contains(err.Error(), expected) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestPager_Options_Struct(t *testing.T) {
	t.Run("Content option sets content", func(t *testing.T) {
		opts := Options{
			Content: "test content",
		}
		if opts.Content != "test content" {
			t.Errorf("expected Content to be 'test content', got %q", opts.Content)
		}
	})

	t.Run("ShowLineNumbers option is part of Options", func(t *testing.T) {
		opts := Options{
			ShowLineNumbers: true,
		}
		if !opts.ShowLineNumbers {
			t.Error("expected ShowLineNumbers to be true")
		}
	})

	t.Run("SoftWrap option is part of Options", func(t *testing.T) {
		opts := Options{
			SoftWrap: true,
		}
		if !opts.SoftWrap {
			t.Error("expected SoftWrap to be true")
		}
	})
}

func TestPager_Run_NotTested(t *testing.T) {
	t.Log("NOTE: pager.Run() with Content enters a full TUI viewport program")
	t.Log("(using tea.WithAltScreen()) which requires user interaction to exit.")
	t.Log("Tested paths:")
	t.Log("  - No content error path (returns error without TUI)")
	t.Log("  - Options struct fields")
	t.Log("Untested paths (requires TTY/interaction):")
	t.Log("  - Full Run() with Content (enters viewport TUI)")
	t.Log("  - Stdout capture (pager does not write to stdout, content goes to TTY)")
}
