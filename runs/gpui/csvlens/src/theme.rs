use gpui::{Hsla, rgb, rgba};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ThemeMode {
    Light,
    Dark,
}

impl ThemeMode {
    pub fn toggle(self) -> Self {
        match self {
            ThemeMode::Light => ThemeMode::Dark,
            ThemeMode::Dark => ThemeMode::Light,
        }
    }
}

#[derive(Clone, Copy, Debug)]
pub struct Theme {
    pub mode: ThemeMode,
    pub bg_app: Hsla,
    pub bg_toolbar: Hsla,
    pub bg_filter_bar: Hsla,
    pub bg_surface: Hsla,
    pub bg_surface_alt: Hsla,
    pub bg_header: Hsla,
    pub bg_header_hover: Hsla,
    pub bg_input: Hsla,
    pub bg_button: Hsla,
    pub bg_button_hover: Hsla,
    pub bg_primary: Hsla,
    pub bg_primary_hover: Hsla,
    pub bg_row_hover: Hsla,
    pub bg_row_selected: Hsla,
    pub bg_inspector: Hsla,
    pub bg_inspector_card: Hsla,
    pub bg_pill: Hsla,
    pub bg_pill_hover: Hsla,
    pub bg_pill_active: Hsla,
    pub bg_footer: Hsla,
    pub border: Hsla,
    pub border_subtle: Hsla,
    pub border_focus: Hsla,
    pub text_primary: Hsla,
    pub text_secondary: Hsla,
    pub text_muted: Hsla,
    pub text_accent: Hsla,
    pub text_on_primary: Hsla,
    pub text_on_pill_active: Hsla,
    pub scrollbar_thumb: Hsla,
    pub scrollbar_thumb_hover: Hsla,
}

impl Theme {
    pub fn for_mode(mode: ThemeMode) -> Self {
        match mode {
            ThemeMode::Light => Self::light(),
            ThemeMode::Dark => Self::dark(),
        }
    }

    pub fn light() -> Self {
        Self {
            mode: ThemeMode::Light,
            bg_app: rgb(0xf8fafc).into(),
            bg_toolbar: rgb(0xffffff).into(),
            bg_filter_bar: rgb(0xf1f5f9).into(),
            bg_surface: rgb(0xffffff).into(),
            bg_surface_alt: rgb(0xf8fafc).into(),
            bg_header: rgb(0xf1f5f9).into(),
            bg_header_hover: rgb(0xe2e8f0).into(),
            bg_input: rgb(0xffffff).into(),
            bg_button: rgb(0xffffff).into(),
            bg_button_hover: rgb(0xf1f5f9).into(),
            bg_primary: rgb(0x2563eb).into(),
            bg_primary_hover: rgb(0x1d4ed8).into(),
            bg_row_hover: rgb(0xf1f5f9).into(),
            bg_row_selected: rgb(0xdbeafe).into(),
            bg_inspector: rgb(0xf8fafc).into(),
            bg_inspector_card: rgb(0xffffff).into(),
            bg_pill: rgb(0xffffff).into(),
            bg_pill_hover: rgb(0xe2e8f0).into(),
            bg_pill_active: rgb(0x1e293b).into(),
            bg_footer: rgb(0xf1f5f9).into(),
            border: rgb(0xcbd5e1).into(),
            border_subtle: rgb(0xe2e8f0).into(),
            border_focus: rgb(0x2563eb).into(),
            text_primary: rgb(0x0f172a).into(),
            text_secondary: rgb(0x334155).into(),
            text_muted: rgb(0x64748b).into(),
            text_accent: rgb(0x2563eb).into(),
            text_on_primary: rgb(0xffffff).into(),
            text_on_pill_active: rgb(0xffffff).into(),
            scrollbar_thumb: rgba(0x64748b88).into(),
            scrollbar_thumb_hover: rgba(0x475569cc).into(),
        }
    }

    pub fn dark() -> Self {
        Self {
            mode: ThemeMode::Dark,
            bg_app: rgb(0x0f172a).into(),
            bg_toolbar: rgb(0x1e293b).into(),
            bg_filter_bar: rgb(0x162032).into(),
            bg_surface: rgb(0x0f172a).into(),
            bg_surface_alt: rgb(0x131d31).into(),
            bg_header: rgb(0x1e293b).into(),
            bg_header_hover: rgb(0x283548).into(),
            bg_input: rgb(0x0f172a).into(),
            bg_button: rgb(0x263449).into(),
            bg_button_hover: rgb(0x334155).into(),
            bg_primary: rgb(0x3b82f6).into(),
            bg_primary_hover: rgb(0x2563eb).into(),
            bg_row_hover: rgb(0x1e293b).into(),
            bg_row_selected: rgb(0x1e3a5f).into(),
            bg_inspector: rgb(0x162032).into(),
            bg_inspector_card: rgb(0x1e293b).into(),
            bg_pill: rgb(0x1e293b).into(),
            bg_pill_hover: rgb(0x334155).into(),
            bg_pill_active: rgb(0x3b82f6).into(),
            bg_footer: rgb(0x162032).into(),
            border: rgb(0x334155).into(),
            border_subtle: rgb(0x1e293b).into(),
            border_focus: rgb(0x60a5fa).into(),
            text_primary: rgb(0xf1f5f9).into(),
            text_secondary: rgb(0xcbd5e1).into(),
            text_muted: rgb(0x94a3b8).into(),
            text_accent: rgb(0x60a5fa).into(),
            text_on_primary: rgb(0xffffff).into(),
            text_on_pill_active: rgb(0xffffff).into(),
            scrollbar_thumb: rgba(0x94a3b866).into(),
            scrollbar_thumb_hover: rgba(0x94a3b8aa).into(),
        }
    }

    pub fn status_badge(&self, value: &str) -> (Hsla, Hsla) {
        let lower = value.to_ascii_lowercase();
        match self.mode {
            ThemeMode::Light => match lower.as_str() {
                "paid" | "active" | "completed" | "success" => {
                    (rgb(0xdcfce7).into(), rgb(0x166534).into())
                }
                "pending" | "in progress" | "processing" => {
                    (rgb(0xfef3c7).into(), rgb(0x92400e).into())
                }
                "overdue" | "failed" | "error" | "cancelled" => {
                    (rgb(0xfee2e2).into(), rgb(0x991b1b).into())
                }
                "refunded" => (rgb(0xede9fe).into(), rgb(0x5b21b6).into()),
                "draft" => (rgb(0xe2e8f0).into(), rgb(0x334155).into()),
                _ => (rgb(0xe0f2fe).into(), rgb(0x075985).into()),
            },
            ThemeMode::Dark => match lower.as_str() {
                "paid" | "active" | "completed" | "success" => {
                    (rgb(0x14532d).into(), rgb(0x86efac).into())
                }
                "pending" | "in progress" | "processing" => {
                    (rgb(0x78350f).into(), rgb(0xfde68a).into())
                }
                "overdue" | "failed" | "error" | "cancelled" => {
                    (rgb(0x7f1d1d).into(), rgb(0xfca5a5).into())
                }
                "refunded" => (rgb(0x4c1d95).into(), rgb(0xddd6fe).into()),
                "draft" => (rgb(0x334155).into(), rgb(0xcbd5e1).into()),
                _ => (rgb(0x0c4a6e).into(), rgb(0xbae6fd).into()),
            },
        }
    }
}
