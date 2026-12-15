package ui

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/glamour/v2"
	gansi "charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
)

// maxRenderBytes caps how much of a file is rendered.
const maxRenderBytes = 512 << 10

// docKind says how a document is typeset.
type docKind int

const (
	docPlain docKind = iota
	docSpec          // a main spec or a delta spec: outline, keywords, marks
	docTasks         // a change's tracked task file
)

// docOpts select how a file is rendered.
type docOpts struct {
	kind docKind
	fold foldMode
	base string // main spec a delta is compared with; "" for none
	// untitled drops a leading level-1 title, for a delta shown under its
	// topic header.
	untitled bool
}

type cacheKey struct {
	path      string
	size      int64
	mod       time.Time
	width     int
	dark      bool
	opts      docOpts
	baseSize  int64
	baseMod   time.Time
	baseFound bool
}

type glamKey struct {
	width int
	dark  bool
	spec  bool
}

// renderer turns files into styled terminal text and caches the result by
// file identity, width, style and variant.
type renderer struct {
	glams  map[glamKey]*glamour.TermRenderer
	cache  map[cacheKey]string
	hits   int
	misses int
}

func newRenderer() *renderer {
	return &renderer{glams: map[glamKey]*glamour.TermRenderer{}, cache: map[cacheKey]string{}}
}

func boolPtr(b bool) *bool    { return &b }
func strPtr(s string) *string { return &s }

// docStyle is glamour's standard style with crossed-out text muted and task
// boxes drawn as a green check or an empty circle; for spec-shaped
// documents headings also lose their "##" prefixes, level 2 becomes a quiet
// uppercase label, level 3 the accent colour and level 4 plain bold.
func docStyle(dark, spec bool) gansi.StyleConfig {
	cfg := styles.LightStyleConfig
	p := lightPalette
	if dark {
		cfg, p = styles.DarkStyleConfig, darkPalette
	}
	cfg.Strikethrough = gansi.StylePrimitive{CrossedOut: boolPtr(true), Color: strPtr(p.muted)}
	cfg.Task.Ticked = span(kCheck, "✓") + " "
	cfg.Task.Unticked = "○ "
	if spec {
		for _, h := range []*gansi.StyleBlock{&cfg.H2, &cfg.H3, &cfg.H4, &cfg.H5, &cfg.H6} {
			h.Prefix = ""
		}
		cfg.H2.Upper = boolPtr(true)
		cfg.H2.Bold = boolPtr(false)
		cfg.H2.Color = strPtr(p.muted)
		cfg.H3.Color = strPtr(p.accent)
		cfg.H3.Bold = boolPtr(true)
		cfg.H4.Color = strPtr(p.text)
		cfg.H4.Bold = boolPtr(true)
	}
	return cfg
}

func (r *renderer) glamour(width int, dark, spec bool) (*glamour.TermRenderer, error) {
	k := glamKey{width, dark, spec}
	if g, ok := r.glams[k]; ok {
		return g, nil
	}
	g, err := glamour.NewTermRenderer(glamour.WithStyles(docStyle(dark, spec)), glamour.WithWordWrap(width))
	if err != nil {
		return nil, err
	}
	r.glams[k] = g
	return g, nil
}

// render returns path rendered for a pane width columns wide.
func (r *renderer) render(path string, width int, dark bool, opts docOpts) (string, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if opts.kind != docSpec {
		opts.fold, opts.base, opts.untitled = 0, "", false
	}
	k := cacheKey{path: path, size: fi.Size(), mod: fi.ModTime(), width: width, dark: dark, opts: opts}
	if opts.base != "" {
		if bi, err := os.Stat(opts.base); err == nil {
			k.baseSize, k.baseMod, k.baseFound = bi.Size(), bi.ModTime(), true
		}
	}
	if s, ok := r.cache[k]; ok {
		r.hits++
		return s, nil
	}
	r.misses++
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	note := ""
	if len(data) > maxRenderBytes {
		data = data[:maxRenderBytes]
		note = fmt.Sprintf("\n\n*… cut at %d KiB of %d KiB*\n", maxRenderBytes>>10, fi.Size()>>10)
	}
	if bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 {
		return fmt.Sprintf("\n  binary file, %d bytes\n", fi.Size()), nil
	}
	src := string(data)
	switch {
	case !isMarkdown(path):
		src = codeBlock(path, src)
		opts.kind = docPlain
	case opts.kind == docSpec:
		var cmp *openspec.Comparison
		if k.baseFound {
			if base, err := os.ReadFile(opts.base); err == nil {
				c := openspec.CompareDelta(src, string(base))
				cmp = &c
			}
		}
		src = specMarkdown(src, opts.fold, cmp, opts.untitled)
	case opts.kind == docTasks:
		src = taskMarkdown(src)
	}
	g, err := r.glamour(max(width-1, 10), dark, opts.kind == docSpec)
	if err != nil {
		return "", err
	}
	out, err := g.Render(src + note)
	if err != nil {
		return "", err
	}
	out = joinFolded(strings.TrimRight(out, "\n "))
	p := lightPalette
	if dark {
		p = darkPalette
	}
	out = colorize(out, p)
	r.cache[k] = out
	return out, nil
}

func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return true
	}
	return false
}

// codeBlock wraps a non-Markdown file in a fence long enough not to clash
// with any fence inside it, tagged with a language from its extension.
func codeBlock(path, src string) string {
	lang := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	switch lang {
	case "yml":
		lang = "yaml"
	case "mjs", "cjs":
		lang = "js"
	}
	fence := "```"
	for strings.Contains(src, fence) {
		fence += "`"
	}
	return fence + lang + "\n" + strings.TrimRight(src, "\n") + "\n" + fence + "\n"
}
