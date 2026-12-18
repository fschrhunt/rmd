# rmd

`rmd` makes a cleaned copy of a file and removes the embedded metadata that [ExifTool](https://exiftool.org/) can write. It is intended for the simple terminal workflow: type `rmd `, drag one or more files into the terminal, and press Enter.

```console
$ rmd ~/Downloads/photo.jpg
Cleaned: /Users/me/Downloads/photo.jpg -> /Users/me/Downloads/photo.cleaned.jpg
```

Original files are never changed unless you explicitly use `--in-place`.

## Install

```bash
curl -fsSL https://get.fschrhunt.com/rmd/install.sh | sh
```

The installer puts one static binary in `~/.local/bin` (macOS and Linux, Intel and Arm) after
checking it against the release's checksums. rmd also needs ExifTool:
`brew install exiftool` on macOS, `apt install libimage-exiftool-perl` on Debian and Ubuntu.

To keep rmd current with [update](https://github.com/arocomputer/update), add its `.update` file:

```bash
curl -fsSL https://get.fschrhunt.com/rmd/rmd.update -o ~/.config/update/rmd.update
```

Or build from a checkout with Go: `go build -o rmd .`

## Use

```bash
# Drag a file into your terminal after typing `rmd `
rmd photo.jpg

# Clean several files
rmd photo.jpg clip.mp4 document.pdf

# Preview work without writing files
rmd --dry-run photo.jpg

# Traverse a folder
rmd --recursive ./to-share

# Replace originals only after a successful cleanup
rmd --in-place photo.jpg
```

Use `rmd --help` for all options.

## What “remove metadata” means

rmd delegates metadata removal to ExifTool (`-all=`). This covers many image, video, audio, PDF, and document formats. ExifTool determines whether a particular format can be rewritten; rmd reports a failure and leaves the original alone when it cannot.

Not every privacy risk is file metadata. In particular, rmd does **not** redact visible text, faces, GPS coordinates printed in an image, document revision content, hidden layers, embedded files, web-page scripts, or tracking information inside the file's actual content. Review a cleaned result before sharing sensitive material.

## Development

```bash
./x hooks   # once per clone: the pre-commit hook
./x check
./x test -run TestRecursive
./x --help
```

`./x` defaults to `check`: gofmt, go vet, shell syntax and `go test`. The tests use a
stand-in ExifTool, so they need only Go. CI runs the same command on pull requests and
pushes to main, and builds the release archives.

## Release

Push a tag: `git tag v0.2.0 && git push origin v0.2.0`. The Release workflow checks,
builds static archives with checksums, signs `rmd.release` for update with the
`UPDATE_KEY` secret, publishes the release, and installs it on Linux and macOS.

## License

MIT
