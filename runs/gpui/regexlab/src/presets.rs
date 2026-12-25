use crate::engine::RegexFlags;

#[derive(Debug, Clone, Copy)]
pub struct Preset {
    pub id: &'static str,
    pub name: &'static str,
    pub pattern: &'static str,
    pub flags: RegexFlags,
    pub replacement: &'static str,
    pub sample_text: &'static str,
}

pub const PRESETS: &[Preset] = &[
    Preset {
        id: "http_logs",
        name: "HTTP Access Logs",
        pattern: r#"(?P<ip>\d{1,3}(?:\.\d{1,3}){3}) - (?P<user>\S+) \[(?P<time>[^\]]+)\] "(?P<method>GET|POST|PUT|DELETE|PATCH) (?P<path>\S+) HTTP/[\d.]+" (?P<status>\d{3}) (?P<bytes>\d+)"#,
        flags: RegexFlags {
            case_insensitive: false,
            multi_line: true,
            dot_matches_new_line: false,
        },
        replacement: "[$time] $method $path -> HTTP $status ($bytes B) from $ip (user=$user)",
        sample_text: concat!(
            "# edge-gateway-01 nginx access log (ap-northeast-1)\n",
            "192.168.1.42 - alice [26/Dec/2026:01:40:12 +0900] \"GET /api/v2/users?limit=25 HTTP/2.0\" 200 4821\n",
            "10.0.4.18 - bob [26/Dec/2026:01:40:15 +0900] \"POST /api/v2/sessions HTTP/2.0\" 201 612\n",
            "172.16.8.9 - - [26/Dec/2026:01:40:19 +0900] \"GET /assets/app.bundle.js HTTP/1.1\" 304 0\n",
            "203.0.113.77 - svc-ci [26/Dec/2026:01:40:24 +0900] \"PUT /api/v2/releases/491 HTTP/2.0\" 200 1284\n",
            "198.51.100.14 - - [26/Dec/2026:01:40:27 +0900] \"DELETE /api/v2/tokens/expired HTTP/2.0\" 401 198\n",
            "10.0.4.22 - carol [26/Dec/2026:01:40:31 +0900] \"GET /api/v2/invoices/INV-9021 HTTP/2.0\" 404 245\n",
            "192.168.1.99 - ops-bot [26/Dec/2026:01:40:38 +0900] \"PATCH /api/v2/clusters/prod HTTP/2.0\" 502 514"
        ),
    },
    Preset {
        id: "iso_dates",
        name: "ISO Dates & Times",
        pattern: r"(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})(?:T(?P<hour>\d{2}):(?P<min>\d{2}):(?P<sec>\d{2})(?P<tz>Z|[+-]\d{2}:\d{2})?)?",
        flags: RegexFlags {
            case_insensitive: false,
            multi_line: true,
            dot_matches_new_line: false,
        },
        replacement: "$year/$month/$day $hour:$min:$sec ($tz)",
        sample_text: concat!(
            "2026-12-26T00:15:04Z       deploy.started   service=api-gateway sha=9f3a11c\n",
            "2026-12-26T09:16:22+09:00  canary.healthy   p99_ms=18.4 errors=0\n",
            "2026-12-25T19:45:10-05:00  backup.verified  snapshot=pg-prod-2026-12-25\n",
            "2026-12-26T01:02:59Z       cert.renewed     domain=api.example.dev\n",
            "Next maintenance window scheduled for 2027-01-10 (02:00 UTC)."
        ),
    },
    Preset {
        id: "emails",
        name: "Email Addresses",
        pattern: r"(?P<local>[a-zA-Z0-9._%+-]+)@(?P<domain>[a-zA-Z0-9.-]+)\.(?P<tld>[a-zA-Z]{2,})",
        flags: RegexFlags {
            case_insensitive: true,
            multi_line: true,
            dot_matches_new_line: false,
        },
        replacement: "$local [at] $domain.$tld",
        sample_text: concat!(
            "From: Alice Tanaka <alice.tanaka@acme-cloud.io>\n",
            "To: SRE On-Call <sre+alerts@infra.acme-cloud.io>, bob_dev@example.org\n",
            "Cc: security-team@corp.example.co.jp\n",
            "Reply-To: no-reply@status.acme-cloud.io\n",
            "Note: invalid addresses like @missing-local or user@localhost are ignored."
        ),
    },
    Preset {
        id: "urls",
        name: "URLs",
        pattern: r"(?P<scheme>https?)://(?P<host>[a-zA-Z0-9.-]+)(?::(?P<port>\d+))?(?P<path>/[^\s?#]*)?(?:\?(?P<query>[^\s#]*))?",
        flags: RegexFlags {
            case_insensitive: true,
            multi_line: true,
            dot_matches_new_line: false,
        },
        replacement: "[$scheme] host=$host port=$port path=$path",
        sample_text: concat!(
            "Production API:  https://api.regexlab.dev/v2/evaluate?timeout=500&format=json\n",
            "Local Gateway:   http://localhost:8080/healthz\n",
            "Staging Webhook: https://hooks.staging.example.com:8443/events/ingest?env=stage\n",
            "Docs Portal:     https://docs.rs/regex/latest/regex/struct.Regex.html\n",
            "Fallback Mirror: http://10.20.30.40:9000/artifacts/release.tar.gz"
        ),
    },
    Preset {
        id: "kv_pairs",
        name: "Key=Value Pairs",
        pattern: r#"(?P<key>[a-zA-Z_][a-zA-Z0-9_.-]*)\s*=\s*(?:"(?P<quoted>[^"]*)"|(?P<bare>[^\s,;]+))"#,
        flags: RegexFlags {
            case_insensitive: false,
            multi_line: true,
            dot_matches_new_line: false,
        },
        replacement: "\"$key\": \"$quoted$bare\"",
        sample_text: concat!(
            "level=info service=\"edge-gateway\" region=ap-northeast-1 latency_ms=14.2 status=200\n",
            "level=warn service=\"billing-worker\" retries=3 msg=\"upstream timeout\" trace_id=tr_88f12c\n",
            "level=error service=\"auth-core\" user_id=u_4910 reason=\"token expired\" elapsed_us=912"
        ),
    },
];
