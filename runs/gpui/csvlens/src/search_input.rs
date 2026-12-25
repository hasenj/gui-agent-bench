use gpui::{
    App, ClipboardItem, Context, EventEmitter, FocusHandle, Focusable, KeyDownEvent, MouseButton,
    Render, SharedString, Window, div, prelude::*, px,
};

use crate::theme::{Theme, ThemeMode};

#[derive(Clone, Debug)]
pub enum SearchInputEvent {
    Changed(String),
    Navigate(isize),
    Blur,
}

pub struct SearchInput {
    focus_handle: FocusHandle,
    value: String,
    cursor: usize,
    placeholder: SharedString,
    theme_mode: ThemeMode,
}

impl EventEmitter<SearchInputEvent> for SearchInput {}

impl Focusable for SearchInput {
    fn focus_handle(&self, _cx: &App) -> FocusHandle {
        self.focus_handle.clone()
    }
}

impl SearchInput {
    pub fn new(placeholder: impl Into<SharedString>, cx: &mut Context<Self>) -> Self {
        Self {
            focus_handle: cx.focus_handle(),
            value: String::new(),
            cursor: 0,
            placeholder: placeholder.into(),
            theme_mode: ThemeMode::Light,
        }
    }

    pub fn set_theme_mode(&mut self, mode: ThemeMode, cx: &mut Context<Self>) {
        self.theme_mode = mode;
        cx.notify();
    }

    #[cfg(test)]
    pub fn set_value(&mut self, value: String, cx: &mut Context<Self>) {
        self.cursor = value.len();
        self.value = value;
        cx.emit(SearchInputEvent::Changed(self.value.clone()));
        cx.notify();
    }

    pub fn clear(&mut self, cx: &mut Context<Self>) {
        if !self.value.is_empty() {
            self.value.clear();
            self.cursor = 0;
            cx.emit(SearchInputEvent::Changed(String::new()));
            cx.notify();
        }
    }

    fn prev_char_boundary(&self, idx: usize) -> usize {
        if idx == 0 {
            return 0;
        }
        let mut i = idx - 1;
        while i > 0 && !self.value.is_char_boundary(i) {
            i -= 1;
        }
        i
    }

    fn next_char_boundary(&self, idx: usize) -> usize {
        if idx >= self.value.len() {
            return self.value.len();
        }
        let mut i = idx + 1;
        while i < self.value.len() && !self.value.is_char_boundary(i) {
            i += 1;
        }
        i
    }

    fn handle_key_down(
        &mut self,
        event: &KeyDownEvent,
        _window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        let ks = &event.keystroke;
        let cmd = ks.modifiers.platform || ks.modifiers.control;

        if cmd {
            match ks.key.as_str() {
                "a" => {
                    self.cursor = self.value.len();
                    cx.notify();
                    cx.stop_propagation();
                    return;
                }
                "c" => {
                    cx.write_to_clipboard(ClipboardItem::new_string(self.value.clone()));
                    cx.stop_propagation();
                    return;
                }
                "x" => {
                    cx.write_to_clipboard(ClipboardItem::new_string(self.value.clone()));
                    self.clear(cx);
                    cx.stop_propagation();
                    return;
                }
                "v" => {
                    if let Some(item) = cx.read_from_clipboard() {
                        if let Some(text) = item.text() {
                            let clean = text.replace(['\r', '\n'], " ");
                            self.value.insert_str(self.cursor, &clean);
                            self.cursor += clean.len();
                            cx.emit(SearchInputEvent::Changed(self.value.clone()));
                            cx.notify();
                        }
                    }
                    cx.stop_propagation();
                    return;
                }
                "backspace" => {
                    self.clear(cx);
                    cx.stop_propagation();
                    return;
                }
                _ => return,
            }
        }

        match ks.key.as_str() {
            "backspace" => {
                if self.cursor > 0 {
                    let prev = self.prev_char_boundary(self.cursor);
                    self.value.drain(prev..self.cursor);
                    self.cursor = prev;
                    cx.emit(SearchInputEvent::Changed(self.value.clone()));
                    cx.notify();
                }
                cx.stop_propagation();
            }
            "delete" => {
                if self.cursor < self.value.len() {
                    let next = self.next_char_boundary(self.cursor);
                    self.value.drain(self.cursor..next);
                    cx.emit(SearchInputEvent::Changed(self.value.clone()));
                    cx.notify();
                }
                cx.stop_propagation();
            }
            "left" => {
                self.cursor = self.prev_char_boundary(self.cursor);
                cx.notify();
                cx.stop_propagation();
            }
            "right" => {
                self.cursor = self.next_char_boundary(self.cursor);
                cx.notify();
                cx.stop_propagation();
            }
            "home" => {
                self.cursor = 0;
                cx.notify();
                cx.stop_propagation();
            }
            "end" => {
                self.cursor = self.value.len();
                cx.notify();
                cx.stop_propagation();
            }
            "escape" => {
                if !self.value.is_empty() {
                    self.clear(cx);
                } else {
                    cx.emit(SearchInputEvent::Blur);
                }
                cx.stop_propagation();
            }
            "up" => {
                cx.emit(SearchInputEvent::Navigate(-1));
                cx.stop_propagation();
            }
            "down" => {
                cx.emit(SearchInputEvent::Navigate(1));
                cx.stop_propagation();
            }
            "enter" => {
                cx.emit(SearchInputEvent::Blur);
                cx.stop_propagation();
            }
            _ => {
                let inserted = ks.key_char.as_deref().or_else(|| {
                    if ks.key.chars().count() == 1 {
                        Some(ks.key.as_str())
                    } else if ks.key == "space" {
                        Some(" ")
                    } else {
                        None
                    }
                });
                if let Some(ch) = inserted {
                    if !ch.chars().any(|c| c.is_control()) {
                        self.value.insert_str(self.cursor, ch);
                        self.cursor += ch.len();
                        cx.emit(SearchInputEvent::Changed(self.value.clone()));
                        cx.notify();
                        cx.stop_propagation();
                    }
                }
            }
        }
    }
}

impl Render for SearchInput {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let theme = Theme::for_mode(self.theme_mode);
        let is_focused = self.focus_handle.is_focused(window);
        let has_value = !self.value.is_empty();
        let cursor = self.cursor.min(self.value.len());
        let before = self.value[..cursor].to_string();
        let after = self.value[cursor..].to_string();

        div()
            .id("search-input")
            .track_focus(&self.focus_handle)
            .on_key_down(cx.listener(Self::handle_key_down))
            .on_mouse_down(
                MouseButton::Left,
                cx.listener(|this, _, window, cx| {
                    this.cursor = this.value.len();
                    this.focus_handle.focus(window);
                    cx.notify();
                }),
            )
            .flex()
            .flex_row()
            .items_center()
            .gap_2()
            .h(px(32.0))
            .px_2p5()
            .rounded_md()
            .bg(theme.bg_input)
            .border_1()
            .border_color(if is_focused {
                theme.border_focus
            } else {
                theme.border
            })
            .cursor_text()
            .child(
                div()
                    .text_xs()
                    .text_color(theme.text_muted)
                    .flex_shrink_0()
                    .child("Search"),
            )
            .child(
                div()
                    .flex_1()
                    .min_w(px(0.0))
                    .overflow_hidden()
                    .flex()
                    .flex_row()
                    .items_center()
                    .text_sm()
                    .whitespace_nowrap()
                    .when(!has_value && !is_focused, |el| {
                        el.text_color(theme.text_muted)
                            .child(self.placeholder.clone())
                    })
                    .when(!has_value && is_focused, |el| {
                        el.child(
                            div()
                                .w(px(1.5))
                                .h(px(16.0))
                                .bg(theme.text_accent)
                                .flex_shrink_0(),
                        )
                        .child(
                            div()
                                .ml_1()
                                .text_color(theme.text_muted)
                                .child(self.placeholder.clone()),
                        )
                    })
                    .when(has_value, |el| {
                        el.text_color(theme.text_primary)
                            .child(before)
                            .when(is_focused, |inner| {
                                inner.child(
                                    div()
                                        .w(px(1.5))
                                        .h(px(16.0))
                                        .bg(theme.text_accent)
                                        .flex_shrink_0(),
                                )
                            })
                            .child(after)
                    }),
            )
            .when(has_value, |el| {
                el.child(
                    div()
                        .id("search-clear")
                        .px_1p5()
                        .py_0p5()
                        .rounded_sm()
                        .text_xs()
                        .text_color(theme.text_muted)
                        .hover(|s| s.bg(theme.bg_button_hover).text_color(theme.text_primary))
                        .cursor_pointer()
                        .on_mouse_down(MouseButton::Left, |_, _, cx| {
                            cx.stop_propagation();
                        })
                        .on_click(cx.listener(|this, _, _, cx| {
                            this.clear(cx);
                        }))
                        .child("×"),
                )
            })
    }
}
