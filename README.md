# Unz!

[![builds.sr.ht status](https://builds.sr.ht/~birkedal/unz/commits/main/ci.yml.svg)](https://builds.sr.ht/~birkedal/unz/commits/main/ci.yml?)

A no-fuzz unpacking tool with sane defaults. Supports multiple formats
and protocols without having to memorize every `tar` flag or install any
extra command line tools like `unrar`.

It even detects if the archive would flood your `pwd` with the contents of the
archive. It then instead creates a folder to contain that nasty file flood.

## Install
```bash
brew tap birkedal/unz https://git.sr.ht/~birkedal/homebrew-unz
brew install unz
```

## Unpack things!
```bash
# Simple and easy
unz archive.tar.bz2

# Because why not
unz weird_archive.tar.gz.Z.bz2

# No `wget` followed by tar arguments and no .tar.gz artifact laying around
unz https://cdn.kernel.org/pub/linux/kernel/v4.x/linux-4.0.1.tar.gz

# "I went ahead and put it in our S3 bucket"
unz s3://mylovelycoworker/files4friends/company_secrets.tar.bz2
```

## Supported Formats

### Archive Formats
<!-- BEGIN ARCHIVERS -->
| Format | Extensions |
|--------|------------|
| 7z | .7z, .cb7 |
| ar | .ar, .a |
| bbf | .bbf |
| iso | .iso |
| rar | .rar, .cbr |
| sit | .sit |
| tar | .tar, .cbt |
| zip | .zip, .cbz, .jar, .war, .ear, .apk, .ipa, .epub, .docx, .xlsx, .pptx, .odt, .ods, .odp, .nupkg, .kmz |
<!-- END ARCHIVERS -->

### Compression Formats
<!-- BEGIN DECOMPRESSORS -->
| Format | Extensions |
|--------|------------|
| bzip2 | .bz2, .bzip2, .tbz2 |
| compress | .Z |
| gzip | .gz, .gzip, .tgz |
| lz4 | .lz4 |
| xz | .xz, .txz |
| zstd | .zst, .zstd |
<!-- END DECOMPRESSORS -->

## Contribute
Yes, please. Check out [CONTRIBUTE.md](CONTRIBUTE.md).
