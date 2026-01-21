// Command gendocs generates format documentation for the README.
//
// It reads the current README.md, updates the format tables between
// marker comments, and writes the result back.
//
// Usage:
//
//	go run ./cmd/gendocs
package main

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"git.sr.ht/~birkedal/unz/internal/formats"

	// Import all format packages to trigger their init() self-registration
	_ "git.sr.ht/~birkedal/unz/internal/un7zip"
	_ "git.sr.ht/~birkedal/unz/internal/unar"
	_ "git.sr.ht/~birkedal/unz/internal/unbbf"
	_ "git.sr.ht/~birkedal/unz/internal/unbzip2"
	_ "git.sr.ht/~birkedal/unz/internal/uncompress"
	_ "git.sr.ht/~birkedal/unz/internal/ungzip"
	_ "git.sr.ht/~birkedal/unz/internal/uniso"
	_ "git.sr.ht/~birkedal/unz/internal/unlz4"
	_ "git.sr.ht/~birkedal/unz/internal/unrar"
	_ "git.sr.ht/~birkedal/unz/internal/unsit"
	_ "git.sr.ht/~birkedal/unz/internal/untar"
	_ "git.sr.ht/~birkedal/unz/internal/unxz"
	_ "git.sr.ht/~birkedal/unz/internal/unzip"
	_ "git.sr.ht/~birkedal/unz/internal/unzstd"
)

const readmePath = "README.md"

func main() {
	content, err := os.ReadFile(readmePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", readmePath, err)
		os.Exit(1)
	}

	registry := formats.GetDefaultRegistry()

	// Generate tables
	archiversTable := generateArchiversTable(registry)
	decompressorsTable := generateDecompressorsTable(registry)

	// Replace content between markers
	updated := replaceSection(content, "ARCHIVERS", archiversTable)
	updated = replaceSection(updated, "DECOMPRESSORS", decompressorsTable)

	if err := os.WriteFile(readmePath, updated, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "error writing %s: %v\n", readmePath, err)
		os.Exit(1)
	}

	fmt.Println("README.md updated successfully")
}

func generateArchiversTable(registry *formats.Registry) string {
	var buf bytes.Buffer

	buf.WriteString("| Format | Extensions |\n")
	buf.WriteString("|--------|------------|\n")

	// Sort archivers by name
	archivers := registry.Archivers()
	sort.Slice(archivers, func(i, j int) bool {
		return archivers[i].Name() < archivers[j].Name()
	})

	for _, a := range archivers {
		extensions := strings.Join(a.Extensions(), ", ")
		buf.WriteString(fmt.Sprintf("| %s | %s |\n", a.Name(), extensions))
	}

	return buf.String()
}

func generateDecompressorsTable(registry *formats.Registry) string {
	var buf bytes.Buffer

	buf.WriteString("| Format | Extensions |\n")
	buf.WriteString("|--------|------------|\n")

	// Sort decompressors by name
	decompressors := registry.Decompressors()
	sort.Slice(decompressors, func(i, j int) bool {
		return decompressors[i].Name() < decompressors[j].Name()
	})

	for _, d := range decompressors {
		extensions := strings.Join(d.Extensions(), ", ")
		buf.WriteString(fmt.Sprintf("| %s | %s |\n", d.Name(), extensions))
	}

	return buf.String()
}

func replaceSection(content []byte, section string, replacement string) []byte {
	beginMarker := fmt.Sprintf("<!-- BEGIN %s -->", section)
	endMarker := fmt.Sprintf("<!-- END %s -->", section)

	// Match markers with optional content between them (including empty)
	pattern := regexp.MustCompile(
		fmt.Sprintf(`(?s)%s\n?.*?%s`, regexp.QuoteMeta(beginMarker), regexp.QuoteMeta(endMarker)),
	)

	newContent := fmt.Sprintf("%s\n%s%s", beginMarker, replacement, endMarker)

	return pattern.ReplaceAll(content, []byte(newContent))
}
