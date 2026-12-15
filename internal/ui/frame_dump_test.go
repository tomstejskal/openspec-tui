package ui

import (
	"os"
	"strconv"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// TestDumpFrame writes a plain-text frame for manual inspection:
// DUMP_ROOT=~/proj DUMP_KEYS="j j 5" go test ./internal/ui -run TestDumpFrame
func TestDumpFrame(t *testing.T) {
	root := os.Getenv("DUMP_ROOT")
	if root == "" {
		t.Skip("DUMP_ROOT not set")
	}
	w, _ := strconv.Atoi(os.Getenv("DUMP_W"))
	h, _ := strconv.Atoi(os.Getenv("DUMP_H"))
	if w == 0 {
		w, h = 140, 40
	}
	m, err := New(Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	for _, k := range splitKeys(os.Getenv("DUMP_KEYS")) {
		m.Update(press(k))
	}
	os.Stdout.WriteString(ansi.Strip(m.render()) + "\n")
}

func splitKeys(s string) []string {
	var out []string
	cur := ""
	for _, r := range s + " " {
		if r == ' ' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	return out
}
