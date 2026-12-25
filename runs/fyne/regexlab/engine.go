package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Flags holds the interactive regex flag toggles.
type Flags struct {
	IgnoreCase bool
	Multiline  bool
	DotAll     bool
}

// Prefix returns the Go RE2 inline flag prefix, e.g. "(?im)".
func (f Flags) Prefix() string {
	var b strings.Builder
	if f.IgnoreCase {
		b.WriteByte('i')
	}
	if f.Multiline {
		b.WriteByte('m')
	}
	if f.DotAll {
		b.WriteByte('s')
	}
	if b.Len() == 0 {
		return ""
	}
	return "(?" + b.String() + ")"
}

// Label returns a concise human-readable flag string like "im" or "none".
func (f Flags) Label() string {
	var b strings.Builder
	if f.IgnoreCase {
		b.WriteByte('i')
	}
	if f.Multiline {
		b.WriteByte('m')
	}
	if f.DotAll {
		b.WriteByte('s')
	}
	if b.Len() == 0 {
		return "none"
	}
	return b.String()
}

// GroupMatch represents one capture group within a match.
type GroupMatch struct {
	Index   int // 1-based group index
	Name    string
	Start   int // byte start offset (-1 if unmatched)
	End     int // byte end offset (-1 if unmatched)
	Text    string
	Matched bool
}

// MatchResult represents a single full regex match and its capture groups.
type MatchResult struct {
	Index  int // 0-based match index
	Start  int // byte start offset
	End    int // byte end offset
	Text   string
	Groups []GroupMatch
}

// EvalResult holds the full outcome of evaluating a regex against sample text.
type EvalResult struct {
	Valid            bool
	Err              string
	Pattern          string
	EffectivePattern string
	GroupNames       []string // length == GroupCount; empty string for unnamed groups
	GroupCount       int
	Matches          []MatchResult
	Duration         time.Duration
	Replaced         string
}

// Evaluate compiles the regex with the active flags, runs matching on sample,
// and computes the live replacement preview.
func Evaluate(pattern string, flags Flags, sample string, replaceTemplate string) EvalResult {
	start := time.Now()
	res := EvalResult{
		Pattern:  pattern,
		Replaced: sample,
	}

	if pattern == "" {
		res.Valid = true
		res.Duration = time.Since(start)
		return res
	}

	effective := flags.Prefix() + pattern
	res.EffectivePattern = effective

	re, err := regexp.Compile(effective)
	if err != nil {
		res.Valid = false
		res.Err = err.Error()
		res.Duration = time.Since(start)
		return res
	}

	res.Valid = true
	res.GroupCount = re.NumSubexp()
	subexpNames := re.SubexpNames()
	if len(subexpNames) > 1 {
		res.GroupNames = append([]string(nil), subexpNames[1:]...)
	}

	locs := re.FindAllStringSubmatchIndex(sample, -1)
	if len(locs) > 0 {
		res.Matches = make([]MatchResult, 0, len(locs))
		for idx, loc := range locs {
			mStart, mEnd := loc[0], loc[1]
			m := MatchResult{
				Index:  idx,
				Start:  mStart,
				End:    mEnd,
				Text:   sample[mStart:mEnd],
				Groups: make([]GroupMatch, res.GroupCount),
			}
			for g := 1; g <= res.GroupCount; g++ {
				gs, ge := loc[2*g], loc[2*g+1]
				name := ""
				if g-1 < len(res.GroupNames) {
					name = res.GroupNames[g-1]
				}
				gm := GroupMatch{
					Index: g,
					Name:  name,
					Start: gs,
					End:   ge,
				}
				if gs >= 0 && ge >= 0 && gs <= len(sample) && ge <= len(sample) {
					gm.Matched = true
					gm.Text = sample[gs:ge]
				}
				m.Groups[g-1] = gm
			}
			res.Matches = append(res.Matches, m)
		}
	}

	res.Replaced = re.ReplaceAllString(sample, replaceTemplate)
	res.Duration = time.Since(start)
	return res
}

// HighlightKind classifies how a character cell in the live preview is highlighted.
type HighlightKind uint8

const (
	HighlightNone HighlightKind = iota
	HighlightFullMatch
	HighlightGroup
)

// ByteHighlight describes the highest-precedence highlight styling at a byte offset.
type ByteHighlight struct {
	Kind       HighlightKind
	MatchIndex int
	GroupIndex int // 1-based capture group index when Kind == HighlightGroup
	Selected   bool
}

// ComputeByteHighlights computes per-byte highlight classification for sample.
// Capture groups overwrite full-match spans, and later (inner) capture groups
// overwrite outer ones. The selected match marks its bytes with Selected = true.
func ComputeByteHighlights(sampleLen int, matches []MatchResult, selectedIdx int) []ByteHighlight {
	highlights := make([]ByteHighlight, sampleLen)
	if sampleLen == 0 || len(matches) == 0 {
		return highlights
	}

	for mi, m := range matches {
		if m.Start < 0 || m.End <= m.Start || m.Start >= sampleLen {
			continue
		}
		end := m.End
		if end > sampleLen {
			end = sampleLen
		}
		isSel := mi == selectedIdx

		// Base full-match highlight
		for i := m.Start; i < end; i++ {
			highlights[i] = ByteHighlight{
				Kind:       HighlightFullMatch,
				MatchIndex: mi,
				Selected:   isSel,
			}
		}

		// Capture groups in order 1..N (outer groups first, inner nested groups win)
		for _, g := range m.Groups {
			if !g.Matched || g.Start < 0 || g.End <= g.Start || g.Start >= sampleLen {
				continue
			}
			gEnd := g.End
			if gEnd > sampleLen {
				gEnd = sampleLen
			}
			for i := g.Start; i < gEnd; i++ {
				highlights[i] = ByteHighlight{
					Kind:       HighlightGroup,
					MatchIndex: mi,
					GroupIndex: g.Index,
					Selected:   isSel,
				}
			}
		}
	}

	return highlights
}

// LineForByteOffset returns the 0-based line number containing byteOffset.
func LineForByteOffset(sample string, byteOffset int) int {
	if byteOffset <= 0 {
		return 0
	}
	if byteOffset > len(sample) {
		byteOffset = len(sample)
	}
	return strings.Count(sample[:byteOffset], "\n")
}

// FormatDuration formats an evaluation duration in microseconds or milliseconds.
func FormatDuration(d time.Duration) string {
	if d < time.Microsecond {
		return "<1 µs"
	}
	if d < time.Millisecond {
		return fmt.Sprintf("%d µs", d.Microseconds())
	}
	if d < time.Second {
		return fmt.Sprintf("%.2f ms", float64(d.Microseconds())/1000.0)
	}
	return fmt.Sprintf("%.2f s", d.Seconds())
}

// EscapeInline converts control whitespace into visible single-line glyphs for table cells.
func EscapeInline(s string) string {
	r := strings.NewReplacer("\r\n", "↵", "\n", "↵", "\r", "↵", "\t", "→")
	return r.Replace(s)
}
