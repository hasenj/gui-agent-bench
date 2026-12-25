package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Flags holds the interactive regex modifier flags.
type Flags struct {
	CaseInsensitive bool // i
	Multiline       bool // m
	DotAll          bool // s
}

// Prefix returns the Go regexp inline flag prefix (e.g. "(?im)") or "".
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

// Letters returns the active flag letters (e.g. "im") or "".
func (f Flags) Letters() string {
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

// Preset defines a built-in pattern, flags, replacement template, and sample text.
type Preset struct {
	ID          string
	Name        string
	Description string
	Pattern     string
	Flags       Flags
	Replacement string
	Sample      string
}

// GroupMatch represents one capture group within a Match.
type GroupMatch struct {
	Index     int // 1-based group index
	Name      string
	Start     int // byte offset (-1 if unmatched)
	End       int // byte offset (-1 if unmatched)
	RuneStart int // rune offset (-1 if unmatched)
	RuneEnd   int // rune offset (-1 if unmatched)
	Text      string
	Matched   bool
}

// Match represents one full regex match and its capture groups.
type Match struct {
	Index     int // 0-based match index
	Start     int // byte offset
	End       int // byte offset
	RuneStart int // rune offset
	RuneEnd   int // rune offset
	Text      string
	Groups    []GroupMatch
}

// EvalResult holds the live evaluation result for the current pattern, flags,
// sample text, and replacement template.
type EvalResult struct {
	Err           string
	GroupNames    []string // length == GroupCount; entry i corresponds to $(i+1)
	GroupCount    int
	Matches       []Match
	Replaced      string
	ReplacedSpans [][2]int // rune [from, to) ranges of substituted fragments in Replaced
	Duration      time.Duration
}

// Presets returns the built-in regex presets. Index 0 is HTTP Access Logs.
func Presets() []Preset {
	return []Preset{
		{
			ID:          "http",
			Name:        "HTTP Access Logs",
			Description: "Parse Nginx/Apache access logs with IP, method, path, status, and bytes",
			Pattern:     `^(?P<ip>\d+(?:\.\d+){3}) - \S+ \[[^\]]+\] "(?P<method>GET|POST|PUT|DELETE|PATCH) (?P<path>\S+) HTTP/[\d.]+" (?P<status>\d{3}) (?P<bytes>\d+)$`,
			Flags:       Flags{Multiline: true},
			Replacement: `[$4] $2 $3 <- $1 ($5 bytes)`,
			Sample: strings.Join([]string{
				`192.168.1.42 - alice [26/Dec/2026:01:14:09 +0000] "GET /api/v2/users?page=1 HTTP/1.1" 200 4812`,
				`10.0.4.18 - bob [26/Dec/2026:01:14:11 +0000] "POST /api/v2/orders HTTP/2.0" 201 948`,
				`172.16.0.91 - - [26/Dec/2026:01:14:15 +0000] "GET /assets/app.bundle.js HTTP/2.0" 304 0`,
				`# upstream healthcheck probe skipped (internal heartbeat)`,
				`203.0.113.7 - carol [26/Dec/2026:01:14:19 +0000] "DELETE /api/v2/sessions/9f2a HTTP/1.1" 204 0`,
				`198.51.100.24 - - [26/Dec/2026:01:14:23 +0000] "GET /admin/config.json HTTP/1.1" 404 162`,
				`10.0.8.105 - deploy [26/Dec/2026:01:14:27 +0000] "PUT /api/v2/flags/darkmode HTTP/2.0" 502 512`,
			}, "\n"),
		},
		{
			ID:          "iso",
			Name:        "ISO Dates & Times",
			Description: "Extract ISO-8601 dates, clock times, and timezone offsets",
			Pattern:     `(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})(?:T(?P<time>\d{2}:\d{2}:\d{2})(?P<tz>Z|[+-]\d{2}:\d{2})?)?`,
			Flags:       Flags{},
			Replacement: `$2/$3/$1 $4 $5`,
			Sample: strings.Join([]string{
				`2026-12-26T01:41:37Z       INFO  build pipeline started (sha=8f3c1b)`,
				`2026-12-26T01:42:05+09:00  INFO  compiled darwin/arm64 binary in 1.2s`,
				`2026-12-26T01:42:18-05:00  WARN  cache miss for artifact snapshot`,
				`Release target date: 2027-01-15 (freeze begins 2027-01-10)`,
				`2026-12-26T01:43:02Z       OK    all 48 verification checks passed`,
			}, "\n"),
		},
		{
			ID:          "email",
			Name:        "Email Addresses",
			Description: "Match mailbox user, domain, and TLD segments",
			Pattern:     `(?P<user>[a-zA-Z0-9._%+-]+)@(?P<domain>[a-zA-Z0-9.-]+)\.(?P<tld>[a-zA-Z]{2,})`,
			Flags:       Flags{CaseInsensitive: true},
			Replacement: `$1 [at] $2.$3`,
			Sample: strings.Join([]string{
				`From: Release Bot <release-bot@acme-cloud.io>`,
				`To: Alice Chen <alice.chen@example.com>, Ops Team <oncall+prod@infra.acme.dev>`,
				`Cc: support@sub.domain.co.uk, invalid-address@localhost`,
				`Reply-To: security.alerts@trust-center.org`,
			}, "\n"),
		},
		{
			ID:          "url",
			Name:        "URLs",
			Description: "Parse HTTP/HTTPS scheme, host, optional port, path, and query string",
			Pattern:     `(?P<scheme>https?)://(?P<host>[a-zA-Z0-9.-]+)(?::(?P<port>\d+))?(?P<path>/[^\s?#]*)?(?:\?(?P<query>[^\s#]*))?`,
			Flags:       Flags{},
			Replacement: `$2$4`,
			Sample: strings.Join([]string{
				`primary_api = https://api.service.dev:8443/v2/events?limit=50&format=json`,
				`docs_portal = https://docs.example.org/guides/getting-started`,
				`local_proxy = http://127.0.0.1:8080/healthz`,
				`webhook_url = https://hooks.notify.io/trigger/9a8b7c?env=staging`,
			}, "\n"),
		},
		{
			ID:          "kv",
			Name:        "Key=Value Pairs",
			Description: "Extract structured logfmt or .env key=value tokens",
			Pattern:     `(?P<key>[a-zA-Z_][a-zA-Z0-9_.-]*)=(?:"(?P<quoted>[^"]*)"|(?P<value>[^\s,]+))`,
			Flags:       Flags{},
			Replacement: `"$1": "$2$3"`,
			Sample: strings.Join([]string{
				`level=info service="edge-gateway" region=ap-northeast-1 latency_ms=14.2`,
				`level=warn service="auth-worker" retries=3 reason="token expired" uid=u_84920`,
				`APP_ENV=production LOG_FORMAT="json" MAX_CONNS=256 TLS_ENABLED=true`,
			}, "\n"),
		},
	}
}

// PresetByID looks up a preset by ID, falling back to the first preset.
func PresetByID(id string) Preset {
	presets := Presets()
	for _, p := range presets {
		if p.ID == id {
			return p
		}
	}
	return presets[0]
}

// buildByteToRune builds a lookup table mapping every byte index in [0..len(s)]
// to its rune index.
func buildByteToRune(s string) []int {
	tbl := make([]int, len(s)+1)
	runeIdx := 0
	for i := 0; i < len(s); {
		_, size := utf8.DecodeRuneInString(s[i:])
		if size <= 0 {
			size = 1
		}
		for k := 0; k < size && i+k < len(s); k++ {
			tbl[i+k] = runeIdx
		}
		i += size
		runeIdx++
	}
	tbl[len(s)] = runeIdx
	return tbl
}

// Evaluate compiles and executes pattern against sample and computes the
// live replacement preview.
func Evaluate(pattern string, flags Flags, sample string, replacement string) EvalResult {
	start := time.Now()
	effective := flags.Prefix() + pattern

	re, err := regexp.Compile(effective)
	if err != nil {
		return EvalResult{
			Err:      err.Error(),
			Replaced: sample,
			Duration: time.Since(start),
		}
	}

	subNames := re.SubexpNames()
	groupCount := re.NumSubexp()
	groupNames := make([]string, groupCount)
	for g := 1; g <= groupCount; g++ {
		if g < len(subNames) {
			groupNames[g-1] = subNames[g]
		}
	}

	locs := re.FindAllStringSubmatchIndex(sample, -1)
	b2r := buildByteToRune(sample)

	matches := make([]Match, 0, len(locs))
	var out strings.Builder
	out.Grow(len(sample))
	var replacedSpans [][2]int
	outRuneLen := 0
	lastByte := 0

	for idx, loc := range locs {
		mStart, mEnd := loc[0], loc[1]
		groups := make([]GroupMatch, groupCount)
		for g := 1; g <= groupCount; g++ {
			gStart, gEnd := loc[2*g], loc[2*g+1]
			gm := GroupMatch{
				Index:     g,
				Name:      groupNames[g-1],
				Start:     gStart,
				End:       gEnd,
				RuneStart: -1,
				RuneEnd:   -1,
			}
			if gStart >= 0 && gEnd >= gStart && gEnd <= len(sample) {
				gm.Matched = true
				gm.RuneStart = b2r[gStart]
				gm.RuneEnd = b2r[gEnd]
				gm.Text = sample[gStart:gEnd]
			}
			groups[g-1] = gm
		}

		matches = append(matches, Match{
			Index:     idx,
			Start:     mStart,
			End:       mEnd,
			RuneStart: b2r[mStart],
			RuneEnd:   b2r[mEnd],
			Text:      sample[mStart:mEnd],
			Groups:    groups,
		})

		// Append unmatched gap before this match.
		if mStart > lastByte {
			gap := sample[lastByte:mStart]
			out.WriteString(gap)
			outRuneLen += utf8.RuneCountInString(gap)
		}

		// Expand replacement template for this match.
		expanded := string(re.ExpandString(nil, replacement, sample, loc))
		expRunes := utf8.RuneCountInString(expanded)
		if expRunes > 0 {
			replacedSpans = append(replacedSpans, [2]int{outRuneLen, outRuneLen + expRunes})
		}
		out.WriteString(expanded)
		outRuneLen += expRunes
		lastByte = mEnd
	}

	if lastByte < len(sample) {
		out.WriteString(sample[lastByte:])
	}

	return EvalResult{
		GroupNames:    groupNames,
		GroupCount:    groupCount,
		Matches:       matches,
		Replaced:      out.String(),
		ReplacedSpans: replacedSpans,
		Duration:      time.Since(start),
	}
}

// FormatDuration formats an execution duration in crisp µs or ms units.
func FormatDuration(d time.Duration) string {
	us := float64(d.Nanoseconds()) / 1000.0
	if us < 1000.0 {
		if us < 10.0 {
			return fmt.Sprintf("%.1f µs", us)
		}
		return fmt.Sprintf("%.0f µs", us)
	}
	return fmt.Sprintf("%.2f ms", us/1000.0)
}

// GroupLabel returns "$1 name" if the group is named, otherwise "$1".
func GroupLabel(index int, name string) string {
	if name != "" {
		return fmt.Sprintf("$%d %s", index, name)
	}
	return fmt.Sprintf("$%d", index)
}
