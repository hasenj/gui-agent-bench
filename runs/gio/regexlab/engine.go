package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Flags represents interactive RE2 flag toggles.
type Flags struct {
	CaseInsensitive bool // i
	Multiline       bool // m
	DotAll          bool // s
}

// String returns the compact flag string (e.g. "ims", "m", "").
func (f Flags) String() string {
	var b strings.Builder
	if f.CaseInsensitive {
		b.WriteByte('i')
	}
	if f.Multiline {
		b.WriteByte('m')
	}
	if f.DotAll {
		b.WriteByte('s')
	}
	return b.String()
}

// Prefix returns the Go RE2 inline flag prefix for active flags.
func (f Flags) Prefix() string {
	s := f.String()
	if s == "" {
		return ""
	}
	return "(?" + s + ")"
}

// CaptureGroup represents a single capture group within a match.
type CaptureGroup struct {
	Index     int    // 1-based group index ($1, $2, ...)
	Name      string // named group label, or "" if unnamed
	ByteStart int    // -1 if unmatched optional group
	ByteEnd   int
	RuneStart int
	RuneEnd   int
	Text      string
	Matched   bool
}

// Match represents one full regex match and its capture groups.
type Match struct {
	Index     int // 0-based match index
	ByteStart int
	ByteEnd   int
	RuneStart int
	RuneEnd   int
	Text      string
	Groups    []CaptureGroup
}

// EvalResult holds the outcome of compiling and running a regex against sample text.
type EvalResult struct {
	Pattern          string
	EffectivePattern string
	Flags            Flags
	Err              error
	Matches          []Match
	GroupCount       int      // number of capture groups declared in pattern
	GroupNames       []string // names for groups 1..GroupCount
	TotalCaptures    int      // total matched capture group instances across all matches
	Replaced         string
	Duration         time.Duration
}

// Evaluate compiles the pattern with flags, finds all matches/groups, and computes replacement output.
func Evaluate(pattern string, flags Flags, sample string, replacement string) EvalResult {
	start := time.Now()
	res := EvalResult{
		Pattern: pattern,
		Flags:   flags,
	}

	if pattern == "" {
		res.Replaced = sample
		res.Duration = time.Since(start)
		return res
	}

	effective := flags.Prefix() + pattern
	res.EffectivePattern = effective

	re, err := regexp.Compile(effective)
	if err != nil {
		res.Err = err
		res.Replaced = sample
		res.Duration = time.Since(start)
		return res
	}

	res.GroupCount = re.NumSubexp()
	subNames := re.SubexpNames()
	if len(subNames) > 1 {
		res.GroupNames = append([]string(nil), subNames[1:]...)
	}

	byteToRune := buildByteToRune(sample)
	locs := re.FindAllStringSubmatchIndex(sample, -1)

	matches := make([]Match, 0, len(locs))
	totalCaptures := 0
	for i, loc := range locs {
		bStart, bEnd := loc[0], loc[1]
		m := Match{
			Index:     i,
			ByteStart: bStart,
			ByteEnd:   bEnd,
			RuneStart: byteToRune[bStart],
			RuneEnd:   byteToRune[bEnd],
			Text:      sample[bStart:bEnd],
		}
		if res.GroupCount > 0 {
			groups := make([]CaptureGroup, 0, res.GroupCount)
			for g := 1; g <= res.GroupCount; g++ {
				gs, ge := loc[2*g], loc[2*g+1]
				name := ""
				if g-1 < len(res.GroupNames) {
					name = res.GroupNames[g-1]
				}
				if gs >= 0 && ge >= 0 {
					totalCaptures++
					groups = append(groups, CaptureGroup{
						Index:     g,
						Name:      name,
						ByteStart: gs,
						ByteEnd:   ge,
						RuneStart: byteToRune[gs],
						RuneEnd:   byteToRune[ge],
						Text:      sample[gs:ge],
						Matched:   true,
					})
				} else {
					groups = append(groups, CaptureGroup{
						Index:     g,
						Name:      name,
						ByteStart: -1,
						ByteEnd:   -1,
						RuneStart: -1,
						RuneEnd:   -1,
						Matched:   false,
					})
				}
			}
			m.Groups = groups
		}
		matches = append(matches, m)
	}

	res.Matches = matches
	res.TotalCaptures = totalCaptures
	res.Replaced = re.ReplaceAllString(sample, replacement)
	res.Duration = time.Since(start)
	return res
}

// buildByteToRune maps every UTF-8 byte boundary in s (including len(s)) to its rune offset.
func buildByteToRune(s string) []int {
	m := make([]int, len(s)+1)
	runeIdx := 0
	for i := 0; i < len(s); {
		m[i] = runeIdx
		_, sz := utf8.DecodeRuneInString(s[i:])
		if sz <= 0 {
			sz = 1
		}
		for k := 1; k < sz && i+k < len(s); k++ {
			m[i+k] = runeIdx
		}
		i += sz
		runeIdx++
	}
	m[len(s)] = runeIdx
	return m
}

// FormatDuration formats an execution time in crisp microseconds or milliseconds.
func FormatDuration(d time.Duration) string {
	if d < time.Millisecond {
		us := float64(d.Nanoseconds()) / 1000.0
		if us < 10 {
			return fmt.Sprintf("%.1f µs", us)
		}
		return fmt.Sprintf("%d µs", d.Microseconds())
	}
	ms := float64(d.Nanoseconds()) / 1e6
	if ms < 100 {
		return fmt.Sprintf("%.2f ms", ms)
	}
	return fmt.Sprintf("%.1f ms", ms)
}
