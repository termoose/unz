//go:generate go run ./cmd/gendocs

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/tui"
	"git.sr.ht/~birkedal/unz/internal/unpacker"
	tea "github.com/charmbracelet/bubbletea"
)

// version is set at build time via -ldflags "-X main.version=x.y.z"
var version = "dev"

func main() {
	// Define flags
	noProgress := flag.Bool("no-progress", false, "Disable progress bar display")
	showVersion := flag.Bool("version", false, "Show version information")
	showFormats := flag.Bool("formats", false, "List all supported formats")

	// Custom usage message
	flag.Usage = func() {
		fmt.Println("unz - Universal archive extractor")
		fmt.Println()
		fmt.Println("Usage: unz [options] <archive> [output_directory]")
		fmt.Println()
		fmt.Println("Arguments:")
		fmt.Println("  <archive>           Path to the archive file to extract")
		fmt.Println("  [output_directory]  Directory to extract files to (default: current directory)")
		fmt.Println()
		fmt.Println("Options:")
		flag.PrintDefaults()
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  unz archive.zip")
		fmt.Println("  unz archive.tar.gz /tmp/output")
		fmt.Println("  unz archive.7z -no-progress")
	}

	flag.Parse()

	// Handle version flag
	if *showVersion {
		fmt.Printf("unz version %s\n", version)
		os.Exit(0)
	}

	// Handle formats flag
	if *showFormats {
		printFormats()
		os.Exit(0)
	}

	// Get positional arguments
	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		os.Exit(1)
	}

	filename := args[0]
	output := "."
	if len(args) > 1 {
		output = args[1]
	}

	// Create a context that cancels on interrupt signals
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	var err error
	if !*noProgress {
		// Run with TUI progress bar
		err = runWithProgress(ctx, filename, output)
	} else {
		// Run without progress
		err = unpacker.Unpack(ctx, filename, output)
	}

	if err != nil {
		if ctx.Err() != nil {
			fmt.Println("Operation cancelled")
			os.Exit(130) // Standard exit code for SIGINT
		}
		fmt.Printf("Error unpacking: %v\n", err)
		os.Exit(1)
	}
}

func printFormats() {
	registry := formats.GetDefaultRegistry()

	fmt.Println("Archive Formats:")
	for _, a := range registry.Archivers() {
		printFormatLine(a.Name(), a.Extensions(), a.RequiresSeek())
	}

	fmt.Println()
	fmt.Println("Compression Formats:")
	for _, d := range registry.Decompressors() {
		printFormatLine(d.Name(), d.Extensions(), false)
	}
}

func printFormatLine(name string, extensions []string, requiresSeek bool) {
	const maxWidth = 80
	const indent = "                  " // 18 chars to align with "extensions: "

	prefix := fmt.Sprintf("  %-12s  ", name)
	line := prefix + "extensions: "

	for i, ext := range extensions {
		addition := ext
		if i < len(extensions)-1 {
			addition += ", "
		}

		if len(line)+len(addition) > maxWidth && len(line) > len(prefix) {
			fmt.Println(line)
			line = indent + addition
		} else {
			line += addition
		}
	}

	if requiresSeek {
		suffix := "(requires seeking)"
		if len(line)+1+len(suffix) > maxWidth {
			fmt.Println(line)
			fmt.Println(indent + suffix)
		} else {
			fmt.Println(line + " " + suffix)
		}
	} else {
		fmt.Println(line)
	}
}

func runWithProgress(ctx context.Context, filename, output string) error {
	// Initialize the TUI model
	model := tui.NewModel()
	program := tea.NewProgram(model)

	// Create progress reporter
	reporter := tui.NewReporter(program)

	// Run unpacker in a goroutine
	errChan := make(chan error, 1)
	go func() {
		err := unpacker.UnpackWithProgress(ctx, filename, output, reporter)
		reporter.Done()
		errChan <- err
	}()

	// Run the TUI (blocks until Done() is called)
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("tui error: %w", err)
	}

	// Check for unpacking errors
	return <-errChan
}
