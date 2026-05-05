// Package program provides a testable wrapper for bubbletea program execution.
package program

import (
	"context"
	"io"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

// defaultRunner is the default implementation of Runner that uses tea.NewProgram.
var defaultRunner Runner = &runner{}

// currentRunner is the currently active runner.
var currentRunner = defaultRunner

// SetRunner replaces the current runner for testing purposes.
// It returns a function to restore the previous runner.
func SetRunner(r Runner) func() {
	prev := currentRunner
	currentRunner = r
	return func() {
		currentRunner = prev
	}
}

// Runner defines the interface for running bubbletea programs.
type Runner interface {
	// Run executes a bubbletea program with the given model and options.
	Run(model tea.Model, opts ...tea.ProgramOption) (tea.Model, error)
}

// runner is the default implementation that delegates to tea.NewProgram.
type runner struct{}

// Run implements Runner.
func (r *runner) Run(model tea.Model, opts ...tea.ProgramOption) (tea.Model, error) {
	return tea.NewProgram(model, opts...).Run()
}

// Run executes a bubbletea program using the current runner.
func Run(model tea.Model, opts ...tea.ProgramOption) (tea.Model, error) {
	return currentRunner.Run(model, opts...)
}

// TestRunner is a test implementation of Runner that allows full control
// over program execution.
type TestRunner struct {
	// RunFunc is called when Run is invoked.
	RunFunc func(model tea.Model, opts ...tea.ProgramOption) (tea.Model, error)
}

// Run implements Runner.
func (r *TestRunner) Run(model tea.Model, opts ...tea.ProgramOption) (tea.Model, error) {
	if r.RunFunc != nil {
		return r.RunFunc(model, opts...)
	}
	return model, nil
}

// ProgramOptions extracts key information from tea.ProgramOption slice.
type ProgramOptions struct {
	Input   io.Reader
	Output  io.Writer
	Context context.Context
}

// ParseOptions parses tea.ProgramOption and returns a ProgramOptions struct.
// Note: This is a best-effort parsing since tea.ProgramOption is opaque.
func ParseOptions(opts ...tea.ProgramOption) ProgramOptions {
	result := ProgramOptions{
		Input:  os.Stdin,
		Output: os.Stderr,
	}
	return result
}
