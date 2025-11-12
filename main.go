package main

import (
	"fmt"
	"os"

	"git.sr.ht/~birkedal/unz/internal/tui"
	"git.sr.ht/~birkedal/unz/internal/unpacker"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: unz <archive> [output_directory] [--no-progress]")
		os.Exit(1)
	}

	// Parse arguments
	filename := ""
	output := "."
	showProgress := true

	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "--no-progress" {
			showProgress = false
		} else if filename == "" {
			filename = arg
		} else if output == "." {
			output = arg
		}
	}

	if filename == "" {
		fmt.Println("Usage: unz <archive> [output_directory] [--no-progress]")
		os.Exit(1)
	}

	var err error
	if showProgress {
		// Run with TUI progress bar
		err = runWithProgress(filename, output)
	} else {
		// Run without progress (original behavior)
		err = unpacker.Unpack(filename, output)
	}

	if err != nil {
		fmt.Printf("Error unpacking: %v\n", err)
		os.Exit(1)
	}
}

func runWithProgress(filename, output string) error {
	// Initialize the TUI model
	model := tui.NewModel()
	program := tea.NewProgram(model)

	// Create progress reporter
	reporter := tui.NewReporter(program)

	// Run unpacker in a goroutine
	errChan := make(chan error, 1)
	go func() {
		err := unpacker.UnpackWithProgress(filename, output, reporter)
		reporter.Done()
		errChan <- err
	}()

	// Run the TUI (blocks until Done() is called)
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}

	// Check for unpacking errors
	return <-errChan
}
