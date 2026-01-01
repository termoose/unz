package main

import (
	"fmt"
	"os"

	"git.sr.ht/~birkedal/unz/internal/tui"
	"git.sr.ht/~birkedal/unz/internal/unpacker"
	tea "github.com/charmbracelet/bubbletea"
)

const version = "0.1.0"

func printHelp() {
	fmt.Println("unz - Universal archive extractor")
	fmt.Println()
	fmt.Println("Usage: unz <archive> [output_directory] [options]")
	fmt.Println()
	fmt.Println("Arguments:")
	fmt.Println("  <archive>           Path to the archive file to extract")
	fmt.Println("  [output_directory]  Directory to extract files to (default: current directory)")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --no-progress       Disable progress bar display")
	fmt.Println("  --help              Show this help message")
	fmt.Println("  --version           Show version information")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  unz archive.zip")
	fmt.Println("  unz archive.tar.gz /tmp/output")
	fmt.Println("  unz archive.7z --no-progress")
}

func printVersion() {
	fmt.Printf("unz version %s\n", version)
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	// Parse arguments
	filename := ""
	output := "."
	showProgress := true

	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "--help" || arg == "-h" {
			printHelp()
			os.Exit(0)
		} else if arg == "--version" || arg == "-v" {
			printVersion()
			os.Exit(0)
		} else if arg == "--no-progress" {
			showProgress = false
		} else if filename == "" {
			filename = arg
		} else if output == "." {
			output = arg
		}
	}

	if filename == "" {
		printHelp()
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
