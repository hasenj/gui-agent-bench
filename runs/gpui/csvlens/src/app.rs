use std::ops::Range;
use std::path::PathBuf;

use gpui::{
    App, Context, Entity, FocusHandle, Focusable, FontWeight, KeyDownEvent, MouseButton,
    MouseDownEvent, MouseMoveEvent, MouseUpEvent, PathPromptOptions, Render, ScrollHandle,
    ScrollStrategy, SharedString, Subscription, UniformListScrollHandle, Window, canvas, div,
    point, prelude::*, px, uniform_list,
};

use crate::data::{CsvTable, TableViewState, format_number_with_commas};
use crate::search_input::{SearchInput, SearchInputEvent};
use crate::theme::{Theme, ThemeMode};

const ROW_INDEX_COL_WIDTH: f32 = 58.0;
const ROW_HEIGHT: f32 = 32.0;
const HEADER_HEIGHT: f32 = 36.0;
const INSPECTOR_WIDTH: f32 = 310.0;
const MIN_COL_WIDTH: f32 = 64.0;
const MAX_COL_WIDTH: f32 = 560.0;
const SCROLLBAR_WIDTH: f32 = 8.0;
const SCROLLBAR_MIN_THUMB: f32 = 36.0;

pub struct CsvLensApp {
    pub state: TableViewState,
    pub theme_mode: ThemeMode,
    pub col_widths: Vec<f32>,
    pub show_inspector: bool,
    pub status_message: String,
    scroll_handle: UniformListScrollHandle,
    h_scroll_handle: ScrollHandle,
    inspector_scroll_handle: ScrollHandle,
    search_input: Entity<SearchInput>,
    focus_handle: FocusHandle,
    resizing_col: Option<(usize, f32, f32)>,
    dragging_scrollbar: Option<f32>,
    _subscriptions: Vec<Subscription>,
}

impl Focusable for CsvLensApp {
    fn focus_handle(&self, _cx: &App) -> FocusHandle {
        self.focus_handle.clone()
    }
}

impl CsvLensApp {
    pub fn new(initial_path: Option<PathBuf>, cx: &mut Context<Self>) -> Self {
        let (table, status_message) = match initial_path {
            Some(path) => match CsvTable::from_path(&path) {
                Ok(t) => {
                    let msg = format!(
                        "Loaded {} rows ({} columns) from {}",
                        format_number_with_commas(t.row_count()),
                        t.col_count(),
                        t.file_name
                    );
                    (t, msg)
                }
                Err(err) => (CsvTable::empty(), err),
            },
            None => (
                CsvTable::empty(),
                "Open a CSV file to start inspecting rows.".to_string(),
            ),
        };

        let col_widths = table.default_col_widths.clone();
        let state = TableViewState::new(table);
        let search_input =
            cx.new(|cx| SearchInput::new("Filter across all columns...", cx));

        let sub = cx.subscribe(&search_input, |this, _, event: &SearchInputEvent, cx| {
            match event {
                SearchInputEvent::Changed(query) => {
                    this.state.set_search(query.clone());
                    this.scroll_handle.scroll_to_item(0, ScrollStrategy::Top);
                    cx.notify();
                }
                SearchInputEvent::Navigate(delta) => {
                    if let Some(vis_idx) = this.state.move_selection(*delta) {
                        this.scroll_handle
                            .scroll_to_item(vis_idx, ScrollStrategy::Center);
                    }
                    cx.notify();
                }
                SearchInputEvent::Blur => {
                    cx.notify();
                }
            }
        });

        Self {
            state,
            theme_mode: ThemeMode::Light,
            col_widths,
            show_inspector: true,
            status_message,
            scroll_handle: UniformListScrollHandle::new(),
            h_scroll_handle: ScrollHandle::new(),
            inspector_scroll_handle: ScrollHandle::new(),
            search_input,
            focus_handle: cx.focus_handle(),
            resizing_col: None,
            dragging_scrollbar: None,
            _subscriptions: vec![sub],
        }
    }

    pub fn load_csv_path(&mut self, path: PathBuf, cx: &mut Context<Self>) {
        match CsvTable::from_path(&path) {
            Ok(table) => {
                let msg = format!(
                    "Loaded {} rows ({} columns) from {}",
                    format_number_with_commas(table.row_count()),
                    table.col_count(),
                    table.file_name
                );
                self.col_widths = table.default_col_widths.clone();
                self.state.replace_table(table);
                self.search_input.update(cx, |input, cx| input.clear(cx));
                self.scroll_handle.scroll_to_item(0, ScrollStrategy::Top);
                self.status_message = msg;
            }
            Err(err) => {
                self.status_message = err;
            }
        }
        cx.notify();
    }

    pub fn toggle_theme(&mut self, cx: &mut Context<Self>) {
        self.set_theme_mode(self.theme_mode.toggle(), cx);
    }

    pub fn set_theme_mode(&mut self, mode: ThemeMode, cx: &mut Context<Self>) {
        self.theme_mode = mode;
        self.search_input
            .update(cx, |input, cx| input.set_theme_mode(mode, cx));
        cx.notify();
    }

    #[cfg(test)]
    pub fn set_search_query(&mut self, query: String, cx: &mut Context<Self>) {
        self.search_input
            .update(cx, |input, cx| input.set_value(query, cx));
    }

    pub fn set_status_filter(&mut self, value: Option<String>, cx: &mut Context<Self>) {
        self.state.set_filter(value);
        self.scroll_handle.scroll_to_item(0, ScrollStrategy::Top);
        cx.notify();
    }

    pub fn toggle_sort_column(&mut self, col: usize, cx: &mut Context<Self>) {
        self.state.toggle_sort(col);
        self.scroll_handle.scroll_to_item(0, ScrollStrategy::Top);
        cx.notify();
    }

    pub fn move_row_selection(&mut self, delta: isize, cx: &mut Context<Self>) {
        if let Some(vis_idx) = self.state.move_selection(delta) {
            self.scroll_handle
                .scroll_to_item(vis_idx, ScrollStrategy::Center);
        }
        cx.notify();
    }

    fn open_csv_dialog(&mut self, cx: &mut Context<Self>) {
        let rx = cx.prompt_for_paths(PathPromptOptions {
            files: true,
            directories: false,
            multiple: false,
            prompt: Some("Open CSV File".into()),
        });

        cx.spawn(async move |this, cx| {
            if let Ok(Ok(Some(paths))) = rx.await {
                if let Some(path) = paths.into_iter().next() {
                    let _ = this.update(cx, |app, cx| {
                        app.load_csv_path(path, cx);
                    });
                }
            }
        })
        .detach();
    }

    fn export_csv_dialog(&mut self, cx: &mut Context<Self>) {
        let base_dir = self
            .state
            .table
            .path
            .as_ref()
            .and_then(|p| p.parent())
            .map(PathBuf::from)
            .or_else(|| std::env::current_dir().ok())
            .unwrap_or_else(|| PathBuf::from("."));

        let suggested = format!(
            "{}_filtered.csv",
            self.state
                .table
                .file_name
                .trim_end_matches(".csv")
                .trim_end_matches(".CSV")
        );

        let rx = cx.prompt_for_new_path(&base_dir, Some(&suggested));
        cx.spawn(async move |this, cx| {
            if let Ok(Ok(Some(dest))) = rx.await {
                let _ = this.update(cx, |app, cx| {
                    match app.state.export_filtered(&dest) {
                        Ok(count) => {
                            let out_name = dest
                                .file_name()
                                .map(|s| s.to_string_lossy().into_owned())
                                .unwrap_or_else(|| dest.display().to_string());
                            app.status_message = format!(
                                "Exported {} rows to {}",
                                format_number_with_commas(count),
                                out_name
                            );
                        }
                        Err(err) => {
                            app.status_message = err;
                        }
                    }
                    cx.notify();
                });
            }
        })
        .detach();
    }

    fn handle_root_key_down(
        &mut self,
        event: &KeyDownEvent,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        let ks = &event.keystroke;
        let cmd = ks.modifiers.platform || ks.modifiers.control;

        if cmd {
            match ks.key.as_str() {
                "f" => {
                    self.search_input
                        .read(cx)
                        .focus_handle(cx)
                        .focus(window);
                    cx.stop_propagation();
                    return;
                }
                "o" => {
                    self.open_csv_dialog(cx);
                    cx.stop_propagation();
                    return;
                }
                "e" => {
                    self.export_csv_dialog(cx);
                    cx.stop_propagation();
                    return;
                }
                "d" => {
                    self.toggle_theme(cx);
                    cx.stop_propagation();
                    return;
                }
                _ => {}
            }
        }

        match ks.key.as_str() {
            "up" => {
                self.move_row_selection(-1, cx);
                cx.stop_propagation();
            }
            "down" => {
                self.move_row_selection(1, cx);
                cx.stop_propagation();
            }
            "pageup" => {
                self.move_row_selection(-20, cx);
                cx.stop_propagation();
            }
            "pagedown" => {
                self.move_row_selection(20, cx);
                cx.stop_propagation();
            }
            "home" => {
                if !self.state.visible_indices.is_empty() {
                    self.state.select_visible_row(0);
                    self.scroll_handle.scroll_to_item(0, ScrollStrategy::Top);
                    cx.notify();
                }
                cx.stop_propagation();
            }
            "end" => {
                if let Some(last) = self.state.visible_indices.len().checked_sub(1) {
                    self.state.select_visible_row(last);
                    self.scroll_handle
                        .scroll_to_item(last, ScrollStrategy::Bottom);
                    cx.notify();
                }
                cx.stop_propagation();
            }
            "/" => {
                self.search_input
                    .read(cx)
                    .focus_handle(cx)
                    .focus(window);
                cx.stop_propagation();
            }
            _ => {}
        }
    }

    fn total_table_width(&self) -> f32 {
        ROW_INDEX_COL_WIDTH + self.col_widths.iter().sum::<f32>() + 16.0
    }

    fn render_toolbar(&mut self, theme: Theme, cx: &mut Context<Self>) -> impl IntoElement {
        let file_name = self.state.table.file_name.clone();
        let next_theme_label = match self.theme_mode {
            ThemeMode::Light => "Dark Mode",
            ThemeMode::Dark => "Light Mode",
        };
        let inspector_label = if self.show_inspector {
            "Hide Inspector"
        } else {
            "Show Inspector"
        };

        div()
            .flex()
            .flex_row()
            .items_center()
            .justify_between()
            .gap_3()
            .h(px(52.0))
            .px_4()
            .flex_shrink_0()
            .bg(theme.bg_toolbar)
            .border_b_1()
            .border_color(theme.border_subtle)
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_2p5()
                    .flex_shrink_0()
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_1p5()
                            .child(
                                div()
                                    .w(px(8.0))
                                    .h(px(8.0))
                                    .rounded_full()
                                    .bg(theme.bg_primary),
                            )
                            .child(
                                div()
                                    .text_base()
                                    .font_weight(FontWeight::BOLD)
                                    .text_color(theme.text_primary)
                                    .child("csvlens"),
                            ),
                    )
                    .child(
                        div()
                            .px_2()
                            .py_0p5()
                            .rounded_sm()
                            .bg(theme.bg_filter_bar)
                            .border_1()
                            .border_color(theme.border_subtle)
                            .text_xs()
                            .text_color(theme.text_secondary)
                            .max_w(px(180.0))
                            .truncate()
                            .child(file_name),
                    )
                    .child(
                        div()
                            .id("open-csv-btn")
                            .h(px(30.0))
                            .px_3()
                            .flex()
                            .items_center()
                            .rounded_md()
                            .bg(theme.bg_button)
                            .hover(|s| s.bg(theme.bg_button_hover))
                            .border_1()
                            .border_color(theme.border)
                            .text_xs()
                            .font_weight(FontWeight::MEDIUM)
                            .text_color(theme.text_primary)
                            .cursor_pointer()
                            .on_click(cx.listener(|this, _, _, cx| {
                                this.open_csv_dialog(cx);
                            }))
                            .child("Open CSV..."),
                    ),
            )
            .child(
                div()
                    .flex_1()
                    .min_w(px(160.0))
                    .max_w(px(360.0))
                    .child(self.search_input.clone()),
            )
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_2()
                    .flex_shrink_0()
                    .child(
                        div()
                            .id("export-csv-btn")
                            .h(px(30.0))
                            .px_3()
                            .flex()
                            .items_center()
                            .rounded_md()
                            .bg(theme.bg_primary)
                            .hover(|s| s.bg(theme.bg_primary_hover))
                            .text_xs()
                            .font_weight(FontWeight::MEDIUM)
                            .text_color(theme.text_on_primary)
                            .cursor_pointer()
                            .on_click(cx.listener(|this, _, _, cx| {
                                this.export_csv_dialog(cx);
                            }))
                            .child("Export Filtered CSV..."),
                    )
                    .child(
                        div()
                            .id("toggle-inspector-btn")
                            .h(px(30.0))
                            .px_2p5()
                            .flex()
                            .items_center()
                            .rounded_md()
                            .bg(theme.bg_button)
                            .hover(|s| s.bg(theme.bg_button_hover))
                            .border_1()
                            .border_color(theme.border)
                            .text_xs()
                            .font_weight(FontWeight::MEDIUM)
                            .text_color(theme.text_secondary)
                            .cursor_pointer()
                            .on_click(cx.listener(|this, _, _, cx| {
                                this.show_inspector = !this.show_inspector;
                                cx.notify();
                            }))
                            .child(inspector_label),
                    )
                    .child(
                        div()
                            .id("toggle-theme-btn")
                            .h(px(30.0))
                            .px_2p5()
                            .flex()
                            .items_center()
                            .rounded_md()
                            .bg(theme.bg_button)
                            .hover(|s| s.bg(theme.bg_button_hover))
                            .border_1()
                            .border_color(theme.border)
                            .text_xs()
                            .font_weight(FontWeight::MEDIUM)
                            .text_color(theme.text_primary)
                            .cursor_pointer()
                            .on_click(cx.listener(|this, _, _, cx| {
                                this.toggle_theme(cx);
                            }))
                            .child(next_theme_label),
                    ),
            )
    }

    fn render_filter_bar(&mut self, theme: Theme, cx: &mut Context<Self>) -> impl IntoElement {
        let showing = format_number_with_commas(self.state.visible_count());
        let total = format_number_with_commas(self.state.table.row_count());
        let count_label = format!("Showing {} of {} rows", showing, total);

        let filter_col_name = self
            .state
            .table
            .filter_col_name()
            .map(|s| s.to_string());
        let filter_values = self.state.table.filter_values.clone();
        let active_filter = self.state.active_filter.clone();

        let sort_badge = self.state.sort_col.and_then(|col| {
            self.state.table.headers.get(col).map(|name| {
                let arrow = if self.state.sort_asc { "▲" } else { "▼" };
                format!("Sorted by {} {}", name, arrow)
            })
        });

        div()
            .flex()
            .flex_row()
            .items_center()
            .justify_between()
            .gap_3()
            .h(px(40.0))
            .px_4()
            .flex_shrink_0()
            .bg(theme.bg_filter_bar)
            .border_b_1()
            .border_color(theme.border_subtle)
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_1p5()
                    .min_w(px(0.0))
                    .overflow_hidden()
                    .when_some(filter_col_name, |el, col_name| {
                        let is_all = active_filter.is_none();
                        let label = format!("{}:", capitalize(&col_name));
                        el.child(
                            div()
                                .text_xs()
                                .font_weight(FontWeight::SEMIBOLD)
                                .text_color(theme.text_muted)
                                .mr_1()
                                .child(label),
                        )
                        .child(
                            div()
                                .id("filter-all")
                                .h(px(24.0))
                                .px_2p5()
                                .flex()
                                .items_center()
                                .rounded_full()
                                .text_xs()
                                .font_weight(FontWeight::MEDIUM)
                                .cursor_pointer()
                                .border_1()
                                .border_color(if is_all {
                                    theme.bg_pill_active
                                } else {
                                    theme.border
                                })
                                .bg(if is_all {
                                    theme.bg_pill_active
                                } else {
                                    theme.bg_pill
                                })
                                .text_color(if is_all {
                                    theme.text_on_pill_active
                                } else {
                                    theme.text_secondary
                                })
                                .hover(|s| {
                                    if is_all {
                                        s
                                    } else {
                                        s.bg(theme.bg_pill_hover)
                                    }
                                })
                                .on_click(cx.listener(|this, _, _, cx| {
                                    this.set_status_filter(None, cx);
                                }))
                                .child("All"),
                        )
                        .children(filter_values.into_iter().enumerate().map(|(i, val)| {
                            let active = active_filter.as_deref() == Some(val.as_str());
                            let val_click = val.clone();
                            div()
                                .id(("filter-val", i))
                                .h(px(24.0))
                                .px_2p5()
                                .flex()
                                .items_center()
                                .rounded_full()
                                .text_xs()
                                .font_weight(FontWeight::MEDIUM)
                                .cursor_pointer()
                                .border_1()
                                .border_color(if active {
                                    theme.bg_pill_active
                                } else {
                                    theme.border
                                })
                                .bg(if active {
                                    theme.bg_pill_active
                                } else {
                                    theme.bg_pill
                                })
                                .text_color(if active {
                                    theme.text_on_pill_active
                                } else {
                                    theme.text_secondary
                                })
                                .hover(|s| {
                                    if active {
                                        s
                                    } else {
                                        s.bg(theme.bg_pill_hover)
                                    }
                                })
                                .on_click(cx.listener(move |this, _, _, cx| {
                                    this.set_status_filter(Some(val_click.clone()), cx);
                                }))
                                .child(val)
                        }))
                    }),
            )
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_2p5()
                    .flex_shrink_0()
                    .when_some(sort_badge, |el, badge| {
                        el.child(
                            div()
                                .id("clear-sort-badge")
                                .px_2()
                                .py_0p5()
                                .rounded_sm()
                                .bg(theme.bg_pill)
                                .border_1()
                                .border_color(theme.border)
                                .text_xs()
                                .text_color(theme.text_accent)
                                .cursor_pointer()
                                .hover(|s| s.bg(theme.bg_pill_hover))
                                .on_click(cx.listener(|this, _, _, cx| {
                                    this.state.clear_sort();
                                    cx.notify();
                                }))
                                .child(format!("{} ×", badge)),
                        )
                    })
                    .child(
                        div()
                            .text_xs()
                            .font_weight(FontWeight::SEMIBOLD)
                            .text_color(theme.text_secondary)
                            .child(count_label),
                    ),
            )
    }

    fn render_table_header(&mut self, theme: Theme, cx: &mut Context<Self>) -> impl IntoElement {
        let headers = self.state.table.headers.clone();
        let numeric_cols = self.state.table.numeric_cols.clone();
        let sort_col = self.state.sort_col;
        let sort_asc = self.state.sort_asc;
        let col_widths = self.col_widths.clone();
        let total_w = self.total_table_width();

        div()
            .flex()
            .flex_row()
            .items_center()
            .h(px(HEADER_HEIGHT))
            .w(px(total_w))
            .flex_shrink_0()
            .bg(theme.bg_header)
            .border_b_1()
            .border_color(theme.border)
            .child(
                div()
                    .w(px(ROW_INDEX_COL_WIDTH))
                    .h_full()
                    .px_2p5()
                    .flex()
                    .items_center()
                    .justify_end()
                    .flex_shrink_0()
                    .border_r_1()
                    .border_color(theme.border_subtle)
                    .text_xs()
                    .font_weight(FontWeight::SEMIBOLD)
                    .text_color(theme.text_muted)
                    .child("#"),
            )
            .children(headers.into_iter().enumerate().map(|(col_idx, header)| {
                let width = col_widths.get(col_idx).copied().unwrap_or(120.0);
                let is_sorted = sort_col == Some(col_idx);
                let is_numeric = numeric_cols.get(col_idx).copied().unwrap_or(false);
                let indicator = if is_sorted {
                    if sort_asc { " ▲" } else { " ▼" }
                } else {
                    ""
                };

                div()
                    .relative()
                    .w(px(width))
                    .h_full()
                    .flex_shrink_0()
                    .flex()
                    .flex_row()
                    .items_center()
                    .border_r_1()
                    .border_color(theme.border_subtle)
                    .child(
                        div()
                            .id(("col-header", col_idx))
                            .flex_1()
                            .min_w(px(0.0))
                            .h_full()
                            .px_2p5()
                            .flex()
                            .flex_row()
                            .items_center()
                            .when(is_numeric, |d| d.justify_end())
                            .gap_1()
                            .cursor_pointer()
                            .hover(|s| s.bg(theme.bg_header_hover))
                            .on_click(cx.listener(move |this, _, _, cx| {
                                this.toggle_sort_column(col_idx, cx);
                            }))
                            .child(
                                div()
                                    .truncate()
                                    .whitespace_nowrap()
                                    .text_xs()
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(if is_sorted {
                                        theme.text_accent
                                    } else {
                                        theme.text_secondary
                                    })
                                    .child(format!("{}{}", header, indicator)),
                            ),
                    )
                    .child(
                        div()
                            .id(("col-resize", col_idx))
                            .w(px(6.0))
                            .h_full()
                            .flex_shrink_0()
                            .cursor_col_resize()
                            .hover(|s| s.bg(theme.border_focus))
                            .on_mouse_down(
                                MouseButton::Left,
                                cx.listener(move |this, ev: &MouseDownEvent, _, cx| {
                                    let current_w =
                                        this.col_widths.get(col_idx).copied().unwrap_or(120.0);
                                    let start_x: f32 = ev.position.x.into();
                                    this.resizing_col = Some((col_idx, start_x, current_w));
                                    cx.stop_propagation();
                                }),
                            ),
                    )
            }))
    }

    fn render_scrollbar(&mut self, theme: Theme, cx: &mut Context<Self>) -> impl IntoElement {
        let state_ref = self.scroll_handle.0.borrow();
        let table_bounds = state_ref.base_handle.bounds();
        let scroll_top: f32 = state_ref.base_handle.offset().y.into();
        let content_height: f32 = state_ref
            .last_item_size
            .map(|s| s.contents.height.into())
            .unwrap_or(0.0);
        let base_handle = state_ref.base_handle.clone();
        drop(state_ref);

        let view_height: f32 = table_bounds.size.height.into();
        if view_height <= 1.0 || content_height <= view_height + 1.0 {
            return div().id("table-scrollbar-empty");
        }

        let max_scroll = (content_height - view_height).max(1.0);
        let ratio = (view_height / content_height).clamp(0.02, 1.0);
        let thumb_height = (view_height * ratio).clamp(SCROLLBAR_MIN_THUMB, view_height - 8.0);
        let track_travel = (view_height - thumb_height - 8.0).max(1.0);
        let scroll_pct = (-scroll_top / max_scroll).clamp(0.0, 1.0);
        let thumb_top = 4.0 + track_travel * scroll_pct;
        let entity = cx.entity();

        div()
            .id("table-scrollbar")
            .absolute()
            .top(px(thumb_top))
            .right(px(3.0))
            .w(px(SCROLLBAR_WIDTH))
            .h(px(thumb_height))
            .rounded_full()
            .bg(theme.scrollbar_thumb)
            .hover(|s| s.bg(theme.scrollbar_thumb_hover))
            .cursor_pointer()
            .child(
                canvas(
                    |_, _, _| (),
                    move |thumb_bounds, _, window, _| {
                        window.on_mouse_event({
                            let entity = entity.clone();
                            move |ev: &MouseDownEvent, _, _, cx| {
                                if !thumb_bounds.contains(&ev.position) {
                                    return;
                                }
                                let click_offset: f32 =
                                    (ev.position.y - thumb_bounds.origin.y).into();
                                entity.update(cx, |this, _| {
                                    this.dragging_scrollbar = Some(click_offset);
                                });
                            }
                        });
                        window.on_mouse_event({
                            let entity = entity.clone();
                            move |_: &MouseUpEvent, _, _, cx| {
                                entity.update(cx, |this, _| {
                                    this.dragging_scrollbar = None;
                                });
                            }
                        });
                        window.on_mouse_event({
                            let entity = entity.clone();
                            let base_handle = base_handle.clone();
                            move |ev: &MouseMoveEvent, _, _, cx| {
                                if !ev.dragging() {
                                    return;
                                }
                                let Some(grab_offset) = entity.read(cx).dragging_scrollbar else {
                                    return;
                                };
                                let rel_y: f32 =
                                    (ev.position.y - table_bounds.origin.y).into();
                                let new_thumb_top =
                                    (rel_y - grab_offset - 4.0).clamp(0.0, track_travel);
                                let pct = (new_thumb_top / track_travel).clamp(0.0, 1.0);
                                let new_scroll_y = -(pct * max_scroll);
                                base_handle.set_offset(point(px(0.0), px(new_scroll_y)));
                                cx.notify(entity.entity_id());
                            }
                        });
                    },
                )
                .size_full(),
            )
    }

    fn render_table(&mut self, theme: Theme, cx: &mut Context<Self>) -> impl IntoElement {
        let visible_count = self.state.visible_count();
        let total_w = self.total_table_width();

        div()
            .flex_1()
            .min_w(px(0.0))
            .min_h(px(0.0))
            .relative()
            .flex()
            .flex_col()
            .bg(theme.bg_surface)
            .child(
                div()
                    .id("table-hscroll")
                    .flex_1()
                    .min_w(px(0.0))
                    .min_h(px(0.0))
                    .overflow_x_scroll()
                    .track_scroll(&self.h_scroll_handle)
                    .flex()
                    .flex_col()
                    .child(
                        div()
                            .flex()
                            .flex_col()
                            .flex_1()
                            .min_h(px(0.0))
                            .w(px(total_w))
                            .min_w_full()
                            .child(self.render_table_header(theme, cx))
                            .child(if visible_count == 0 {
                                div()
                                    .flex_1()
                                    .flex()
                                    .items_center()
                                    .justify_center()
                                    .p_8()
                                    .text_sm()
                                    .text_color(theme.text_muted)
                                    .child(if self.state.table.row_count() == 0 {
                                        "No CSV file loaded. Click \"Open CSV...\" to load a file."
                                    } else {
                                        "No rows match the current search and filter criteria."
                                    })
                                    .into_any_element()
                            } else {
                                div()
                                    .relative()
                                    .flex_1()
                                    .min_h(px(0.0))
                                    .w(px(total_w))
                                    .min_w_full()
                                    .child(
                                        uniform_list(
                                            "csv-virtual-rows",
                                            visible_count,
                                            cx.processor(
                                                move |this, range: Range<usize>, _window, cx| {
                                                    let theme = Theme::for_mode(this.theme_mode);
                                                    let filter_col = this.state.table.filter_col;
                                                    let selected_vis =
                                                        this.state.selected_visible_row;
                                                    let mut items =
                                                        Vec::with_capacity(range.len());

                                                    for vis_idx in range {
                                                        let Some(&data_idx) =
                                                            this.state.visible_indices.get(vis_idx)
                                                        else {
                                                            continue;
                                                        };
                                                        let Some(row) =
                                                            this.state.table.rows.get(data_idx)
                                                        else {
                                                            continue;
                                                        };
                                                        let is_selected =
                                                            selected_vis == Some(vis_idx);
                                                        let bg = if is_selected {
                                                            theme.bg_row_selected
                                                        } else if vis_idx % 2 == 1 {
                                                            theme.bg_surface_alt
                                                        } else {
                                                            theme.bg_surface
                                                        };

                                                        let row_el = div()
                                                            .id(("csv-row", vis_idx))
                                                            .h(px(ROW_HEIGHT))
                                                            .w_full()
                                                            .flex()
                                                            .flex_row()
                                                            .items_center()
                                                            .bg(bg)
                                                            .border_b_1()
                                                            .border_color(theme.border_subtle)
                                                            .when(is_selected, |d| {
                                                                d.border_l_2()
                                                                    .border_color(theme.bg_primary)
                                                            })
                                                            .hover(|s| {
                                                                if is_selected {
                                                                    s
                                                                } else {
                                                                    s.bg(theme.bg_row_hover)
                                                                }
                                                            })
                                                            .cursor_pointer()
                                                            .on_click(cx.listener(
                                                                move |this, _, window, cx| {
                                                                    this.state
                                                                        .select_visible_row(
                                                                            vis_idx,
                                                                        );
                                                                    this.focus_handle
                                                                        .focus(window);
                                                                    cx.notify();
                                                                },
                                                            ))
                                                            .child(
                                                                div()
                                                                    .w(px(ROW_INDEX_COL_WIDTH))
                                                                    .h_full()
                                                                    .px_2p5()
                                                                    .flex()
                                                                    .items_center()
                                                                    .justify_end()
                                                                    .flex_shrink_0()
                                                                    .border_r_1()
                                                                    .border_color(
                                                                        theme.border_subtle,
                                                                    )
                                                                    .text_xs()
                                                                    .text_color(theme.text_muted)
                                                                    .child(format!(
                                                                        "{}",
                                                                        data_idx + 1
                                                                    )),
                                                            )
                                                            .children(
                                                                row.iter().enumerate().map(
                                                                    |(col_idx, cell)| {
                                                                        let width = this
                                                                            .col_widths
                                                                            .get(col_idx)
                                                                            .copied()
                                                                            .unwrap_or(120.0);
                                                                        let is_num = this
                                                                            .state
                                                                            .table
                                                                            .numeric_cols
                                                                            .get(col_idx)
                                                                            .copied()
                                                                            .unwrap_or(false);
                                                                        let is_status = filter_col
                                                                            == Some(col_idx);

                                                                        let cell_div = div()
                                                                            .w(px(width))
                                                                            .h_full()
                                                                            .px_2p5()
                                                                            .flex()
                                                                            .items_center()
                                                                            .flex_shrink_0()
                                                                            .overflow_hidden()
                                                                            .border_r_1()
                                                                            .border_color(
                                                                                theme.border_subtle,
                                                                            );

                                                                        if is_status
                                                                            && !cell.is_empty()
                                                                        {
                                                                            let (pill_bg, pill_fg) =
                                                                                theme.status_badge(
                                                                                    cell,
                                                                                );
                                                                            cell_div.child(
                                                                                div()
                                                                                    .px_2()
                                                                                    .py_0p5()
                                                                                    .rounded_full()
                                                                                    .bg(pill_bg)
                                                                                    .text_xs()
                                                                                    .font_weight(
                                                                                        FontWeight::MEDIUM,
                                                                                    )
                                                                                    .text_color(
                                                                                        pill_fg,
                                                                                    )
                                                                                    .whitespace_nowrap()
                                                                                    .child(
                                                                                        SharedString::from(
                                                                                            cell.clone(),
                                                                                        ),
                                                                                    ),
                                                                            )
                                                                        } else {
                                                                            let text_color = if col_idx
                                                                                == 0
                                                                            {
                                                                                theme.text_primary
                                                                            } else if is_num {
                                                                                theme.text_primary
                                                                            } else {
                                                                                theme.text_secondary
                                                                            };
                                                                            cell_div
                                                                                .when(is_num, |d| {
                                                                                    d.justify_end()
                                                                                })
                                                                                .child(
                                                                                    div()
                                                                                        .truncate()
                                                                                        .whitespace_nowrap()
                                                                                        .text_xs()
                                                                                        .when(
                                                                                            col_idx
                                                                                                == 0
                                                                                                || is_num,
                                                                                            |d| {
                                                                                                d.font_weight(
                                                                                                    FontWeight::MEDIUM,
                                                                                                )
                                                                                            },
                                                                                        )
                                                                                        .text_color(
                                                                                            text_color,
                                                                                        )
                                                                                        .child(
                                                                                            SharedString::from(
                                                                                                cell.clone(),
                                                                                            ),
                                                                                        ),
                                                                                )
                                                                        }
                                                                    },
                                                                ),
                                                            );
                                                        items.push(row_el);
                                                    }
                                                    items
                                                },
                                            ),
                                        )
                                        .size_full()
                                        .track_scroll(self.scroll_handle.clone()),
                                    )
                                    .into_any_element()
                            }),
                    ),
            )
            .child(self.render_scrollbar(theme, cx))
    }

    fn render_inspector(&mut self, theme: Theme) -> impl IntoElement {
        let selected = self.state.selected_row().map(|(data_idx, row)| {
            let pairs: Vec<(String, String, bool)> = self
                .state
                .table
                .headers
                .iter()
                .enumerate()
                .map(|(i, h)| {
                    let val = row.get(i).cloned().unwrap_or_default();
                    let is_status = self.state.table.filter_col == Some(i);
                    (h.clone(), val, is_status)
                })
                .collect();
            (data_idx, pairs)
        });

        let total_rows = format_number_with_commas(self.state.table.row_count());

        div()
            .w(px(INSPECTOR_WIDTH))
            .h_full()
            .flex_shrink_0()
            .flex()
            .flex_col()
            .bg(theme.bg_inspector)
            .border_l_1()
            .border_color(theme.border)
            .child(
                div()
                    .h(px(HEADER_HEIGHT))
                    .px_3p5()
                    .flex()
                    .flex_row()
                    .items_center()
                    .justify_between()
                    .flex_shrink_0()
                    .bg(theme.bg_header)
                    .border_b_1()
                    .border_color(theme.border)
                    .child(
                        div()
                            .text_xs()
                            .font_weight(FontWeight::BOLD)
                            .text_color(theme.text_primary)
                            .child("ROW INSPECTOR"),
                    )
                    .when_some(selected.as_ref(), |el, (data_idx, _)| {
                        el.child(
                            div()
                                .text_xs()
                                .font_weight(FontWeight::MEDIUM)
                                .text_color(theme.text_muted)
                                .child(format!(
                                    "Row #{} / {}",
                                    format_number_with_commas(data_idx + 1),
                                    total_rows
                                )),
                        )
                    }),
            )
            .child(match selected {
                Some((_, pairs)) => div()
                    .id("inspector-scroll")
                    .flex_1()
                    .min_h(px(0.0))
                    .overflow_y_scroll()
                    .track_scroll(&self.inspector_scroll_handle)
                    .p_3()
                    .flex()
                    .flex_col()
                    .gap_2()
                    .children(pairs.into_iter().map(|(col, val, is_status)| {
                        let card = div()
                            .p_2p5()
                            .rounded_md()
                            .bg(theme.bg_inspector_card)
                            .border_1()
                            .border_color(theme.border_subtle)
                            .flex()
                            .flex_col()
                            .gap_1()
                            .child(
                                div()
                                    .text_xs()
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(theme.text_muted)
                                    .child(col),
                            );

                        if is_status && !val.is_empty() {
                            let (pill_bg, pill_fg) = theme.status_badge(&val);
                            card.child(
                                div().flex().child(
                                    div()
                                        .px_2p5()
                                        .py_0p5()
                                        .rounded_full()
                                        .bg(pill_bg)
                                        .text_xs()
                                        .font_weight(FontWeight::SEMIBOLD)
                                        .text_color(pill_fg)
                                        .child(val),
                                ),
                            )
                        } else if val.is_empty() {
                            card.child(
                                div()
                                    .text_sm()
                                    .text_color(theme.text_muted)
                                    .child("(empty)"),
                            )
                        } else {
                            card.child(
                                div()
                                    .text_sm()
                                    .text_color(theme.text_primary)
                                    .child(val),
                            )
                        }
                    }))
                    .into_any_element(),
                None => div()
                    .flex_1()
                    .flex()
                    .items_center()
                    .justify_center()
                    .p_6()
                    .text_xs()
                    .text_color(theme.text_muted)
                    .child("Select a row to inspect all column values.")
                    .into_any_element(),
            })
    }

    fn render_footer(&self, theme: Theme) -> impl IntoElement {
        div()
            .h(px(28.0))
            .px_4()
            .flex_shrink_0()
            .flex()
            .flex_row()
            .items_center()
            .justify_between()
            .bg(theme.bg_footer)
            .border_t_1()
            .border_color(theme.border_subtle)
            .text_xs()
            .text_color(theme.text_muted)
            .child(
                div()
                    .truncate()
                    .whitespace_nowrap()
                    .child(self.status_message.clone()),
            )
            .child(
                div()
                    .flex_shrink_0()
                    .ml_4()
                    .child("↑/↓ Select row  ·  Click header to sort  ·  Drag header edge to resize  ·  ⌘F Search"),
            )
    }
}

impl Render for CsvLensApp {
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let theme = Theme::for_mode(self.theme_mode);

        div()
            .id("csvlens-root")
            .track_focus(&self.focus_handle)
            .on_key_down(cx.listener(Self::handle_root_key_down))
            .on_mouse_move(cx.listener(|this, ev: &MouseMoveEvent, _, cx| {
                if let Some((col_idx, start_x, start_w)) = this.resizing_col {
                    if ev.dragging() {
                        let cur_x: f32 = ev.position.x.into();
                        let next_w = (start_w + (cur_x - start_x)).clamp(MIN_COL_WIDTH, MAX_COL_WIDTH);
                        if let Some(slot) = this.col_widths.get_mut(col_idx) {
                            *slot = next_w;
                            cx.notify();
                        }
                    } else {
                        this.resizing_col = None;
                    }
                }
            }))
            .on_mouse_up(
                MouseButton::Left,
                cx.listener(|this, _, _, _| {
                    this.resizing_col = None;
                }),
            )
            .size_full()
            .flex()
            .flex_col()
            .bg(theme.bg_app)
            .text_color(theme.text_primary)
            .child(self.render_toolbar(theme, cx))
            .child(self.render_filter_bar(theme, cx))
            .child(
                div()
                    .flex_1()
                    .min_h(px(0.0))
                    .min_w(px(0.0))
                    .flex()
                    .flex_row()
                    .child(self.render_table(theme, cx))
                    .when(self.show_inspector, |el| el.child(self.render_inspector(theme))),
            )
            .child(self.render_footer(theme))
    }
}

fn capitalize(s: &str) -> String {
    let mut chars = s.chars();
    match chars.next() {
        None => String::new(),
        Some(first) => first.to_uppercase().collect::<String>() + chars.as_str(),
    }
}
