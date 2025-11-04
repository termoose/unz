package main

import (
	"flag"
	"fmt"
	"os"

	"git.sr.ht/~birkedal/unz/internal/unpacker"
)

func main() {
	parallel := flag.Bool("parallel", false, "Enable parallel decompression and extraction")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Usage: unz [-parallel] <archive> [output_directory]")
		os.Exit(1)
	}

	filename := args[0]
	output := "."
	if len(args) >= 2 {
		output = args[1]
	}

	err := unpacker.Unpack(filename, output, *parallel)
	if err != nil {
		fmt.Printf("Error unpacking: %v\n", err)
		os.Exit(1)
	}
}
