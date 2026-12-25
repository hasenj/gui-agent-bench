package main

// Preset defines a built-in regex pattern, flags, realistic sample text, and replacement template.
type Preset struct {
	Name        string
	ShortLabel  string
	Pattern     string
	Flags       Flags
	SampleText  string
	Replacement string
}

// BuiltinPresets returns the built-in presets, starting with HTTP Access Logs.
func BuiltinPresets() []Preset {
	return []Preset{
		{
			Name:       "HTTP Access Logs",
			ShortLabel: "HTTP Logs",
			Pattern:    `(?P<ip>\d+\.\d+\.\d+\.\d+)\s+-\s+\S+\s+\[(?P<time>[^\]]+)\]\s+"(?P<method>GET|POST|PUT|DELETE|PATCH)\s+(?P<path>\S+)\s+HTTP/[\d.]+"\s+(?P<status>\d{3})\s+(?P<bytes>\d+)`,
			Flags:      Flags{Multiline: true},
			SampleText: `10.0.4.18 - api-gw [26/Dec/2026:01:41:02 +0900] "GET /api/v2/orders?limit=25 HTTP/1.1" 200 18420
192.168.12.74 - - [26/Dec/2026:01:41:05 +0900] "POST /api/v2/auth/token HTTP/2.0" 201 612
172.16.8.103 - edge [26/Dec/2026:01:41:09 +0900] "GET /assets/bundle.4f9a.js HTTP/2.0" 304 0
10.0.4.91 - worker [26/Dec/2026:01:41:14 +0900] "PUT /api/v2/users/4821 HTTP/1.1" 200 1428
203.0.113.42 - - [26/Dec/2026:01:41:19 +0900] "DELETE /api/v2/sessions/expired HTTP/1.1" 401 184
198.51.100.19 - proxy [26/Dec/2026:01:41:23 +0900] "GET /api/v2/reports/q4.pdf HTTP/2.0" 404 319
10.0.4.18 - api-gw [26/Dec/2026:01:41:31 +0900] "PATCH /api/v2/invoices/9912 HTTP/1.1" 502 512
192.168.12.5 - health [26/Dec/2026:01:41:40 +0900] "GET /healthz HTTP/1.1" 200 64`,
			Replacement: `[$status] $method $path ($bytes B) <- $ip`,
		},
		{
			Name:       "ISO Dates & Times",
			ShortLabel: "ISO Dates",
			Pattern:    `(?P<date>(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2}))[T ](?P<hour>\d{2}):(?P<min>\d{2}):(?P<sec>\d{2})(?P<tz>Z|[+-]\d{2}:\d{2})?`,
			Flags:      Flags{Multiline: true},
			SampleText: `2026-12-26T01:15:08Z        INFO  deploy: started rollout build=v2.14.3
2026-12-26T01:15:42+09:00   INFO  migrate: applied 3 schema migrations
2026-12-26 01:16:19-05:00   WARN  cache: warmup latency 412ms exceeded threshold
2026-12-26T01:17:04Z        INFO  health: 12/12 replicas passing readiness probe
2026-12-26 01:18:55         ERROR worker: job #8492 timed out after 30s
2026-12-26T01:19:11+00:00   INFO  deploy: rollout completed cleanly`,
			Replacement: `$day/$month/$year @ $hour:$min:$sec`,
		},
		{
			Name:       "Email Addresses",
			ShortLabel: "Emails",
			Pattern:    `(?P<user>[a-zA-Z0-9._%+\-]+)@(?P<domain>(?P<host>[a-zA-Z0-9.\-]+)\.(?P<tld>[a-zA-Z]{2,}))`,
			Flags:      Flags{CaseInsensitive: true},
			SampleText: `From: release-bot@ci.acme-dev.io
To: Elena Vance <elena.vance@acme-dev.io>, ops+alerts@eu.acme-dev.co.uk
Cc: support_team@helpdesk.example.org, QA-Lead@staging.acme.dev

Please escalate P1 incidents to oncall.sre@pager.acme-dev.io before 18:00 UTC.
Invalid samples (ignored): user@localhost, @missing-user.com, plain-text`,
			Replacement: `$user [at] $domain`,
		},
		{
			Name:       "URLs",
			ShortLabel: "URLs",
			Pattern:    `(?P<scheme>https?)://(?P<host>[a-zA-Z0-9.\-]+)(?::(?P<port>\d+))?(?P<path>/[^\s?#]*)?(?:\?(?P<query>[^\s#]*))?`,
			Flags:      Flags{CaseInsensitive: true},
			SampleText: `Primary API:   https://api.service.dev:8443/v2/webhooks?env=prod&retry=3
Docs Portal:   https://docs.service.dev/guides/getting-started
Local Proxy:   http://localhost:8080/debug/pprof/profile?seconds=15
Status Feed:   https://status.cloud-edge.io/incidents/2026-12
Asset Mirror:  http://cdn01.static.example.com/releases/v4.2/app.tar.gz`,
			Replacement: `$scheme://$host$path`,
		},
		{
			Name:       "Key=Value Pairs",
			ShortLabel: "Key=Value",
			Pattern:    `(?P<key>[a-zA-Z_][a-zA-Z0-9_.-]*)=(?:"(?P<quoted>[^"]*)"|(?P<value>[^\s,;]+))`,
			Flags:      Flags{Multiline: true},
			SampleText: `level=info service=billing-api region=ap-northeast-1 latency_ms=14.8 msg="charge captured"
level=warn service=auth-edge retries=3 user_agent="Mozilla/5.0 (Macintosh)" status=429
db.host=pg-primary.internal db.port=5432 db.sslmode=verify-full pool_max=64
feature.dark_mode=true release_tag="v3.8.0-rc2" trace_id=9f8a7c6b5e4d`,
			Replacement: `"$key": "$quoted$value"`,
		},
	}
}
