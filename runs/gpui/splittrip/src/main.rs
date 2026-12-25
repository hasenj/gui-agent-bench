mod app;
mod model;
mod text_input;
mod theme;

use app::SplitTripApp;
use gpui::{
    App, Application, Bounds, TitlebarOptions, WindowBounds, WindowOptions, prelude::*, px, size,
};
use model::TripData;

fn main() {
    Application::new().run(|cx: &mut App| {
        SplitTripApp::bind_keys(cx);
        let bounds = Bounds::centered(None, size(px(1280.0), px(840.0)), cx);
        let storage_path = TripData::default_storage_path();

        cx.open_window(
            WindowOptions {
                window_bounds: Some(WindowBounds::Windowed(bounds)),
                titlebar: Some(TitlebarOptions {
                    title: Some("splittrip — Kyoto Weekend".into()),
                    ..Default::default()
                }),
                ..Default::default()
            },
            |_, cx| cx.new(|cx| SplitTripApp::new(storage_path, cx)),
        )
        .expect("failed to open splittrip window");
        cx.activate(true);
    });
}
