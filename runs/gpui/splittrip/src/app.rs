use crate::model::{
    Category, Expense, PersonBalance, SplitMode, Transfer, TripData, equal_split_shares,
    format_jpy, format_signed_jpy, parse_jpy,
};
use crate::text_input::{TextInput, TextInputEvent};
use crate::theme::{AppTheme, Palette, TabularNumsExt, ThemeMode};
use gpui::{
    App, ClipboardItem, Context, Entity, FocusHandle, Focusable, FontWeight, KeyBinding,
    MouseButton, SharedString, Subscription, Window, actions, div, prelude::*, px, relative,
};
use std::collections::{BTreeMap, BTreeSet};
use std::path::PathBuf;
use std::time::Duration;

actions!(splittrip_app, [CloseModal, QuitApp]);

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
enum ModalSplitTab {
    Equal,
    Custom,
}

struct ExpenseModal {
    editing_id: Option<u64>,
    description_input: Entity<TextInput>,
    amount_input: Entity<TextInput>,
    category: Category,
    payer: String,
    payer_dropdown_open: bool,
    split_tab: ModalSplitTab,
    equal_selected: BTreeSet<String>,
    custom_inputs: BTreeMap<String, Entity<TextInput>>,
    error: Option<String>,
    _subscriptions: Vec<Subscription>,
}

pub struct SplitTripApp {
    storage_path: PathBuf,
    trip: TripData,
    theme_mode: ThemeMode,
    focus_handle: FocusHandle,

    // Participants UI
    participant_input: Entity<TextInput>,
    participant_error: Option<String>,

    // Expense filters
    filter_category: Option<Category>,
    filter_payer: Option<String>,
    payer_filter_open: bool,

    // Modal state
    modal: Option<ExpenseModal>,

    // Copy feedback state
    copied_feedback: bool,
    copy_generation: u64,

    // Status message (e.g. save/reset notice)
    status_notice: Option<String>,
    notice_generation: u64,

    _subscriptions: Vec<Subscription>,
}

impl Focusable for SplitTripApp {
    fn focus_handle(&self, _: &App) -> FocusHandle {
        self.focus_handle.clone()
    }
}

impl SplitTripApp {
    pub fn bind_keys(cx: &mut App) {
        TextInput::bind_keys(cx);
        cx.bind_keys([
            KeyBinding::new("escape", CloseModal, None),
            KeyBinding::new("cmd-q", QuitApp, None),
        ]);
    }

    pub fn new(storage_path: PathBuf, cx: &mut Context<Self>) -> Self {
        let trip = TripData::load_or_seed(&storage_path);
        Self::with_trip(storage_path, trip, ThemeMode::Light, cx)
    }

    pub fn with_trip(
        storage_path: PathBuf,
        trip: TripData,
        theme_mode: ThemeMode,
        cx: &mut Context<Self>,
    ) -> Self {
        cx.set_global(AppTheme(theme_mode));
        let participant_input = cx.new(|cx| TextInput::new(cx, "Add person..."));

        let sub = cx.subscribe(&participant_input, |this, _, event, cx| match event {
            TextInputEvent::Changed => {
                if this.participant_error.is_some() {
                    this.participant_error = None;
                    cx.notify();
                }
            }
            TextInputEvent::Submitted => {
                this.submit_add_participant_without_window(cx);
            }
        });

        Self {
            storage_path,
            trip,
            theme_mode,
            focus_handle: cx.focus_handle(),
            participant_input,
            participant_error: None,
            filter_category: None,
            filter_payer: None,
            payer_filter_open: false,
            modal: None,
            copied_feedback: false,
            copy_generation: 0,
            status_notice: None,
            notice_generation: 0,
            _subscriptions: vec![sub],
        }
    }

    pub fn set_theme(&mut self, mode: ThemeMode, cx: &mut Context<Self>) {
        self.theme_mode = mode;
        cx.set_global(AppTheme(mode));
        cx.notify();
    }

    fn toggle_theme(&mut self, cx: &mut Context<Self>) {
        self.set_theme(self.theme_mode.toggle(), cx);
    }

    fn persist(&mut self) {
        if let Err(err) = self.trip.save(&self.storage_path) {
            self.status_notice = Some(err);
        }
    }

    fn show_notice(&mut self, msg: impl Into<String>, cx: &mut Context<Self>) {
        self.status_notice = Some(msg.into());
        self.notice_generation += 1;
        let generation = self.notice_generation;
        cx.notify();
        cx.spawn(async move |this, cx| {
            cx.background_executor()
                .timer(Duration::from_millis(2600))
                .await;
            let _ = this.update(cx, |this, cx| {
                if this.notice_generation == generation {
                    this.status_notice = None;
                    cx.notify();
                }
            });
        })
        .detach();
    }

    fn reset_sample(&mut self, cx: &mut Context<Self>) {
        self.trip = TripData::seeded_kyoto();
        self.filter_category = None;
        self.filter_payer = None;
        self.payer_filter_open = false;
        self.participant_error = None;
        self.modal = None;
        self.persist();
        self.show_notice("Reset to Kyoto Weekend sample trip", cx);
    }

    fn submit_add_participant_without_window(&mut self, cx: &mut Context<Self>) {
        let name = self.participant_input.read(cx).text().to_string();
        match self.trip.add_participant(&name) {
            Ok(added) => {
                self.participant_error = None;
                self.participant_input
                    .update(cx, |input, cx| input.set_text("", cx));
                self.persist();
                self.show_notice(format!("Added {added}"), cx);
            }
            Err(err) => {
                self.participant_error = Some(err);
                cx.notify();
            }
        }
    }

    fn submit_add_participant(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        let name = self.participant_input.read(cx).text().to_string();
        match self.trip.add_participant(&name) {
            Ok(added) => {
                self.participant_error = None;
                self.participant_input
                    .update(cx, |input, cx| input.clear(window, cx));
                self.persist();
                self.show_notice(format!("Added {added}"), cx);
            }
            Err(err) => {
                self.participant_error = Some(err);
                cx.notify();
            }
        }
    }

    fn remove_participant(&mut self, name: &str, cx: &mut Context<Self>) {
        match self.trip.remove_participant(name) {
            Ok(()) => {
                if self.filter_payer.as_deref() == Some(name) {
                    self.filter_payer = None;
                }
                self.participant_error = None;
                self.persist();
                self.show_notice(format!("Removed {name}"), cx);
            }
            Err(err) => {
                self.participant_error = Some(err);
                cx.notify();
            }
        }
    }

    fn delete_expense(&mut self, id: u64, cx: &mut Context<Self>) {
        if self.trip.delete_expense(id) {
            self.persist();
            self.show_notice("Expense deleted", cx);
        }
    }

    fn copy_settlement_summary(&mut self, cx: &mut Context<Self>) {
        let summary = self.trip.settlement_summary_text();
        cx.write_to_clipboard(ClipboardItem::new_string(summary));
        self.copied_feedback = true;
        self.copy_generation += 1;
        let generation = self.copy_generation;
        cx.notify();
        cx.spawn(async move |this, cx| {
            cx.background_executor()
                .timer(Duration::from_millis(2400))
                .await;
            let _ = this.update(cx, |this, cx| {
                if this.copy_generation == generation {
                    this.copied_feedback = false;
                    cx.notify();
                }
            });
        })
        .detach();
    }

    fn open_add_modal(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        let default_payer = self
            .trip
            .participants
            .first()
            .cloned()
            .unwrap_or_default();
        let all_members: BTreeSet<String> = self.trip.participants.iter().cloned().collect();
        self.open_modal_internal(
            None,
            "",
            "",
            Category::Food,
            default_payer,
            ModalSplitTab::Equal,
            all_members,
            BTreeMap::new(),
            Some(window),
            cx,
        );
    }

    fn open_edit_modal(&mut self, expense: &Expense, window: &mut Window, cx: &mut Context<Self>) {
        let (tab, equal_selected, custom_values) = match &expense.split {
            SplitMode::Equal(members) => (
                ModalSplitTab::Equal,
                members.iter().cloned().collect(),
                expense.shares(),
            ),
            SplitMode::Custom(map) => (
                ModalSplitTab::Custom,
                self.trip.participants.iter().cloned().collect(),
                map.clone(),
            ),
        };
        self.open_modal_internal(
            Some(expense.id),
            &expense.description,
            &expense.amount.to_string(),
            expense.category,
            expense.payer.clone(),
            tab,
            equal_selected,
            custom_values,
            Some(window),
            cx,
        );
    }

    #[allow(clippy::too_many_arguments)]
    fn open_modal_internal(
        &mut self,
        editing_id: Option<u64>,
        description: &str,
        amount_str: &str,
        category: Category,
        payer: String,
        split_tab: ModalSplitTab,
        equal_selected: BTreeSet<String>,
        custom_values: BTreeMap<String, i64>,
        window: Option<&mut Window>,
        cx: &mut Context<Self>,
    ) {
        let description_owned = description.to_string();
        let amount_owned = amount_str.to_string();
        let description_input = cx.new(move |cx| {
            TextInput::new(cx, "e.g., Kaiseki dinner at Pontocho").with_value(description_owned)
        });
        let amount_input = cx.new(move |cx| {
            TextInput::new(cx, "0")
                .with_prefix("¥")
                .numeric_only()
                .with_value(amount_owned)
        });

        let mut subs = Vec::new();
        subs.push(cx.subscribe(&description_input, |this, _, event, cx| {
            if let TextInputEvent::Changed = event
                && let Some(modal) = &mut this.modal
                && modal.error.is_some()
            {
                modal.error = None;
                cx.notify();
            }
        }));
        subs.push(cx.subscribe(&amount_input, |this, _, event, cx| {
            if let TextInputEvent::Changed = event {
                if let Some(modal) = &mut this.modal {
                    modal.error = None;
                }
                cx.notify();
            }
        }));

        let mut custom_inputs = BTreeMap::new();
        for person in &self.trip.participants {
            let initial = custom_values
                .get(person)
                .copied()
                .filter(|&v| v > 0)
                .map(|v| v.to_string())
                .unwrap_or_default();
            let input = cx.new(|cx| {
                TextInput::new(cx, "0")
                    .with_prefix("¥")
                    .numeric_only()
                    .with_value(initial)
            });
            subs.push(cx.subscribe(&input, |this, _, event, cx| {
                if let TextInputEvent::Changed = event {
                    if let Some(modal) = &mut this.modal {
                        modal.error = None;
                    }
                    cx.notify();
                }
            }));
            custom_inputs.insert(person.clone(), input);
        }

        if let Some(win) = window {
            let focus = description_input.read(cx).focus_handle(cx);
            win.focus(&focus);
        }

        self.payer_filter_open = false;
        self.modal = Some(ExpenseModal {
            editing_id,
            description_input,
            amount_input,
            category,
            payer,
            payer_dropdown_open: false,
            split_tab,
            equal_selected,
            custom_inputs,
            error: None,
            _subscriptions: subs,
        });
        cx.notify();
    }

    fn close_modal(&mut self, _: &CloseModal, _window: &mut Window, cx: &mut Context<Self>) {
        if self.modal.is_some() || self.payer_filter_open {
            self.modal = None;
            self.payer_filter_open = false;
            cx.notify();
        }
    }

    fn quit_app(&mut self, _: &QuitApp, _window: &mut Window, cx: &mut Context<Self>) {
        cx.quit();
    }

    fn fill_custom_equally(&mut self, cx: &mut Context<Self>) {
        let Some(modal) = &self.modal else {
            return;
        };
        let amount = parse_jpy(modal.amount_input.read(cx).text()).unwrap_or(0);
        if amount <= 0 {
            return;
        }
        let shares = equal_split_shares(amount, &self.trip.participants);
        let updates: Vec<(Entity<TextInput>, String)> = modal
            .custom_inputs
            .iter()
            .map(|(person, input)| {
                let val = shares.get(person).copied().unwrap_or(0);
                (input.clone(), val.to_string())
            })
            .collect();
        for (input, val) in updates {
            input.update(cx, |inp, cx| inp.set_text(val, cx));
        }
        cx.notify();
    }

    fn save_modal(&mut self, cx: &mut Context<Self>) {
        let Some(modal) = &self.modal else {
            return;
        };
        let editing_id = modal.editing_id;
        let description = modal.description_input.read(cx).text().to_string();
        let amount_raw = modal.amount_input.read(cx).text().to_string();
        let category = modal.category;
        let payer = modal.payer.clone();
        let split_tab = modal.split_tab;
        let equal_selected = modal.equal_selected.clone();
        let custom_raws: Vec<(String, String)> = modal
            .custom_inputs
            .iter()
            .map(|(person, input)| (person.clone(), input.read(cx).text().trim().to_string()))
            .collect();

        let amount = match parse_jpy(&amount_raw) {
            Ok(v) if v > 0 => v,
            Ok(_) => {
                if let Some(m) = &mut self.modal {
                    m.error = Some("Amount must be greater than ¥0.".to_string());
                }
                cx.notify();
                return;
            }
            Err(err) => {
                if let Some(m) = &mut self.modal {
                    m.error = Some(err);
                }
                cx.notify();
                return;
            }
        };

        let split = match split_tab {
            ModalSplitTab::Equal => {
                let ordered: Vec<String> = self
                    .trip
                    .participants
                    .iter()
                    .filter(|p| equal_selected.contains(*p))
                    .cloned()
                    .collect();
                SplitMode::Equal(ordered)
            }
            ModalSplitTab::Custom => {
                let mut map = BTreeMap::new();
                for (person, raw) in custom_raws {
                    if raw.is_empty() {
                        continue;
                    }
                    match parse_jpy(&raw) {
                        Ok(v) => {
                            if v > 0 {
                                map.insert(person, v);
                            }
                        }
                        Err(err) => {
                            if let Some(m) = &mut self.modal {
                                m.error = Some(format!("{person}: {err}"));
                            }
                            cx.notify();
                            return;
                        }
                    }
                }
                SplitMode::Custom(map)
            }
        };

        let result = match editing_id {
            Some(id) => self
                .trip
                .update_expense(id, &description, amount, category, &payer, split)
                .map(|()| "Expense updated"),
            None => self
                .trip
                .add_expense(&description, amount, category, &payer, split)
                .map(|_| "Expense added"),
        };

        match result {
            Ok(msg) => {
                self.modal = None;
                self.persist();
                self.show_notice(msg, cx);
            }
            Err(err) => {
                if let Some(m) = &mut self.modal {
                    m.error = Some(err);
                }
                cx.notify();
            }
        }
    }

    fn participant_index(&self, name: &str) -> usize {
        self.trip
            .participants
            .iter()
            .position(|p| p == name)
            .unwrap_or(0)
    }

    fn filtered_expenses(&self) -> Vec<Expense> {
        self.trip
            .expenses
            .iter()
            .filter(|e| {
                self.filter_category.is_none_or(|c| e.category == c)
                    && self.filter_payer.as_deref().is_none_or(|p| e.payer == p)
            })
            .cloned()
            .collect()
    }

    fn render_avatar(&self, name: &str, size_px: f32) -> gpui::Div {
        let idx = self.participant_index(name);
        let (bg, fg) = Palette::avatar_colors(self.theme_mode, idx);
        let initial = name
            .chars()
            .next()
            .map(|c| c.to_uppercase().to_string())
            .unwrap_or_else(|| "?".to_string());
        div()
            .size(px(size_px))
            .rounded_full()
            .bg(bg)
            .text_color(fg)
            .font_weight(FontWeight::SEMIBOLD)
            .text_size(px((size_px * 0.48).max(10.0)))
            .flex()
            .items_center()
            .justify_center()
            .flex_shrink_0()
            .child(initial)
    }

    fn render_header(&self, p: Palette, cx: &mut Context<Self>) -> impl IntoElement {
        let total = self.trip.total_spend();
        let expense_count = self.trip.expenses.len();
        let people_count = self.trip.participants.len();
        let is_dark = self.theme_mode.is_dark();

        div()
            .w_full()
            .h(px(64.0))
            .px_6()
            .bg(p.bg_card)
            .border_b_1()
            .border_color(p.border)
            .flex()
            .flex_row()
            .items_center()
            .justify_between()
            .gap_4()
            .flex_shrink_0()
            // Brand + Trip Title
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_3()
                    .child(
                        div()
                            .size(px(34.0))
                            .rounded_lg()
                            .bg(p.accent)
                            .text_color(p.text_on_accent)
                            .font_weight(FontWeight::BOLD)
                            .text_size(px(16.0))
                            .flex()
                            .items_center()
                            .justify_center()
                            .child("¥"),
                    )
                    .child(
                        div()
                            .flex()
                            .flex_col()
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_2()
                                    .child(
                                        div()
                                            .text_size(px(16.0))
                                            .font_weight(FontWeight::BOLD)
                                            .text_color(p.text_primary)
                                            .child(self.trip.title.clone()),
                                    )
                                    .child(
                                        div()
                                            .px_1p5()
                                            .py(px(1.0))
                                            .rounded_sm()
                                            .bg(p.bg_subtle)
                                            .border_1()
                                            .border_color(p.border)
                                            .text_size(px(10.5))
                                            .font_weight(FontWeight::SEMIBOLD)
                                            .text_color(p.text_secondary)
                                            .child(self.trip.currency.clone()),
                                    ),
                            )
                            .child(
                                div()
                                    .text_size(px(11.5))
                                    .text_color(p.text_muted)
                                    .child("splittrip · offline group expense splitter"),
                            ),
                    ),
            )
            // Summary metrics strip
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_3()
                    .when_some(self.status_notice.clone(), |el, notice| {
                        el.child(
                            div()
                                .px_2p5()
                                .py_1()
                                .rounded_full()
                                .bg(p.positive_soft)
                                .text_color(p.positive)
                                .text_size(px(12.0))
                                .font_weight(FontWeight::MEDIUM)
                                .child(notice),
                        )
                    })
                    .child(
                        div()
                            .px_3()
                            .py_1p5()
                            .rounded_lg()
                            .bg(p.bg_subtle)
                            .border_1()
                            .border_color(p.border)
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_3()
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_1p5()
                                    .child(
                                        div()
                                            .text_size(px(11.5))
                                            .text_color(p.text_muted)
                                            .child("Total"),
                                    )
                                    .child(
                                        div()
                                            .text_size(px(14.0))
                                            .font_weight(FontWeight::BOLD)
                                            .tabular_nums()
                                            .text_color(p.text_primary)
                                            .child(format_jpy(total)),
                                    ),
                            )
                            .child(div().w(px(1.0)).h(px(14.0)).bg(p.border_strong))
                            .child(
                                div()
                                    .text_size(px(12.0))
                                    .tabular_nums()
                                    .text_color(p.text_secondary)
                                    .child(format!("{expense_count} expenses · {people_count} people")),
                            ),
                    ),
            )
            // Controls: Theme toggle, Reset Sample, + Add Expense
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_2()
                    // Light / Dark segmented toggle
                    .child(
                        div()
                            .id("theme-toggle")
                            .p(px(2.0))
                            .rounded_md()
                            .bg(p.bg_subtle)
                            .border_1()
                            .border_color(p.border)
                            .flex()
                            .flex_row()
                            .items_center()
                            .cursor_pointer()
                            .on_click(cx.listener(|this, _, _, cx| this.toggle_theme(cx)))
                            .child(
                                div()
                                    .px_2p5()
                                    .py_1()
                                    .rounded(px(4.0))
                                    .text_size(px(12.0))
                                    .font_weight(if !is_dark {
                                        FontWeight::SEMIBOLD
                                    } else {
                                        FontWeight::MEDIUM
                                    })
                                    .bg(if !is_dark { p.bg_card } else { p.bg_subtle })
                                    .text_color(if !is_dark {
                                        p.text_primary
                                    } else {
                                        p.text_muted
                                    })
                                    .child("Light"),
                            )
                            .child(
                                div()
                                    .px_2p5()
                                    .py_1()
                                    .rounded(px(4.0))
                                    .text_size(px(12.0))
                                    .font_weight(if is_dark {
                                        FontWeight::SEMIBOLD
                                    } else {
                                        FontWeight::MEDIUM
                                    })
                                    .bg(if is_dark { p.bg_card } else { p.bg_subtle })
                                    .text_color(if is_dark {
                                        p.text_primary
                                    } else {
                                        p.text_muted
                                    })
                                    .child("Dark"),
                            ),
                    )
                    // Reset Sample
                    .child(
                        div()
                            .id("reset-sample-btn")
                            .h(px(34.0))
                            .px_3()
                            .rounded_md()
                            .bg(p.bg_card)
                            .border_1()
                            .border_color(p.border_strong)
                            .hover(|s| s.bg(p.bg_hover))
                            .cursor_pointer()
                            .flex()
                            .items_center()
                            .text_size(px(12.5))
                            .font_weight(FontWeight::MEDIUM)
                            .text_color(p.text_secondary)
                            .on_click(cx.listener(|this, _, _, cx| this.reset_sample(cx)))
                            .child("Reset Sample"),
                    )
                    // Primary + Add Expense CTA
                    .child(
                        div()
                            .id("add-expense-btn")
                            .h(px(34.0))
                            .px_3p5()
                            .rounded_md()
                            .bg(p.accent)
                            .hover(|s| s.bg(p.accent_hover))
                            .cursor_pointer()
                            .flex()
                            .items_center()
                            .gap_1()
                            .text_size(px(13.0))
                            .font_weight(FontWeight::SEMIBOLD)
                            .text_color(p.text_on_accent)
                            .on_click(cx.listener(|this, _, window, cx| {
                                this.open_add_modal(window, cx);
                            }))
                            .child("+ Add Expense"),
                    ),
            )
    }

    fn render_participants_card(&self, p: Palette, cx: &mut Context<Self>) -> impl IntoElement {
        let chips: Vec<_> = self
            .trip
            .participants
            .iter()
            .enumerate()
            .map(|(idx, name)| {
                let removable = self.trip.can_remove_participant(name);
                let name_owned = name.clone();
                let name_for_remove = name.clone();
                let mut chip = div()
                    .h(px(30.0))
                    .pl_1p5()
                    .pr(if removable { px(6.0) } else { px(10.0) })
                    .rounded_full()
                    .bg(p.bg_subtle)
                    .border_1()
                    .border_color(p.border)
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_1p5()
                    .child(self.render_avatar(&name_owned, 20.0))
                    .child(
                        div()
                            .text_size(px(12.5))
                            .font_weight(FontWeight::MEDIUM)
                            .text_color(p.text_primary)
                            .child(name_owned),
                    );

                if removable {
                    chip = chip.child(
                        div()
                            .id(("remove-person", idx))
                            .size(px(18.0))
                            .rounded_full()
                            .hover(|s| s.bg(p.negative_soft).text_color(p.negative))
                            .cursor_pointer()
                            .flex()
                            .items_center()
                            .justify_center()
                            .text_size(px(12.0))
                            .text_color(p.text_muted)
                            .on_click(cx.listener(move |this, _, _, cx| {
                                this.remove_participant(&name_for_remove, cx);
                            }))
                            .child("×"),
                    );
                }
                chip
            })
            .collect();

        div()
            .w_full()
            .p_4()
            .rounded_xl()
            .bg(p.bg_card)
            .border_1()
            .border_color(p.border)
            .shadow_sm()
            .flex()
            .flex_col()
            .gap_3()
            .flex_shrink_0()
            // Top bar: label + inline add input
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .justify_between()
                    .gap_3()
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_2()
                            .child(
                                div()
                                    .text_size(px(14.0))
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(p.text_primary)
                                    .child("Participants"),
                            )
                            .child(
                                div()
                                    .px_2()
                                    .py(px(1.0))
                                    .rounded_full()
                                    .bg(p.bg_subtle)
                                    .text_size(px(11.5))
                                    .tabular_nums()
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(p.text_secondary)
                                    .child(format!("{}", self.trip.participants.len())),
                            ),
                    )
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_2()
                            .child(div().w(px(180.0)).child(self.participant_input.clone()))
                            .child(
                                div()
                                    .id("add-participant-btn")
                                    .h(px(34.0))
                                    .px_3()
                                    .rounded_md()
                                    .bg(p.bg_subtle)
                                    .border_1()
                                    .border_color(p.border_strong)
                                    .hover(|s| s.bg(p.bg_hover))
                                    .cursor_pointer()
                                    .flex()
                                    .items_center()
                                    .text_size(px(12.5))
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(p.text_primary)
                                    .on_click(cx.listener(|this, _, window, cx| {
                                        this.submit_add_participant(window, cx);
                                    }))
                                    .child("+ Add"),
                            ),
                    ),
            )
            // Validation error
            .when_some(self.participant_error.clone(), |el, err| {
                el.child(
                    div()
                        .px_2p5()
                        .py_1p5()
                        .rounded_md()
                        .bg(p.negative_soft)
                        .text_size(px(12.0))
                        .font_weight(FontWeight::MEDIUM)
                        .text_color(p.negative)
                        .child(err),
                )
            })
            // Participant pills
            .child(
                div()
                    .flex()
                    .flex_row()
                    .flex_wrap()
                    .items_center()
                    .gap_2()
                    .children(chips),
            )
    }

    fn render_expenses_card(&self, p: Palette, cx: &mut Context<Self>) -> impl IntoElement {
        let filtered = self.filtered_expenses();
        let filtered_total: i64 = filtered.iter().map(|e| e.amount).sum();
        let has_filters = self.filter_category.is_some() || self.filter_payer.is_some();

        // Category filter pills
        let mut cat_pills = Vec::new();
        let all_active = self.filter_category.is_none();
        cat_pills.push(
            div()
                .id("filter-cat-all")
                .px_2p5()
                .py_1()
                .rounded_full()
                .cursor_pointer()
                .text_size(px(12.0))
                .font_weight(if all_active {
                    FontWeight::SEMIBOLD
                } else {
                    FontWeight::MEDIUM
                })
                .bg(if all_active { p.accent } else { p.bg_subtle })
                .text_color(if all_active {
                    p.text_on_accent
                } else {
                    p.text_secondary
                })
                .on_click(cx.listener(|this, _, _, cx| {
                    this.filter_category = None;
                    cx.notify();
                }))
                .child("All"),
        );

        for (i, cat) in Category::ALL.iter().copied().enumerate() {
            let active = self.filter_category == Some(cat);
            let (cat_bg, cat_fg) = p.category_colors(self.theme_mode, cat);
            cat_pills.push(
                div()
                    .id(("filter-cat", i))
                    .px_2p5()
                    .py_1()
                    .rounded_full()
                    .cursor_pointer()
                    .text_size(px(12.0))
                    .font_weight(if active {
                        FontWeight::SEMIBOLD
                    } else {
                        FontWeight::MEDIUM
                    })
                    .bg(if active { cat_bg } else { p.bg_subtle })
                    .border_1()
                    .border_color(if active { cat_fg } else { p.bg_subtle })
                    .text_color(if active { cat_fg } else { p.text_secondary })
                    .on_click(cx.listener(move |this, _, _, cx| {
                        this.filter_category = if this.filter_category == Some(cat) {
                            None
                        } else {
                            Some(cat)
                        };
                        cx.notify();
                    }))
                    .child(cat.label()),
            );
        }

        let payer_label = self
            .filter_payer
            .as_deref()
            .map(|n| format!("Payer: {n} ▾"))
            .unwrap_or_else(|| "Payer: All ▾".to_string());

        let payer_menu_items: Vec<_> = std::iter::once(None)
            .chain(self.trip.participants.iter().cloned().map(Some))
            .enumerate()
            .map(|(idx, person_opt)| {
                let is_selected = self.filter_payer == person_opt;
                let label = person_opt
                    .clone()
                    .unwrap_or_else(|| "All payers".to_string());
                div()
                    .id(("payer-filter-opt", idx))
                    .px_3()
                    .py_1p5()
                    .rounded_md()
                    .cursor_pointer()
                    .bg(if is_selected { p.accent_soft } else { p.bg_card })
                    .hover(|s| s.bg(p.bg_hover))
                    .flex()
                    .flex_row()
                    .items_center()
                    .justify_between()
                    .gap_2()
                    .text_size(px(12.5))
                    .font_weight(if is_selected {
                        FontWeight::SEMIBOLD
                    } else {
                        FontWeight::NORMAL
                    })
                    .text_color(if is_selected {
                        p.accent
                    } else {
                        p.text_primary
                    })
                    .on_click(cx.listener(move |this, _, _, cx| {
                        this.filter_payer = person_opt.clone();
                        this.payer_filter_open = false;
                        cx.notify();
                    }))
                    .child(label)
                    .when(is_selected, |el| el.child("✓"))
            })
            .collect();

        // Expense rows
        let rows: Vec<_> = filtered
            .iter()
            .map(|expense| {
                let (cat_bg, cat_fg) = p.category_colors(self.theme_mode, expense.category);
                let exp_for_edit = expense.clone();
                let exp_id = expense.id;

                div()
                    .w_full()
                    .px_4()
                    .py_3()
                    .border_b_1()
                    .border_color(p.border)
                    .hover(|s| s.bg(p.bg_subtle))
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_3()
                    // Description + Category badge
                    .child(
                        div()
                            .flex_1()
                            .min_w_0()
                            .flex()
                            .flex_col()
                            .gap_1()
                            .child(
                                div()
                                    .text_size(px(13.5))
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(p.text_primary)
                                    .truncate()
                                    .child(expense.description.clone()),
                            )
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_2()
                                    .child(
                                        div()
                                            .px_2()
                                            .py(px(1.0))
                                            .rounded_full()
                                            .bg(cat_bg)
                                            .text_color(cat_fg)
                                            .text_size(px(11.0))
                                            .font_weight(FontWeight::SEMIBOLD)
                                            .child(expense.category.label()),
                                    )
                                    .child(
                                        div()
                                            .text_size(px(11.5))
                                            .text_color(p.text_muted)
                                            .child(expense.split_summary()),
                                    ),
                            ),
                    )
                    // Payer
                    .child(
                        div()
                            .w(px(92.0))
                            .flex_shrink_0()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_1p5()
                            .child(self.render_avatar(&expense.payer, 20.0))
                            .child(
                                div()
                                    .text_size(px(12.5))
                                    .text_color(p.text_secondary)
                                    .truncate()
                                    .child(expense.payer.clone()),
                            ),
                    )
                    // Amount (tabular numerals, right-aligned)
                    .child(
                        div()
                            .w(px(96.0))
                            .flex_shrink_0()
                            .flex()
                            .justify_end()
                            .text_size(px(14.0))
                            .font_weight(FontWeight::SEMIBOLD)
                            .tabular_nums()
                            .text_color(p.text_primary)
                            .child(format_jpy(expense.amount)),
                    )
                    // Edit & Delete buttons
                    .child(
                        div()
                            .w(px(96.0))
                            .flex_shrink_0()
                            .flex()
                            .flex_row()
                            .items_center()
                            .justify_end()
                            .gap_1p5()
                            .child(
                                div()
                                    .id(("edit-exp", exp_id as usize))
                                    .px_2()
                                    .py_1()
                                    .rounded_md()
                                    .bg(p.bg_subtle)
                                    .border_1()
                                    .border_color(p.border)
                                    .hover(|s| s.bg(p.bg_hover))
                                    .cursor_pointer()
                                    .text_size(px(11.5))
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(p.text_secondary)
                                    .on_click(cx.listener(move |this, _, window, cx| {
                                        this.open_edit_modal(&exp_for_edit, window, cx);
                                    }))
                                    .child("Edit"),
                            )
                            .child(
                                div()
                                    .id(("del-exp", exp_id as usize))
                                    .px_2()
                                    .py_1()
                                    .rounded_md()
                                    .bg(p.bg_subtle)
                                    .border_1()
                                    .border_color(p.border)
                                    .hover(|s| s.bg(p.negative_soft).text_color(p.negative))
                                    .cursor_pointer()
                                    .text_size(px(11.5))
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(p.text_muted)
                                    .on_click(cx.listener(move |this, _, _, cx| {
                                        this.delete_expense(exp_id, cx);
                                    }))
                                    .child("Del"),
                            ),
                    )
            })
            .collect();

        div()
            .flex_1()
            .min_h_0()
            .w_full()
            .rounded_xl()
            .bg(p.bg_card)
            .border_1()
            .border_color(p.border)
            .shadow_sm()
            .flex()
            .flex_col()
            .overflow_hidden()
            // Card header + filters
            .child(
                div()
                    .p_4()
                    .border_b_1()
                    .border_color(p.border)
                    .flex()
                    .flex_col()
                    .gap_3()
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .justify_between()
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_2()
                                    .child(
                                        div()
                                            .text_size(px(14.5))
                                            .font_weight(FontWeight::SEMIBOLD)
                                            .text_color(p.text_primary)
                                            .child("Expenses"),
                                    )
                                    .child(
                                        div()
                                            .px_2()
                                            .py(px(1.0))
                                            .rounded_full()
                                            .bg(p.bg_subtle)
                                            .text_size(px(11.5))
                                            .tabular_nums()
                                            .text_color(p.text_secondary)
                                            .child(if has_filters {
                                                format!(
                                                    "{} of {}",
                                                    filtered.len(),
                                                    self.trip.expenses.len()
                                                )
                                            } else {
                                                format!("{}", self.trip.expenses.len())
                                            }),
                                    ),
                            )
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_2()
                                    .when(has_filters, |el| {
                                        el.child(
                                            div()
                                                .text_size(px(12.0))
                                                .tabular_nums()
                                                .text_color(p.text_muted)
                                                .child(format!(
                                                    "Filtered: {}",
                                                    format_jpy(filtered_total)
                                                )),
                                        )
                                    })
                                    // Payer filter dropdown button
                                    .child(
                                        div()
                                            .id("payer-filter-trigger")
                                            .h(px(28.0))
                                            .px_2p5()
                                            .rounded_md()
                                            .bg(if self.filter_payer.is_some() {
                                                p.accent_soft
                                            } else {
                                                p.bg_subtle
                                            })
                                            .border_1()
                                            .border_color(if self.filter_payer.is_some() {
                                                p.accent
                                            } else {
                                                p.border_strong
                                            })
                                            .cursor_pointer()
                                            .flex()
                                            .items_center()
                                            .text_size(px(12.0))
                                            .font_weight(FontWeight::MEDIUM)
                                            .text_color(if self.filter_payer.is_some() {
                                                p.accent
                                            } else {
                                                p.text_secondary
                                            })
                                            .on_click(cx.listener(|this, _, _, cx| {
                                                this.payer_filter_open = !this.payer_filter_open;
                                                cx.notify();
                                            }))
                                            .child(payer_label),
                                    ),
                            ),
                    )
                    // Inline payer dropdown panel when open
                    .when(self.payer_filter_open, |el| {
                        el.child(
                            div()
                                .p_1p5()
                                .rounded_lg()
                                .bg(p.bg_card)
                                .border_1()
                                .border_color(p.border_strong)
                                .shadow_md()
                                .flex()
                                .flex_row()
                                .flex_wrap()
                                .gap_1()
                                .children(payer_menu_items),
                        )
                    })
                    // Category pills
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .flex_wrap()
                            .items_center()
                            .gap_1p5()
                            .children(cat_pills),
                    ),
            )
            // Table column headers
            .child(
                div()
                    .w_full()
                    .px_4()
                    .py_2()
                    .bg(p.bg_subtle)
                    .border_b_1()
                    .border_color(p.border)
                    .flex()
                    .flex_row()
                    .items_center()
                    .gap_3()
                    .text_size(px(11.0))
                    .font_weight(FontWeight::SEMIBOLD)
                    .text_color(p.text_muted)
                    .child(div().flex_1().child("EXPENSE"))
                    .child(div().w(px(92.0)).flex_shrink_0().child("PAID BY"))
                    .child(
                        div()
                            .w(px(96.0))
                            .flex_shrink_0()
                            .flex()
                            .justify_end()
                            .child("AMOUNT"),
                    )
                    .child(
                        div()
                            .w(px(96.0))
                            .flex_shrink_0()
                            .flex()
                            .justify_end()
                            .child("ACTIONS"),
                    ),
            )
            // Scrollable rows
            .child(
                div()
                    .id("expenses-list-scroll")
                    .flex_1()
                    .min_h_0()
                    .w_full()
                    .overflow_y_scroll()
                    .flex()
                    .flex_col()
                    .when(rows.is_empty(), |el| {
                        el.items_center()
                            .justify_center()
                            .p_8()
                            .gap_2()
                            .child(
                                div()
                                    .text_size(px(13.5))
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(p.text_secondary)
                                    .child(if has_filters {
                                        "No expenses match the active filters."
                                    } else {
                                        "No expenses recorded yet."
                                    }),
                            )
                            .when(has_filters, |inner| {
                                inner.child(
                                    div()
                                        .id("clear-filters-btn")
                                        .px_3()
                                        .py_1p5()
                                        .rounded_md()
                                        .bg(p.bg_subtle)
                                        .border_1()
                                        .border_color(p.border_strong)
                                        .cursor_pointer()
                                        .text_size(px(12.0))
                                        .font_weight(FontWeight::MEDIUM)
                                        .text_color(p.text_primary)
                                        .on_click(cx.listener(|this, _, _, cx| {
                                            this.filter_category = None;
                                            this.filter_payer = None;
                                            cx.notify();
                                        }))
                                        .child("Clear filters"),
                                )
                            })
                    })
                    .children(rows),
            )
    }

    fn render_balances_card(&self, balances: &[PersonBalance], p: Palette) -> impl IntoElement {
        let max_abs = balances
            .iter()
            .map(|b| b.net_balance.abs())
            .max()
            .unwrap_or(0)
            .max(1);

        let balance_rows: Vec<_> = balances
            .iter()
            .map(|b| {
                let ratio = (b.net_balance.abs() as f32 / max_abs as f32).clamp(0.0, 1.0);
                let visible_ratio = if b.net_balance != 0 {
                    ratio.max(0.05)
                } else {
                    0.0
                };
                let net_color = if b.net_balance > 0 {
                    p.positive
                } else if b.net_balance < 0 {
                    p.negative
                } else {
                    p.text_muted
                };

                div()
                    .w_full()
                    .flex()
                    .flex_col()
                    .gap_1p5()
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
                                    .gap_2()
                                    .child(self.render_avatar(&b.name, 26.0))
                                    .child(
                                        div()
                                            .flex()
                                            .flex_col()
                                            .child(
                                                div()
                                                    .text_size(px(13.5))
                                                    .font_weight(FontWeight::SEMIBOLD)
                                                    .text_color(p.text_primary)
                                                    .child(b.name.clone()),
                                            )
                                            .child(
                                                div()
                                                    .text_size(px(11.5))
                                                    .tabular_nums()
                                                    .text_color(p.text_muted)
                                                    .child(format!(
                                                        "Paid {} · Share {}",
                                                        format_jpy(b.total_paid),
                                                        format_jpy(b.fair_share)
                                                    )),
                                            ),
                                    ),
                            )
                            .child(
                                div()
                                    .text_size(px(14.5))
                                    .font_weight(FontWeight::BOLD)
                                    .tabular_nums()
                                    .text_color(net_color)
                                    .child(format_signed_jpy(b.net_balance)),
                            ),
                    )
                    // Centered diverging positive/negative horizontal balance bar
                    .child(
                        div()
                            .w_full()
                            .h(px(10.0))
                            .rounded_full()
                            .bg(p.bar_track)
                            .overflow_hidden()
                            .flex()
                            .flex_row()
                            .items_center()
                            // Negative half (grows left from center)
                            .child(
                                div()
                                    .flex_1()
                                    .h_full()
                                    .flex()
                                    .flex_row()
                                    .justify_end()
                                    .when(b.net_balance < 0, |el| {
                                        el.child(
                                            div()
                                                .h_full()
                                                .w(relative(visible_ratio))
                                                .rounded_l_full()
                                                .bg(p.negative),
                                        )
                                    }),
                            )
                            // Center zero tick
                            .child(div().w(px(2.0)).h_full().bg(p.bar_zero).flex_shrink_0())
                            // Positive half (grows right from center)
                            .child(
                                div()
                                    .flex_1()
                                    .h_full()
                                    .flex()
                                    .flex_row()
                                    .justify_start()
                                    .when(b.net_balance > 0, |el| {
                                        el.child(
                                            div()
                                                .h_full()
                                                .w(relative(visible_ratio))
                                                .rounded_r_full()
                                                .bg(p.positive),
                                        )
                                    }),
                            ),
                    )
            })
            .collect();

        div()
            .w_full()
            .p_4()
            .rounded_xl()
            .bg(p.bg_card)
            .border_1()
            .border_color(p.border)
            .shadow_sm()
            .flex()
            .flex_col()
            .gap_3p5()
            .flex_shrink_0()
            .child(
                div()
                    .flex()
                    .flex_row()
                    .items_center()
                    .justify_between()
                    .child(
                        div()
                            .text_size(px(14.5))
                            .font_weight(FontWeight::SEMIBOLD)
                            .text_color(p.text_primary)
                            .child("Live Balances"),
                    )
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_3()
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_1()
                                    .child(div().size(px(8.0)).rounded_full().bg(p.negative))
                                    .child(
                                        div()
                                            .text_size(px(11.0))
                                            .text_color(p.text_muted)
                                            .child("Owes"),
                                    ),
                            )
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_1()
                                    .child(div().size(px(8.0)).rounded_full().bg(p.positive))
                                    .child(
                                        div()
                                            .text_size(px(11.0))
                                            .text_color(p.text_muted)
                                            .child("Owed"),
                                    ),
                            ),
                    ),
            )
            .child(div().flex().flex_col().gap_3().children(balance_rows))
    }

    fn render_settlement_card(
        &self,
        transfers: &[Transfer],
        p: Palette,
        cx: &mut Context<Self>,
    ) -> impl IntoElement {
        let count_label = match transfers.len() {
            0 => "All settled".to_string(),
            1 => "1 transfer".to_string(),
            n => format!("{n} transfers"),
        };

        let transfer_rows: Vec<_> = transfers
            .iter()
            .map(|t| {
                div()
                    .w_full()
                    .px_3()
                    .py_2p5()
                    .rounded_lg()
                    .bg(p.bg_subtle)
                    .border_1()
                    .border_color(p.border)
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
                            .gap_2()
                            .min_w_0()
                            .child(self.render_avatar(&t.from, 22.0))
                            .child(
                                div()
                                    .text_size(px(13.0))
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(p.text_primary)
                                    .child(t.from.clone()),
                            )
                            .child(
                                div()
                                    .text_size(px(13.5))
                                    .font_weight(FontWeight::BOLD)
                                    .text_color(p.accent)
                                    .child("→"),
                            )
                            .child(self.render_avatar(&t.to, 22.0))
                            .child(
                                div()
                                    .text_size(px(13.0))
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(p.text_primary)
                                    .child(t.to.clone()),
                            ),
                    )
                    .child(
                        div()
                            .text_size(px(14.0))
                            .font_weight(FontWeight::BOLD)
                            .tabular_nums()
                            .text_color(p.text_primary)
                            .flex_shrink_0()
                            .child(format_jpy(t.amount)),
                    )
            })
            .collect();

        div()
            .flex_1()
            .min_h_0()
            .w_full()
            .p_4()
            .rounded_xl()
            .bg(p.bg_card)
            .border_1()
            .border_color(p.border)
            .shadow_sm()
            .flex()
            .flex_col()
            .gap_3()
            // Header
            .child(
                div()
                    .flex()
                    .flex_col()
                    .gap_0p5()
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .justify_between()
                            .child(
                                div()
                                    .text_size(px(14.5))
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .text_color(p.text_primary)
                                    .child("Settlement Plan"),
                            )
                            .child(
                                div()
                                    .px_2p5()
                                    .py(px(2.0))
                                    .rounded_full()
                                    .bg(if transfers.is_empty() {
                                        p.positive_soft
                                    } else {
                                        p.accent_soft
                                    })
                                    .text_color(if transfers.is_empty() {
                                        p.positive
                                    } else {
                                        p.accent
                                    })
                                    .text_size(px(11.5))
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .child(count_label),
                            ),
                    )
                    .child(
                        div()
                            .text_size(px(11.5))
                            .text_color(p.text_muted)
                            .child("Minimum transfers needed to settle all debts"),
                    ),
            )
            // Transfers list
            .child(
                div()
                    .id("settlements-scroll")
                    .flex_1()
                    .min_h_0()
                    .overflow_y_scroll()
                    .flex()
                    .flex_col()
                    .gap_2()
                    .when(transfers.is_empty(), |el| {
                        el.child(
                            div()
                                .p_4()
                                .rounded_lg()
                                .bg(p.positive_soft)
                                .text_color(p.positive)
                                .text_size(px(13.0))
                                .font_weight(FontWeight::MEDIUM)
                                .child("All settled up! No bank transfers needed."),
                        )
                    })
                    .children(transfer_rows),
            )
            // Copy Settlement Summary button
            .child(
                div()
                    .id("copy-settlement-btn")
                    .w_full()
                    .h(px(36.0))
                    .rounded_md()
                    .bg(if self.copied_feedback {
                        p.positive_soft
                    } else {
                        p.bg_subtle
                    })
                    .border_1()
                    .border_color(if self.copied_feedback {
                        p.positive
                    } else {
                        p.border_strong
                    })
                    .hover(|s| {
                        if self.copied_feedback {
                            s.bg(p.positive_soft)
                        } else {
                            s.bg(p.bg_hover)
                        }
                    })
                    .cursor_pointer()
                    .flex()
                    .items_center()
                    .justify_center()
                    .text_size(px(13.0))
                    .font_weight(FontWeight::SEMIBOLD)
                    .text_color(if self.copied_feedback {
                        p.positive
                    } else {
                        p.text_primary
                    })
                    .on_click(cx.listener(|this, _, _, cx| {
                        this.copy_settlement_summary(cx);
                    }))
                    .child(if self.copied_feedback {
                        "✓ Copied Settlement Summary to Clipboard"
                    } else {
                        "Copy Settlement Summary"
                    }),
            )
    }

    fn render_expense_modal(
        &self,
        p: Palette,
        cx: &mut Context<Self>,
    ) -> Option<gpui::Stateful<gpui::Div>> {
        let modal = self.modal.as_ref()?;
        let is_edit = modal.editing_id.is_some();
        let parsed_amount = parse_jpy(modal.amount_input.read(cx).text()).ok().filter(|&v| v > 0);

        // Category pills
        let cat_buttons: Vec<_> = Category::ALL
            .iter()
            .copied()
            .enumerate()
            .map(|(i, cat)| {
                let active = modal.category == cat;
                let (cat_bg, cat_fg) = p.category_colors(self.theme_mode, cat);
                div()
                    .id(("modal-cat", i))
                    .px_2p5()
                    .py_1()
                    .rounded_full()
                    .cursor_pointer()
                    .bg(if active { cat_bg } else { p.bg_subtle })
                    .border_1()
                    .border_color(if active { cat_fg } else { p.border })
                    .text_size(px(12.0))
                    .font_weight(if active {
                        FontWeight::SEMIBOLD
                    } else {
                        FontWeight::MEDIUM
                    })
                    .text_color(if active { cat_fg } else { p.text_secondary })
                    .on_click(cx.listener(move |this, _, _, cx| {
                        if let Some(m) = &mut this.modal {
                            m.category = cat;
                            cx.notify();
                        }
                    }))
                    .child(cat.label())
            })
            .collect();

        // Payer dropdown items
        let payer_options: Vec<_> = self
            .trip
            .participants
            .iter()
            .enumerate()
            .map(|(idx, person)| {
                let selected = modal.payer == *person;
                let person_owned = person.clone();
                div()
                    .id(("modal-payer-opt", idx))
                    .px_2p5()
                    .py_1p5()
                    .rounded_md()
                    .cursor_pointer()
                    .bg(if selected { p.accent_soft } else { p.bg_card })
                    .hover(|s| s.bg(p.bg_hover))
                    .flex()
                    .flex_row()
                    .items_center()
                    .justify_between()
                    .on_click(cx.listener(move |this, _, _, cx| {
                        if let Some(m) = &mut this.modal {
                            m.payer = person_owned.clone();
                            m.payer_dropdown_open = false;
                            cx.notify();
                        }
                    }))
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .gap_2()
                            .child(self.render_avatar(person, 20.0))
                            .child(
                                div()
                                    .text_size(px(13.0))
                                    .font_weight(if selected {
                                        FontWeight::SEMIBOLD
                                    } else {
                                        FontWeight::NORMAL
                                    })
                                    .text_color(if selected { p.accent } else { p.text_primary })
                                    .child(person.clone()),
                            ),
                    )
                    .when(selected, |el| {
                        el.child(div().text_color(p.accent).text_size(px(12.0)).child("✓"))
                    })
            })
            .collect();

        // Split section body
        let split_section = match modal.split_tab {
            ModalSplitTab::Equal => {
                let selected_ordered: Vec<String> = self
                    .trip
                    .participants
                    .iter()
                    .filter(|person| modal.equal_selected.contains(*person))
                    .cloned()
                    .collect();
                let preview_shares = parsed_amount
                    .map(|amt| equal_split_shares(amt, &selected_ordered))
                    .unwrap_or_default();

                let member_rows: Vec<_> = self
                    .trip
                    .participants
                    .iter()
                    .enumerate()
                    .map(|(idx, person)| {
                        let checked = modal.equal_selected.contains(person);
                        let person_owned = person.clone();
                        let share_txt = preview_shares
                            .get(person)
                            .copied()
                            .map(format_jpy)
                            .unwrap_or_else(|| "—".to_string());

                        div()
                            .id(("modal-equal-member", idx))
                            .w_full()
                            .px_3()
                            .py_2()
                            .rounded_lg()
                            .bg(if checked { p.bg_subtle } else { p.bg_card })
                            .border_1()
                            .border_color(if checked { p.accent } else { p.border })
                            .cursor_pointer()
                            .flex()
                            .flex_row()
                            .items_center()
                            .justify_between()
                            .on_click(cx.listener(move |this, _, _, cx| {
                                if let Some(m) = &mut this.modal {
                                    if m.equal_selected.contains(&person_owned) {
                                        m.equal_selected.remove(&person_owned);
                                    } else {
                                        m.equal_selected.insert(person_owned.clone());
                                    }
                                    m.error = None;
                                    cx.notify();
                                }
                            }))
                            .child(
                                div()
                                    .flex()
                                    .flex_row()
                                    .items_center()
                                    .gap_2()
                                    .child(
                                        div()
                                            .size(px(16.0))
                                            .rounded(px(4.0))
                                            .bg(if checked { p.accent } else { p.bg_input })
                                            .border_1()
                                            .border_color(if checked {
                                                p.accent
                                            } else {
                                                p.border_strong
                                            })
                                            .flex()
                                            .items_center()
                                            .justify_center()
                                            .text_size(px(11.0))
                                            .text_color(p.text_on_accent)
                                            .child(if checked { "✓" } else { "" }),
                                    )
                                    .child(self.render_avatar(person, 20.0))
                                    .child(
                                        div()
                                            .text_size(px(13.0))
                                            .font_weight(FontWeight::MEDIUM)
                                            .text_color(p.text_primary)
                                            .child(person.clone()),
                                    ),
                            )
                            .child(
                                div()
                                    .text_size(px(12.5))
                                    .tabular_nums()
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(if checked {
                                        p.text_primary
                                    } else {
                                        p.text_muted
                                    })
                                    .child(share_txt),
                            )
                    })
                    .collect();

                div()
                    .flex()
                    .flex_col()
                    .gap_2()
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .justify_between()
                            .child(
                                div()
                                    .text_size(px(12.0))
                                    .text_color(p.text_secondary)
                                    .child(format!(
                                        "{} of {} selected",
                                        selected_ordered.len(),
                                        self.trip.participants.len()
                                    )),
                            )
                            .child(
                                div()
                                    .id("modal-select-all")
                                    .text_size(px(12.0))
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(p.accent)
                                    .cursor_pointer()
                                    .on_click(cx.listener(|this, _, _, cx| {
                                        if let Some(m) = &mut this.modal {
                                            m.equal_selected =
                                                this.trip.participants.iter().cloned().collect();
                                            cx.notify();
                                        }
                                    }))
                                    .child("Select all"),
                            ),
                    )
                    .child(div().flex().flex_col().gap_1p5().children(member_rows))
            }
            ModalSplitTab::Custom => {
                let mut custom_sum = 0i64;
                for input in modal.custom_inputs.values() {
                    if let Ok(v) = parse_jpy(input.read(cx).text()) {
                        custom_sum += v;
                    }
                }
                let (rem_label, rem_bg, rem_fg) = match parsed_amount {
                    Some(total) => {
                        let rem = total - custom_sum;
                        if rem == 0 {
                            ("Remaining: ¥0 ✓".to_string(), p.positive_soft, p.positive)
                        } else if rem > 0 {
                            (
                                format!("{} left to allocate", format_jpy(rem)),
                                p.warning_soft,
                                p.warning,
                            )
                        } else {
                            (
                                format!("Over by {}", format_jpy(-rem)),
                                p.negative_soft,
                                p.negative,
                            )
                        }
                    }
                    None => (
                        format!("Allocated: {}", format_jpy(custom_sum)),
                        p.bg_subtle,
                        p.text_secondary,
                    ),
                };

                let custom_rows: Vec<_> = self
                    .trip
                    .participants
                    .iter()
                    .filter_map(|person| {
                        let input = modal.custom_inputs.get(person)?.clone();
                        Some(
                            div()
                                .w_full()
                                .flex()
                                .flex_row()
                                .items_center()
                                .justify_between()
                                .gap_3()
                                .child(
                                    div()
                                        .flex()
                                        .flex_row()
                                        .items_center()
                                        .gap_2()
                                        .child(self.render_avatar(person, 22.0))
                                        .child(
                                            div()
                                                .text_size(px(13.0))
                                                .font_weight(FontWeight::MEDIUM)
                                                .text_color(p.text_primary)
                                                .child(person.clone()),
                                        ),
                                )
                                .child(div().w(px(150.0)).child(input)),
                        )
                    })
                    .collect();

                div()
                    .flex()
                    .flex_col()
                    .gap_2()
                    .child(
                        div()
                            .flex()
                            .flex_row()
                            .items_center()
                            .justify_between()
                            .child(
                                div()
                                    .px_2p5()
                                    .py_1()
                                    .rounded_full()
                                    .bg(rem_bg)
                                    .text_color(rem_fg)
                                    .text_size(px(12.0))
                                    .font_weight(FontWeight::SEMIBOLD)
                                    .tabular_nums()
                                    .child(rem_label),
                            )
                            .child(
                                div()
                                    .id("modal-fill-equal")
                                    .text_size(px(12.0))
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(p.accent)
                                    .cursor_pointer()
                                    .on_click(cx.listener(|this, _, _, cx| {
                                        this.fill_custom_equally(cx);
                                    }))
                                    .child("Fill equal"),
                            ),
                    )
                    .child(div().flex().flex_col().gap_2().children(custom_rows))
            }
        };

        Some(
            div()
                .id("expense-modal-backdrop")
                .absolute()
                .inset_0()
                .bg(p.bg_overlay)
                .flex()
                .items_center()
                .justify_center()
                .p_6()
                .on_mouse_down(
                    MouseButton::Left,
                    cx.listener(|this, _, _, cx| {
                        this.modal = None;
                        cx.notify();
                    }),
                )
                .child(
                    div()
                        .id("expense-modal-card")
                        .w(px(520.0))
                        .max_h(px(740.0))
                        .rounded_2xl()
                        .bg(p.bg_card)
                        .border_1()
                        .border_color(p.border_strong)
                        .shadow_lg()
                        .p_5()
                        .flex()
                        .flex_col()
                        .gap_4()
                        .on_mouse_down(MouseButton::Left, |_, _, cx| {
                            cx.stop_propagation();
                        })
                        // Modal header
                        .child(
                            div()
                                .flex()
                                .flex_row()
                                .items_center()
                                .justify_between()
                                .child(
                                    div()
                                        .text_size(px(16.0))
                                        .font_weight(FontWeight::BOLD)
                                        .text_color(p.text_primary)
                                        .child(if is_edit {
                                            "Edit Expense"
                                        } else {
                                            "Add Expense"
                                        }),
                                )
                                .child(
                                    div()
                                        .id("modal-close-btn")
                                        .size(px(28.0))
                                        .rounded_md()
                                        .hover(|s| s.bg(p.bg_hover))
                                        .cursor_pointer()
                                        .flex()
                                        .items_center()
                                        .justify_center()
                                        .text_size(px(16.0))
                                        .text_color(p.text_muted)
                                        .on_click(cx.listener(|this, _, _, cx| {
                                            this.modal = None;
                                            cx.notify();
                                        }))
                                        .child("×"),
                                ),
                        )
                        // Scrollable modal body
                        .child(
                            div()
                                .id("modal-body-scroll")
                                .flex_1()
                                .min_h_0()
                                .overflow_y_scroll()
                                .flex()
                                .flex_col()
                                .gap_3p5()
                                // Description
                                .child(
                                    div()
                                        .flex()
                                        .flex_col()
                                        .gap_1()
                                        .child(
                                            div()
                                                .text_size(px(12.0))
                                                .font_weight(FontWeight::SEMIBOLD)
                                                .text_color(p.text_secondary)
                                                .child("Description"),
                                        )
                                        .child(modal.description_input.clone()),
                                )
                                // Amount + Payer dropdown row
                                .child(
                                    div()
                                        .flex()
                                        .flex_row()
                                        .gap_3()
                                        .child(
                                            div()
                                                .flex_1()
                                                .flex()
                                                .flex_col()
                                                .gap_1()
                                                .child(
                                                    div()
                                                        .text_size(px(12.0))
                                                        .font_weight(FontWeight::SEMIBOLD)
                                                        .text_color(p.text_secondary)
                                                        .child("Amount (JPY)"),
                                                )
                                                .child(modal.amount_input.clone()),
                                        )
                                        .child(
                                            div()
                                                .flex_1()
                                                .flex()
                                                .flex_col()
                                                .gap_1()
                                                .child(
                                                    div()
                                                        .text_size(px(12.0))
                                                        .font_weight(FontWeight::SEMIBOLD)
                                                        .text_color(p.text_secondary)
                                                        .child("Paid by"),
                                                )
                                                .child(
                                                    div()
                                                        .id("modal-payer-trigger")
                                                        .w_full()
                                                        .h(px(34.0))
                                                        .px_2p5()
                                                        .rounded_md()
                                                        .bg(p.bg_input)
                                                        .border_1()
                                                        .border_color(if modal.payer_dropdown_open {
                                                            p.accent
                                                        } else {
                                                            p.border_strong
                                                        })
                                                        .cursor_pointer()
                                                        .flex()
                                                        .flex_row()
                                                        .items_center()
                                                        .justify_between()
                                                        .on_click(cx.listener(|this, _, _, cx| {
                                                            if let Some(m) = &mut this.modal {
                                                                m.payer_dropdown_open =
                                                                    !m.payer_dropdown_open;
                                                                cx.notify();
                                                            }
                                                        }))
                                                        .child(
                                                            div()
                                                                .flex()
                                                                .flex_row()
                                                                .items_center()
                                                                .gap_2()
                                                                .child(
                                                                    self.render_avatar(
                                                                        &modal.payer,
                                                                        20.0,
                                                                    ),
                                                                )
                                                                .child(
                                                                    div()
                                                                        .text_size(px(13.0))
                                                                        .font_weight(
                                                                            FontWeight::MEDIUM,
                                                                        )
                                                                        .text_color(p.text_primary)
                                                                        .child(modal.payer.clone()),
                                                                ),
                                                        )
                                                        .child(
                                                            div()
                                                                .text_size(px(12.0))
                                                                .text_color(p.text_muted)
                                                                .child("▾"),
                                                        ),
                                                ),
                                        ),
                                )
                                // Payer dropdown list (when open)
                                .when(modal.payer_dropdown_open, |el| {
                                    el.child(
                                        div()
                                            .p_1p5()
                                            .rounded_lg()
                                            .bg(p.bg_subtle)
                                            .border_1()
                                            .border_color(p.border_strong)
                                            .flex()
                                            .flex_col()
                                            .gap_1()
                                            .children(payer_options),
                                    )
                                })
                                // Category pills
                                .child(
                                    div()
                                        .flex()
                                        .flex_col()
                                        .gap_1p5()
                                        .child(
                                            div()
                                                .text_size(px(12.0))
                                                .font_weight(FontWeight::SEMIBOLD)
                                                .text_color(p.text_secondary)
                                                .child("Category"),
                                        )
                                        .child(
                                            div()
                                                .flex()
                                                .flex_row()
                                                .flex_wrap()
                                                .gap_1p5()
                                                .children(cat_buttons),
                                        ),
                                )
                                // Split mode segmented switch
                                .child(
                                    div()
                                        .flex()
                                        .flex_col()
                                        .gap_2()
                                        .child(
                                            div()
                                                .text_size(px(12.0))
                                                .font_weight(FontWeight::SEMIBOLD)
                                                .text_color(p.text_secondary)
                                                .child("Split Mode"),
                                        )
                                        .child(
                                            div()
                                                .p(px(3.0))
                                                .rounded_lg()
                                                .bg(p.bg_subtle)
                                                .border_1()
                                                .border_color(p.border)
                                                .flex()
                                                .flex_row()
                                                .gap_1()
                                                .child(
                                                    div()
                                                        .id("modal-split-equal")
                                                        .flex_1()
                                                        .py_1p5()
                                                        .rounded_md()
                                                        .cursor_pointer()
                                                        .flex()
                                                        .justify_center()
                                                        .bg(if modal.split_tab
                                                            == ModalSplitTab::Equal
                                                        {
                                                            p.bg_card
                                                        } else {
                                                            p.bg_subtle
                                                        })
                                                        .text_size(px(12.5))
                                                        .font_weight(FontWeight::SEMIBOLD)
                                                        .text_color(if modal.split_tab
                                                            == ModalSplitTab::Equal
                                                        {
                                                            p.text_primary
                                                        } else {
                                                            p.text_muted
                                                        })
                                                        .on_click(cx.listener(|this, _, _, cx| {
                                                            if let Some(m) = &mut this.modal {
                                                                m.split_tab = ModalSplitTab::Equal;
                                                                m.error = None;
                                                                cx.notify();
                                                            }
                                                        }))
                                                        .child("Equal split"),
                                                )
                                                .child(
                                                    div()
                                                        .id("modal-split-custom")
                                                        .flex_1()
                                                        .py_1p5()
                                                        .rounded_md()
                                                        .cursor_pointer()
                                                        .flex()
                                                        .justify_center()
                                                        .bg(if modal.split_tab
                                                            == ModalSplitTab::Custom
                                                        {
                                                            p.bg_card
                                                        } else {
                                                            p.bg_subtle
                                                        })
                                                        .text_size(px(12.5))
                                                        .font_weight(FontWeight::SEMIBOLD)
                                                        .text_color(if modal.split_tab
                                                            == ModalSplitTab::Custom
                                                        {
                                                            p.text_primary
                                                        } else {
                                                            p.text_muted
                                                        })
                                                        .on_click(cx.listener(|this, _, _, cx| {
                                                            if let Some(m) = &mut this.modal {
                                                                m.split_tab = ModalSplitTab::Custom;
                                                                m.error = None;
                                                                cx.notify();
                                                            }
                                                        }))
                                                        .child("Custom amounts"),
                                                ),
                                        )
                                        .child(split_section),
                                ),
                        )
                        // Validation error banner
                        .when_some(modal.error.clone(), |el, err| {
                            el.child(
                                div()
                                    .px_3()
                                    .py_2()
                                    .rounded_md()
                                    .bg(p.negative_soft)
                                    .text_size(px(12.5))
                                    .font_weight(FontWeight::MEDIUM)
                                    .text_color(p.negative)
                                    .child(err),
                            )
                        })
                        // Footer actions
                        .child(
                            div()
                                .pt_2()
                                .border_t_1()
                                .border_color(p.border)
                                .flex()
                                .flex_row()
                                .items_center()
                                .justify_end()
                                .gap_2()
                                .child(
                                    div()
                                        .id("modal-cancel-btn")
                                        .h(px(36.0))
                                        .px_4()
                                        .rounded_md()
                                        .bg(p.bg_subtle)
                                        .border_1()
                                        .border_color(p.border_strong)
                                        .hover(|s| s.bg(p.bg_hover))
                                        .cursor_pointer()
                                        .flex()
                                        .items_center()
                                        .text_size(px(13.0))
                                        .font_weight(FontWeight::MEDIUM)
                                        .text_color(p.text_secondary)
                                        .on_click(cx.listener(|this, _, _, cx| {
                                            this.modal = None;
                                            cx.notify();
                                        }))
                                        .child("Cancel"),
                                )
                                .child(
                                    div()
                                        .id("modal-save-btn")
                                        .h(px(36.0))
                                        .px_4()
                                        .rounded_md()
                                        .bg(p.accent)
                                        .hover(|s| s.bg(p.accent_hover))
                                        .cursor_pointer()
                                        .flex()
                                        .items_center()
                                        .text_size(px(13.0))
                                        .font_weight(FontWeight::SEMIBOLD)
                                        .text_color(p.text_on_accent)
                                        .on_click(cx.listener(|this, _, _, cx| {
                                            this.save_modal(cx);
                                        }))
                                        .child(if is_edit {
                                            "Save Changes"
                                        } else {
                                            "Add Expense"
                                        }),
                                ),
                        ),
                ),
        )
    }
}

impl Render for SplitTripApp {
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let p = Palette::for_mode(self.theme_mode);
        let balances = self.trip.balances();
        let transfers = self.trip.settlements();

        div()
            .relative()
            .size_full()
            .bg(p.bg_canvas)
            .text_color(p.text_primary)
            .font_family(SharedString::from(".SystemUIFont"))
            .track_focus(&self.focus_handle)
            .on_action(cx.listener(Self::close_modal))
            .on_action(cx.listener(Self::quit_app))
            .flex()
            .flex_col()
            .child(self.render_header(p, cx))
            .child(
                div()
                    .flex_1()
                    .min_h_0()
                    .w_full()
                    .p_5()
                    .flex()
                    .flex_row()
                    .gap_5()
                    // Left column: Participants + Expenses
                    .child(
                        div()
                            .flex_1()
                            .min_w_0()
                            .min_h_0()
                            .flex()
                            .flex_col()
                            .gap_4()
                            .child(self.render_participants_card(p, cx))
                            .child(self.render_expenses_card(p, cx)),
                    )
                    // Right column: Live Balances + Settlement Plan
                    .child(
                        div()
                            .w(px(430.0))
                            .flex_shrink_0()
                            .min_h_0()
                            .flex()
                            .flex_col()
                            .gap_4()
                            .child(self.render_balances_card(&balances, p))
                            .child(self.render_settlement_card(&transfers, p, cx)),
                    ),
            )
            .when_some(self.render_expense_modal(p, cx), |el, modal| el.child(modal))
    }
}

#[cfg(test)]
mod ui_tests {
    use super::*;
    use gpui::TestAppContext;

    #[gpui::test]
    fn gpui_test_app_flows_and_settlement_verification(cx: &mut TestAppContext) {
        let dir = tempfile::tempdir().unwrap();
        let storage_path = dir.path().join("trip.json");

        cx.update(SplitTripApp::bind_keys);
        let window = cx.add_window(|_, cx| SplitTripApp::new(storage_path.clone(), cx));

        // Draw initial light-mode frame
        cx.run_until_parked();

        // Toggle dark mode and verify global theme updates
        window
            .update(cx, |app, _window, cx| {
                assert_eq!(app.theme_mode, ThemeMode::Light);
                app.toggle_theme(cx);
                assert_eq!(app.theme_mode, ThemeMode::Dark);
                assert_eq!(cx.global::<AppTheme>().0, ThemeMode::Dark);
                app.toggle_theme(cx);
                assert_eq!(app.theme_mode, ThemeMode::Light);
            })
            .unwrap();

        // Test adding participant + duplicate validation + removal
        window
            .update(cx, |app, window, cx| {
                app.participant_input
                    .update(cx, |inp, cx| inp.set_text("Ken", cx));
                app.submit_add_participant(window, cx);
                assert!(app.participant_error.is_some());

                app.participant_input
                    .update(cx, |inp, cx| inp.set_text("Sora", cx));
                app.submit_add_participant(window, cx);
                assert!(app.participant_error.is_none());
                assert!(app.trip.participants.contains(&"Sora".to_string()));

                app.remove_participant("Sora", cx);
                assert!(!app.trip.participants.contains(&"Sora".to_string()));
            })
            .unwrap();

        // Test adding a new expense via modal and verifying balances & settlements
        window
            .update(cx, |app, window, cx| {
                app.open_add_modal(window, cx);
                let modal = app.modal.as_ref().unwrap();
                modal
                    .description_input
                    .update(cx, |inp, cx| inp.set_text("Gion tea ceremony", cx));
                modal
                    .amount_input
                    .update(cx, |inp, cx| inp.set_text("8000", cx));
                app.save_modal(cx);

                assert!(app.modal.is_none(), "modal closes after valid save");
                assert_eq!(app.trip.expenses.len(), 7);
                assert_eq!(app.trip.total_spend(), 147_800);

                let balances = app.trip.balances();
                let net_sum: i64 = balances.iter().map(|b| b.net_balance).sum();
                assert_eq!(net_sum, 0);

                // Verify clipboard copy summary
                app.copy_settlement_summary(cx);
                assert!(app.copied_feedback);
                let clip = cx.read_from_clipboard().and_then(|c| c.text()).unwrap();
                assert!(clip.contains("Kyoto Weekend"));
                assert!(clip.contains("Minimum Transfers:"));

                // Verify custom split modal validation + fill_custom_equally + edit + filters + reset
                let last_exp = app.trip.expenses.last().unwrap().clone();
                app.open_edit_modal(&last_exp, window, cx);
                {
                    let modal = app.modal.as_mut().unwrap();
                    modal.split_tab = ModalSplitTab::Custom;
                    for input in modal.custom_inputs.values() {
                        input.update(cx, |inp, cx| inp.set_text("1000", cx));
                    }
                }
                app.save_modal(cx);
                assert!(
                    app.modal.as_ref().and_then(|m| m.error.as_ref()).is_some(),
                    "mismatched custom split should report error"
                );
                app.fill_custom_equally(cx);
                app.save_modal(cx);
                assert!(app.modal.is_none(), "balanced custom split saves cleanly");

                // Category & payer filters
                app.filter_category = Some(Category::Food);
                assert!(app.filtered_expenses().iter().all(|e| e.category == Category::Food));
                app.filter_payer = Some("Yuki".to_string());
                assert!(app.filtered_expenses().iter().all(|e| e.payer == "Yuki"));

                // Reset Sample restores 6 Kyoto expenses
                app.reset_sample(cx);
                assert_eq!(app.trip.expenses.len(), 6);
                assert_eq!(app.trip.total_spend(), 139_800);
            })
            .unwrap();

        // Verify JSON persisted to disk after reset
        let reloaded = TripData::load_or_seed(&storage_path);
        assert_eq!(reloaded.expenses.len(), 6);
        assert_eq!(reloaded.total_spend(), 139_800);
    }
}
