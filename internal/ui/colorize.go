package ui

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Coloured spans are marked in Markdown before glamour renders it and
// turned into colours afterwards: a start rune U+E100+kind, the text, and
// the end rune U+E001. Private-use runes pass through glamour unchanged and
// stay next to the text they wrap.
const (
	spanEnd   = '\ue001'
	spanStart = '\ue100'
)

type spanKind int

const (
	kWhen spanKind = iota // WHEN, GIVEN
	kThen
	kAnd
	kMust // MUST, SHALL
	kAdded
	kModified
	kRemoved
	kRenamed
	kCheck  // a done task's check mark
	kMarker // fold markers
	kMarkChanged
	kMarkNew
	kMarkSame
	kMarkRenamed
	kMarkMissing
	kDropped
	kCountDone
	kCountOpen
	numKinds
)

// span wraps s in the sentinels of kind k.
func span(k spanKind, s string) string {
	return string(rune(spanStart+int(k))) + s + string(spanEnd)
}

func isSpanRune(r rune) bool {
	return r == spanEnd || r >= spanStart && r < spanStart+rune(numKinds)
}

// kindColors maps each kind to a palette colour.
func kindColors(p palette) [numKinds]string {
	return [numKinds]string{
		kWhen: p.blue, kThen: p.green, kAnd: p.grey, kMust: p.red,
		kAdded: p.orange, kModified: p.blue, kRemoved: p.purple, kRenamed: p.pink,
		kCheck: p.green, kMarker: p.accent,
		kMarkChanged: p.yellow, kMarkNew: p.green, kMarkSame: p.muted, kMarkRenamed: p.blue,
		kMarkMissing: p.orange, kDropped: p.red,
		kCountDone: p.green, kCountOpen: p.muted,
	}
}

// fgSGR is the escape sequence setting the foreground to a #rrggbb colour.
func fgSGR(hex string) string {
	v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", v>>16&0xff, v>>8&0xff, v&0xff)
}

// colorize replaces span sentinels in rendered text with colours. At a
// span's end it resets and replays the styling that was active before, so
// the surrounding bold and colour carry on.
func colorize(s string, p palette) string {
	if !strings.ContainsFunc(s, isSpanRune) {
		return s
	}
	var sgr [numKinds]string
	for k, hex := range kindColors(p) {
		sgr[k] = fgSGR(hex)
	}
	var b strings.Builder
	b.Grow(len(s) + len(s)/8)
	var active []string // SGR sequences since the last reset
	for i := 0; i < len(s); {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			if j < len(s) {
				seq := s[i : j+1]
				if s[j] == 'm' {
					if params := seq[2 : len(seq)-1]; params == "" || params == "0" {
						active = active[:0]
					} else {
						active = append(active, seq)
					}
				}
				b.WriteString(seq)
				i = j + 1
				continue
			}
		}
		r, size := rune(s[i]), 1
		if s[i] >= 0x80 {
			r, size = utf8.DecodeRuneInString(s[i:])
		}
		switch {
		case r == spanEnd:
			b.WriteString("\x1b[m")
			for _, a := range active {
				b.WriteString(a)
			}
		case r >= spanStart && r < spanStart+rune(numKinds):
			b.WriteString(sgr[r-spanStart])
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}
