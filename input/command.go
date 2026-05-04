package input

import (
	"errors"
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/textinput"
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

	if o.Value == "" {
		if in, _ := stdin.Read(stdin.StripANSI(o.StripANSI)); in != "" {
			o.Value = in
		}
	}

	i := textinput.New()
	if o.Value != "" {
		i.SetValue(o.Value)
	} else if in, _ := stdin.Read(stdin.StripANSI(o.StripANSI)); in != "" {
		i.SetValue(in)
	}
	i.Focus()
	i.Prompt = o.Prompt
	i.Placeholder = o.Placeholder
	i.Width = o.Width
	i.PromptStyle = o.PromptStyle.ToLipgloss()
	i.PlaceholderStyle = o.PlaceholderStyle.ToLipgloss()
	i.Cursor.Style = o.CursorStyle.ToLipgloss()
	i.Cursor.SetMode(cursor.Modes[o.CursorMode])
	i.CharLimit = o.CharLimit

	if o.Password {
		i.EchoMode = textinput.EchoPassword
		i.EchoCharacter = '•'
	}

	top, right, bottom, left := style.ParsePadding(o.Padding)
	m := model{
		textinput:   i,
		header:      o.Header,
		headerStyle: o.HeaderStyle.ToLipgloss(),
		padding:     []int{top, right, bottom, left},
		autoWidth:   o.Width < 1,
		showHelp:    o.ShowHelp,
		help:        help.New(),
		keymap:      defaultKeymap(),
	}

	ctx, cancel := timeout.Context(o.Timeout)
	defer cancel()

	progOpts := []tea.ProgramOption{
		tea.WithOutput(os.Stderr),
		tea.WithReportFocus(),
		tea.WithContext(ctx),
	}

	if o.Session.Record != "" {
		rec := session.NewRecorder(session.CmdInput, version.GetVersion()).WithPath(o.Session.Record)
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
		return fmt.Errorf("failed to run input: %w", err)
	}

	m = tm.(model)
	if !m.submitted {
		err = errors.New("not submitted")
		if o.Session.Record != "" {
			o.recordResult("", false, err)
		}
		return err
	}
	output := m.textinput.Value()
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

	if s.Command != session.CmdInput {
		return fmt.Errorf("session file is for %q command, expected %q", s.Command, session.CmdInput)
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
	rec := session.NewRecorder(session.CmdInput, version.GetVersion()).WithPath(o.Session.Record)
	rec.Session().Description = o.Session.SessionDesc

	args := session.InputArgs{
		Placeholder: o.Placeholder,
		Prompt:      o.Prompt,
		Value:       o.Value,
		CharLimit:   o.CharLimit,
		Width:       o.Width,
		Password:    o.Password,
		Header:      o.Header,
		ShowHelp:    o.ShowHelp,
		Timeout:     o.Timeout.String(),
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
