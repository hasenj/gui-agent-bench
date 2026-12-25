use gpui::{Hsla, rgb, rgba};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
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

#[derive(Debug, Clone, Copy)]
pub struct GroupColor {
    pub bg: Hsla,
    pub fg: Hsla,
    pub pill_bg: Hsla,
    pub pill_border: Hsla,
}

#[derive(Debug, Clone, Copy)]
pub struct Palette {
    pub window_bg: Hsla,
    pub toolbar_bg: Hsla,
    pub panel_bg: Hsla,
    pub panel_header_bg: Hsla,
    pub input_bg: Hsla,
    pub code_bg: Hsla,
    pub gutter_bg: Hsla,
    pub status_bg: Hsla,
    pub hover_bg: Hsla,
    pub row_bg: Hsla,
    pub row_selected_bg: Hsla,

    pub border: Hsla,
    pub border_subtle: Hsla,
    pub border_focus: Hsla,

    pub text: Hsla,
    pub text_secondary: Hsla,
    pub text_muted: Hsla,
    pub placeholder: Hsla,

    pub accent: Hsla,
    pub accent_bg: Hsla,
    pub accent_border: Hsla,
    pub accent_text: Hsla,
    pub accent_fg_on_solid: Hsla,

    pub selection_bg: Hsla,
    pub cursor: Hsla,

    pub error_bg: Hsla,
    pub error_border: Hsla,
    pub error_text: Hsla,

    pub success_dot: Hsla,
    pub success_bg: Hsla,
    pub success_text: Hsla,

    pub match_bg: Hsla,
    pub match_fg: Hsla,
    pub match_selected_bg: Hsla,
    pub match_selected_fg: Hsla,

    pub groups: [GroupColor; 6],
}

impl Palette {
    pub fn for_mode(mode: ThemeMode) -> Self {
        match mode {
            ThemeMode::Light => Self::light(),
            ThemeMode::Dark => Self::dark(),
        }
    }

    pub fn group_color(&self, group_index: usize) -> GroupColor {
        let idx = group_index.saturating_sub(1) % self.groups.len();
        self.groups[idx]
    }

    pub fn light() -> Self {
        Self {
            window_bg: rgb(0xf1f5f9).into(),
            toolbar_bg: rgb(0xffffff).into(),
            panel_bg: rgb(0xffffff).into(),
            panel_header_bg: rgb(0xf8fafc).into(),
            input_bg: rgb(0xffffff).into(),
            code_bg: rgb(0xfafbfd).into(),
            gutter_bg: rgb(0xf1f5f9).into(),
            status_bg: rgb(0xf8fafc).into(),
            hover_bg: rgb(0xf1f5f9).into(),
            row_bg: rgb(0xffffff).into(),
            row_selected_bg: rgb(0xeff6ff).into(),

            border: rgb(0xd5dde7).into(),
            border_subtle: rgb(0xe6ecf2).into(),
            border_focus: rgb(0x2563eb).into(),

            text: rgb(0x0f172a).into(),
            text_secondary: rgb(0x334155).into(),
            text_muted: rgb(0x64748b).into(),
            placeholder: rgb(0x94a3b8).into(),

            accent: rgb(0x2563eb).into(),
            accent_bg: rgb(0xeff6ff).into(),
            accent_border: rgb(0x93c5fd).into(),
            accent_text: rgb(0x1d4ed8).into(),
            accent_fg_on_solid: rgb(0xffffff).into(),

            selection_bg: rgba(0x2563eb33).into(),
            cursor: rgb(0x2563eb).into(),

            error_bg: rgb(0xfef2f2).into(),
            error_border: rgb(0xfca5a5).into(),
            error_text: rgb(0xb91c1c).into(),

            success_dot: rgb(0x10b981).into(),
            success_bg: rgb(0xecfdf5).into(),
            success_text: rgb(0x047857).into(),

            match_bg: rgba(0xf59e0b38).into(),
            match_fg: rgb(0x78350f).into(),
            match_selected_bg: rgba(0x2563eb3d).into(),
            match_selected_fg: rgb(0x1e3a8a).into(),

            groups: [
                // $1 Blue
                GroupColor {
                    bg: rgba(0x3b82f636).into(),
                    fg: rgb(0x1e40af).into(),
                    pill_bg: rgb(0xdbeafe).into(),
                    pill_border: rgb(0x93c5fd).into(),
                },
                // $2 Emerald
                GroupColor {
                    bg: rgba(0x10b98136).into(),
                    fg: rgb(0x065f46).into(),
                    pill_bg: rgb(0xd1fae5).into(),
                    pill_border: rgb(0x6ee7b7).into(),
                },
                // $3 Violet
                GroupColor {
                    bg: rgba(0x8b5cf636).into(),
                    fg: rgb(0x5b21b6).into(),
                    pill_bg: rgb(0xede9fe).into(),
                    pill_border: rgb(0xc4b5fd).into(),
                },
                // $4 Amber
                GroupColor {
                    bg: rgba(0xf59e0b42).into(),
                    fg: rgb(0x92400e).into(),
                    pill_bg: rgb(0xfef3c7).into(),
                    pill_border: rgb(0xfcd34d).into(),
                },
                // $5 Rose
                GroupColor {
                    bg: rgba(0xf43f5e36).into(),
                    fg: rgb(0x9f1239).into(),
                    pill_bg: rgb(0xffe4e6).into(),
                    pill_border: rgb(0xfda4af).into(),
                },
                // $6 Cyan
                GroupColor {
                    bg: rgba(0x06b6d438).into(),
                    fg: rgb(0x155e75).into(),
                    pill_bg: rgb(0xcffafe).into(),
                    pill_border: rgb(0x67e8f9).into(),
                },
            ],
        }
    }

    pub fn dark() -> Self {
        Self {
            window_bg: rgb(0x0d1117).into(),
            toolbar_bg: rgb(0x131922).into(),
            panel_bg: rgb(0x151b24).into(),
            panel_header_bg: rgb(0x1a222e).into(),
            input_bg: rgb(0x0f141c).into(),
            code_bg: rgb(0x10151e).into(),
            gutter_bg: rgb(0x141a24).into(),
            status_bg: rgb(0x131922).into(),
            hover_bg: rgb(0x1d2636).into(),
            row_bg: rgb(0x161d27).into(),
            row_selected_bg: rgb(0x17253e).into(),

            border: rgb(0x283344).into(),
            border_subtle: rgb(0x1f2837).into(),
            border_focus: rgb(0x60a5fa).into(),

            text: rgb(0xe6edf3).into(),
            text_secondary: rgb(0xb8c4d4).into(),
            text_muted: rgb(0x7d8a9f).into(),
            placeholder: rgb(0x526075).into(),

            accent: rgb(0x3b82f6).into(),
            accent_bg: rgb(0x172642).into(),
            accent_border: rgb(0x2d5aa6).into(),
            accent_text: rgb(0x93c5fd).into(),
            accent_fg_on_solid: rgb(0xffffff).into(),

            selection_bg: rgba(0x60a5fa44).into(),
            cursor: rgb(0x60a5fa).into(),

            error_bg: rgb(0x2c1418).into(),
            error_border: rgb(0x7f1d1d).into(),
            error_text: rgb(0xfca5a5).into(),

            success_dot: rgb(0x34d399).into(),
            success_bg: rgb(0x0e2a22).into(),
            success_text: rgb(0x6ee7b7).into(),

            match_bg: rgba(0xf59e0b36).into(),
            match_fg: rgb(0xfde68a).into(),
            match_selected_bg: rgba(0x3b82f658).into(),
            match_selected_fg: rgb(0xdbeafe).into(),

            groups: [
                // $1 Blue
                GroupColor {
                    bg: rgba(0x3b82f648).into(),
                    fg: rgb(0x93c5fd).into(),
                    pill_bg: rgb(0x162542).into(),
                    pill_border: rgb(0x254b82).into(),
                },
                // $2 Emerald
                GroupColor {
                    bg: rgba(0x10b98144).into(),
                    fg: rgb(0x6ee7b7).into(),
                    pill_bg: rgb(0x0e2a23).into(),
                    pill_border: rgb(0x185c49).into(),
                },
                // $3 Violet
                GroupColor {
                    bg: rgba(0x8b5cf64a).into(),
                    fg: rgb(0xc4b5fd).into(),
                    pill_bg: rgb(0x24193f).into(),
                    pill_border: rgb(0x4b3285).into(),
                },
                // $4 Amber
                GroupColor {
                    bg: rgba(0xf59e0b46).into(),
                    fg: rgb(0xfcd34d).into(),
                    pill_bg: rgb(0x30220d).into(),
                    pill_border: rgb(0x6e4b16).into(),
                },
                // $5 Rose
                GroupColor {
                    bg: rgba(0xf43f5e48).into(),
                    fg: rgb(0xfda4af).into(),
                    pill_bg: rgb(0x341520).into(),
                    pill_border: rgb(0x7a2741).into(),
                },
                // $6 Cyan
                GroupColor {
                    bg: rgba(0x06b6d448).into(),
                    fg: rgb(0x67e8f9).into(),
                    pill_bg: rgb(0x0d2a33).into(),
                    pill_border: rgb(0x195d70).into(),
                },
            ],
        }
    }
}
