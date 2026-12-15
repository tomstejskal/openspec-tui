package ui

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func expectSignal(t *testing.T, w *watcher, within time.Duration, what string) {
	t.Helper()
	select {
	case <-w.C:
	case <-time.After(within):
		t.Fatalf("no signal for %s within %v", what, within)
	}
}

func expectQuiet(t *testing.T, w *watcher, for_ time.Duration, what string) {
	t.Helper()
	select {
	case <-w.C:
		t.Fatalf("unexpected extra signal after %s", what)
	case <-time.After(for_):
	}
}

func TestWatcherDebouncesAndFollowsNewDirs(t *testing.T) {
	dir := t.TempDir()
	w, err := newWatcher(dir, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	for i := 0; i < 10; i++ {
		os.WriteFile(filepath.Join(dir, "f.md"), []byte{byte(i)}, 0o644)
		time.Sleep(5 * time.Millisecond)
	}
	expectSignal(t, w, time.Second, "a burst of writes")
	expectQuiet(t, w, 250*time.Millisecond, "a burst of writes")

	sub := filepath.Join(dir, "changes", "new-change")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	expectSignal(t, w, time.Second, "a new directory")
	os.WriteFile(filepath.Join(sub, "proposal.md"), []byte("# P\n"), 0o644)
	expectSignal(t, w, time.Second, "a file in the new directory")
}
