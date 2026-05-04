// Package run provides a unified runner for Bubble Tea programs with common
// handling of context, timeout, program options, and result extraction.
package run

import (
	"context"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/gum/internal/timeout"
)

// Model is the interface that interactive command models should implement
// to support common result checking.
type Model interface {
	tea.Model
	Submitted() bool
}

// ProgramOptions contains common options for creating a Bubble Tea program.
type ProgramOptions struct {
	Timeout     time.Duration
	AltScreen   bool
	ReportFocus bool
	Output      *os.File
}

// DefaultProgramOptions returns the default program options.
func DefaultProgramOptions() ProgramOptions {
	return ProgramOptions{
		Output: os.Stderr,
	}
}

// Result represents the result of running an interactive program.
type Result[M tea.Model] struct {
	Model     M
	Err       error
	IsTimeout bool
}

// Runner handles running Bubble Tea programs with common configuration.
type Runner struct {
	opts ProgramOptions
}

// New creates a new Runner with the given options.
func New(opts ProgramOptions) *Runner {
	return &Runner{opts: opts}
}

// WithTimeout sets the timeout for the runner.
func (r *Runner) WithTimeout(timeout time.Duration) *Runner {
	r.opts.Timeout = timeout
	return r
}

// WithAltScreen enables alt screen mode.
func (r *Runner) WithAltScreen(enabled bool) *Runner {
	r.opts.AltScreen = enabled
	return r
}

// WithReportFocus enables focus reporting.
func (r *Runner) WithReportFocus(enabled bool) *Runner {
	r.opts.ReportFocus = enabled
	return r
}

// buildProgramOptions builds the tea.ProgramOption slice from the config.
func (r *Runner) buildProgramOptions(ctx context.Context) []tea.ProgramOption {
	var opts []tea.ProgramOption

	if r.opts.Output != nil {
		opts = append(opts, tea.WithOutput(r.opts.Output))
	}

	if ctx != nil {
		opts = append(opts, tea.WithContext(ctx))
	}

	if r.opts.AltScreen {
		opts = append(opts, tea.WithAltScreen())
	}

	if r.opts.ReportFocus {
		opts = append(opts, tea.WithReportFocus())
	}

	return opts
}

// RunWithCtx executes the model with a caller-provided context.
// The caller is responsible for managing the context lifecycle.
func (r *Runner) RunWithCtx(ctx context.Context, model tea.Model) (tea.Model, error) {
	programOpts := r.buildProgramOptions(ctx)
	tm, err := tea.NewProgram(model, programOpts...).Run()
	return tm, err
}

// Run executes the model with the configured options and internal timeout context.
// Returns the model, whether the error was due to timeout, and the error itself.
func (r *Runner) Run(model tea.Model) (tea.Model, bool, error) {
	ctx, cancel := timeout.Context(r.opts.Timeout)
	defer cancel()

	programOpts := r.buildProgramOptions(ctx)

	tm, err := tea.NewProgram(model, programOpts...).Run()
	isTimeout := err != nil && ctx.Err() == context.DeadlineExceeded
	return tm, isTimeout, err
}

// RunSimple runs a model with default options and returns the typed model.
// Returns the model, whether the error was due to timeout, and the error itself.
func RunSimple[M tea.Model](model M, timeout time.Duration, opts ...func(*ProgramOptions)) (M, bool, error) {
	po := DefaultProgramOptions()
	po.Timeout = timeout

	for _, opt := range opts {
		opt(&po)
	}

	r := New(po)
	tm, isTimeout, err := r.Run(model)
	if err != nil {
		var zero M
		return zero, isTimeout, err
	}

	return tm.(M), isTimeout, nil
}

// WithAltScreen is an option function to enable alt screen mode.
func WithAltScreen() func(*ProgramOptions) {
	return func(o *ProgramOptions) {
		o.AltScreen = true
	}
}

// WithReportFocus is an option function to enable focus reporting.
func WithReportFocus() func(*ProgramOptions) {
	return func(o *ProgramOptions) {
		o.ReportFocus = true
	}
}

// CheckSubmitted checks if a model was submitted and returns an error if not.
func CheckSubmitted(m Model, errMsg string) error {
	if !m.Submitted() {
		return fmt.Errorf("%s", errMsg)
	}
	return nil
}
