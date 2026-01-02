# Contribute

## Step 1: create all the things
Create a folder with `un{name_of_format}` in this repository.
```bash
mkdir unmasterpacker
```

Create some files in the folder with the same name as the folder, including a test!
```bash
touch unmasterpacker.go
touch unmasterpacker_test.go
```

### Decompressor
This is what's needed if you are implementing what we're calling a decompressor.
It's a scheme where we get one file in and one file out.
```bash
file.gz -> file
```

When implementing a decompressor you need to implement part of the `Decompressor`
interface, namely these two functions

```go
func Extract(stream io.Reader) (io.Reader, error)
func ExtractToFile(targetFile string, stream io.Reader) error
```

The `Extract` function will be called when we are passing the uncompressed data
to another decompressor or archiver, for example if it's part of a longer
chain of unpacking like it would be for something like `bundle.tar.gz`. Here
the `gunzip` uncompressor would call `Extract` and the return `io.Reader` would be
sent onwards to the `tar` unarchiver.

Take a look in the `ungzip` folder for a nice example of how a decompressor
could be implemented.

### Archiver
Archivers are a bit more complicated, they are a way to bundle a bunch of files
into one file that is then ready for compression (typically `bundle.tar.gz`).

```go
func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error
func ShouldCreateSubdirFile(filename string) (bool, error)
func ShouldCreateSubdirStream(stream io.Reader) (bool, error)
```

Puh that's a lot of functions! Luckily `ExtractFile` is usually just a small wrapper
around `ExtractFromReader` (just look in `untar.go`).
The `reporter` is there for creating nice status bars, so you need to find the size
of your archive and set it using `reporter.SetTotal`. Then you set the current
filename that we unarchive with `reporter.SetFile` to make them flash rapidly in
the terminal to give an illusion of super fast progress! Many files!
Then in the end we wrap the `io.Reader` like so:
```go
writer := progress.NewWriter(outputFile, reporter, &currentProgress)
```
Take a look in `unzip.go` for a nice example.

The last two functions are there to signal that the unarchiver should create a sub directory
to avoid flodding your `pwd` with lots of files! We've all been there.
These functions can usually look at all top level items in the archive and return `true` if
there are more than one top level items. `ShouldCreateSubdirFile` is again usually just a
wrapper around `ShouldCreateSubdirStream`. Look at `untar.go` for an example.

## Step 2: register everything!

Now we need to make our unarchiver or decompressor available for `unz` to call. We
do it by adding it to the global registry using an `init()` in the package you just created.

### Uncompressor

Give your uncompressor a name, add all file extensions it supports and specify
the magic bytes unique to this file type. It can be any number of bytes and you can also
specify an offset into the file (look at `uniso.go`) where the magic bytes are located.
Usually they are at the start, so no offset needed like in our silly example below.

You also specify your two `Extract*` functions.

```go
func init() {
	formats.RegisterFormat(
		formats.NewDecompressor("mp").
			WithExtensions(".mp", ".masterpacker").
			WithMagicBytes(0x01, 0x02, 0x03, 0x04).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}
```

### Unarchiver
Again a bit more complicated than the uncompressors, but it boils to down giving it a name,
setting the extensions supported and adding the magic bytes. Register the four different
functions, you implemented earlier and you are good to go. If seeking is required then set it
to `true`, this is used for progress tracking in the TUI.

```go
func init() {
	formats.RegisterFormat(
		formats.NewArchiver("bundlediz").
			WithExtensions(".bz", ".bundlediz").
			WithMagicBytes(0x01, 0x02, 0x03, 0x04). // New version?
			WithMagicBytes(0x04, 0x03, 0x02, 0x01). // Old stuff!
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithShouldCreateSubdirFile(ShouldCreateSubdirFile).
			WithShouldCreateSubdirStream(ShouldCreateSubdirStream).
			WithRequiresSeek(true),
	)
}
```
