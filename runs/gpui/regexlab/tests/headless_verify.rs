use gpui::TestAppContext;
use regexlab::{InspectorTab, RegexLab, ThemeMode, presets::PRESETS, text_input};

#[gpui::test]
fn gpui_view_renders_and_updates_live(cx: &mut TestAppContext) {
    cx.update(text_input::bind_keys);
    let (view, cx) = cx.add_window_view(|_window, cx| RegexLab::new(cx));

    // Initial HTTP Access Logs preset is loaded and rendered.
    view.read_with(cx, |app, _| {
        let res = app.eval_result();
        assert!(res.error.is_none());
        assert_eq!(res.matches.len(), 7);
        assert_eq!(res.group_count, 7);
        assert!(res.replaced.contains("GET /api/v2/users?limit=25 -> HTTP 200 (4821 B)"));
        assert_eq!(app.theme_mode(), ThemeMode::Light);
    });

    // Switch to Dark mode and verify render completes cleanly.
    view.update(cx, |app, cx| {
        app.set_theme_mode(ThemeMode::Dark, cx);
    });
    cx.run_until_parked();
    view.read_with(cx, |app, _| {
        assert_eq!(app.theme_mode(), ThemeMode::Dark);
    });

    // Switch to Replace tab and customize template.
    view.update(cx, |app, cx| {
        app.set_active_tab(InspectorTab::Replace, cx);
        app.set_replacement_text("[$method] $path -> $status", cx);
    });
    cx.run_until_parked();
    view.read_with(cx, |app, _| {
        assert!(app.eval_result().replaced.contains("[POST] /api/v2/sessions -> 201"));
    });

    // Switch through all 5 presets and confirm matches update live.
    for preset in PRESETS {
        view.update(cx, |app, cx| {
            app.apply_preset(preset, cx);
        });
        cx.run_until_parked();
        view.read_with(cx, |app, _| {
            let res = app.eval_result();
            assert!(res.error.is_none(), "preset {} errored", preset.name);
            assert!(!res.matches.is_empty(), "preset {} had 0 matches", preset.name);
        });
    }

    // Invalid regex renders inline error banner without panicking.
    view.update(cx, |app, cx| {
        app.set_pattern_text("([unclosed", cx);
    });
    cx.run_until_parked();
    view.read_with(cx, |app, _| {
        assert!(app.eval_result().error.is_some());
        assert!(app.eval_result().matches.is_empty());
    });

    // Flag toggle updates live match results.
    view.update(cx, |app, cx| {
        app.apply_preset(&PRESETS[0], cx);
        app.set_pattern_text("get", cx);
    });
    cx.run_until_parked();
    view.read_with(cx, |app, _| {
        assert_eq!(app.eval_result().matches.len(), 0);
    });

    view.update(cx, |app, cx| {
        app.toggle_case_insensitive(cx);
    });
    cx.run_until_parked();
    view.read_with(cx, |app, _| {
        assert_eq!(app.eval_result().matches.len(), 3);
    });
}
