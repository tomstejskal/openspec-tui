package ui

import (
	"io/fs"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/fsnotify/fsnotify"
)

// watcher watches a directory tree and signals on C, once per burst of
// changes, after debounce has passed without further events.
type watcher struct {
	fw   *fsnotify.Watcher
	C    chan struct{}
	done chan struct{}
}

func newWatcher(dir string, debounce time.Duration) (*watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	w := &watcher{fw: fw, C: make(chan struct{}, 1), done: make(chan struct{})}
	w.addTree(dir)
	go w.loop(debounce)
	return w, nil
}

// addTree watches dir and every directory below it. fsnotify is not
// recursive, so each directory is added on its own; failures are ignored.
func (w *watcher) addTree(dir string) {
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = w.fw.Add(p)
		}
		return nil
	})
}

func (w *watcher) loop(debounce time.Duration) {
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	for {
		select {
		case ev, ok := <-w.fw.Events:
			if !ok {
				return
			}
			if ev.Op == fsnotify.Chmod {
				continue
			}
			if ev.Has(fsnotify.Create) {
				if fi, err := os.Stat(ev.Name); err == nil && fi.IsDir() {
					w.addTree(ev.Name)
				}
			}
			timer.Reset(debounce)
		case <-timer.C:
			select {
			case w.C <- struct{}{}:
			default: // a signal is already pending
			}
		case _, ok := <-w.fw.Errors:
			if !ok {
				return
			}
		case <-w.done:
			return
		}
	}
}

func (w *watcher) Close() {
	select {
	case <-w.done:
	default:
		close(w.done)
		_ = w.fw.Close()
	}
}

type fsChangedMsg struct{}

// waitForChange is a command that returns when the watcher signals.
func waitForChange(c <-chan struct{}) tea.Cmd {
	return func() tea.Msg {
		if _, ok := <-c; !ok {
			return nil
		}
		return fsChangedMsg{}
	}
}
