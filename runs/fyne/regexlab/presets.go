package main

// Preset defines a ready-to-run regex pattern, flags, realistic sample text, and replacement template.
type Preset struct {
	Name        string
	Pattern     string
	Flags       Flags
	Sample      string
	Replacement string
}

// BuiltinPresets returns the built-in presets loaded in the preset selector.
// Index 0 ("HTTP Access Logs") is loaded automatically on startup.
func BuiltinPresets() []Preset {
	return []Preset{
		{
			Name:    "HTTP Access Logs",
			Pattern: `^(?P<ip>\d{1,3}(?:\.\d{1,3}){3}) \S+ (?P<user>\S+) \[(?P<time>[^\]]+)\] "(?P<method>GET|POST|PUT|DELETE|PATCH) (?P<path>\S+) HTTP/[\d.]+" (?P<status>\d{3}) (?P<bytes>\d+)`,
			Flags:   Flags{Multiline: true},
			Sample: `203.0.113.42 - alice [26/Dec/2026:01:14:02 +0900] "GET /api/v2/orders?limit=25 HTTP/2.0" 200 18432
198.51.100.17 - deploy [26/Dec/2026:01:14:05 +0900] "POST /api/v2/releases HTTP/1.1" 201 942
192.0.2.88 - - [26/Dec/2026:01:14:09 +0900] "GET /healthz HTTP/1.1" 200 16
203.0.113.91 - bob [26/Dec/2026:01:14:12 +0900] "DELETE /api/v2/sessions/9f3c HTTP/2.0" 204 0
198.51.100.204 - - [26/Dec/2026:01:14:18 +0900] "GET /admin/export.csv HTTP/1.1" 403 318
# upstream reconnect notice (non-access log line)
192.0.2.15 - carol [26/Dec/2026:01:14:25 +0900] "PATCH /api/v2/users/4812 HTTP/2.0" 200 1205
203.0.113.42 - alice [26/Dec/2026:01:14:31 +0900] "POST /api/v2/webhooks/stripe HTTP/1.1" 502 589`,
			Replacement: `[$4] $5 -> HTTP $6 ($7 bytes) by $2 @ $1`,
		},
		{
			Name:    "ISO Dates & Times",
			Pattern: `(?P<year>\d{4})-(?P<month>0[1-9]|1[0-2])-(?P<day>0[1-9]|[12]\d|3[01])[T ](?P<hour>[01]\d|2[0-3]):(?P<min>[0-5]\d):(?P<sec>[0-5]\d)(?P<tz>Z|[+-]\d{2}:\d{2})?`,
			Flags:   Flags{Multiline: true},
			Sample: `2026-12-26T00:05:11Z        job=backup-db        status=started
2026-12-26T00:12:48Z        job=backup-db        status=completed
2026-12-26 09:30:00+09:00   job=index-rebuild    status=queued
2026-12-25T23:59:59-05:00   job=daily-rollups    status=completed
invalid-date 2026-13-45T99:00:00Z skipped
2026-11-03T14:22:07+00:00   job=cert-renew       status=ok`,
			Replacement: `$2/$3/$1 $4:$5:$6 ($7)`,
		},
		{
			Name:    "Email Addresses",
			Pattern: `(?P<user>[a-zA-Z0-9._%+-]+)@(?P<domain>[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*)\.(?P<tld>[a-zA-Z]{2,})`,
			Flags:   Flags{IgnoreCase: true, Multiline: true},
			Sample: `From: Alice Chen <alice.chen+ops@acme-cloud.io>
To: On-Call SRE <sre-team@infra.example.org>, Support <help@example.com>
Cc: security_alerts@corp.co.uk
Reply-To: no-reply@mailer.sub.domain.dev
Invalid samples: local@localhost, missing-domain@, @example.com`,
			Replacement: `$1 [at] $2.$3`,
		},
		{
			Name:    "URLs",
			Pattern: `(?P<scheme>https?)://(?P<host>[a-zA-Z0-9.-]+)(?::(?P<port>\d+))?(?P<path>/[^\s?#]*)?(?:\?(?P<query>[^\s#]*))?`,
			Flags:   Flags{IgnoreCase: true, Multiline: true},
			Sample: `API Gateway:  https://api.example.com:8443/v2/search?q=regex&page=1
Docs Portal:  https://docs.fyne.io/started/quick-start
Local Dev:    http://localhost:3000/dashboard/metrics?window=15m
Webhook:      https://hooks.internal.net/events/deploy
Non-HTTP:     ftp://files.example.org/archive.tar.gz`,
			Replacement: `$1://$2$4`,
		},
		{
			Name:    "Key=Value Pairs",
			Pattern: `(?P<key>[a-zA-Z_][\w.-]*)=(?:"(?P<quoted>[^"]*)"|(?P<value>[^\s,]+))`,
			Flags:   Flags{Multiline: true},
			Sample: `level=info ts=1735142042 service="payments-api" method=POST latency_ms=42.8 status=200
level=warn ts=1735142049 service="auth-gateway" user="alice@acme.io" retry_count=3 reason="token expired"
level=error ts=1735142055 service="worker-pool" queue=emails_high err="dial tcp timeout" attempts=5`,
			Replacement: `"$1": "$2$3"`,
		},
		{
			Name:    "Semantic Versions",
			Pattern: `v?(?P<major>0|[1-9]\d*)\.(?P<minor>0|[1-9]\d*)\.(?P<patch>0|[1-9]\d*)(?:-(?P<prerelease>[0-9A-Za-z.-]+))?`,
			Flags:   Flags{Multiline: true},
			Sample: `fyne.io/fyne/v2       v2.8.5        (stable release)
golang.org/x/text     v0.21.0       (dependency)
regexlab-cli          3.0.0-beta.2  (prerelease candidate)
legacy-parser         0.9.14-rc.1   (deprecated)
not-a-semver          1.2 or 01.2.3`,
			Replacement: `v$1.$2.$3`,
		},
	}
}
