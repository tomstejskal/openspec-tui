package openspec

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// ResultKind says what a search result points at.
type ResultKind int

const (
	ResultSpec ResultKind = iota
	ResultActive
	ResultArchived
)

func (k ResultKind) String() string {
	switch k {
	case ResultActive:
		return "change"
	case ResultArchived:
		return "archived"
	}
	return "spec"
}

// SearchResult is one item found by a search.
type SearchResult struct {
	Kind    ResultKind
	Spec    *Spec
	Change  *Change
	Name    string
	File    string // absolute path of the document the result comes from
	Snippet string // one line around the first occurrence
	// MatchAt and MatchLen locate the query in Snippet, in runes; MatchLen is
	// 0 when only the name matched.
	MatchAt, MatchLen int
}

type searchDoc struct {
	path  string
	text  []rune
	lower []rune
}

type searchItem struct {
	kind   ResultKind
	spec   *Spec
	change *Change
	name   string
	names  [][]rune // lowered id and its humanised form
	docs   []searchDoc
}

// SearchIndex holds the documents of a workspace in memory.
type SearchIndex struct {
	items []searchItem
}

var humanizeRe = regexp.MustCompile(`[-_]+`)

// lowerRunes folds case one rune at a time, so offsets in the folded text
// are offsets in the original.
func lowerRunes(s string) []rune {
	r := []rune(s)
	for i, c := range r {
		r[i] = unicode.ToLower(c)
	}
	return r
}

func itemNames(id string) [][]rune {
	return [][]rune{lowerRunes(id), lowerRunes(humanizeRe.ReplaceAllString(id, " "))}
}

func readDoc(path string) searchDoc {
	data, _ := os.ReadFile(path)
	text := []rune(string(data))
	return searchDoc{path: path, text: text, lower: lowerRunes(string(data))}
}

// changeDocs lists a change's root Markdown, YAML and JSON files by name.
func changeDocs(dir string) []searchDoc {
	var docs []searchDoc
	for _, e := range readDirSorted(dir) {
		n := e.Name()
		if !e.Type().IsRegular() || strings.HasPrefix(n, ".") {
			continue
		}
		switch strings.ToLower(filepath.Ext(n)) {
		case ".md", ".yaml", ".yml", ".json":
			docs = append(docs, readDoc(filepath.Join(dir, n)))
		}
	}
	return docs
}

// NewSearchIndex reads the searched documents of ws: each main spec.md and
// each root document of every active and archived change. Delta specs are
// left out; the main spec holds the same text.
func NewSearchIndex(ws *Workspace) *SearchIndex {
	ix := &SearchIndex{}
	specs := append([]*Spec{}, ws.Specs...)
	sort.Slice(specs, func(i, j int) bool { return specs[i].ID < specs[j].ID })
	for _, s := range specs {
		ix.items = append(ix.items, searchItem{kind: ResultSpec, spec: s, name: s.ID, names: itemNames(s.ID), docs: []searchDoc{readDoc(s.Path)}})
	}
	active := append([]*Change{}, ws.Changes...)
	sort.Slice(active, func(i, j int) bool { return active[i].ID < active[j].ID })
	for _, c := range active {
		ix.items = append(ix.items, searchItem{kind: ResultActive, change: c, name: c.ID, names: itemNames(c.ID), docs: changeDocs(c.Dir)})
	}
	archived := append([]*Change{}, ws.Archived...)
	sort.Slice(archived, func(i, j int) bool { return archived[i].DirName() > archived[j].DirName() })
	for _, c := range archived {
		ix.items = append(ix.items, searchItem{kind: ResultArchived, change: c, name: c.ID, names: itemNames(c.ID), docs: changeDocs(c.Dir)})
	}
	return ix
}

func indexRunes(s, sub []rune) int {
	if len(sub) == 0 {
		return -1
	}
outer:
	for i := 0; i+len(sub) <= len(s); i++ {
		for j, c := range sub {
			if s[i+j] != c {
				continue outer
			}
		}
		return i
	}
	return -1
}

// Search returns at most one result per item, in index order: specs by id,
// active changes by id, archived changes newest directory first.
func (ix *SearchIndex) Search(query string) []SearchResult {
	q := lowerRunes(strings.TrimSpace(query))
	if len(q) == 0 {
		return nil
	}
	var out []SearchResult
	for _, it := range ix.items {
		res := SearchResult{Kind: it.kind, Spec: it.spec, Change: it.change, Name: it.name}
		found := false
		for _, d := range it.docs {
			if at := indexRunes(d.lower, q); at >= 0 {
				res.File = d.path
				res.Snippet, res.MatchAt = snippet(d.text, at, len(q))
				res.MatchLen = len(q)
				found = true
				break
			}
		}
		if !found {
			nameHit := false
			for _, n := range it.names {
				if indexRunes(n, q) >= 0 {
					nameHit = true
				}
			}
			if !nameHit {
				continue
			}
			if len(it.docs) > 0 {
				res.File = it.docs[0].path
				res.Snippet = firstLine(it.docs[0].text)
			}
		}
		out = append(out, res)
	}
	return out
}

const snippetBefore, snippetAfter = 30, 70

// snippet returns the text around text[at:at+n] on one line, with
// whitespace runs collapsed, and where the match starts in it.
func snippet(text []rune, at, n int) (string, int) {
	from := max(at-snippetBefore, 0)
	to := min(at+n+snippetAfter, len(text))
	var b []rune
	if from > 0 {
		b = append(b, '…')
	}
	matchAt := 0
	for i := from; i < to; i++ {
		if i == at {
			matchAt = len(b)
		}
		c := text[i]
		if unicode.IsSpace(c) {
			// Collapse a run, but never inside the match, whose length is fixed.
			if i > at && i < at+n || len(b) == 0 || b[len(b)-1] != ' ' || i == at {
				b = append(b, ' ')
			}
			continue
		}
		b = append(b, c)
	}
	if to < len(text) {
		b = append(b, '…')
	}
	return string(b), matchAt
}

func firstLine(text []rune) string {
	for _, l := range strings.Split(string(text), "\n") {
		if l = strings.TrimSpace(strings.TrimLeft(l, "# ")); l != "" {
			r := []rune(l)
			if len(r) > snippetBefore+snippetAfter {
				return string(r[:snippetBefore+snippetAfter]) + "…"
			}
			return l
		}
	}
	return ""
}
