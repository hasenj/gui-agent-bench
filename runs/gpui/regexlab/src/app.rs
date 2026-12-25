use gpui::{
    App, ClipboardItem, Context, Entity, FocusHandle, Focusable, FontWeight, HighlightStyle,
    IntoElement, Render, StyledText, Subscription, UnderlineStyle, Window, div, prelude::*, px,
    relative,
};

use crate::engine::{
    EvalResult, HighlightKind, RegexFlags, compute_line_highlights, evaluate, format_duration,
    split_lines_with_offsets,
};
use crate::presets::{PRESETS, Preset};
use crate::text_input::{TextInput, TextInputEvent};
use crate::theme::{Palette, ThemeMode};

const MONO_FONT: &str = "Menlo";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum InspectorTab {
    Matches,
    Replace,
}

pub struct RegexLab {
    focus_handle: FocusHandle,
    theme_mode: ThemeMode,
    active_preset_id: Option<&'static str>,
    flags: RegexFlags,
    active_tab: InspectorTab,
    selected_match: Option<usize>,
    copied_notice: bool,

    pattern_input: Entity<TextInput>,
    sample_input: Entity<TextInput>,
    replace_input: Entity<TextInput>,

    eval: EvalResult,
    _subscriptions: Vec<Subscription>,
}

impl RegexLab {
    pub fn new(cx: &mut Context<Self>) -> Self {
        let initial = &PRESETS[0];

        let pattern_input = cx.new(|cx| {
            TextInput::new(
                cx,
                initial.pattern,
                "Enter regular expression pattern...",
                false,
                1,
            )
        });
        let sample_input = cx.new(|cx| {
            TextInput::new(
                cx,
                initial.sample_text,
                "Paste or type sample text and log lines...",
                true,
                8,
            )
        });
        let replace_input = cx.new(|cx| {
            TextInput::new(
                cx,
                initial.replacement,
                "Replacement template ($0, $1, $name)...",
                false,
                1,
            )
        });

        let mut subscriptions = Vec::new();
        subscriptions.push(cx.subscribe(
            &pattern_input,
            |this, _, _event: &TextInputEvent, cx| {
                this.active_preset_id = None;
                this.copied_notice = false;
                this.recompute(cx);
            },
        ));
        subscriptions.push(cx.subscribe(
            &sample_input,
            |this, _, _event: &TextInputEvent, cx| {
                this.copied_notice = false;
                this.recompute(cx);
            },
        ));
        subscriptions.push(cx.subscribe(
            &replace_input,
            |this, _, _event: &TextInputEvent, cx| {
                this.copied_notice = false;
                this.recompute(cx);
            },
        ));

        let eval = evaluate(
            initial.pattern,
            initial.flags,
            initial.sample_text,
            initial.replacement,
        );

        let mut app = Self {
            focus_handle: cx.focus_handle(),
            theme_mode: ThemeMode::Light,
            active_preset_id: Some(initial.id),
            flags: initial.flags,
            active_tab: InspectorTab::Matches,
            selected_match: Some(0),
            copied_notice: false,
            pattern_input,
            sample_input,
            replace_input,
            eval,
            _subscriptions: subscriptions,
        };
        app.sync_input_colors(cx);
        app
    }

    pub fn theme_mode(&self) -> ThemeMode {
        self.theme_mode
    }

    pub fn set_theme_mode(&mut self, mode: ThemeMode, cx: &mut Context<Self>) {
        self.theme_mode = mode;
        self.sync_input_colors(cx);
        cx.notify();
    }

    pub fn set_active_tab(&mut self, tab: InspectorTab, cx: &mut Context<Self>) {
        self.active_tab = tab;
        cx.notify();
    }

    pub fn select_match(&mut self, match_idx: Option<usize>, cx: &mut Context<Self>) {
        self.selected_match = match_idx;
        cx.notify();
    }

    pub fn eval_result(&self) -> &EvalResult {
        &self.eval
    }

    pub fn set_pattern_text(&mut self, pattern: &str, cx: &mut Context<Self>) {
        self.active_preset_id = None;
        self.copied_notice = false;
        self.pattern_input.update(cx, |input, cx| {
            input.set_content(pattern.to_string(), cx);
        });
        self.recompute(cx);
    }

    pub fn set_replacement_text(&mut self, replacement: &str, cx: &mut Context<Self>) {
        self.copied_notice = false;
        self.replace_input.update(cx, |input, cx| {
            input.set_content(replacement.to_string(), cx);
        });
        self.recompute(cx);
    }

    pub fn toggle_case_insensitive(&mut self, cx: &mut Context<Self>) {
        self.flags.case_insensitive = !self.flags.case_insensitive;
        self.recompute(cx);
    }

    pub fn toggle_multi_line(&mut self, cx: &mut Context<Self>) {
        self.flags.multi_line = !self.flags.multi_line;
        self.recompute(cx);
    }

    pub fn toggle_dot_all(&mut self, cx: &mut Context<Self>) {
        self.flags.dot_matches_new_line = !self.flags.dot_matches_new_line;
        self.recompute(cx);
    }

    pub fn apply_preset(&mut self, preset: &'static Preset, cx: &mut Context<Self>) {
        self.active_preset_id = Some(preset.id);
        self.flags = preset.flags;
        self.copied_notice = false;
        self.pattern_input.update(cx, |input, cx| {
            input.set_content(preset.pattern, cx);
        });
        self.sample_input.update(cx, |input, cx| {
            input.set_content(preset.sample_text, cx);
        });
        self.replace_input.update(cx, |input, cx| {
            input.set_content(preset.replacement, cx);
        });
        self.recompute(cx);
        self.selected_match = (!self.eval.matches.is_empty()).then_some(0);
        cx.notify();
    }

    fn sync_input_colors(&mut self, cx: &mut Context<Self>) {
        let p = Palette::for_mode(self.theme_mode);
        for input in [&self.pattern_input, &self.sample_input, &self.replace_input] {
            input.update(cx, |inp, _| {
                inp.set_colors(p.text, p.placeholder, p.selection_bg, p.cursor);
            });
        }
    }

    fn recompute(&mut self, cx: &mut Context<Self>) {
        let pattern = self.pattern_input.read(cx).content().to_string();
        let sample = self.sample_input.read(cx).content().to_string();
        let replacement = self.replace_input.read(cx).content().to_string();
        self.eval = evaluate(&pattern, self.flags, &sample, &replacement);
        if let Some(sel) = self.selected_match {
            if sel >= self.eval.matches.len() {
                self.selected_match = (!self.eval.matches.is_empty()).then_some(0);
            }
        }
        cx.notify();
    }

    fn render_toolbar(&self, p: &Palette, cx: &mut Context<Self>) -> impl IntoElement {
        let mode_label = match self.theme_mode {
            ThemeMode::Light => "Dark Mode",
            ThemeMode::Dark => "Light Mode",
        };
        let mode_glyph = match self.theme_mode {
            ThemeMode::Light => "☾",
            ThemeMode::Dark => "☀",
        };

        div()
            .flex()
            .flex_row()
            .items_center()
            .justify_between()
            .gap_3()
            .px_4()
            .py_2()
            .bg(p.toolbar_bg)
            .border_b_1()
            .border_color(p.border)
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_2()
                    .flex_shrink_0()
                    .child(
                        div()
                            .px_2()
                            .py(px(3.0))
                            .rounded(px(6.0))
                            .bg(p.accent)
                            .text_color(p.accent_fg_on_solid)
                            .font_family(MONO_FONT)
                            .text_xs()
                            .font_weight(FontWeight::BOLD)
                            .child("/.*/"),
                    )
                    .child(
                        div()
                            .text_sm()
                            .font_weight(FontWeight::BOLD)
                            .text_color(p.text)
                            .child("regexlab"),
                    ),
            )
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_1p5()
                    .flex_wrap()
                    .children(PRESETS.iter().map(|preset| {
                        let active = self.active_preset_id == Some(preset.id);
                        let bg = if active { p.accent_bg } else { p.panel_bg };
                        let border = if active {
                            p.accent_border
                        } else {
                            p.border
                        };
                        let fg = if active {
                            p.accent_text
                        } else {
                            p.text_secondary
                        };
                        let hover_bg = p.hover_bg;

                        div()
                            .id(preset.id)
                            .px_2p5()
                            .py(px(4.0))
                            .rounded(px(6.0))
                            .border_1()
                            .border_color(border)
                            .bg(bg)
                            .text_xs()
                            .font_weight(if active {
                                FontWeight::SEMIBOLD
                            } else {
                                FontWeight::MEDIUM
                            })
                            .text_color(fg)
                            .cursor_pointer()
                            .hover(move |s| if active { s } else { s.bg(hover_bg) })
                            .on_click(cx.listener(move |this, _, _, cx| {
                                this.apply_preset(preset, cx);
                            }))
                            .child(preset.name)
                    })),
            )
            .child(
                div()
                    .id("theme-toggle")
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_1p5()
                    .flex_shrink_0()
                    .px_2p5()
                    .py(px(4.0))
                    .rounded(px(6.0))
                    .border_1()
                    .border_color(p.border)
                    .bg(p.panel_bg)
                    .text_xs()
                    .font_weight(FontWeight::MEDIUM)
                    .text_color(p.text_secondary)
                    .cursor_pointer()
                    .hover({
                        let hover_bg = p.hover_bg;
                        move |s| s.bg(hover_bg)
                    })
                    .on_click(cx.listener(|this, _, _, cx| {
                        let next = this.theme_mode.toggle();
                        this.set_theme_mode(next, cx);
                    }))
                    .child(mode_glyph)
                    .child(mode_label),
            )
    }

    fn render_pattern_bar(
        &self,
        p: &Palette,
        window: &Window,
        cx: &mut Context<Self>,
    ) -> impl IntoElement {
        let has_error = self.eval.error.is_some();
        let pattern_focused = self.pattern_input.focus_handle(cx).is_focused(window);
        let input_border = if has_error {
            p.error_border
        } else if pattern_focused {
            p.border_focus
        } else {
            p.border
        };

        let flag_button = |id: &'static str,
                           label: &'static str,
                           desc: &'static str,
                           active: bool,
                           on_toggle: Box<dyn Fn(&mut RegexLab, &mut Context<RegexLab>)>| {
            let bg = if active { p.accent } else { p.panel_header_bg };
            let border = if active { p.accent } else { p.border };
            let fg = if active {
                p.accent_fg_on_solid
            } else {
                p.text_secondary
            };
            let hover_bg = p.hover_bg;

            div()
                .id(id)
                .flex()
                .flex_row()
                .items_center()
                .gap_1()
                .px_2()
                .py(px(4.0))
                .rounded(px(5.0))
                .border_1()
                .border_color(border)
                .bg(bg)
                .text_xs()
                .cursor_pointer()
                .hover(move |s| if active { s } else { s.bg(hover_bg) })
                .on_click(cx.listener(move |this, _, _, cx| {
                    on_toggle(this, cx);
                }))
                .child(
                    div()
                        .font_family(MONO_FONT)
                        .font_weight(FontWeight::BOLD)
                        .text_color(fg)
                        .child(label),
                )
                .child(
                    div()
                        .text_color(if active {
                            p.accent_fg_on_solid
                        } else {
                            p.text_muted
                        })
                        .child(desc),
                )
        };

        div()
            .flex()
            .flex_col()
            .gap_1p5()
            .px_4()
            .py_2p5()
            .bg(p.window_bg)
            .border_b_1()
            .border_color(p.border)
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_2()
                    .child(
                        div()
                            .flex()
                            .flex_1()
                            .min_w_0()
                            .flex_row()
                            .items_center()
                            .gap_1p5()
                            .px_2p5()
                            .py(px(5.0))
                            .rounded(px(7.0))
                            .bg(p.input_bg)
                            .border_1()
                            .border_color(input_border)
                            .child(
                                div()
                                    .font_family(MONO_FONT)
                                    .text_sm()
                                    .font_weight(FontWeight::BOLD)
                                    .text_color(p.accent_text)
                                    .child("/"),
                            )
                            .child(
                                div()
                                    .flex_1()
                                    .min_w_0()
                                    .overflow_hidden()
                                    .font_family(MONO_FONT)
                                    .text_size(px(13.0))
                                    .line_height(px(20.0))
                                    .child(self.pattern_input.clone()),
                            )
                            .child(
                                div()
                                    .font_family(MONO_FONT)
                                    .text_sm()
                                    .font_weight(FontWeight::BOLD)
                                    .text_color(p.accent_text)
                                    .child(format!("/{}", self.flags.to_flag_string())),
                            ),
                    )
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_1()
                            .flex_shrink_0()
                            .child(flag_button(
                                "flag-i",
                                "i",
                                "case",
                                self.flags.case_insensitive,
                                Box::new(|this, cx| this.toggle_case_insensitive(cx)),
                            ))
                            .child(flag_button(
                                "flag-m",
                                "m",
                                "multi",
                                self.flags.multi_line,
                                Box::new(|this, cx| this.toggle_multi_line(cx)),
                            ))
                            .child(flag_button(
                                "flag-s",
                                "s",
                                "dotall",
                                self.flags.dot_matches_new_line,
                                Box::new(|this, cx| this.toggle_dot_all(cx)),
                            )),
                    ),
            )
            .when_some(self.eval.error.clone(), |el, err_msg| {
                el.child(
                    div()
                        .flex()
                        .flex_row()
                        .items_center()
                        .gap_2()
                        .px_3()
                        .py_1p5()
                        .rounded(px(6.0))
                        .bg(p.error_bg)
                        .border_1()
                        .border_color(p.error_border)
                        .child(
                            div()
                                .text_xs()
                                .font_weight(FontWeight::BOLD)
                                .text_color(p.error_text)
                                .child("Regex Syntax Error:"),
                        )
                        .child(
                            div()
                                .flex_1()
                                .min_w_0()
                                .font_family(MONO_FONT)
                                .text_xs()
                                .text_color(p.error_text)
                                .child(err_msg),
                        ),
                )
            })
    }

    fn render_sample_editor(
        &self,
        p: &Palette,
        window: &Window,
        cx: &mut Context<Self>,
    ) -> impl IntoElement {
        let sample = self.sample_input.read(cx).content().to_string();
        let line_count = self.sample_input.read(cx).line_count();
        let char_count = sample.chars().count();
        let focused = self.sample_input.focus_handle(cx).is_focused(window);
        let border = if focused { p.border_focus } else { p.border };

        div()
            .flex()
            .flex_col()
            .flex_basis(relative(0.42))
            .min_h(px(140.0))
            .min_w_0()
            .rounded(px(8.0))
            .border_1()
            .border_color(border)
            .bg(p.panel_bg)
            .overflow_hidden()
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .justify_between()
                    .px_3()
                    .py_1p5()
                    .bg(p.panel_header_bg)
                    .border_b_1()
                    .border_color(p.border_subtle)
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_2()
                            .child(
                                div()
                                    .text_xs()
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(p.text_secondary)
                                    .child("SAMPLE TEXT"),
                            )
                            .child(
                                div()
                                    .text_xs()
                                    .text_color(p.text_muted)
                                    .child(format!("{line_count} lines · {char_count} chars")),
                            ),
                    )
                    .child(
                        div()
                            .id("clear-sample")
                            .px_2()
                            .py(px(2.0))
                            .rounded(px(4.0))
                            .text_xs()
                            .text_color(p.text_muted)
                            .cursor_pointer()
                            .hover({
                                let hover_bg = p.hover_bg;
                                let text = p.text;
                                move |s| s.bg(hover_bg).text_color(text)
                            })
                            .on_click(cx.listener(|this, _, _, cx| {
                                this.sample_input
                                    .update(cx, |inp, cx| inp.set_content("", cx));
                                this.recompute(cx);
                            }))
                            .child("Clear"),
                    ),
            )
            .child(
                div()
                    .id("sample-editor-scroll")
                    .flex_1()
                    .min_h_0()
                    .overflow_y_scroll()
                    .bg(p.input_bg)
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .w_full()
                            .min_h_full()
                            .child(
                                div()
                                    .flex()
                                    .flex_col()
                                    .w(px(36.0))
                                    .flex_shrink_0()
                                    .py_2()
                                    .pr_2()
                                    .bg(p.gutter_bg)
                                    .border_r_1()
                                    .border_color(p.border_subtle)
                                    .font_family(MONO_FONT)
                                    .text_size(px(11.5))
                                    .line_height(px(19.0))
                                    .text_color(p.text_muted)
                                    .children((1..=line_count.max(8)).map(|n| {
                                        div()
                                            .flex()
                                            .justify_end()
                                            .child(n.to_string())
                                    })),
                            )
                            .child(
                                div()
                                    .flex_1()
                                    .min_w_0()
                                    .px_2p5()
                                    .py_2()
                                    .font_family(MONO_FONT)
                                    .text_size(px(12.0))
                                    .line_height(px(19.0))
                                    .child(self.sample_input.clone()),
                            ),
                    ),
            )
    }

    fn render_highlighted_preview(
        &self,
        p: &Palette,
        cx: &mut Context<Self>,
    ) -> impl IntoElement {
        let sample = self.sample_input.read(cx).content().to_string();
        let lines = split_lines_with_offsets(&sample);
        let group_legend_count = self.eval.group_count.min(6);

        div()
            .flex()
            .flex_col()
            .flex_1()
            .min_h(px(160.0))
            .min_w_0()
            .rounded(px(8.0))
            .border_1()
            .border_color(p.border)
            .bg(p.panel_bg)
            .overflow_hidden()
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .justify_between()
                    .gap_2()
                    .px_3()
                    .py_1p5()
                    .bg(p.panel_header_bg)
                    .border_b_1()
                    .border_color(p.border_subtle)
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_2()
                            .child(
                                div()
                                    .text_xs()
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(p.text_secondary)
                                    .child("HIGHLIGHTED PREVIEW"),
                            )
                            .when_some(self.selected_match, |el, idx| {
                                el.child(
                                    div()
                                        .px_1p5()
                                        .py(px(1.0))
                                        .rounded(px(4.0))
                                        .bg(p.accent_bg)
                                        .border_1()
                                        .border_color(p.accent_border)
                                        .text_xs()
                                        .font_family(MONO_FONT)
                                        .text_color(p.accent_text)
                                        .child(format!("Selected #{}", idx + 1)),
                                )
                            }),
                    )
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_1()
                            .child(
                                div()
                                    .px_1p5()
                                    .py(px(1.0))
                                    .rounded(px(4.0))
                                    .bg(p.match_bg)
                                    .text_xs()
                                    .font_family(MONO_FONT)
                                    .text_color(p.match_fg)
                                    .child("Match"),
                            )
                            .children((1..=group_legend_count).map(|g| {
                                let gc = p.group_color(g);
                                let name = self
                                    .eval
                                    .group_names
                                    .get(g - 1)
                                    .and_then(|n| n.as_deref());
                                let label = match name {
                                    Some(n) => format!("${g} {n}"),
                                    None => format!("${g}"),
                                };
                                div()
                                    .px_1p5()
                                    .py(px(1.0))
                                    .rounded(px(4.0))
                                    .bg(gc.pill_bg)
                                    .border_1()
                                    .border_color(gc.pill_border)
                                    .text_xs()
                                    .font_family(MONO_FONT)
                                    .text_color(gc.fg)
                                    .child(label)
                            })),
                    ),
            )
            .child(
                div()
                    .id("highlighted-preview-scroll")
                    .flex_1()
                    .min_h_0()
                    .overflow_y_scroll()
                    .bg(p.code_bg)
                    .child(
                        div()
                            .flex()
                            .flex_col()
                            .w_full()
                            .py_1p5()
                            .children(lines.into_iter().enumerate().map(|(line_idx, (byte_start, line_str))| {
                                let line_highlights = compute_line_highlights(
                                    byte_start,
                                    line_str.len(),
                                    &self.eval.matches,
                                    self.selected_match,
                                );
                                let styled_runs: Vec<_> = line_highlights
                                    .into_iter()
                                    .map(|lh| {
                                        let style = match lh.kind {
                                            HighlightKind::FullMatch { selected } => HighlightStyle {
                                                background_color: Some(if selected {
                                                    p.match_selected_bg
                                                } else {
                                                    p.match_bg
                                                }),
                                                color: Some(if selected {
                                                    p.match_selected_fg
                                                } else {
                                                    p.match_fg
                                                }),
                                                underline: selected.then_some(UnderlineStyle {
                                                    color: Some(p.accent),
                                                    thickness: px(1.5),
                                                    wavy: false,
                                                }),
                                                ..Default::default()
                                            },
                                            HighlightKind::CaptureGroup {
                                                group_index,
                                                selected,
                                            } => {
                                                let gc = p.group_color(group_index);
                                                HighlightStyle {
                                                    background_color: Some(gc.bg),
                                                    color: Some(gc.fg),
                                                    font_weight: if selected {
                                                        Some(FontWeight::SEMIBOLD)
                                                    } else {
                                                        None
                                                    },
                                                    underline: selected.then_some(UnderlineStyle {
                                                        color: Some(p.accent),
                                                        thickness: px(1.5),
                                                        wavy: false,
                                                    }),
                                                    ..Default::default()
                                                }
                                            }
                                        };
                                        (lh.range, style)
                                    })
                                    .collect();

                                let has_selected = self.selected_match.is_some_and(|sel| {
                                    self.eval.matches.get(sel).is_some_and(|m| {
                                        m.end > byte_start && m.start < byte_start + line_str.len().max(1)
                                    })
                                });

                                let display_line = if line_str.is_empty() {
                                    " ".to_string()
                                } else {
                                    line_str.to_string()
                                };

                                div()
                                    .flex()
                                    .flex_row()
                                    .w_full()
                                    .bg(if has_selected {
                                        p.row_selected_bg
                                    } else {
                                        p.code_bg
                                    })
                                    .child(
                                        div()
                                            .w(px(36.0))
                                            .flex_shrink_0()
                                            .pr_2()
                                            .py(px(1.0))
                                            .bg(p.gutter_bg)
                                            .border_r_1()
                                            .border_color(p.border_subtle)
                                            .font_family(MONO_FONT)
                                            .text_size(px(11.5))
                                            .line_height(px(19.0))
                                            .text_color(if has_selected {
                                                p.accent_text
                                            } else {
                                                p.text_muted
                                            })
                                            .flex()
                                            .justify_end()
                                            .child((line_idx + 1).to_string()),
                                    )
                                    .child(
                                        div()
                                            .flex_1()
                                            .min_w_0()
                                            .px_2p5()
                                            .py(px(1.0))
                                            .font_family(MONO_FONT)
                                            .text_size(px(12.0))
                                            .line_height(px(19.0))
                                            .text_color(p.text)
                                            .child(
                                                StyledText::new(display_line)
                                                    .with_highlights(styled_runs),
                                            ),
                                    )
                            })),
                    ),
            )
    }

    fn render_matches_tab(&self, p: &Palette, cx: &mut Context<Self>) -> impl IntoElement {
        if let Some(ref err) = self.eval.error {
            return div()
                .flex_1()
                .flex()
                .flex_col()
                .items_center()
                .justify_center()
                .p_6()
                .gap_2()
                .child(
                    div()
                        .text_sm()
                        .font_weight(FontWeight::SEMIBOLD)
                        .text_color(p.error_text)
                        .child("Fix regex pattern to inspect matches"),
                )
                .child(
                    div()
                        .font_family(MONO_FONT)
                        .text_xs()
                        .text_color(p.text_muted)
                        .child(err.clone()),
                )
                .into_any_element();
        }

        if self.eval.matches.is_empty() {
            return div()
                .flex_1()
                .flex()
                .flex_col()
                .items_center()
                .justify_center()
                .p_6()
                .gap_1()
                .child(
                    div()
                        .text_sm()
                        .font_weight(FontWeight::MEDIUM)
                        .text_color(p.text_secondary)
                        .child("No matches found"),
                )
                .child(
                    div()
                        .text_xs()
                        .text_color(p.text_muted)
                        .child("Adjust your pattern, flags, or sample text."),
                )
                .into_any_element();
        }

        div()
            .id("matches-list-scroll")
            .flex_1()
            .min_h_0()
            .overflow_y_scroll()
            .p_2p5()
            .flex()
            .flex_col()
            .gap_2()
            .children(self.eval.matches.iter().map(|m| {
                let idx = m.index;
                let selected = self.selected_match == Some(idx);
                let row_bg = if selected { p.row_selected_bg } else { p.row_bg };
                let row_border = if selected {
                    p.accent_border
                } else {
                    p.border_subtle
                };
                let hover_bg = p.hover_bg;

                div()
                    .id(("match-row", idx))
                    .flex()
                    .flex_col()
                    .gap_1p5()
                    .p_2p5()
                    .rounded(px(7.0))
                    .border_1()
                    .border_color(row_border)
                    .bg(row_bg)
                    .cursor_pointer()
                    .hover(move |s| if selected { s } else { s.bg(hover_bg) })
                    .on_click(cx.listener(move |this, _, _, cx| {
                        let next = if this.selected_match == Some(idx) {
                            None
                        } else {
                            Some(idx)
                        };
                        this.select_match(next, cx);
                    }))
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .justify_between()
                            .gap_2()
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_1p5()
                                    .child(
                                        div()
                                            .px_1p5()
                                            .py(px(1.0))
                                            .rounded(px(4.0))
                                            .bg(if selected {
                                                p.accent
                                            } else {
                                                p.panel_header_bg
                                            })
                                            .text_color(if selected {
                                                p.accent_fg_on_solid
                                            } else {
                                                p.text_secondary
                                            })
                                            .font_family(MONO_FONT)
                                            .text_xs()
                                            .font_weight(FontWeight::BOLD)
                                            .child(format!("#{}", idx + 1)),
                                    )
                                    .child(
                                        div()
                                            .font_family(MONO_FONT)
                                            .text_xs()
                                            .text_color(p.text_muted)
                                            .child(format!("[{}:{}]", m.start, m.end)),
                                    ),
                            )
                            .child(
                                div()
                                    .font_family(MONO_FONT)
                                    .text_xs()
                                    .text_color(p.text_muted)
                                    .child(format!("{} B", m.end.saturating_sub(m.start))),
                            ),
                    )
                    .child(
                        div()
                            .px_2()
                            .py_1()
                            .rounded(px(5.0))
                            .bg(p.code_bg)
                            .border_1()
                            .border_color(p.border_subtle)
                            .font_family(MONO_FONT)
                            .text_size(px(11.5))
                            .text_color(p.text)
                            .overflow_hidden()
                            .truncate()
                            .child(m.text.replace('\n', "↵")),
                    )
                    .when(!m.captures.is_empty(), |el| {
                        el.child(
                            div()
                                .flex()
                                .flex_row()
                                .flex_wrap()
                                .gap_1()
                                .children(m.captures.iter().map(|cap| {
                                    let gc = p.group_color(cap.index);
                                    let tag = match cap.name.as_deref() {
                                        Some(name) => format!("${} {name}", cap.index),
                                        None => format!("${}", cap.index),
                                    };
                                    let val = cap
                                        .value
                                        .as_deref()
                                        .map(|s| s.replace('\n', "↵"))
                                        .unwrap_or_else(|| "∅".to_string());

                                    div()
                                        .flex()
                                        .flex_row()
                                        .items_center()
                                        .gap_1()
                                        .px_1p5()
                                        .py(px(2.0))
                                        .rounded(px(5.0))
                                        .bg(gc.pill_bg)
                                        .border_1()
                                        .border_color(gc.pill_border)
                                        .font_family(MONO_FONT)
                                        .text_size(px(11.0))
                                        .child(
                                            div()
                                                .font_weight(FontWeight::BOLD)
                                                .text_color(gc.fg)
                                                .child(tag),
                                        )
                                        .child(
                                            div()
                                                .text_color(p.text_muted)
                                                .child("="),
                                        )
                                        .child(
                                            div()
                                                .text_color(if cap.value.is_some() {
                                                    p.text
                                                } else {
                                                    p.text_muted
                                                })
                                                .child(val),
                                        )
                                })),
                        )
                    })
            }))
            .into_any_element()
    }

    fn render_replace_tab(
        &self,
        p: &Palette,
        window: &Window,
        cx: &mut Context<Self>,
    ) -> impl IntoElement {
        let replace_focused = self.replace_input.focus_handle(cx).is_focused(window);
        let input_border = if replace_focused {
            p.border_focus
        } else {
            p.border
        };
        let output_lines = split_lines_with_offsets(&self.eval.replaced);
        let output_line_count = output_lines.len();

        div()
            .flex_1()
            .min_h_0()
            .flex()
            .flex_col()
            .p_3()
            .gap_3()
            .child(
                div()
                    .flex()
                    .flex_col()
                    .gap_1p5()
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .justify_between()
                            .child(
                                div()
                                    .text_xs()
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(p.text_secondary)
                                    .child("REPLACEMENT TEMPLATE"),
                            )
                            .child(
                                div()
                                    .font_family(MONO_FONT)
                                    .text_xs()
                                    .text_color(p.text_muted)
                                    .child("$0 match · $1..$n · $name"),
                            ),
                    )
                    .child(
                        div()
                            .px_2p5()
                            .py_1p5()
                            .rounded(px(6.0))
                            .bg(p.input_bg)
                            .border_1()
                            .border_color(input_border)
                            .font_family(MONO_FONT)
                            .text_size(px(12.5))
                            .line_height(px(20.0))
                            .child(self.replace_input.clone()),
                    ),
            )
            .child(
                div()
                    .flex_1()
                    .min_h_0()
                    .flex()
                    .flex_col()
                    .rounded(px(7.0))
                    .border_1()
                    .border_color(p.border)
                    .bg(p.code_bg)
                    .overflow_hidden()
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .justify_between()
                            .px_3()
                            .py_1p5()
                            .bg(p.panel_header_bg)
                            .border_b_1()
                            .border_color(p.border_subtle)
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_2()
                                    .child(
                                        div()
                                            .text_xs()
                                            .font_weight(FontWeight::SEMIBOLD)
                                            .text_color(p.text_secondary)
                                            .child("REPLACED OUTPUT"),
                                    )
                                    .child(
                                        div()
                                            .text_xs()
                                            .text_color(p.text_muted)
                                            .child(format!("{output_line_count} lines")),
                                    ),
                            )
                            .child(
                                div()
                                    .id("copy-replaced")
                                    .px_2p5()
                                    .py(px(3.0))
                                    .rounded(px(5.0))
                                    .bg(if self.copied_notice {
                                        p.success_bg
                                    } else {
                                        p.accent
                                    })
                                    .text_xs()
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(if self.copied_notice {
                                        p.success_text
                                    } else {
                                        p.accent_fg_on_solid
                                    })
                                    .cursor_pointer()
                                    .on_click(cx.listener(|this, _, _, cx| {
                                        cx.write_to_clipboard(ClipboardItem::new_string(
                                            this.eval.replaced.clone(),
                                        ));
                                        this.copied_notice = true;
                                        cx.notify();
                                    }))
                                    .child(if self.copied_notice {
                                        "Copied!"
                                    } else {
                                        "Copy Result"
                                    }),
                            ),
                    )
                    .child(
                        div()
                            .id("replaced-output-scroll")
                            .flex_1()
                            .min_h_0()
                            .overflow_y_scroll()
                            .py_1p5()
                            .children(output_lines.into_iter().enumerate().map(|(i, (_, line))| {
                                let text = if line.is_empty() {
                                    " ".to_string()
                                } else {
                                    line.to_string()
                                };
                                div()
                                    .flex()
                                    .flex_row()
                                    .w_full()
                                    .child(
                                        div()
                                            .w(px(34.0))
                                            .flex_shrink_0()
                                            .pr_2()
                                            .bg(p.gutter_bg)
                                            .border_r_1()
                                            .border_color(p.border_subtle)
                                            .font_family(MONO_FONT)
                                            .text_size(px(11.0))
                                            .line_height(px(19.0))
                                            .text_color(p.text_muted)
                                            .flex()
                                            .justify_end()
                                            .child((i + 1).to_string()),
                                    )
                                    .child(
                                        div()
                                            .flex_1()
                                            .min_w_0()
                                            .px_2p5()
                                            .font_family(MONO_FONT)
                                            .text_size(px(12.0))
                                            .line_height(px(19.0))
                                            .text_color(p.text)
                                            .child(text),
                                    )
                            })),
                    ),
            )
    }

    fn render_inspector(
        &self,
        p: &Palette,
        window: &Window,
        cx: &mut Context<Self>,
    ) -> impl IntoElement {
        let matches_active = self.active_tab == InspectorTab::Matches;
        let replace_active = self.active_tab == InspectorTab::Replace;

        div()
            .flex()
            .flex_col()
            .flex_1()
            .min_w_0()
            .min_h_0()
            .rounded(px(8.0))
            .border_1()
            .border_color(p.border)
            .bg(p.panel_bg)
            .overflow_hidden()
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .justify_between()
                    .px_3()
                    .py_1p5()
                    .bg(p.panel_header_bg)
                    .border_b_1()
                    .border_color(p.border_subtle)
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_1p5()
                            .child(
                                div()
                                    .id("tab-matches")
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_1p5()
                                    .px_2p5()
                                    .py(px(4.0))
                                    .rounded(px(6.0))
                                    .border_1()
                                    .border_color(if matches_active {
                                        p.accent_border
                                    } else {
                                        p.panel_header_bg
                                    })
                                    .bg(if matches_active {
                                        p.accent_bg
                                    } else {
                                        p.panel_header_bg
                                    })
                                    .text_xs()
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(if matches_active {
                                        p.accent_text
                                    } else {
                                        p.text_muted
                                    })
                                    .cursor_pointer()
                                    .on_click(cx.listener(|this, _, _, cx| {
                                        this.set_active_tab(InspectorTab::Matches, cx);
                                    }))
                                    .child("Matches")
                                    .child(
                                        div()
                                            .px_1p5()
                                            .rounded(px(4.0))
                                            .bg(if matches_active {
                                                p.accent
                                            } else {
                                                p.border_subtle
                                            })
                                            .text_color(if matches_active {
                                                p.accent_fg_on_solid
                                            } else {
                                                p.text_secondary
                                            })
                                            .font_family(MONO_FONT)
                                            .text_size(px(10.5))
                                            .child(self.eval.matches.len().to_string()),
                                    ),
                            )
                            .child(
                                div()
                                    .id("tab-replace")
                                    .px_2p5()
                                    .py(px(4.0))
                                    .rounded(px(6.0))
                                    .border_1()
                                    .border_color(if replace_active {
                                        p.accent_border
                                    } else {
                                        p.panel_header_bg
                                    })
                                    .bg(if replace_active {
                                        p.accent_bg
                                    } else {
                                        p.panel_header_bg
                                    })
                                    .text_xs()
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(if replace_active {
                                        p.accent_text
                                    } else {
                                        p.text_muted
                                    })
                                    .cursor_pointer()
                                    .on_click(cx.listener(|this, _, _, cx| {
                                        this.set_active_tab(InspectorTab::Replace, cx);
                                    }))
                                    .child("Replace"),
                            ),
                    )
                    .child(
                        div()
                            .text_xs()
                            .text_color(p.text_muted)
                            .child(if matches_active {
                                "Click match to highlight"
                            } else {
                                "Live template substitution"
                            }),
                    ),
            )
            .child(if matches_active {
                self.render_matches_tab(p, cx).into_any_element()
            } else {
                self.render_replace_tab(p, window, cx).into_any_element()
            })
    }

    fn render_status_bar(&self, p: &Palette) -> impl IntoElement {
        let match_count = self.eval.matches.len();
        let group_count = self.eval.group_count;
        let duration = format_duration(self.eval.elapsed_us);
        let has_error = self.eval.error.is_some();
        let flags_str = self.flags.to_flag_string();
        let flags_display = if flags_str.is_empty() {
            "flags: none".to_string()
        } else {
            format!("flags: /{flags_str}")
        };

        let selected_summary = self.selected_match.and_then(|idx| {
            self.eval
                .matches
                .get(idx)
                .map(|m| format!("Selected #{} [{}:{}]", idx + 1, m.start, m.end))
        });

        div()
            .flex()
            .flex_row()
            .items_center()
            .justify_between()
            .px_4()
            .py_1p5()
            .bg(p.status_bg)
            .border_t_1()
            .border_color(p.border)
            .text_xs()
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_4()
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_1p5()
                            .child(
                                div()
                                    .w(px(7.0))
                                    .h(px(7.0))
                                    .rounded(px(4.0))
                                    .bg(if has_error {
                                        p.error_text
                                    } else {
                                        p.success_dot
                                    }),
                            )
                            .child(
                                div()
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(if has_error {
                                        p.error_text
                                    } else {
                                        p.text_secondary
                                    })
                                    .child(if has_error { "Invalid regex" } else { "Valid regex" }),
                            ),
                    )
                    .child(
                        div()
                            .font_family(MONO_FONT)
                            .text_color(p.text)
                            .font_weight(FontWeight::SEMIBOLD)
                            .child(format!(
                                "{match_count} {}",
                                if match_count == 1 { "match" } else { "matches" }
                            )),
                    )
                    .child(
                        div()
                            .font_family(MONO_FONT)
                            .text_color(p.text_secondary)
                            .child(format!(
                                "{group_count} {}",
                                if group_count == 1 {
                                    "capture group"
                                } else {
                                    "capture groups"
                                }
                            )),
                    )
                    .child(
                        div()
                            .font_family(MONO_FONT)
                            .text_color(p.accent_text)
                            .child(format!("exec: {duration}")),
                    ),
            )
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_3()
                    .when_some(selected_summary, |el, s| {
                        el.child(
                            div()
                                .font_family(MONO_FONT)
                                .text_color(p.accent_text)
                                .child(s),
                        )
                    })
                    .child(
                        div()
                            .font_family(MONO_FONT)
                            .text_color(p.text_muted)
                            .child(flags_display),
                    ),
            )
    }
}

impl Focusable for RegexLab {
    fn focus_handle(&self, _: &App) -> FocusHandle {
        self.focus_handle.clone()
    }
}

impl Render for RegexLab {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let p = Palette::for_mode(self.theme_mode);

        div()
            .flex()
            .flex_col()
            .size_full()
            .bg(p.window_bg)
            .text_color(p.text)
            .track_focus(&self.focus_handle)
            .child(self.render_toolbar(&p, cx))
            .child(self.render_pattern_bar(&p, window, cx))
            .child(
                div()
                    .flex()
                    .flex_row()
                    .flex_1()
                    .min_h_0()
                    .min_w_0()
                    .gap_3()
                    .p_3()
                    .overflow_hidden()
                    .child(
                        div()
                            .flex()
                            .flex_col()
                            .flex_basis(relative(0.55))
                            .min_w_0()
                            .min_h_0()
                            .gap_3()
                            .child(self.render_sample_editor(&p, window, cx))
                            .child(self.render_highlighted_preview(&p, cx)),
                    )
                    .child(self.render_inspector(&p, window, cx)),
            )
            .child(self.render_status_bar(&p))
    }
}
