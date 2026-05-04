package file

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/filepicker"
	"github.com/charmbracelet/bubbles/help"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/gum/internal/session"
	"github.com/charmbracelet/gum/internal/timeout"
	"github.com/charmbracelet/gum/internal/version"
	"github.com/charmbracelet/gum/style"
)

func (o Options) Run() error {
	if o.Session.Replay != "" {
		return o.replay()
	}

	if !o.File && !o.Directory {
		return errors.New("at least one between --file and --directory must be set")
	}

	if o.Path == "" {
		o.Path = "."
	}

	path, err := filepath.Abs(o.Path)
	if err != nil {
		return fmt.Errorf("file not found: %w", err)
	}

	fp := filepicker.New()
	fp.CurrentDirectory = path
	fp.Path = path
	fp.SetHeight(o.Height)
	fp.AutoHeight = o.Height == 0
	fp.Cursor = o.Cursor
	fp.DirAllowed = o.Directory
	fp.FileAllowed = o.File
	fp.ShowPermissions = o.Permissions
	fp.ShowSize = o.Size
	fp.ShowHidden = o.All
	fp.Styles = filepicker.DefaultStyles()
	fp.Styles.Cursor = o.CursorStyle.ToLipgloss()
	fp.Styles.Symlink = o.SymlinkStyle.ToLipgloss()
	fp.Styles.Directory = o.DirectoryStyle.ToLipgloss()
	fp.Styles.File = o.FileStyle.ToLipgloss()
	fp.Styles.Permission = o.PermissionsStyle.ToLipgloss()
	fp.Styles.Selected = o.SelectedStyle.ToLipgloss()
	fp.Styles.FileSize = o.FileSizeStyle.ToLipgloss()
	top, right, bottom, left := style.ParsePadding(o.Padding)
	m := model{
		filepicker:  fp,
		padding:     []int{top, right, bottom, left},
		showHelp:    o.ShowHelp,
		help:        help.New(),
		keymap:      defaultKeymap(),
		headerStyle: o.HeaderStyle.ToLipgloss(),
		header:      o.Header,
	}

	ctx, cancel := timeout.Context(o.Timeout)
	defer cancel()

	progOpts := []tea.ProgramOption{
		tea.WithOutput(os.Stderr),
		tea.WithContext(ctx),
	}

	if o.Session.Record != "" {
		rec := session.NewRecorder(session.CmdFile, version.GetVersion()).WithPath(o.Session.Record)
		rec.Session().Description = o.Session.SessionDesc
		filter := session.NewEventFilter(rec.Session())
		progOpts = append(progOpts, tea.WithFilter(filter.Filter))
	}

	tm, err := tea.NewProgram(&m, progOpts...).Run()
	if err != nil {
		if o.Session.Record != "" {
			o.recordResult("", false, err)
		}
		return fmt.Errorf("unable to pick selection: %w", err)
	}
	m = tm.(model)
	if m.selectedPath == "" {
		err = errors.New("no file selected")
		if o.Session.Record != "" {
			o.recordResult("", false, err)
		}
		return err
	}

	output := m.selectedPath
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

	if s.Command != session.CmdFile {
		return fmt.Errorf("session file is for %q command, expected %q", s.Command, session.CmdFile)
	}

	result, err := session.ReplayResult(s)
	if err != nil {
		return err
	}

	if result.Aborted {
		if result.Error != "" {
			return errors.New(result.Error)
		}
		return errors.New("no file selected")
	}

	if result.Output != "" {
		fmt.Println(result.Output)
	}

	return nil
}

func (o Options) recordResult(output string, submitted bool, runErr error) error {
	rec := session.NewRecorder(session.CmdFile, version.GetVersion()).WithPath(o.Session.Record)
	rec.Session().Description = o.Session.SessionDesc

	args := session.FileArgs{
		Path:        o.Path,
		File:        o.File,
		Directory:   o.Directory,
		Height:      o.Height,
		Cursor:      o.Cursor,
		Permissions: o.Permissions,
		Size:        o.Size,
		All:         o.All,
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
		return rec.RecordResult(1, errors.New("no file selected"))
	}

	return rec.RecordResult(0, nil)
}
