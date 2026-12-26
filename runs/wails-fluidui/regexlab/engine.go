package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Flags controls regex compilation modifiers.
type Flags struct {
	CaseInsensitive   bool
	Multiline         bool
	DotMatchesNewline bool
}

// Prefix returns the Go RE2 inline flag prefix for the enabled flags.
func (f Flags) Prefix() string {
	var b strings.Builder
	if f.CaseInsensitive {
		b.WriteByte('i')
	}
	if f.Multiline {
		b.WriteByte('m')
	}
	if f.DotMatchesNewline {
		b.WriteByte('s')
	}
	if b.Len() == 0 {
		return ""
	}
	return "(?" + b.String() + ")"
}

// Label returns a human-readable summary of active flags.
func (f Flags) Label() string {
	var b strings.Builder
	if f.CaseInsensitive {
		b.WriteByte('i')
	}
	if f.Multiline {
		b.WriteByte('m')
	}
	if f.DotMatchesNewline {
		b.WriteByte('s')
	}
	if b.Len() == 0 {
		return "none"
	}
	return b.String()
}

// GroupMatch represents a single capture group within a match.
type GroupMatch struct {
	Index   int    // 1-based capture group index
	Name    string // Optional named capture group
	Start   int    // UTF-8 byte start offset (-1 if unmatched)
	End     int    // UTF-8 byte end offset (-1 if unmatched)
	Text    string
	Matched bool
}

// DisplayLabel returns "$1" or "$1 (name)" for named groups.
func (g GroupMatch) DisplayLabel() string {
	if g.Name != "" {
		return fmt.Sprintf("$%d (%s)", g.Index, g.Name)
	}
	return fmt.Sprintf("$%d", g.Index)
}

// Match represents one regex match and all of its capture groups.
type Match struct {
	Index     int // 1-based match index
	Start     int // UTF-8 byte start offset
	End       int // UTF-8 byte end offset
	RuneStart int // Rune start offset
	RuneEnd   int // Rune end offset
	Text      string
	Groups    []GroupMatch
}

// EvalResult holds the outcome of compiling and running a regex against sample text.
type EvalResult struct {
	Valid      bool
	Error      string
	Matches    []Match
	GroupCount int
	GroupNames []string // 0-indexed corresponding to $1..$N
	Replaced   string
	Duration   time.Duration
}

// Preset is a built-in pattern + sample text + replacement template example.
type Preset struct {
	ID              string
	Name            string
	Pattern         string
	Flags           Flags
	Sample          string
	ReplaceTemplate string
}

// Presets provides 5 realistic developer presets, starting with HTTP Access Logs.
var Presets = []Preset{
	{
		ID:      "http-logs",
		Name:    "HTTP Access Logs",
		Pattern: `(?P<ip>\d{1,3}(?:\.\d{1,3}){3}) - (?P<user>\S+) \[(?P<time>[^\]]+)\] "(?P<method>GET|POST|PUT|DELETE|PATCH) (?P<path>\S+) HTTP/[\d.]+" (?P<status>\d{3}) (?P<bytes>\d+)`,
		Flags:   Flags{Multiline: true},
		Sample: `# Production edge gateway access log (us-east-1)
192.168.1.42 - alice [25/Dec/2026:14:22:01 +0000] "GET /api/v2/orders?limit=25 HTTP/2.0" 200 4821
10.0.4.19 - - [25/Dec/2026:14:22:03 +0000] "POST /api/v2/auth/login HTTP/1.1" 401 184
172.16.8.105 - deploy [25/Dec/2026:14:22:05 +0000] "PUT /api/v2/releases/481 HTTP/2.0" 201 912
203.0.113.77 - - [25/Dec/2026:14:22:08 +0000] "GET /assets/bundle.v8.js HTTP/2.0" 304 0
198.51.100.14 - bob [25/Dec/2026:14:22:11 +0000] "DELETE /api/v2/sessions/99a1 HTTP/2.0" 204 0
10.0.4.88 - - [25/Dec/2026:14:22:14 +0000] "GET /api/v2/reports/export HTTP/1.1" 502 642`,
		ReplaceTemplate: `[$status] $method $path ($bytes B) <- $ip ($user)`,
	},
	{
		ID:      "iso-dates",
		Name:    "ISO Dates & Times",
		Pattern: `(?P<year>\d{4})-(?P<month>0[1-9]|1[0-2])-(?P<day>0[1-9]|[12]\d|3[01])(?:[T ](?P<hour>[01]\d|2[0-3]):(?P<min>[0-5]\d):(?P<sec>[0-5]\d)(?P<tz>Z|[+-]\d{2}:\d{2})?)?`,
		Flags:   Flags{Multiline: true},
		Sample: `Release window: 2026-12-25T09:00:00Z -> 2026-12-25T11:30:00Z
2026-12-24 23:45:12-05:00  backup snapshot completed (db-primary)
2026-12-25T02:15:44+01:00  canary healthcheck passed in eu-central-1
Next maintenance date: 2027-01-15 (scheduled)
Invalid calendar entry ignored: 2026-13-45T99:00:00Z`,
		ReplaceTemplate: `$day/$month/$year $hour:$min$tz`,
	},
	{
		ID:      "emails",
		Name:    "Email Addresses",
		Pattern: `(?P<local>[a-zA-Z0-9._%+-]+)@(?P<domain>[a-zA-Z0-9.-]+)\.(?P<tld>[a-zA-Z]{2,})`,
		Flags:   Flags{CaseInsensitive: true, Multiline: true},
		Sample: `On-call primary: SRE Team <oncall+prod@acme-cloud.io>
Escalation: Elena.Rostova@eng.acme-cloud.co.uk, ops-alerts@status.example.org
Billing contact: invoices_2026@billing.vendor.dev
Malformed entries (should not match): user@, @nodomain.com, plain-text`,
		ReplaceTemplate: `$local [at] $domain.$tld`,
	},
	{
		ID:      "urls",
		Name:    "URLs",
		Pattern: `(?P<scheme>https?)://(?P<host>[a-zA-Z0-9.-]+)(?::(?P<port>\d+))?(?P<path>/[^\s?#]*)?(?:\?(?P<query>[^\s#]*))?`,
		Flags:   Flags{CaseInsensitive: true, Multiline: true},
		Sample: `API gateway:  https://api.service.dev:8443/v3/webhooks?active=true&limit=50
Docs portal:  https://v3.wails.io/experimental/fluidui/
Local debug:  http://localhost:3000/metrics/prometheus
Asset mirror: https://cdn.example.net/releases/v3.2.0/app.tar.gz`,
		ReplaceTemplate: `$scheme://$host$path`,
	},
	{
		ID:      "key-value",
		Name:    "Key=Value Pairs",
		Pattern: `(?P<key>[a-zA-Z_][a-zA-Z0-9_.-]*)=(?:"(?P<quoted>[^"]*)"|(?P<value>[^\s,]+))`,
		Flags:   Flags{Multiline: true},
		Sample: `level=info service=billing region=us-east-1 latency_ms=14.2 msg="invoice settled"
level=warn service=auth user_id=usr_9412 retries=3 msg="rate limit approaching"
level=error service=worker queue=emails.outbound timeout_s=30 msg="smtp connection reset"`,
		ReplaceTemplate: `"$key": "$quoted$value"`,
	},
}

// PresetByID looks up a built-in preset by its ID, falling back to the first preset.
func PresetByID(id string) Preset {
	for _, p := range Presets {
		if p.ID == id {
			return p
		}
	}
	return Presets[0]
}

// Evaluate compiles and executes the regex pattern with flags against sample text
// and computes the live replacement result.
func Evaluate(pattern string, flags Flags, sample string, replaceTemplate string) EvalResult {
	start := time.Now()
	if pattern == "" {
		return EvalResult{
			Valid:    true,
			Replaced: sample,
			Duration: time.Since(start),
		}
	}

	re, err := regexp.Compile(flags.Prefix() + pattern)
	if err != nil {
		return EvalResult{
			Valid:    false,
			Error:    cleanRegexError(err.Error()),
			Replaced: sample,
			Duration: time.Since(start),
		}
	}

	rawMatches := re.FindAllStringSubmatchIndex(sample, -1)
	subexpNames := re.SubexpNames()
	groupCount := re.NumSubexp()
	var groupNames []string
	if groupCount > 0 {
		groupNames = make([]string, groupCount)
		copy(groupNames, subexpNames[1:])
	}

	byteToRune := buildByteToRuneMap(sample)
	matches := make([]Match, 0, len(rawMatches))
	for i, loc := range rawMatches {
		mStart, mEnd := loc[0], loc[1]
		groups := make([]GroupMatch, 0, groupCount)
		for g := 1; g <= groupCount; g++ {
			gStart, gEnd := loc[2*g], loc[2*g+1]
			name := ""
			if g < len(subexpNames) {
				name = subexpNames[g]
			}
			gm := GroupMatch{
				Index:   g,
				Name:    name,
				Start:   gStart,
				End:     gEnd,
				Matched: gStart >= 0 && gEnd >= gStart,
			}
			if gm.Matched {
				gm.Text = sample[gStart:gEnd]
			}
			groups = append(groups, gm)
		}
		matches = append(matches, Match{
			Index:     i + 1,
			Start:     mStart,
			End:       mEnd,
			RuneStart: byteToRune[mStart],
			RuneEnd:   byteToRune[mEnd],
			Text:      sample[mStart:mEnd],
			Groups:    groups,
		})
	}

	replaced := re.ReplaceAllString(sample, replaceTemplate)
	elapsed := time.Since(start)

	return EvalResult{
		Valid:      true,
		Matches:    matches,
		GroupCount: groupCount,
		GroupNames: groupNames,
		Replaced:   replaced,
		Duration:   elapsed,
	}
}

func buildByteToRuneMap(s string) []int {
	m := make([]int, len(s)+1)
	rIdx := 0
	for i := 0; i < len(s); {
		_, size := utf8.DecodeRuneInString(s[i:])
		for j := 0; j < size && i+j < len(s); j++ {
			m[i+j] = rIdx
		}
		i += size
		rIdx++
	}
	m[len(s)] = rIdx
	return m
}

func cleanRegexError(msg string) string {
	return strings.TrimPrefix(msg, "error parsing regexp: ")
}

// FormatDuration formats an evaluation duration cleanly in µs or ms.
func FormatDuration(d time.Duration) string {
	if d < time.Millisecond {
		us := d.Microseconds()
		if us < 1 {
			return "<1 µs"
		}
		return fmt.Sprintf("%d µs", us)
	}
	return fmt.Sprintf("%.2f ms", float64(d.Microseconds())/1000.0)
}
