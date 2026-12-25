use gpui::{
    App, AppContext as _, Application, Bounds, KeyBinding, TitlebarOptions, WindowBounds,
    WindowOptions, actions, px, size,
};
use regexlab::{RegexLab, text_input};

actions!(regexlab, [Quit]);

fn main() {
    Application::new().run(|cx: &mut App| {
        text_input::bind_keys(cx);
        cx.bind_keys([KeyBinding::new("cmd-q", Quit, None)]);
        cx.on_action(|_: &Quit, cx| cx.quit());

        let bounds = Bounds::centered(None, size(px(1280.0), px(820.0)), cx);
        cx.open_window(
            WindowOptions {
                window_bounds: Some(WindowBounds::Windowed(bounds)),
                titlebar: Some(TitlebarOptions {
                    title: Some("regexlab — Live Regex & Replacement Scratchpad".into()),
                    ..Default::default()
                }),
                ..Default::default()
            },
            |_window, cx| cx.new(RegexLab::new),
        )
        .expect("failed to open regexlab window");

        cx.activate(true);
    });
}
