mod app;
mod data;
mod search_input;
mod theme;

use std::path::PathBuf;

use gpui::{App, Application, Bounds, Focusable, WindowBounds, WindowOptions, prelude::*, px, size};

use crate::app::CsvLensApp;
use crate::data::resolve_default_csv_path;

fn main() {
    let cli_arg = std::env::args().nth(1).map(PathBuf::from);
    let initial_path = resolve_default_csv_path(cli_arg);

    Application::new().run(move |cx: &mut App| {
        cx.on_window_closed(|cx| {
            if cx.windows().is_empty() {
                cx.quit();
            }
        })
        .detach();

        let bounds = Bounds::centered(None, size(px(1280.0), px(800.0)), cx);
        cx.open_window(
            WindowOptions {
                window_bounds: Some(WindowBounds::Windowed(bounds)),
                titlebar: Some(gpui::TitlebarOptions {
                    title: Some("csvlens — Fast Local CSV Inspector".into()),
                    ..Default::default()
                }),
                focus: true,
                ..Default::default()
            },
            move |window, cx| {
                let view = cx.new(|cx| CsvLensApp::new(initial_path.clone(), cx));
                view.read(cx).focus_handle(cx).focus(window);
                view
            },
        )
        .expect("failed to open csvlens window");

        cx.activate(true);
    });
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::app::CsvLensApp;
    use crate::data::{CsvTable, TableViewState, format_number_with_commas, resolve_default_csv_path};
    use crate::theme::ThemeMode;

    #[test]
    fn test_csv_load_sort_filter_and_export() {
        let sample = "\
id,region,amount_usd,status,notes
INV-1,Tokyo,120.50,Paid,First invoice
INV-2,Osaka,9.99,Overdue,Urgent follow-up
INV-3,New York,1500.00,Pending,Annual contract
INV-4,Tokyo,45.25,Paid,Renewal note";

        let table = CsvTable::from_reader(sample.as_bytes(), "test.csv".to_string()).unwrap();
        assert_eq!(table.row_count(), 4);
        assert_eq!(table.col_count(), 5);
        assert_eq!(table.numeric_cols, vec![false, false, true, false, false]);
        assert_eq!(table.filter_col, Some(3));
        assert_eq!(table.filter_values, vec!["Overdue", "Paid", "Pending"]);

        let mut state = TableViewState::new(table);
        assert_eq!(state.visible_count(), 4);

        // Numeric-aware ascending sort on amount_usd (col 2)
        state.toggle_sort(2);
        let amounts: Vec<&str> = state
            .visible_indices
            .iter()
            .map(|&i| state.table.rows[i][2].as_str())
            .collect();
        assert_eq!(amounts, vec!["9.99", "45.25", "120.50", "1500.00"]);

        // Numeric-aware descending sort on amount_usd
        state.toggle_sort(2);
        let amounts_desc: Vec<&str> = state
            .visible_indices
            .iter()
            .map(|&i| state.table.rows[i][2].as_str())
            .collect();
        assert_eq!(amounts_desc, vec!["1500.00", "120.50", "45.25", "9.99"]);

        // Status filter + search query
        state.set_filter(Some("Paid".to_string()));
        assert_eq!(state.visible_count(), 2);

        state.set_search("renewal".to_string());
        assert_eq!(state.visible_count(), 1);
        assert_eq!(state.selected_row().unwrap().1[0], "INV-4");

        // Export filtered CSV and verify round-trip
        let out_path = std::env::temp_dir().join("csvlens_unit_test_export.csv");
        let written = state.export_filtered(&out_path).unwrap();
        assert_eq!(written, 1);

        let exported = CsvTable::from_path(&out_path).unwrap();
        assert_eq!(exported.row_count(), 1);
        assert_eq!(exported.rows[0][0], "INV-4");
        let _ = std::fs::remove_file(&out_path);
    }

    #[test]
    fn test_50k_fixture_performance_and_format() {
        assert_eq!(format_number_with_commas(0), "0");
        assert_eq!(format_number_with_commas(999), "999");
        assert_eq!(format_number_with_commas(50_000), "50,000");

        let fixture = resolve_default_csv_path(None).expect("sample_50k.csv fixture must exist");
        let table = CsvTable::from_path(&fixture).expect("load sample_50k.csv");
        assert_eq!(table.row_count(), 50_000);
        assert_eq!(table.col_count(), 8);
        assert!(table.numeric_cols[5], "amount_usd should be detected as numeric");
        assert_eq!(table.filter_col_name(), Some("status"));

        let mut state = TableViewState::new(table);
        state.toggle_sort(5); // sort amount_usd asc
        let first_amt: f64 = state.table.rows[state.visible_indices[0]][5]
            .parse()
            .unwrap();
        let last_amt: f64 = state.table.rows[*state.visible_indices.last().unwrap()][5]
            .parse()
            .unwrap();
        assert!(first_amt <= last_amt);

        state.set_filter(Some("Overdue".to_string()));
        assert!(state.visible_count() > 0 && state.visible_count() < 50_000);

        state.set_search("tokyo".to_string());
        assert!(state.visible_count() > 0);
        for &idx in &state.visible_indices {
            assert_eq!(state.table.rows[idx][6], "Overdue");
            assert!(state.table.search_haystacks[idx].contains("tokyo"));
        }
    }

    #[gpui::test]
    fn test_gpui_view_render_and_interactions(cx: &mut TestAppContext) {
        let fixture = resolve_default_csv_path(None).expect("sample_50k.csv fixture must exist");
        let (view, cx) = cx.add_window_view(|_window, cx| CsvLensApp::new(Some(fixture), cx));

        cx.run_until_parked();

        let paid_count = view.update(cx, |this, cx| {
            assert_eq!(this.state.table.row_count(), 50_000);
            assert_eq!(this.state.visible_count(), 50_000);
            assert_eq!(this.theme_mode, ThemeMode::Light);

            // Row navigation
            this.move_row_selection(3, cx);
            assert_eq!(this.state.selected_visible_row, Some(3));

            // Theme toggle
            this.toggle_theme(cx);
            assert_eq!(this.theme_mode, ThemeMode::Dark);
            this.toggle_theme(cx);
            assert_eq!(this.theme_mode, ThemeMode::Light);

            // Numeric sort on amount_usd (col 5)
            this.toggle_sort_column(5, cx);
            assert_eq!(this.state.sort_col, Some(5));
            assert!(this.state.sort_asc);

            // Status filter
            this.set_status_filter(Some("Paid".to_string()), cx);
            let paid_count = this.state.visible_count();
            assert!(paid_count > 0 && paid_count < 50_000);

            // Live search filter (emits SearchInputEvent::Changed processed on effect flush)
            this.set_search_query("Tokyo".to_string(), cx);
            paid_count
        });

        cx.run_until_parked();

        view.read_with(cx, |this, _| {
            let tokyo_paid = this.state.visible_count();
            assert!(tokyo_paid > 0 && tokyo_paid < paid_count);
            let (_, row) = this.state.selected_row().expect("selected row after filter");
            assert_eq!(row[6], "Paid");
        });
    }
}
