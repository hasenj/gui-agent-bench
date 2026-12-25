use regex::RegexBuilder;
use serde::{Deserialize, Serialize};
use std::time::Instant;

pub const MAX_DISPLAY_MATCHES: usize = 5_000;

#[derive(Debug, Clone, Default, Deserialize, Serialize, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct RegexFlags {
    pub i: bool,
    pub m: bool,
    pub s: bool,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct EvaluateRequest {
    pub pattern: String,
    pub flags: RegexFlags,
    pub text: String,
    pub replacement: String,
}

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct GroupSpec {
    pub index: usize,
    pub name: Option<String>,
}

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct CaptureGroupValue {
    pub index: usize,
    pub name: Option<String>,
    pub matched: bool,
    pub text: Option<String>,
    pub start: Option<usize>,
    pub end: Option<usize>,
    pub utf16_start: Option<usize>,
    pub utf16_end: Option<usize>,
}

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct MatchEntry {
    pub index: usize,
    pub start: usize,
    pub end: usize,
    pub utf16_start: usize,
    pub utf16_end: usize,
    pub text: String,
    pub groups: Vec<CaptureGroupValue>,
}

#[derive(Debug, Clone, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct EvaluateResponse {
    pub valid: bool,
    pub error: Option<String>,
    pub empty_pattern: bool,
    pub matches: Vec<MatchEntry>,
    pub total_matches: usize,
    pub truncated: bool,
    pub group_specs: Vec<GroupSpec>,
    pub capture_group_count: usize,
    pub total_captured_groups: usize,
    pub replaced_text: String,
    pub elapsed_us: u64,
}

fn build_offset_maps(text: &str) -> (Vec<usize>, Vec<usize>) {
    let mut byte_to_char = vec![0usize; text.len() + 1];
    let mut byte_to_utf16 = vec![0usize; text.len() + 1];
    let mut char_idx = 0usize;
    let mut utf16_idx = 0usize;

    for (byte_idx, ch) in text.char_indices() {
        byte_to_char[byte_idx] = char_idx;
        byte_to_utf16[byte_idx] = utf16_idx;
        char_idx += 1;
        utf16_idx += ch.len_utf16();
    }
    byte_to_char[text.len()] = char_idx;
    byte_to_utf16[text.len()] = utf16_idx;

    (byte_to_char, byte_to_utf16)
}

pub fn evaluate(req: &EvaluateRequest) -> EvaluateResponse {
    let started = Instant::now();

    if req.pattern.is_empty() {
        return EvaluateResponse {
            valid: true,
            error: None,
            empty_pattern: true,
            matches: Vec::new(),
            total_matches: 0,
            truncated: false,
            group_specs: Vec::new(),
            capture_group_count: 0,
            total_captured_groups: 0,
            replaced_text: req.text.clone(),
            elapsed_us: started.elapsed().as_micros() as u64,
        };
    }

    let compiled = RegexBuilder::new(&req.pattern)
        .case_insensitive(req.flags.i)
        .multi_line(req.flags.m)
        .dot_matches_new_line(req.flags.s)
        .build();

    let re = match compiled {
        Ok(re) => re,
        Err(err) => {
            return EvaluateResponse {
                valid: false,
                error: Some(err.to_string()),
                empty_pattern: false,
                matches: Vec::new(),
                total_matches: 0,
                truncated: false,
                group_specs: Vec::new(),
                capture_group_count: 0,
                total_captured_groups: 0,
                replaced_text: req.text.clone(),
                elapsed_us: started.elapsed().as_micros() as u64,
            };
        }
    };

    let group_specs: Vec<GroupSpec> = re
        .capture_names()
        .enumerate()
        .skip(1)
        .map(|(index, name)| GroupSpec {
            index,
            name: name.map(str::to_owned),
        })
        .collect();
    let capture_group_count = group_specs.len();

    let (byte_to_char, byte_to_utf16) = build_offset_maps(&req.text);

    let mut matches = Vec::new();
    let mut total_matches = 0usize;
    let mut total_captured_groups = 0usize;
    let mut truncated = false;

    for caps in re.captures_iter(&req.text) {
        total_matches += 1;

        let Some(full) = caps.get(0) else {
            continue;
        };

        if matches.len() < MAX_DISPLAY_MATCHES {
            let mut groups = Vec::with_capacity(capture_group_count);
            for spec in &group_specs {
                match caps.get(spec.index) {
                    Some(m) => {
                        total_captured_groups += 1;
                        groups.push(CaptureGroupValue {
                            index: spec.index,
                            name: spec.name.clone(),
                            matched: true,
                            text: Some(m.as_str().to_owned()),
                            start: Some(byte_to_char[m.start()]),
                            end: Some(byte_to_char[m.end()]),
                            utf16_start: Some(byte_to_utf16[m.start()]),
                            utf16_end: Some(byte_to_utf16[m.end()]),
                        });
                    }
                    None => {
                        groups.push(CaptureGroupValue {
                            index: spec.index,
                            name: spec.name.clone(),
                            matched: false,
                            text: None,
                            start: None,
                            end: None,
                            utf16_start: None,
                            utf16_end: None,
                        });
                    }
                }
            }

            matches.push(MatchEntry {
                index: total_matches,
                start: byte_to_char[full.start()],
                end: byte_to_char[full.end()],
                utf16_start: byte_to_utf16[full.start()],
                utf16_end: byte_to_utf16[full.end()],
                text: full.as_str().to_owned(),
                groups,
            });
        } else {
            truncated = true;
            for spec in &group_specs {
                if caps.get(spec.index).is_some() {
                    total_captured_groups += 1;
                }
            }
        }
    }

    let replaced_text = re
        .replace_all(&req.text, req.replacement.as_str())
        .into_owned();

    EvaluateResponse {
        valid: true,
        error: None,
        empty_pattern: false,
        matches,
        total_matches,
        truncated,
        group_specs,
        capture_group_count,
        total_captured_groups,
        replaced_text,
        elapsed_us: started.elapsed().as_micros() as u64,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn req(pattern: &str, flags: RegexFlags, text: &str, replacement: &str) -> EvaluateRequest {
        EvaluateRequest {
            pattern: pattern.to_owned(),
            flags,
            text: text.to_owned(),
            replacement: replacement.to_owned(),
        }
    }

    #[test]
    fn evaluates_http_access_logs_with_named_groups() {
        let pattern = r#"^(?<ip>\d{1,3}(?:\.\d{1,3}){3})\s+-\s+(?<user>\S+)\s+\[(?<time>[^\]]+)\]\s+"(?<method>GET|POST|PUT|DELETE|PATCH)\s+(?<path>\S+)\s+HTTP/[\d.]+"\s+(?<status>\d{3})\s+(?<bytes>\d+)"#;
        let sample = concat!(
            "203.0.113.42 - alice [26/Dec/2026:01:12:04 +0000] \"GET /api/v2/orders?limit=25 HTTP/2.0\" 200 4821\n",
            "198.51.100.17 - - [26/Dec/2026:01:12:09 +0000] \"POST /api/v2/sessions HTTP/1.1\" 201 512\n",
            "# malformed diagnostic line\n",
            "192.0.2.88 - bob [26/Dec/2026:01:12:15 +0000] \"DELETE /api/v2/tokens/99 HTTP/2.0\" 404 128"
        );

        let res = evaluate(&req(
            pattern,
            RegexFlags { i: false, m: true, s: false },
            sample,
            "[$time] $method $path -> $status ($ip)",
        ));

        assert!(res.valid);
        assert!(res.error.is_none());
        assert_eq!(res.total_matches, 3);
        assert_eq!(res.capture_group_count, 7);
        assert_eq!(res.total_captured_groups, 21);
        assert_eq!(res.matches[0].groups[0].name.as_deref(), Some("ip"));
        assert_eq!(res.matches[0].groups[0].text.as_deref(), Some("203.0.113.42"));
        assert_eq!(res.matches[1].groups[3].text.as_deref(), Some("POST"));
        assert_eq!(res.matches[2].groups[5].text.as_deref(), Some("404"));
        assert!(res.replaced_text.contains("[26/Dec/2026:01:12:04 +0000] GET /api/v2/orders?limit=25 -> 200 (203.0.113.42)"));
        assert!(res.replaced_text.contains("# malformed diagnostic line"));
    }

    #[test]
    fn handles_invalid_regex_gracefully() {
        let res = evaluate(&req(
            r"(unclosed[group",
            RegexFlags::default(),
            "hello world",
            "$1",
        ));

        assert!(!res.valid);
        assert!(res.error.is_some());
        assert_eq!(res.total_matches, 0);
        assert_eq!(res.replaced_text, "hello world");
    }

    #[test]
    fn handles_empty_pattern() {
        let res = evaluate(&req("", RegexFlags::default(), "abc", "x"));
        assert!(res.valid);
        assert!(res.empty_pattern);
        assert_eq!(res.total_matches, 0);
        assert_eq!(res.replaced_text, "abc");
    }

    #[test]
    fn respects_i_m_s_flags() {
        // Case-insensitive flag `i`
        let case_sensitive = evaluate(&req("error", RegexFlags::default(), "ERROR error", ""));
        let case_insensitive = evaluate(&req(
            "error",
            RegexFlags { i: true, m: false, s: false },
            "ERROR error",
            "",
        ));
        assert_eq!(case_sensitive.total_matches, 1);
        assert_eq!(case_insensitive.total_matches, 2);

        // Multiline flag `m`
        let single_line = evaluate(&req("^line", RegexFlags::default(), "line1\nline2", ""));
        let multi_line = evaluate(&req(
            "^line",
            RegexFlags { i: false, m: true, s: false },
            "line1\nline2",
            "",
        ));
        assert_eq!(single_line.total_matches, 1);
        assert_eq!(multi_line.total_matches, 2);

        // Dotall flag `s`
        let no_dotall = evaluate(&req("a.+b", RegexFlags::default(), "a\nb", ""));
        let with_dotall = evaluate(&req(
            "a.+b",
            RegexFlags { i: false, m: false, s: true },
            "a\nb",
            "",
        ));
        assert_eq!(no_dotall.total_matches, 0);
        assert_eq!(with_dotall.total_matches, 1);
    }

    #[test]
    fn computes_exact_char_and_utf16_offsets_for_unicode() {
        // "🚀" is 4 UTF-8 bytes, 1 Rust char, 2 UTF-16 code units.
        let text = "🚀 café=42";
        let res = evaluate(&req(
            r"(?<key>café)=(?<val>\d+)",
            RegexFlags::default(),
            text,
            "$key:$val",
        ));

        assert!(res.valid);
        assert_eq!(res.total_matches, 1);
        let m = &res.matches[0];
        // Chars: 0='🚀', 1=' ', 2='c', 3='a', 4='f', 5='é', 6='=', 7='4', 8='2'
        assert_eq!(m.start, 2);
        assert_eq!(m.end, 9);
        // UTF-16: 0..2='🚀', 2=' ', 3='c' .. 10='2'
        assert_eq!(m.utf16_start, 3);
        assert_eq!(m.utf16_end, 10);
        assert_eq!(res.replaced_text, "🚀 café:42");
    }

    #[test]
    fn handles_numbered_replacement_and_optional_groups() {
        let res = evaluate(&req(
            r"(\w+)(?::(\d+))?",
            RegexFlags::default(),
            "web:8080 db",
            "$1[$2]",
        ));
        assert!(res.valid);
        assert_eq!(res.total_matches, 2);
        assert!(res.matches[0].groups[1].matched);
        assert!(!res.matches[1].groups[1].matched);
        assert_eq!(res.replaced_text, "web[8080] db[]");
    }
}
