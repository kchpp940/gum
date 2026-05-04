package confirm

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/help"
	tea "github.com/charmbracelet/bubbletea"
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

	line, err := stdin.Read(stdin.SingleLine(true))
	if err == nil {
		var confirmed bool
		switch line {
		case "yes", "y":
			confirmed = true
		default:
			confirmed = false
		}
		if o.Session.Record != "" {
			o.recordResult(confirmed, nil)
		}
		if confirmed {
			return nil
		}
		return exit.ErrExit(1)
	}

	ctx, cancel := timeout.Context(o.Timeout)
	defer cancel()

	top, right, bottom, left := style.ParsePadding(o.Padding)
	m := model{
		affirmative:      o.Affirmative,
		negative:         o.Negative,
		showOutput:       o.ShowOutput,
		confirmation:     o.Default,
		defaultSelection: o.Default,
		keys:             defaultKeymap(o.Affirmative, o.Negative),
		help:             help.New(),
		showHelp:         o.ShowHelp,
		prompt:           o.Prompt,
		selectedStyle:    o.SelectedStyle.ToLipgloss(),
		unselectedStyle:  o.UnselectedStyle.ToLipgloss(),
		promptStyle:      o.PromptStyle.ToLipgloss(),
		padding:          []int{top, right, bottom, left},
	}

	progOpts := []tea.ProgramOption{
		tea.WithOutput(os.Stderr),
		tea.WithContext(ctx),
	}

	if o.Session.Record != "" {
		rec := session.NewRecorder(session.CmdConfirm, version.GetVersion()).WithPath(o.Session.Record)
		rec.Session().Description = o.Session.SessionDesc
		filter := session.NewEventFilter(rec.Session())
		progOpts = append(progOpts, tea.WithFilter(filter.Filter))
	}

	tm, err := tea.NewProgram(m, progOpts...).Run()
	if err != nil && ctx.Err() != context.DeadlineExceeded {
		var exitErr exit.ErrExit
		if errors.As(err, &exitErr) {
			if o.Session.Record != "" {
				o.recordResult(false, err)
			}
			return err
		}
		if errors.Is(err, tea.ErrInterrupted) {
			if o.Session.Record != "" {
				o.recordResult(false, err)
			}
			return err
		}
		if o.Session.Record != "" {
			o.recordResult(false, err)
		}
		return fmt.Errorf("unable to confirm: %w", err)
	}
	m = tm.(model)

	if o.ShowOutput {
		confirmationText := m.negative
		if m.confirmation {
			confirmationText = m.affirmative
		}
		fmt.Println(m.prompt, confirmationText)
	}

	if o.Session.Record != "" {
		o.recordResult(m.confirmation, nil)
	}

	if m.confirmation {
		return nil
	}

	return exit.ErrExit(1)
}

func (o Options) replay() error {
	s, err := session.Load(o.Session.Replay)
	if err != nil {
		return err
	}

	if s.Command != session.CmdConfirm {
		return fmt.Errorf("session file is for %q command, expected %q", s.Command, session.CmdConfirm)
	}

	result, err := session.ReplayResult(s)
	if err != nil {
		return err
	}

	if result.Aborted {
		if result.Error != "" {
			return errors.New(result.Error)
		}
		return exit.ErrExit(1)
	}

	if result.Confirmed != nil {
		if o.ShowOutput {
			confirmationText := o.Negative
			if *result.Confirmed {
				confirmationText = o.Affirmative
			}
			fmt.Println(o.Prompt, confirmationText)
		}
		if *result.Confirmed {
			return nil
		}
		return exit.ErrExit(1)
	}

	return nil
}

func (o Options) recordResult(confirmed bool, runErr error) error {
	rec := session.NewRecorder(session.CmdConfirm, version.GetVersion()).WithPath(o.Session.Record)
	rec.Session().Description = o.Session.SessionDesc

	args := session.ConfirmArgs{
		Prompt:      o.Prompt,
		Default:     o.Default,
		ShowOutput:  o.ShowOutput,
		Affirmative: o.Affirmative,
		Negative:    o.Negative,
		ShowHelp:    o.ShowHelp,
		Timeout:     o.Timeout.String(),
	}
	if err := rec.SetArgs(args); err != nil {
		return err
	}

	rec.WithConfirmed(&confirmed)

	exitCode := 0
	if !confirmed {
		exitCode = 1
	}

	if runErr != nil {
		return rec.RecordResult(1, runErr)
	}

	return rec.RecordResult(exitCode, nil)
}
