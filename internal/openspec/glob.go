package openspec

import (
	"path"
	"strings"
)

func hasGlobMeta(p string) bool { return strings.ContainsAny(p, "*?[{") }

// matchGlob matches a slash-separated relative path against a pattern in which
// "**" stands for zero or more whole segments and other segments follow
// path.Match. Like tinyglobby's default, a wildcard never matches a segment
// that starts with a dot unless the pattern segment does too.
func matchGlob(pattern, name string) bool {
	return matchSegs(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

func matchSegs(pat, segs []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			rest := pat[1:]
			for i := 0; i <= len(segs); i++ {
				if i > 0 && strings.HasPrefix(segs[i-1], ".") {
					return false
				}
				if matchSegs(rest, segs[i:]) {
					return true
				}
			}
			return false
		}
		if len(segs) == 0 {
			return false
		}
		if strings.HasPrefix(segs[0], ".") && !strings.HasPrefix(pat[0], ".") {
			return false
		}
		if ok, err := path.Match(pat[0], segs[0]); err != nil || !ok {
			return false
		}
		pat, segs = pat[1:], segs[1:]
	}
	return len(segs) == 0
}
