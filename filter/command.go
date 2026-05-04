package filter

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/gum/internal/exit"
	"github.com/charmbracelet/gum/internal/files"
	"github.com/charmbracelet/gum/internal/session"
	"github.com/charmbracelet/gum/internal/stdin"
	"github.com/charmbracelet/gum/internal/timeout"
	"github.com/charmbracelet/gum/internal/tty"
	"github.com/charmbracelet/gum/internal/version"
	"github.com/charmbracelet/gum/style"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"
)

func (o Options) Run() error {
	if o.Session.Replay != "" {
		return o.replay()
	}

	i := textinput.New()
	i.Focus()

	i.Prompt = o.Prompt
	i.PromptStyle = o.PromptStyle.ToLipgloss()
	i.PlaceholderStyle = o.PlaceholderStyle.ToLipgloss()
	i.Placeholder = o.Placeholder
	i.Width = o.Width

	v := viewport.New(o.Width, o.Height)

	if len(o.Options) == 0 {
		if input, _ := stdin.Read(stdin.StripANSI(o.StripANSI)); input != "" {
			o.Options = strings.Split(input, o.InputDelimiter)
		} else {
			o.Options = files.List()
		}
	}

	if len(o.Options) == 0 {
		return errors.New("no options provided, see `gum filter --help`")
	}

	ctx, cancel := timeout.Context(o.Timeout)
	defer cancel()

	options := []tea.ProgramOption{
		tea.WithOutput(os.Stderr),
		tea.WithReportFocus(),
		tea.WithContext(ctx),
	}
	if o.Height == 0 {
		options = append(options, tea.WithAltScreen())
	}

	var matches []fuzzy.Match
	if o.Value != "" {
		i.SetValue(o.Value)
	}

	choices := map[string]string{}
	filteringChoices := []string{}
	for _, opt := range o.Options {
		s := ansi.Strip(opt)
		choices[s] = opt
		filteringChoices = append(filteringChoices, s)
	}
	switch {
	case o.Value != "" && o.Fuzzy:
		matches = fuzzy.Find(o.Value, filteringChoices)
	case o.Value != "" && !o.Fuzzy:
		matches = exactMatches(o.Value, filteringChoices)
	default:
		matches = matchAll(filteringChoices)
	}

	if o.NoLimit {
		o.Limit = len(o.Options)
	}

	if o.SelectIfOne && len(matches) == 1 {
		output := matches[0].Str
		tty.Println(output)
		if o.Session.Record != "" {
			o.recordResult(output, []string{output}, true, nil)
		}
		return nil
	}

	km := defaultKeymap()
	if o.NoLimit || o.Limit > 1 {
		km.Toggle.SetEnabled(true)
		km.ToggleAndPrevious.SetEnabled(true)
		km.ToggleAndNext.SetEnabled(true)
		km.ToggleAll.SetEnabled(true)
	}
	top, right, bottom, left := style.ParsePadding(o.Padding)
	m := model{
		choices:               choices,
		filteringChoices:      filteringChoices,
		indicator:             o.Indicator,
		matches:               matches,
		header:                o.Header,
		textinput:             i,
		viewport:              &v,
		indicatorStyle:        o.IndicatorStyle.ToLipgloss(),
		selectedPrefixStyle:   o.SelectedPrefixStyle.ToLipgloss(),
		selectedPrefix:        o.SelectedPrefix,
		unselectedPrefixStyle: o.UnselectedPrefixStyle.ToLipgloss(),
		unselectedPrefix:      o.UnselectedPrefix,
		matchStyle:            o.MatchStyle.ToLipgloss(),
		headerStyle:           o.HeaderStyle.ToLipgloss(),
		textStyle:             o.TextStyle.ToLipgloss(),
		cursorTextStyle:       o.CursorTextStyle.ToLipgloss(),
		height:                o.Height,
		padding:               []int{top, right, bottom, left},
		selected:              make(map[string]struct{}),
		limit:                 o.Limit,
		reverse:               o.Reverse,
		fuzzy:                 o.Fuzzy,
		sort:                  o.Sort && o.FuzzySort,
		strict:                o.Strict,
		showHelp:              o.ShowHelp,
		keymap:                km,
		help:                  help.New(),
	}

	isSelectAll := len(o.Selected) == 1 && o.Selected[0] == "*"
	currentSelected := 0
	if len(o.Selected) > 0 {
		for i, option := range matches {
			if currentSelected >= o.Limit || (!isSelectAll && !slices.Contains(o.Selected, option.Str)) {
				continue
			}
			if o.Limit == 1 {
				m.cursor = i
				m.selected[option.Str] = struct{}{}
			} else {
				currentSelected++
				m.selected[option.Str] = struct{}{}
			}
		}
	}

	if o.Session.Record != "" {
		rec := session.NewRecorder(session.CmdFilter, version.GetVersion()).WithPath(o.Session.Record)
		rec.Session().Description = o.Session.SessionDesc
		filter := session.NewEventFilter(rec.Session())
		options = append(options, tea.WithFilter(filter.Filter))
	}

	tm, err := tea.NewProgram(m, options...).Run()
	if err != nil {
		var exitErr exit.ErrExit
		if errors.As(err, &exitErr) {
			if o.Session.Record != "" {
				o.recordResult("", nil, false, err)
			}
			return err
		}
		if errors.Is(err, tea.ErrInterrupted) {
			if o.Session.Record != "" {
				o.recordResult("", nil, false, err)
			}
			return err
		}
		if o.Session.Record != "" {
			o.recordResult("", nil, false, err)
		}
		return fmt.Errorf("unable to run filter: %w", err)
	}

	m = tm.(model)
	if !m.submitted {
		err = errors.New("nothing selected")
		if o.Session.Record != "" {
			o.recordResult("", nil, false, err)
		}
		return err
	}

	var output string
	var selected []string
	if len(m.selected) > 0 {
		out := make([]string, 0, len(m.selected))
		for k := range m.selected {
			out = append(out, k)
		}
		output = strings.Join(out, o.OutputDelimiter)
		selected = out
		tty.Println(output)
	} else if len(m.matches) > m.cursor && m.cursor >= 0 {
		output = m.matches[m.cursor].Str
		selected = []string{output}
		tty.Println(output)
	}

	if o.Session.Record != "" {
		o.recordResult(output, selected, true, nil)
	}

	return nil
}

func (o Options) replay() error {
	s, err := session.Load(o.Session.Replay)
	if err != nil {
		return err
	}

	if s.Command != session.CmdFilter {
		return fmt.Errorf("session file is for %q command, expected %q", s.Command, session.CmdFilter)
	}

	result, err := session.ReplayResult(s)
	if err != nil {
		return err
	}

	if result.Aborted {
		if result.Error != "" {
			return errors.New(result.Error)
		}
		return errors.New("nothing selected")
	}

	if result.Output != "" {
		tty.Println(result.Output)
	}

	return nil
}

func (o Options) recordResult(output string, selected []string, submitted bool, runErr error) error {
	rec := session.NewRecorder(session.CmdFilter, version.GetVersion()).WithPath(o.Session.Record)
	rec.Session().Description = o.Session.SessionDesc

	args := session.FilterArgs{
		Options:          o.Options,
		Indicator:        o.Indicator,
		Limit:            o.Limit,
		NoLimit:          o.NoLimit,
		SelectIfOne:      o.SelectIfOne,
		Selected:         o.Selected,
		ShowHelp:         o.ShowHelp,
		Strict:           o.Strict,
		SelectedPrefix:   o.SelectedPrefix,
		UnselectedPrefix: o.UnselectedPrefix,
		Header:           o.Header,
		Placeholder:      o.Placeholder,
		Prompt:           o.Prompt,
		Width:            o.Width,
		Height:           o.Height,
		Value:            o.Value,
		Reverse:          o.Reverse,
		Fuzzy:            o.Fuzzy,
		FuzzySort:        o.FuzzySort,
		InputDelimiter:   o.InputDelimiter,
		OutputDelimiter:  o.OutputDelimiter,
		Timeout:          o.Timeout.String(),
	}
	if err := rec.SetArgs(args); err != nil {
		return err
	}

	rec.WithOutput(&output).WithSelected(&selected)

	if runErr != nil {
		return rec.RecordResult(1, runErr)
	}

	if !submitted {
		return rec.RecordResult(1, errors.New("nothing selected"))
	}

	return rec.RecordResult(0, nil)
}
