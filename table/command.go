package table

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/gum/internal/session"
	"github.com/charmbracelet/gum/internal/stdin"
	"github.com/charmbracelet/gum/internal/timeout"
	"github.com/charmbracelet/gum/internal/version"
	"github.com/charmbracelet/gum/style"
	"github.com/charmbracelet/lipgloss"
	ltable "github.com/charmbracelet/lipgloss/table"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

func (o Options) Run() error {
	if o.Session.Replay != "" {
		return o.replay()
	}

	var input *os.File
	if o.File != "" {
		var err error
		input, err = os.Open(o.File)
		if err != nil {
			return fmt.Errorf("could not render file: %w", err)
		}
	} else {
		if stdin.IsEmpty() {
			return fmt.Errorf("no data provided")
		}
		input = os.Stdin
	}
	defer input.Close()

	transformer := unicode.BOMOverride(encoding.Nop.NewDecoder())
	reader := csv.NewReader(transform.NewReader(input, transformer))
	reader.LazyQuotes = o.LazyQuotes
	reader.FieldsPerRecord = o.FieldsPerRecord
	separatorRunes := []rune(o.Separator)
	if len(separatorRunes) != 1 {
		return fmt.Errorf("separator must be single character")
	}
	reader.Comma = separatorRunes[0]

	writer := csv.NewWriter(os.Stdout)
	writer.Comma = separatorRunes[0]

	var columnNames []string
	var err error
	if len(o.Columns) <= 0 {
		columnNames, err = reader.Read()
		if err != nil {
			return fmt.Errorf("unable to parse columns")
		}
	} else {
		columnNames = o.Columns
	}

	data, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("invalid data provided")
	}
	columns := make([]table.Column, 0, len(columnNames))

	for i, title := range columnNames {
		width := lipgloss.Width(title)
		if len(o.Widths) > i {
			width = o.Widths[i]
		}
		columns = append(columns, table.Column{
			Title: title,
			Width: width,
		})
	}

	defaultStyles := table.DefaultStyles()
	top, right, bottom, left := style.ParsePadding(o.Padding)

	styles := table.Styles{
		Cell:     defaultStyles.Cell.Inherit(o.CellStyle.ToLipgloss()),
		Header:   defaultStyles.Header.Inherit(o.HeaderStyle.ToLipgloss()),
		Selected: o.SelectedStyle.ToLipgloss(),
	}

	rows := make([]table.Row, 0, len(data))
	for row := range data {
		if len(data[row]) > len(columns) {
			return fmt.Errorf("invalid number of columns")
		}

		for len(data[row]) < len(columns) {
			data[row] = append(data[row], "")
		}

		for i, col := range data[row] {
			if len(o.Widths) == 0 {
				width := lipgloss.Width(col)
				if width > columns[i].Width {
					columns[i].Width = width
				}
			}
		}

		rows = append(rows, table.Row(data[row]))
	}

	if o.Print {
		table := ltable.New().
			Headers(columnNames...).
			Rows(data...).
			BorderStyle(o.BorderStyle.ToLipgloss()).
			Border(style.Border[o.Border]).
			StyleFunc(func(row, _ int) lipgloss.Style {
				if row == 0 {
					return styles.Header
				}
				return styles.Cell
			})

		fmt.Println(table.Render())
		return nil
	}

	opts := []table.Option{
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithRows(rows),
		table.WithStyles(styles),
	}
	if o.Height > 0 {
		opts = append(opts, table.WithHeight(o.Height-top-bottom))
	}

	tbl := table.New(opts...)

	ctx, cancel := timeout.Context(o.Timeout)
	defer cancel()

	m := model{
		table:     tbl,
		showHelp:  o.ShowHelp,
		hideCount: o.HideCount,
		help:      help.New(),
		keymap:    defaultKeymap(),
		padding:   []int{top, right, bottom, left},
	}

	progOpts := []tea.ProgramOption{
		tea.WithOutput(os.Stderr),
		tea.WithContext(ctx),
	}

	if o.Session.Record != "" {
		rec := session.NewRecorder(session.CmdTable, version.GetVersion()).WithPath(o.Session.Record)
		rec.Session().Description = o.Session.SessionDesc
		filter := session.NewEventFilter(rec.Session())
		progOpts = append(progOpts, tea.WithFilter(filter.Filter))
	}

	tm, err := tea.NewProgram(m, progOpts...).Run()
	if err != nil {
		if o.Session.Record != "" {
			o.recordResult(nil, false, err)
		}
		return fmt.Errorf("failed to start tea program: %w", err)
	}

	if tm == nil {
		err = fmt.Errorf("failed to get selection")
		if o.Session.Record != "" {
			o.recordResult(nil, false, err)
		}
		return err
	}

	m = tm.(model)
	var output []string
	if o.ReturnColumn > 0 && o.ReturnColumn <= len(m.selected) {
		output = []string{m.selected[o.ReturnColumn-1]}
		if err = writer.Write(output); err != nil {
			if o.Session.Record != "" {
				o.recordResult(nil, false, err)
			}
			return fmt.Errorf("failed to write col %d of selected row: %w", o.ReturnColumn, err)
		}
	} else {
		output = m.selected
		if err = writer.Write([]string(m.selected)); err != nil {
			if o.Session.Record != "" {
				o.recordResult(nil, false, err)
			}
			return fmt.Errorf("failed to write selected row: %w", err)
		}
	}

	writer.Flush()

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

	if s.Command != session.CmdTable {
		return fmt.Errorf("session file is for %q command, expected %q", s.Command, session.CmdTable)
	}

	result, err := session.ReplayResult(s)
	if err != nil {
		return err
	}

	if result.Aborted {
		if result.Error != "" {
			return errors.New(result.Error)
		}
		return errors.New("no selection made")
	}

	if result.Selected != nil {
		writer := csv.NewWriter(os.Stdout)
		writer.Comma = rune(o.Separator[0])
		if o.ReturnColumn > 0 && o.ReturnColumn <= len(result.Selected) {
			writer.Write([]string{result.Selected[o.ReturnColumn-1]})
		} else {
			writer.Write(result.Selected)
		}
		writer.Flush()
	}

	return nil
}

func (o Options) recordResult(selected []string, submitted bool, runErr error) error {
	rec := session.NewRecorder(session.CmdTable, version.GetVersion()).WithPath(o.Session.Record)
	rec.Session().Description = o.Session.SessionDesc

	args := session.TableArgs{
		File:            o.File,
		Columns:         o.Columns,
		Widths:          o.Widths,
		Height:          o.Height,
		Print:           o.Print,
		Border:          o.Border,
		ShowHelp:        o.ShowHelp,
		HideCount:       o.HideCount,
		LazyQuotes:      o.LazyQuotes,
		FieldsPerRecord: o.FieldsPerRecord,
		ReturnColumn:    o.ReturnColumn,
		Timeout:         o.Timeout.String(),
	}
	if err := rec.SetArgs(args); err != nil {
		return err
	}

	rec.WithSelected(&selected)

	if runErr != nil {
		return rec.RecordResult(1, runErr)
	}

	if !submitted {
		return rec.RecordResult(1, errors.New("no selection made"))
	}

	return rec.RecordResult(0, nil)
}
