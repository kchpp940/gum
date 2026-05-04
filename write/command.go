package write

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/gum/cursor"
	"github.com/charmbracelet/gum/internal/exit"
	"github.com/charmbracelet/gum/internal/session"
	"github.com/charmbracelet/gum/internal/stdin"
	"github.com/charmbracelet/gum/internal/timeout"
	"github.com/charmbracelet/gum/internal/version"
	"github.com/charmbracelet/gum/style"
)

func (o Options) Run() error {
	if o.Session.Replay != "" {
		return o.replay()
	}

	in, _ := stdin.Read(stdin.StripANSI(o.StripANSI))
	if in != "" && o.Value == "" {
		o.Value = strings.ReplaceAll(in, "\r", "")
	}

	a := textarea.New()
	a.Focus()

	a.Prompt = o.Prompt
	a.Placeholder = o.Placeholder
	a.ShowLineNumbers = o.ShowLineNumbers
	a.CharLimit = o.CharLimit
	a.MaxHeight = o.MaxLines
	top, right, bottom, left := style.ParsePadding(o.Padding)

	style := textarea.Style{
		Base:             o.BaseStyle.ToLipgloss(),
		Placeholder:      o.PlaceholderStyle.ToLipgloss(),
		CursorLine:       o.CursorLineStyle.ToLipgloss(),
		CursorLineNumber: o.CursorLineNumberStyle.ToLipgloss(),
		EndOfBuffer:      o.EndOfBufferStyle.ToLipgloss(),
		LineNumber:       o.LineNumberStyle.ToLipgloss(),
		Prompt:           o.PromptStyle.ToLipgloss(),
	}

	a.BlurredStyle = style
	a.FocusedStyle = style
	a.Cursor.Style = o.CursorStyle.ToLipgloss()
	a.Cursor.SetMode(cursor.Modes[o.CursorMode])

	a.SetWidth(max(0, o.Width-left-right))
	a.SetHeight(max(0, o.Height-top-bottom))
	a.SetValue(o.Value)

	m := model{
		textarea:    a,
		header:      o.Header,
		headerStyle: o.HeaderStyle.ToLipgloss(),
		autoWidth:   o.Width < 1,
		help:        help.New(),
		showHelp:    o.ShowHelp,
		keymap:      defaultKeymap(),
		padding:     []int{top, right, bottom, left},
	}

	m.textarea.KeyMap.InsertNewline = m.keymap.InsertNewline

	ctx, cancel := timeout.Context(o.Timeout)
	defer cancel()

	progOpts := []tea.ProgramOption{
		tea.WithOutput(os.Stderr),
		tea.WithReportFocus(),
		tea.WithContext(ctx),
	}

	if o.Session.Record != "" {
		rec := session.NewRecorder(session.CmdWrite, version.GetVersion()).WithPath(o.Session.Record)
		rec.Session().Description = o.Session.SessionDesc
		filter := session.NewEventFilter(rec.Session())
		progOpts = append(progOpts, tea.WithFilter(filter.Filter))
	}

	tm, err := tea.NewProgram(m, progOpts...).Run()
	if err != nil {
		var exitErr exit.ErrExit
		if errors.As(err, &exitErr) {
			if o.Session.Record != "" {
				o.recordResult("", false, err)
			}
			return err
		}
		if errors.Is(err, tea.ErrInterrupted) {
			if o.Session.Record != "" {
				o.recordResult("", false, err)
			}
			return err
		}
		if o.Session.Record != "" {
			o.recordResult("", false, err)
		}
		return fmt.Errorf("failed to run write: %w", err)
	}
	m = tm.(model)
	if !m.submitted {
		err = errors.New("not submitted")
		if o.Session.Record != "" {
			o.recordResult("", false, err)
		}
		return err
	}
	output := m.textarea.Value()
	fmt.Println(output)

	if o.Session.Record != "" {
		o.recordResult(output, true, nil)
	}

	return nil
}

func (o Options) replay() error {
	s, err := session.Load(o.Session.Replay)
	if err != nil {
		return err
	}

	if s.Command != session.CmdWrite {
		return fmt.Errorf("session file is for %q command, expected %q", s.Command, session.CmdWrite)
	}

	result, err := session.ReplayResult(s)
	if err != nil {
		return err
	}

	if result.Aborted {
		if result.Error != "" {
			return errors.New(result.Error)
		}
		return errors.New("not submitted")
	}

	if result.Output != "" {
		fmt.Println(result.Output)
	}

	return nil
}

func (o Options) recordResult(output string, submitted bool, runErr error) error {
	rec := session.NewRecorder(session.CmdWrite, version.GetVersion()).WithPath(o.Session.Record)
	rec.Session().Description = o.Session.SessionDesc

	args := session.WriteArgs{
		Placeholder:     o.Placeholder,
		Prompt:          o.Prompt,
		Value:           o.Value,
		ShowLineNumbers: o.ShowLineNumbers,
		CharLimit:       o.CharLimit,
		MaxLines:        o.MaxLines,
		Width:           o.Width,
		Height:          o.Height,
		Header:          o.Header,
		ShowHelp:        o.ShowHelp,
		Timeout:         o.Timeout.String(),
	}
	if err := rec.SetArgs(args); err != nil {
		return err
	}

	rec.WithOutput(&output)

	if runErr != nil {
		return rec.RecordResult(1, runErr)
	}

	if !submitted {
		return rec.RecordResult(1, errors.New("not submitted"))
	}

	return rec.RecordResult(0, nil)
}
