package main

import (
	"fmt"
	"os"

	"git.sr.ht/~birkedal/unz/internal/unpacker"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: unz <archive> [output_directory]")
		os.Exit(1)
	}

	filename := os.Args[1]
	output := "."
	if len(os.Args) >= 3 {
		output = os.Args[2]
	}

	err := unpacker.Unpack(filename, output)
	if err != nil {
		fmt.Printf("Error unpacking: %v\n", err)
		os.Exit(1)
	}
}
