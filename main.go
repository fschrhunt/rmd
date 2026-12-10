// rmd makes a cleaned copy of each file it is given, with the embedded
// metadata ExifTool can write removed. Originals are never changed unless
// --in-place says so, and then only after the cleanup succeeded.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// version is set at release time with -ldflags "-X main.version=vX.Y.Z".
var version = "dev"

const usage = `usage: rmd [options] FILE...

Remove embedded metadata using ExifTool without changing originals.
Type "rmd ", drag files into the terminal, and press Enter.

  -r, --recursive    clean files inside the directories given
      --in-place     replace each original after a successful cleanup
      --dry-run      show the files rmd would process
      --exiftool CMD the ExifTool executable to use (default: exiftool)
      --version      print rmd's version
  -h, --help         show this help
`

// options are rmd's parsed command line.
type options struct {
	paths                   []string
	recursive, inPlace, dry bool
	exiftool                string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is rmd's whole behavior: it returns the exit status, 2 for bad input
// and 1 when any file failed to clean.
func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parse(args)
	switch {
	case errors.Is(err, errHelp):
		fmt.Fprint(stdout, usage)
		return 0
	case errors.Is(err, errVersion):
		fmt.Fprintf(stdout, "rmd %s\n", version)
		return 0
	case err != nil:
		fmt.Fprintf(stderr, "rmd: %v\n%s", err, usage)
		return 2
	}

	missing, directory := false, false
	for _, path := range opts.paths {
		info, err := os.Stat(path)
		if err != nil {
			fmt.Fprintf(stderr, "rmd: not found: %s\n", path)
			missing = true
		} else if info.IsDir() {
			directory = true
		}
	}
	if missing {
		return 2
	}
	if directory && !opts.recursive {
		fmt.Fprintln(stderr, "rmd: directories require --recursive")
		return 2
	}

	files := inputFiles(opts.paths, opts.recursive)
	if len(files) == 0 {
		fmt.Fprintln(stderr, "rmd: no files found")
		return 2
	}
	if !opts.dry {
		if _, err := exec.LookPath(opts.exiftool); err != nil {
			fmt.Fprintln(stderr, "rmd: ExifTool is required. Install it, then try again.")
			return 2
		}
	}

	status := 0
	for _, source := range files {
		destination := source
		if !opts.inPlace {
			destination = cleanedPath(source)
		}
		if opts.dry {
			fmt.Fprintf(stdout, "Would clean: %s -> %s\n", source, destination)
			continue
		}
		if err := clean(source, destination, opts); err != nil {
			fmt.Fprintf(stderr, "Failed: %s\n  %v\n", source, err)
			status = 1
			continue
		}
		fmt.Fprintf(stdout, "Cleaned: %s -> %s\n", source, destination)
	}
	return status
}

var (
	errHelp    = errors.New("help")
	errVersion = errors.New("version")
)

// parse reads options anywhere among the paths; "--" ends options.
func parse(args []string) (options, error) {
	opts := options{exiftool: "exiftool"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			opts.paths = append(opts.paths, args[i+1:]...)
			i = len(args)
		case arg == "-h" || arg == "--help":
			return opts, errHelp
		case arg == "--version":
			return opts, errVersion
		case arg == "-r" || arg == "--recursive":
			opts.recursive = true
		case arg == "--in-place":
			opts.inPlace = true
		case arg == "--dry-run":
			opts.dry = true
		case arg == "--exiftool":
			if i+1 == len(args) {
				return opts, errors.New("--exiftool needs a command")
			}
			i++
			opts.exiftool = args[i]
		case strings.HasPrefix(arg, "--exiftool="):
			opts.exiftool = strings.TrimPrefix(arg, "--exiftool=")
		case len(arg) > 1 && arg[0] == '-':
			return opts, fmt.Errorf("unknown option %s", arg)
		default:
			opts.paths = append(opts.paths, arg)
		}
	}
	if len(opts.paths) == 0 {
		return opts, errors.New("name at least one file")
	}
	return opts, nil
}

// inputFiles lists the regular files to clean, each once, walking
// directories only when recursive.
func inputFiles(paths []string, recursive bool) []string {
	var files []string
	seen := map[string]bool{}
	add := func(path string) {
		key, err := filepath.EvalSymlinks(path)
		if err == nil {
			key, err = filepath.Abs(key)
		}
		if err != nil {
			key = path
		}
		if !seen[key] {
			seen[key] = true
			files = append(files, path)
		}
	}
	for _, path := range paths {
		info, err := os.Stat(path)
		switch {
		case err != nil:
		case info.Mode().IsRegular():
			add(path)
		case info.IsDir() && recursive:
			filepath.WalkDir(path, func(child string, _ fs.DirEntry, err error) error {
				if err == nil {
					if info, err := os.Stat(child); err == nil && info.Mode().IsRegular() {
						add(child)
					}
				}
				return nil
			})
		}
	}
	return files
}

// splitName splits "photo.tar.gz" into "photo" and ".tar.gz"; leading dots
// belong to the stem, so ".bashrc" has no extension.
func splitName(name string) (stem, ext string) {
	trimmed := strings.TrimLeft(name, ".")
	if strings.HasSuffix(name, ".") {
		return name, ""
	}
	if i := strings.Index(trimmed, "."); i >= 0 {
		cut := len(name) - len(trimmed) + i
		return name[:cut], name[cut:]
	}
	return name, ""
}

// cleanedPath names a cleaned copy beside source that doesn't exist yet:
// photo.cleaned.jpg, then photo.cleaned-2.jpg, and so on.
func cleanedPath(source string) string {
	dir, name := filepath.Split(source)
	stem, ext := splitName(name)
	candidate := filepath.Join(dir, stem+".cleaned"+ext)
	for n := 2; exists(candidate); n++ {
		candidate = filepath.Join(dir, fmt.Sprintf("%s.cleaned-%d%s", stem, n, ext))
	}
	return candidate
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// clean writes a metadata-free copy of source to destination. In place, it
// cleans a temporary copy beside source and only then renames it over source.
func clean(source, destination string, opts options) error {
	target := destination
	if opts.inPlace {
		dir, name := filepath.Split(source)
		stem, ext := splitName(name)
		tmp, err := os.CreateTemp(dir, "."+stem+".rmd-*"+ext)
		if err != nil {
			return err
		}
		tmp.Close()
		target = tmp.Name()
	}
	if err := removeMetadata(source, target, opts.exiftool); err != nil {
		return err
	}
	if opts.inPlace {
		return os.Rename(target, source)
	}
	return nil
}

// removeMetadata copies source to destination, then has ExifTool remove
// every writable tag from the copy. On failure the copy is removed.
func removeMetadata(source, destination, exiftool string) error {
	if err := copyFile(source, destination); err != nil {
		os.Remove(destination)
		return err
	}
	out, err := exec.Command(exiftool, "-all=", "-overwrite_original", destination).CombinedOutput()
	if err == nil {
		return nil
	}
	os.Remove(destination)
	if detail := strings.TrimSpace(string(out)); detail != "" {
		return errors.New(detail)
	}
	return errors.New("ExifTool failed")
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
