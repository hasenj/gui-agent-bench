import type { RegexFlags } from './engine.js';

export interface RegexPreset {
  id: string;
  name: string;
  description: string;
  pattern: string;
  flags: RegexFlags;
  replacement: string;
  sampleText: string;
}

export const PRESETS: RegexPreset[] = [
  {
    id: 'http-access-logs',
    name: 'HTTP Access Logs',
    description: 'Parse client IP, method, path, status, bytes, and latency from access logs',
    pattern:
      '^(?<ip>\\d{1,3}(?:\\.\\d{1,3}){3}) - (?<user>\\S+) \\[(?<time>[^\\]]+)\\] "(?<method>GET|POST|PUT|DELETE|PATCH) (?<path>\\S+) HTTP/[\\d.]+" (?<status>\\d{3}) (?<bytes>\\d+) (?<ms>\\d+)ms$',
    flags: { i: false, m: true, s: false },
    replacement: '[$<status>] $<method> $<path> ($<ms>ms, $<bytes>B) <- $<ip>',
    sampleText: [
      '# Edge Gateway Access Log — prod-us-west-2',
      '203.0.113.42 - alice [26/Dec:01:40:12] "GET /api/v2/projects?limit=25 HTTP/2" 200 18420 14ms',
      '198.51.100.17 - bob [26/Dec:01:40:15] "POST /api/v2/deployments HTTP/2" 201 942 87ms',
      '192.0.2.88 - - [26/Dec:01:40:18] "GET /assets/bundle.min.js HTTP/1.1" 304 0 3ms',
      '203.0.113.91 - carol [26/Dec:01:40:21] "PUT /api/v2/users/419/roles HTTP/2" 200 512 22ms',
      '198.51.100.204 - - [26/Dec:01:40:24] "GET /api/v2/invoices/99102 HTTP/2" 404 168 9ms',
      '203.0.113.15 - dave [26/Dec:01:40:29] "DELETE /api/v2/tokens/tok_8f2a HTTP/2" 204 0 18ms',
      '192.0.2.144 - worker [26/Dec:01:40:33] "POST /webhooks/stripe HTTP/2" 500 314 142ms',
      '198.51.100.55 - elena [26/Dec:01:40:37] "PATCH /api/v2/flags/dark HTTP/2" 200 289 11ms',
    ].join('\n'),
  },
  {
    id: 'iso-dates',
    name: 'ISO Dates & Times',
    description: 'Extract ISO-8601 date, time, and timezone offset components',
    pattern:
      '(?<year>\\d{4})-(?<month>\\d{2})-(?<day>\\d{2})T(?<time>\\d{2}:\\d{2}:\\d{2}(?:\\.\\d+)?)(?<tz>Z|[+-]\\d{2}:\\d{2})',
    flags: { i: false, m: true, s: false },
    replacement: '$<year>/$<month>/$<day> $<time> [$<tz>]',
    sampleText: [
      'deploy.started   at 2026-12-26T00:15:42.128Z by release-bot',
      'migration.ok     at 2026-12-26T09:16:04+09:00 duration=1.4s',
      'canary.verified  at 2026-12-25T16:18:55.004-08:00 region=us-west',
      'alert.resolved   at 2026-12-26T01:22:19Z incident=#4821',
      'backup.snapshot  at 2026-12-26T02:00:00+00:00 size=4.2GB',
    ].join('\n'),
  },
  {
    id: 'emails',
    name: 'Email Addresses',
    description: 'Match email addresses with local-part, domain, and TLD capture groups',
    pattern:
      '(?<local>[a-zA-Z0-9._%+-]+)@(?<domain>[a-zA-Z0-9-]+(?:\\.[a-zA-Z0-9-]+)*)\\.(?<tld>[a-zA-Z]{2,})',
    flags: { i: true, m: false, s: false },
    replacement: '$<local> [at] $<domain>.$<tld>',
    sampleText: [
      'Primary on-call: maya.chen+alerts@infra.acme.dev',
      'Escalation lead: s.patel@engineering.example.org',
      'Billing contact: finance-team@cloud-vendor.co.uk',
      'Invalid entries: missing-domain@, @no-local.com, plain-text',
      'Security reports: security@regexlab.io (PGP key 0x9F1A)',
    ].join('\n'),
  },
  {
    id: 'urls',
    name: 'URLs',
    description: 'Capture scheme, host, optional port, path, and query string',
    pattern:
      '(?<scheme>https?)://(?<host>[a-zA-Z0-9.-]+)(?::(?<port>\\d+))?(?<path>/[^\\s?#]*)?(?:\\?(?<query>[^\\s#]*))?',
    flags: { i: true, m: true, s: false },
    replacement: '$<host>$<path>',
    sampleText: [
      'Docs:     https://www.electronjs.org/docs/latest/api/browser-window',
      'Local:    http://localhost:5173/api/search?q=regex&limit=20',
      'Webhook:  https://hooks.acme.internal:8443/v1/events/ingest?env=prod',
      'Registry: https://registry.npmjs.org/@electron/packager',
      'Health:   http://10.0.4.12:9090/metrics',
    ].join('\n'),
  },
  {
    id: 'key-value',
    name: 'Key=Value Pairs',
    description: 'Extract structured logfmt keys with quoted or bare values',
    pattern: '(?<key>[a-zA-Z_][\\w.-]*)=(?:"(?<quoted>[^"]*)"|(?<bare>[^\\s,]+))',
    flags: { i: false, m: true, s: false },
    replacement: '"$<key>": "$<quoted>$<bare>"',
    sampleText: [
      'level=info service=auth-api latency_ms=14 user="alice@acme.dev" ok=true',
      'level=warn service=billing retry=3 reason="upstream timeout" region=eu-central-1',
      'level=error service=worker job_id=job_98211 exit_code=137 msg="out of memory"',
    ].join('\n'),
  },
  {
    id: 'semver',
    name: 'Semantic Versions',
    description: 'Capture major, minor, patch, pre-release, and build metadata',
    pattern:
      'v?(?<major>0|[1-9]\\d*)\\.(?<minor>0|[1-9]\\d*)\\.(?<patch>0|[1-9]\\d*)(?:-(?<pre>[0-9A-Za-z.-]+))?(?:\\+(?<build>[0-9A-Za-z.-]+))?',
    flags: { i: false, m: true, s: false },
    replacement: 'v$<major>.$<minor>.$<patch>',
    sampleText: [
      'electron      45.8.2',
      'typescript    7.1.2-rc.1+20261217',
      'node          v26.13.0',
      'regexlab-core 1.0.0-beta.4+arm64',
      'openssl       3.4.1',
    ].join('\n'),
  },
];

export const DEFAULT_PRESET_ID = 'http-access-logs';

export function getPresetById(id: string): RegexPreset {
  return PRESETS.find((p) => p.id === id) ?? PRESETS[0];
}
