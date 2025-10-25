package main

import (
	"os"

	"git.sr.ht/~birkedal/pux/internal/ungzip"
	"git.sr.ht/~birkedal/pux/internal/untar"
)

func main() {
	filename := os.Args[1]

	handle, _ := os.Open(filename)

	gzipReader, err := ungzip.Extract(handle)
	if err != nil {
		panic(err)
	}
	untar.ExtractFile(".", gzipReader)
}
