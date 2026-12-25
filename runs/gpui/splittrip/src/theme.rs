use crate::model::Category;
use gpui::{FontFeatures, Global, Hsla, Rgba, Styled, rgb, rgba};
use std::sync::Arc;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct AppTheme(pub ThemeMode);

impl Global for AppTheme {}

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

    pub fn is_dark(self) -> bool {
        matches!(self, ThemeMode::Dark)
    }
}

#[derive(Debug, Clone, Copy)]
pub struct Palette {
    pub bg_canvas: Rgba,
    pub bg_card: Rgba,
    pub bg_subtle: Rgba,
    pub bg_hover: Rgba,
    pub bg_input: Rgba,
    pub bg_overlay: Rgba,

    pub border: Rgba,
    pub border_strong: Rgba,

    pub text_primary: Rgba,
    pub text_secondary: Rgba,
    pub text_muted: Rgba,
    pub text_on_accent: Rgba,

    pub accent: Rgba,
    pub accent_hover: Rgba,
    pub accent_soft: Rgba,

    pub positive: Rgba,
    pub positive_soft: Rgba,
    pub negative: Rgba,
    pub negative_soft: Rgba,
    pub warning: Rgba,
    pub warning_soft: Rgba,

    pub bar_track: Rgba,
    pub bar_zero: Rgba,
    pub selection: Rgba,
}

impl Palette {
    pub fn for_mode(mode: ThemeMode) -> Self {
        match mode {
            ThemeMode::Light => Self {
                bg_canvas: rgb(0xF8F5EF),
                bg_card: rgb(0xFFFFFF),
                bg_subtle: rgb(0xF2EDE4),
                bg_hover: rgb(0xEAE3D7),
                bg_input: rgb(0xFDFBF7),
                bg_overlay: rgba(0x1C191788),

                border: rgb(0xE6DFD3),
                border_strong: rgb(0xD2C7B7),

                text_primary: rgb(0x1F1C18),
                text_secondary: rgb(0x5E574E),
                text_muted: rgb(0x8D8478),
                text_on_accent: rgb(0xFFFFFF),

                accent: rgb(0xC6532D),
                accent_hover: rgb(0xAE4522),
                accent_soft: rgb(0xFBECE5),

                positive: rgb(0x1C7C54),
                positive_soft: rgb(0xE6F4EC),
                negative: rgb(0xC23B2B),
                negative_soft: rgb(0xFDECE9),
                warning: rgb(0xB4690E),
                warning_soft: rgb(0xFEF3E2),

                bar_track: rgb(0xEFEAE0),
                bar_zero: rgb(0xB8AE9F),
                selection: rgba(0xC6532D38),
            },
            ThemeMode::Dark => Self {
                bg_canvas: rgb(0x161513),
                bg_card: rgb(0x201E1B),
                bg_subtle: rgb(0x2A2723),
                bg_hover: rgb(0x34302B),
                bg_input: rgb(0x1A1816),
                bg_overlay: rgba(0x000000A8),

                border: rgb(0x332F2A),
                border_strong: rgb(0x47413A),

                text_primary: rgb(0xF4EFE7),
                text_secondary: rgb(0xB5ACA0),
                text_muted: rgb(0x827A70),
                text_on_accent: rgb(0xFFFFFF),

                accent: rgb(0xDF6D46),
                accent_hover: rgb(0xEA7E59),
                accent_soft: rgb(0x3B231B),

                positive: rgb(0x4CC68F),
                positive_soft: rgb(0x183428),
                negative: rgb(0xEC6F60),
                negative_soft: rgb(0x3A1F1D),
                warning: rgb(0xE6A142),
                warning_soft: rgb(0x372A18),

                bar_track: rgb(0x2C2925),
                bar_zero: rgb(0x5E574E),
                selection: rgba(0xDF6D4648),
            },
        }
    }

    pub fn category_colors(self, mode: ThemeMode, cat: Category) -> (Rgba, Rgba) {
        // Returns (background, foreground)
        match (mode, cat) {
            (ThemeMode::Light, Category::Food) => (rgb(0xFEF0DC), rgb(0xA45B0E)),
            (ThemeMode::Light, Category::Transit) => (rgb(0xE7EFFA), rgb(0x285B9E)),
            (ThemeMode::Light, Category::Lodging) => (rgb(0xFBE9E3), rgb(0xB04624)),
            (ThemeMode::Light, Category::Tickets) => (rgb(0xF2EAF9), rgb(0x6E3FA0)),
            (ThemeMode::Light, Category::Other) => (rgb(0xECEAE6), rgb(0x57534E)),

            (ThemeMode::Dark, Category::Food) => (rgb(0x382A18), rgb(0xF2B25C)),
            (ThemeMode::Dark, Category::Transit) => (rgb(0x1B2B40), rgb(0x7AB3F5)),
            (ThemeMode::Dark, Category::Lodging) => (rgb(0x3C231B), rgb(0xF08B6A)),
            (ThemeMode::Dark, Category::Tickets) => (rgb(0x2F223D), rgb(0xC59CF2)),
            (ThemeMode::Dark, Category::Other) => (rgb(0x2E2C29), rgb(0xB5AFA6)),
        }
    }

    pub fn avatar_colors(mode: ThemeMode, index: usize) -> (Rgba, Rgba) {
        let light = [
            (rgb(0xFBE9E3), rgb(0xB04624)),
            (rgb(0xE4F2EC), rgb(0x1A734E)),
            (rgb(0xE7EFFA), rgb(0x285B9E)),
            (rgb(0xF2EAF9), rgb(0x6E3FA0)),
            (rgb(0xFEF0DC), rgb(0xA45B0E)),
            (rgb(0xFCE8F1), rgb(0xA63667)),
        ];
        let dark = [
            (rgb(0x3D231B), rgb(0xF08B6A)),
            (rgb(0x183529), rgb(0x59CE99)),
            (rgb(0x1B2B40), rgb(0x7AB3F5)),
            (rgb(0x2F223D), rgb(0xC59CF2)),
            (rgb(0x382A18), rgb(0xF2B25C)),
            (rgb(0x3B1F2C), rgb(0xF08AB8)),
        ];
        match mode {
            ThemeMode::Light => light[index % light.len()],
            ThemeMode::Dark => dark[index % dark.len()],
        }
    }
}

pub trait TabularNumsExt: Styled + Sized {
    fn tabular_nums(mut self) -> Self {
        self.text_style()
            .get_or_insert_with(Default::default)
            .font_features = Some(FontFeatures(Arc::new(vec![("tnum".to_string(), 1)])));
        self
    }
}

impl<T: Styled> TabularNumsExt for T {}

pub fn hsla_from(c: Rgba) -> Hsla {
    c.into()
}
