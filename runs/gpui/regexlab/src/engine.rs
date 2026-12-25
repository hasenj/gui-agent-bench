use regex::RegexBuilder;
use std::ops::Range;
use std::time::Instant;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct RegexFlags {
    pub case_insensitive: bool,
    pub multi_line: bool,
    pub dot_matches_new_line: bool,
}

impl Default for RegexFlags {
    fn default() -> Self {
        Self {
            case_insensitive: false,
            multi_line: true,
            dot_matches_new_line: false,
        }
    }
}

impl RegexFlags {
    pub fn to_flag_string(&self) -> String {
        let mut s = String::with_capacity(3);
        if self.case_insensitive {
            s.push('i');
        }
        if self.multi_line {
            s.push('m');
        }
        if self.dot_matches_new_line {
            s.push('s');
        }
        s
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct CaptureGroup {
    /// 1-based capture group index ($1, $2, ...).
    pub index: usize,
    pub name: Option<String>,
    pub range: Option<(usize, usize)>,
    pub value: Option<String>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MatchItem {
    /// 0-based match index.
    pub index: usize,
    pub start: usize,
    pub end: usize,
    pub text: String,
    pub captures: Vec<CaptureGroup>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct EvalResult {
    pub matches: Vec<MatchItem>,
    pub group_count: usize,
    pub group_names: Vec<Option<String>>,
    pub replaced: String,
    pub elapsed_us: u64,
    pub error: Option<String>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum HighlightKind {
    FullMatch { selected: bool },
    CaptureGroup { group_index: usize, selected: bool },
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct LineHighlight {
    pub range: Range<usize>,
    pub kind: HighlightKind,
}

pub fn evaluate(pattern: &str, flags: RegexFlags, text: &str, replacement: &str) -> EvalResult {
    let started = Instant::now();

    if pattern.is_empty() {
        return EvalResult {
            matches: Vec::new(),
            group_count: 0,
            group_names: Vec::new(),
            replaced: text.to_string(),
            elapsed_us: started.elapsed().as_micros() as u64,
            error: None,
        };
    }

    let built = RegexBuilder::new(pattern)
        .case_insensitive(flags.case_insensitive)
        .multi_line(flags.multi_line)
        .dot_matches_new_line(flags.dot_matches_new_line)
        .build();

    let re = match built {
        Ok(re) => re,
        Err(err) => {
            return EvalResult {
                matches: Vec::new(),
                group_count: 0,
                group_names: Vec::new(),
                replaced: text.to_string(),
                elapsed_us: started.elapsed().as_micros() as u64,
                error: Some(format_regex_error(&err.to_string())),
            };
        }
    };

    let group_names: Vec<Option<String>> = re
        .capture_names()
        .skip(1)
        .map(|name| name.map(ToOwned::to_owned))
        .collect();
    let group_count = group_names.len();

    let mut matches = Vec::new();
    for (idx, caps) in re.captures_iter(text).enumerate() {
        let Some(full) = caps.get(0) else {
            continue;
        };
        let mut captures = Vec::with_capacity(group_count);
        for group_idx in 1..=group_count {
            let name = group_names
                .get(group_idx - 1)
                .and_then(|n| n.as_ref().cloned());
            let (range, value) = match caps.get(group_idx) {
                Some(m) => (Some((m.start(), m.end())), Some(m.as_str().to_string())),
                None => (None, None),
            };
            captures.push(CaptureGroup {
                index: group_idx,
                name,
                range,
                value,
            });
        }
        matches.push(MatchItem {
            index: idx,
            start: full.start(),
            end: full.end(),
            text: full.as_str().to_string(),
            captures,
        });
    }

    let replaced = re.replace_all(text, replacement).into_owned();
    let elapsed_us = started.elapsed().as_micros() as u64;

    EvalResult {
        matches,
        group_count,
        group_names,
        replaced,
        elapsed_us,
        error: None,
    }
}

fn format_regex_error(raw: &str) -> String {
    let lines: Vec<&str> = raw
        .lines()
        .map(str::trim)
        .filter(|line| !line.is_empty())
        .collect();
    if let Some(err_line) = lines.iter().rev().find(|l| l.starts_with("error:")) {
        err_line.trim_start_matches("error:").trim().to_string()
    } else {
        lines.join(" — ")
    }
}

pub fn format_duration(us: u64) -> String {
    if us < 1_000 {
        format!("{us} µs")
    } else if us < 1_000_000 {
        format!("{:.2} ms", us as f64 / 1_000.0)
    } else {
        format!("{:.2} s", us as f64 / 1_000_000.0)
    }
}

/// Computes sorted, strictly non-overlapping line-local byte highlight spans for a single line.
///
/// Inner/more-specific capture groups take visual precedence over outer capture groups
/// and the surrounding full match highlight.
pub fn compute_line_highlights(
    line_start: usize,
    line_len: usize,
    matches: &[MatchItem],
    selected_match: Option<usize>,
) -> Vec<LineHighlight> {
    if line_len == 0 || matches.is_empty() {
        return Vec::new();
    }

    let line_end = line_start + line_len;
    let mut out: Vec<LineHighlight> = Vec::new();

    for m in matches {
        if m.end <= line_start || m.start >= line_end || m.start == m.end {
            continue;
        }
        let selected = selected_match == Some(m.index);
        let seg_start = m.start.max(line_start);
        let seg_end = m.end.min(line_end);

        let mut points = Vec::with_capacity(2 + m.captures.len() * 2);
        points.push(seg_start);
        points.push(seg_end);

        for cap in &m.captures {
            if let Some((cs, ce)) = cap.range {
                if ce > seg_start && cs < seg_end && cs < ce {
                    points.push(cs.max(seg_start));
                    points.push(ce.min(seg_end));
                }
            }
        }

        points.sort_unstable();
        points.dedup();

        for pair in points.windows(2) {
            let a = pair[0];
            let b = pair[1];
            if a >= b {
                continue;
            }
            // Pick the innermost (smallest span; tie-break by highest index) capture group covering [a, b).
            let best_group = m
                .captures
                .iter()
                .filter_map(|cap| {
                    let (cs, ce) = cap.range?;
                    if cs <= a && ce >= b && cs < ce {
                        Some((ce - cs, std::cmp::Reverse(cap.index), cap.index))
                    } else {
                        None
                    }
                })
                .min()
                .map(|(_, _, idx)| idx);

            let kind = match best_group {
                Some(group_index) => HighlightKind::CaptureGroup {
                    group_index,
                    selected,
                },
                None => HighlightKind::FullMatch { selected },
            };

            let local_range = (a - line_start)..(b - line_start);
            if let Some(prev) = out.last_mut() {
                if prev.range.end == local_range.start && prev.kind == kind {
                    prev.range.end = local_range.end;
                    continue;
                }
            }
            out.push(LineHighlight {
                range: local_range,
                kind,
            });
        }
    }

    out
}

/// Splits text into `(byte_start, line_slice)` entries, always producing at least one entry.
pub fn split_lines_with_offsets(text: &str) -> Vec<(usize, &str)> {
    let mut lines = Vec::new();
    let mut start = 0usize;
    for (idx, ch) in text.char_indices() {
        if ch == '\n' {
            lines.push((start, &text[start..idx]));
            start = idx + 1;
        }
    }
    lines.push((start, &text[start..]));
    lines
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::presets::PRESETS;

    #[test]
    fn http_preset_matches_and_replaces() {
        let preset = &PRESETS[0];
        let res = evaluate(
            preset.pattern,
            preset.flags,
            preset.sample_text,
            preset.replacement,
        );
        assert!(res.error.is_none(), "unexpected error: {:?}", res.error);
        assert_eq!(res.matches.len(), 7);
        assert_eq!(res.group_count, 7);
        assert_eq!(res.matches[0].captures[0].name.as_deref(), Some("ip"));
        assert_eq!(
            res.matches[0].captures[0].value.as_deref(),
            Some("192.168.1.42")
        );
        assert!(res.replaced.contains("GET /api/v2/users?limit=25 -> HTTP 200"));
    }

    #[test]
    fn all_presets_compile_and_match() {
        for preset in PRESETS {
            let res = evaluate(
                preset.pattern,
                preset.flags,
                preset.sample_text,
                preset.replacement,
            );
            assert!(
                res.error.is_none(),
                "preset {} failed: {:?}",
                preset.name,
                res.error
            );
            assert!(
                !res.matches.is_empty(),
                "preset {} had zero matches",
                preset.name
            );
            assert!(
                res.group_count >= 2,
                "preset {} should have capture groups",
                preset.name
            );
        }
    }

    #[test]
    fn invalid_regex_returns_error_without_panic() {
        let res = evaluate(r"(?P<unclosed>[a-z+", RegexFlags::default(), "abc", "$1");
        assert!(res.error.is_some());
        assert!(res.matches.is_empty());
        assert_eq!(res.replaced, "abc");
    }

    #[test]
    fn flags_affect_matching() {
        let off = evaluate(
            "error",
            RegexFlags {
                case_insensitive: false,
                multi_line: true,
                dot_matches_new_line: false,
            },
            "ERROR: failed",
            "WARN",
        );
        assert_eq!(off.matches.len(), 0);

        let on = evaluate(
            "error",
            RegexFlags {
                case_insensitive: true,
                multi_line: true,
                dot_matches_new_line: false,
            },
            "ERROR: failed",
            "WARN",
        );
        assert_eq!(on.matches.len(), 1);
        assert_eq!(on.replaced, "WARN: failed");

        let dotall = evaluate(
            "start.*end",
            RegexFlags {
                case_insensitive: false,
                multi_line: false,
                dot_matches_new_line: true,
            },
            "start\nmiddle\nend",
            "OK",
        );
        assert_eq!(dotall.matches.len(), 1);
        assert_eq!(dotall.replaced, "OK");
    }

    #[test]
    fn line_highlights_are_non_overlapping_and_sorted() {
        let res = evaluate(
            r"((\d+)-(\d+))",
            RegexFlags::default(),
            "id=12-34 and id=56-78",
            "$2/$3",
        );
        let spans = compute_line_highlights(0, "id=12-34 and id=56-78".len(), &res.matches, Some(0));
        assert!(!spans.is_empty());
        for pair in spans.windows(2) {
            assert!(pair[0].range.end <= pair[1].range.start);
        }
        // Inner group $2 ("12") should win over outer group $1 ("12-34").
        assert_eq!(
            spans[0],
            LineHighlight {
                range: 3..5,
                kind: HighlightKind::CaptureGroup {
                    group_index: 2,
                    selected: true,
                },
            }
        );
    }

    #[test]
    fn duration_formatting() {
        assert_eq!(format_duration(42), "42 µs");
        assert_eq!(format_duration(1250), "1.25 ms");
    }
}
