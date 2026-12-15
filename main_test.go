package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomstejskal/openspec-tui/internal/ui"
)

func runCLI(t *testing.T, args ...string) (code int, stdout, stderr string, opts *ui.Options) {
	t.Helper()
	var out, errb bytes.Buffer
	code = run(args, &out, &errb, func(o ui.Options) error {
		opts = &o
		return nil
	})
	return code, out.String(), errb.String(), opts
}

func TestCLI(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	fixture, _ := filepath.Abs("testdata/project")

	code, out, _, opts := runCLI(t, "--list", fixture)
	if code != 0 || opts != nil {
		t.Fatalf("--list: code %d, UI started: %v", code, opts != nil)
	}
	for _, s := range []string{"root " + fixture, "Changes (6)", "add-export", "in progress", "3/8",
		"Specs (2)", "identity/user-auth", "Archive (3)", "2026-11-10"} {
		if !strings.Contains(out, s) {
			t.Errorf("--list output lacks %q:\n%s", s, out)
		}
	}

	code, _, _, opts = runCLI(t, filepath.Join(fixture, "openspec", "changes"), "--no-watch")
	if code != 0 || opts == nil || opts.Root != fixture || opts.Watch {
		t.Errorf("path + --no-watch: code %d opts %+v", code, opts)
	}

	if code, out, _, _ := runCLI(t, "--version"); code != 0 || !strings.HasPrefix(out, "openspec-tui ") {
		t.Errorf("--version: %d %q", code, out)
	}
	if code, out, _, _ := runCLI(t, "--help"); code != 0 || !strings.HasPrefix(out, "Usage:") {
		t.Errorf("--help: %d %q", code, out)
	}
	if code, _, errOut, _ := runCLI(t, "--bogus"); code != 2 || !strings.Contains(errOut, "Usage:") {
		t.Errorf("--bogus: %d %q", code, errOut)
	}
	if code, _, _, _ := runCLI(t, "a", "b"); code != 2 {
		t.Errorf("two paths: %d", code)
	}

	empty := t.TempDir()
	code, _, errOut, _ := runCLI(t, empty)
	if code != 1 || !strings.Contains(errOut, "no OpenSpec root found from "+empty) {
		t.Errorf("outside a project: %d %q", code, errOut)
	}

	var errb bytes.Buffer
	if code := run([]string{fixture}, os.Stdout, &errb, func(ui.Options) error { return errors.New("boom") }); code != 1 {
		t.Errorf("UI error: code %d", code)
	}
}
