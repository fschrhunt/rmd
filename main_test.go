package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeExifTool writes a stand-in ExifTool that records its arguments in log
// and fails when fail is set.
func fakeExifTool(t *testing.T, fail bool) (tool, log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "args")
	exit := "0"
	if fail {
		exit = "1"
	}
	tool = filepath.Join(dir, "exiftool")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + log + "\necho 'cannot write this format' >&2\nexit " + exit + "\n"
	if err := os.WriteFile(tool, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return tool, log
}

func file(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func rmd(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestCleanedPathKeepsTheWholeExtensionAndNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	if got := filepath.Base(cleanedPath(filepath.Join(dir, "clip.tar.gz"))); got != "clip.cleaned.tar.gz" {
		t.Errorf("got %s", got)
	}
	file(t, dir, "photo.cleaned.jpg", "")
	if got := filepath.Base(cleanedPath(filepath.Join(dir, "photo.jpg"))); got != "photo.cleaned-2.jpg" {
		t.Errorf("got %s", got)
	}
	if got := filepath.Base(cleanedPath(filepath.Join(dir, ".env"))); got != ".env.cleaned" {
		t.Errorf("got %s", got)
	}
}

func TestCleaningWritesACopyAndLeavesTheOriginal(t *testing.T) {
	dir := t.TempDir()
	source := file(t, dir, "photo.jpg", "original")
	tool, log := fakeExifTool(t, false)
	if code, out, _ := rmd("--exiftool", tool, source); code != 0 || !strings.Contains(out, "Cleaned: ") {
		t.Fatalf("exit %d, %q", code, out)
	}
	copy := filepath.Join(dir, "photo.cleaned.jpg")
	args, _ := os.ReadFile(log)
	if want := "-all=\n-overwrite_original\n" + copy + "\n"; string(args) != want {
		t.Errorf("ExifTool got %q, want %q", args, want)
	}
	if got, _ := os.ReadFile(source); string(got) != "original" {
		t.Errorf("the original changed: %q", got)
	}
}

func TestAFailedCleanupLeavesNoCopyAndExits1(t *testing.T) {
	dir := t.TempDir()
	source := file(t, dir, "photo.jpg", "original")
	tool, _ := fakeExifTool(t, true)
	code, _, errOut := rmd("--in-place", "--exiftool", tool, source)
	if code != 1 || !strings.Contains(errOut, "cannot write this format") {
		t.Fatalf("exit %d, %q", code, errOut)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("left files behind: %v", entries)
	}
	if got, _ := os.ReadFile(source); string(got) != "original" {
		t.Errorf("the original changed: %q", got)
	}
}

func TestDryRunNeedsNoExifToolAndWritesNothing(t *testing.T) {
	dir := t.TempDir()
	source := file(t, dir, "photo.jpg", "")
	if code, out, _ := rmd("--exiftool", "/nonexistent/exiftool", "--dry-run", source); code != 0 || !strings.HasPrefix(out, "Would clean: ") {
		t.Fatalf("exit %d, %q", code, out)
	}
	if exists(filepath.Join(dir, "photo.cleaned.jpg")) {
		t.Error("a dry run wrote a copy")
	}
}

func TestBadInputExits2(t *testing.T) {
	dir := t.TempDir()
	source := file(t, dir, "photo.jpg", "")
	for name, args := range map[string][]string{
		"directory without -r": {dir},
		"missing file":         {filepath.Join(dir, "nope.jpg")},
		"missing ExifTool":     {"--exiftool", "/nonexistent/exiftool", source},
		"unknown option":       {"--nope", source},
	} {
		if code, _, _ := rmd(args...); code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code)
		}
	}
}

func TestRecursiveCleansEachFileOnce(t *testing.T) {
	dir := t.TempDir()
	source := file(t, dir, "a.jpg", "")
	if err := os.Symlink(source, filepath.Join(dir, "b.jpg")); err != nil {
		t.Fatal(err)
	}
	_, out, _ := rmd("--dry-run", "-r", dir, source)
	if n := strings.Count(out, "Would clean"); n != 1 {
		t.Errorf("cleaned %d times:\n%s", n, out)
	}
}

func TestVersion(t *testing.T) {
	if _, out, _ := rmd("--version"); out != "rmd dev\n" {
		t.Errorf("got %q", out)
	}
}
