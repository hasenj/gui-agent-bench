package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Flags represents interactive regex compilation flags.
type Flags struct {
	CaseInsensitive bool // (?i)
	Multiline       bool // (?m)
	DotAll          bool // (?s)
}

// Prefix returns the inline RE2 flag prefix, e.g. "(?im)", or "" if none set.
func (f Flags) Prefix() string {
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
	if b.Len() == 0 {
		return ""
	}
	return "(?" + b.String() + ")"
}

// Short returns a compact human display like "ims" or "—".
func (f Flags) Short() string {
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
	if b.Len() == 0 {
		return "—"
	}
	return b.String()
}

// Preset is a built-in example with pattern, flags, replacement, and sample text.
type Preset struct {
	Name        string
	Description string
	Pattern     string
	Flags       Flags
	Replacement string
	SampleText  string
}

// Presets lists the built-in presets; Presets[0] is loaded on launch.
var Presets = []Preset{
	{
		Name:        "HTTP Access Logs",
		Description: "Combined access log lines with named capture groups",
		Pattern:     `^(?P<ip>\d{1,3}(?:\.\d{1,3}){3})\s+-\s+\S+\s+\[(?P<time>[^\]]+)\]\s+"(?P<method>GET|POST|PUT|DELETE|PATCH)\s+(?P<path>\S+)\s+HTTP/[\d.]+"\s+(?P<status>\d{3})\s+(?P<bytes>\d+)`,
		Flags:       Flags{Multiline: true},
		Replacement: `[${status}] ${method} ${path} (${bytes} B) <- ${ip}`,
		SampleText: strings.Join([]string{
			`192.168.1.42 - alice [26/Dec/2026:08:14:02 +0000] "GET /api/v2/users?limit=25 HTTP/2.0" 200 4821`,
			`10.0.4.18 - - [26/Dec/2026:08:14:05 +0000] "POST /api/v2/sessions HTTP/2.0" 201 612`,
			`203.0.113.77 - bob [26/Dec/2026:08:14:11 +0000] "GET /assets/app.bundle.js HTTP/1.1" 304 0`,
			`# healthcheck skipped by proxy`,
			`198.51.100.9 - - [26/Dec/2026:08:14:19 +0000] "DELETE /api/v2/tokens/tk_98a1 HTTP/2.0" 204 0`,
			`172.16.0.105 - carol [26/Dec/2026:08:14:24 +0000] "GET /api/v2/invoices/9042 HTTP/2.0" 404 189`,
			`10.0.4.18 - - [26/Dec/2026:08:14:31 +0000] "PATCH /api/v2/projects/14 HTTP/2.0" 502 342`,
		}, "\n"),
	},
	{
		Name:        "ISO Dates & Times",
		Description: "ISO-8601 timestamps with date, time, and timezone groups",
		Pattern:     `(?P<year>\d{4})-(?P<month>0[1-9]|1[0-2])-(?P<day>0[1-9]|[12]\d|3[01])[T ](?P<hour>[01]\d|2[0-3]):(?P<min>[0-5]\d):(?P<sec>[0-5]\d)(?P<tz>Z|[+-]\d{2}:\d{2})?`,
		Flags:       Flags{Multiline: true},
		Replacement: `${year}/${month}/${day} ${hour}:${min}:${sec}`,
		SampleText: strings.Join([]string{
			`deploy.started   2026-12-26T00:05:12Z       release=v2.14.0`,
			`db.migrated      2026-12-26T00:05:49+00:00  duration=37s`,
			`cache.warmed     2026-12-26 00:06:15-05:00  keys=18420`,
			`alert.resolved   2026-12-26T01:12:04+02:00  severity=low`,
			`invalid.sample   2026-13-45T25:99:00Z       ignored`,
		}, "\n"),
	},
	{
		Name:        "Email Addresses",
		Description: "Extract local part, domain, and top-level domain",
		Pattern:     `(?P<local>[a-zA-Z0-9._%+-]+)@(?P<domain>[a-zA-Z0-9.-]+)\.(?P<tld>[a-zA-Z]{2,})`,
		Flags:       Flags{CaseInsensitive: true, Multiline: true},
		Replacement: `${local} [at] ${domain}.${tld}`,
		SampleText: strings.Join([]string{
			`From: Elena Vance <elena.vance@acme-cloud.io>`,
			`To: Platform Team <ops+alerts@prod.example.org>, dev@sub.domain.co.uk`,
			`Cc: support_team@regexlab.dev`,
			`Note: invalid@@broken or missing-tld@localhost should not match.`,
		}, "\n"),
	},
	{
		Name:        "URLs",
		Description: "Parse scheme, host, path, and query string",
		Pattern:     `(?P<scheme>https?)://(?P<host>[a-zA-Z0-9.-]+(?::\d+)?)(?P<path>/[^\s?#]*)?(?:\?(?P<query>[^\s#]*))?`,
		Flags:       Flags{CaseInsensitive: true, Multiline: true},
		Replacement: `${host}${path}`,
		SampleText: strings.Join([]string{
			`Docs:    https://mygo.run/docs/ui.md`,
			`API:     https://api.service.internal:8443/v1/search?q=regex&limit=20`,
			`Webhook: http://localhost:3000/hooks/github?delivery=9f1a2c`,
			`Status:  https://status.cloud-ops.net/incidents/2026-12`,
		}, "\n"),
	},
	{
		Name:        "Key=Value Pairs",
		Description: "Structured logfmt key=value fields with quoted or bare values",
		Pattern:     `(?P<key>[a-zA-Z_][a-zA-Z0-9_.-]*)=(?:"(?P<quoted>[^"]*)"|(?P<value>[^\s,]+))`,
		Flags:       Flags{Multiline: true},
		Replacement: `"${key}": "${quoted}${value}"`,
		SampleText: strings.Join([]string{
			`level=info service="auth-api" method=POST status=200 latency_ms=14.2`,
			`level=warn service="billing-worker" retry=3 reason="upstream timeout"`,
			`level=error service="edge-proxy" code=502 host=eu-west-2a`,
		}, "\n"),
	},
	{
		Name:        "Semantic Versions",
		Description: "Major, minor, patch, and optional pre-release tags",
		Pattern:     `v?(?P<major>0|[1-9]\d*)\.(?P<minor>0|[1-9]\d*)\.(?P<patch>0|[1-9]\d*)(?:-(?P<prerelease>[0-9A-Za-z.-]+))?`,
		Flags:       Flags{Multiline: true},
		Replacement: `major=${major} minor=${minor} patch=${patch}`,
		SampleText: strings.Join([]string{
			`github.com/egoist/mygo v1.0.0-beta.16`,
			`runtime/core 2.18.4 (stable)`,
			`cli/packager v0.9.12-rc.2`,
			`gateway 10.0.1-alpha.1`,
		}, "\n"),
	},
}

// PresetNames returns the list of preset titles in display order.
func PresetNames() []string {
	out := make([]string, len(Presets))
	for i, p := range Presets {
		out[i] = p.Name
	}
	return out
}

// FindPreset looks up a preset by name.
func FindPreset(name string) (Preset, bool) {
	for _, p := range Presets {
		if p.Name == name {
			return p, true
		}
	}
	return Preset{}, false
}

// GroupMatch represents one capture group within a match.
type GroupMatch struct {
	Index   int    // 1-based capture group index
	Name    string // optional named group from (?P<name>...)
	Start   int    // byte offset in sample text (-1 if unmatched)
	End     int    // byte offset in sample text (-1 if unmatched)
	Text    string
	Matched bool
}

// Match represents one regex match and all its capture groups.
type Match struct {
	Index  int // 0-based match index
	Start  int // byte start offset
	End    int // byte end offset
	Text   string
	Groups []GroupMatch
}

// EvalResult holds the outcome of compiling and evaluating a pattern.
type EvalResult struct {
	Valid            bool
	Empty            bool
	Err              string
	EffectivePattern string
	GroupNames       []string
	GroupCount       int
	Matches          []Match
	Replaced         string
	Duration         time.Duration
}

// Evaluate compiles pattern with flags, finds all matches in text, and computes replacement output.
func Evaluate(pattern string, flags Flags, text string, replacement string) EvalResult {
	start := time.Now()
	if pattern == "" {
		return EvalResult{
			Valid:    true,
			Empty:    true,
			Replaced: text,
			Duration: time.Since(start),
		}
	}

	effective := flags.Prefix() + pattern
	re, err := regexp.Compile(effective)
	if err != nil {
		return EvalResult{
			Valid:            false,
			Err:              err.Error(),
			EffectivePattern: effective,
			Replaced:         text,
			Duration:         time.Since(start),
		}
	}

	locs := re.FindAllStringSubmatchIndex(text, -1)
	names := re.SubexpNames()
	numGroups := re.NumSubexp()

	matches := make([]Match, 0, len(locs))
	for i, loc := range locs {
		mStart, mEnd := loc[0], loc[1]
		m := Match{
			Index:  i,
			Start:  mStart,
			End:    mEnd,
			Text:   text[mStart:mEnd],
			Groups: make([]GroupMatch, 0, numGroups),
		}
		for g := 1; g <= numGroups; g++ {
			gStart, gEnd := loc[2*g], loc[2*g+1]
			gm := GroupMatch{
				Index: g,
				Name:  names[g],
				Start: gStart,
				End:   gEnd,
			}
			if gStart >= 0 && gEnd >= gStart && gEnd <= len(text) {
				gm.Matched = true
				gm.Text = text[gStart:gEnd]
			}
			m.Groups = append(m.Groups, gm)
		}
		matches = append(matches, m)
	}

	replaced := re.ReplaceAllString(text, replacement)
	elapsed := time.Since(start)

	groupNames := make([]string, 0, numGroups)
	for g := 1; g <= numGroups; g++ {
		groupNames = append(groupNames, names[g])
	}

	return EvalResult{
		Valid:            true,
		EffectivePattern: effective,
		GroupNames:       groupNames,
		GroupCount:       numGroups,
		Matches:          matches,
		Replaced:         replaced,
		Duration:         elapsed,
	}
}

// HighlightSegment is a contiguous slice of text with uniform highlight styling.
type HighlightSegment struct {
	Text     string
	MatchIdx int  // -1 for plain unmatched text
	GroupIdx int  // 0 for full match background, 1..N for capture group
	Selected bool // true when MatchIdx == selectedMatch
}

// BuildHighlightSegments partitions text into styled segments for full matches and capture groups.
// Segments are split on newline boundaries so inline highlight backgrounds never bleed across lines.
func BuildHighlightSegments(text string, matches []Match, selectedIdx int) []HighlightSegment {
	if len(text) == 0 {
		return nil
	}
	if len(matches) == 0 {
		return []HighlightSegment{{Text: text, MatchIdx: -1}}
	}

	n := len(text)
	matchAt := make([]int, n)
	groupAt := make([]int, n)
	for i := range matchAt {
		matchAt[i] = -1
	}

	for _, m := range matches {
		if m.Start < 0 || m.End <= m.Start || m.End > n {
			continue
		}
		for b := m.Start; b < m.End; b++ {
			matchAt[b] = m.Index
			groupAt[b] = 0
		}
		// Apply capture groups in order; inner/later groups refine outer groups
		// when their span is narrower or equal.
		groupSpan := make([]int, m.End-m.Start)
		for idx := range groupSpan {
			groupSpan[idx] = m.End - m.Start + 1
		}
		for _, g := range m.Groups {
			if !g.Matched || g.Start < m.Start || g.End <= g.Start || g.End > m.End {
				continue
			}
			spanLen := g.End - g.Start
			for b := g.Start; b < g.End; b++ {
				rel := b - m.Start
				if spanLen <= groupSpan[rel] {
					groupSpan[rel] = spanLen
					groupAt[b] = g.Index
				}
			}
		}
	}

	var out []HighlightSegment
	push := func(s string, mIdx, gIdx int) {
		if s == "" {
			return
		}
		sel := mIdx >= 0 && mIdx == selectedIdx
		out = append(out, HighlightSegment{
			Text:     s,
			MatchIdx: mIdx,
			GroupIdx: gIdx,
			Selected: sel,
		})
	}

	start := 0
	for i := 0; i < n; i++ {
		if text[i] == '\n' {
			if i > start {
				push(text[start:i], matchAt[start], groupAt[start])
			}
			// Keep newline unstyled so line-break backgrounds stay crisp.
			push("\n", -1, 0)
			start = i + 1
			continue
		}
		if i > start && (matchAt[i] != matchAt[start] || groupAt[i] != groupAt[start]) {
			push(text[start:i], matchAt[start], groupAt[start])
			start = i
		}
	}
	if start < n {
		push(text[start:n], matchAt[start], groupAt[start])
	}
	return out
}

// FormatDuration formats regex execution time in µs or ms.
func FormatDuration(d time.Duration) string {
	us := d.Microseconds()
	if us < 1 {
		ns := d.Nanoseconds()
		if ns <= 0 {
			return "<1 µs"
		}
		return fmt.Sprintf("%.1f µs", float64(ns)/1000.0)
	}
	if us < 1000 {
		return fmt.Sprintf("%d µs", us)
	}
	return fmt.Sprintf("%.2f ms", float64(us)/1000.0)
}
