//go:generate go run ./cmd/gendocs

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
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
	showArchivers := flag.Bool("archivers", false, "List all registered archive formats")
	showDecompressors := flag.Bool("uncompressors", false, "List all registered decompression formats")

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

	// Handle archivers flag
	if *showArchivers {
		printArchivers()
		os.Exit(0)
	}

	// Handle uncompressors flag
	if *showDecompressors {
		printDecompressors()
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

func printArchivers() {
	registry := formats.GetDefaultRegistry()
	archivers := registry.Archivers()

	fmt.Println("Registered Archive Formats:")
	fmt.Println()

	for _, a := range archivers {
		exts := strings.Join(a.Extensions(), ", ")
		seekInfo := ""
		if a.RequiresSeek() {
			seekInfo = " (requires seeking)"
		}
		fmt.Printf("  %-12s  extensions: %-20s%s\n", a.Name(), exts, seekInfo)
	}
}

func printDecompressors() {
	registry := formats.GetDefaultRegistry()
	decompressors := registry.Decompressors()

	fmt.Println("Registered Decompression Formats:")
	fmt.Println()

	for _, d := range decompressors {
		exts := strings.Join(d.Extensions(), ", ")
		fmt.Printf("  %-12s  extensions: %s\n", d.Name(), exts)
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
