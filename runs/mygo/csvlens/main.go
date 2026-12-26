package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Adaptive status badge colors resolved automatically by the active theme.
var (
	paidBg       = s.LightDark(s.Hex("#dcfce7"), s.Hex("#14532d"))
	paidFg       = s.LightDark(s.Hex("#166534"), s.Hex("#86efac"))
	pendingBg    = s.LightDark(s.Hex("#fef3c7"), s.Hex("#78350f"))
	pendingFg    = s.LightDark(s.Hex("#92400e"), s.Hex("#fcd34d"))
	overdueBg    = s.LightDark(s.Hex("#fee2e2"), s.Hex("#7f1d1d"))
	overdueFg    = s.LightDark(s.Hex("#991b1b"), s.Hex("#fca5a5"))
	refundedBg   = s.LightDark(s.Hex("#e0e7ff"), s.Hex("#312e81"))
	refundedFg   = s.LightDark(s.Hex("#3730a3"), s.Hex("#a5b4fc"))
	draftBg      = s.LightDark(s.Hex("#f1f5f9"), s.Hex("#1e293b"))
	draftFg      = s.LightDark(s.Hex("#475569"), s.Hex("#cbd5e1"))
	countBadgeBg = s.LightDark(s.Hex("#eff6ff"), s.Hex("#1e3a5f"))
	countBadgeFg = s.LightDark(s.Hex("#1d4ed8"), s.Hex("#93c5fd"))
	inspectorBg  = s.LightDark(s.Hex("#f8fafc"), s.Hex("#151821"))
	fieldCardBg  = s.LightDark(s.Hex("#ffffff"), s.Hex("#1c202c"))
)

// Shared style bundles decoded once.
var (
	rootStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	)
	toolbarStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 14),
		s.Gap(10),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	)
	filterBarStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 14),
		s.Gap(10),
		s.Align(s.Center),
		s.Background(s.Palette.Background),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	)
	statusBarStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(6, 14),
		s.Gap(12),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Border),
	)
	statusPillBase = s.Of(
		s.Padding(2, 8),
		s.Radius(999),
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.NoWrap(true),
	)
	inspectorPaneStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(inspectorBg),
	)
	inspectorHeaderStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 14),
		s.Gap(8),
		s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)
	fieldCardStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 12),
		s.Gap(4),
		s.Radius(8),
		s.Background(fieldCardBg),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
	fieldLabelStyle = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.TextMuted),
		s.LetterSpacing(0.4),
	)
	fieldValueStyle = s.Of(
		s.FontSize(13),
		s.TextColor(s.Palette.Text),
		s.LineHeight(1.4),
	)
)

func lightAppTheme() *ui.Theme {
	t := *ui.LightTheme()
	t.Background = s.Hex("#ffffff")
	t.Surface = s.Hex("#f6f8fa")
	t.SurfaceHover = s.Hex("#eef2f6")
	t.SurfacePressed = s.Hex("#e2e8f0")
	t.Border = s.Hex("#e2e8f0")
	t.BorderStrong = s.Hex("#cbd5e1")
	t.Text = s.Hex("#0f172a")
	t.TextMuted = s.Hex("#64748b")
	t.Accent = s.Hex("#2563eb")
	t.AccentHover = s.Hex("#1d4ed8")
	t.AccentPressed = s.Hex("#1e40af")
	t.AccentText = s.Hex("#ffffff")
	t.Selection = s.Hex("#dbeafe")
	t.Focus = s.Hex("#2563eb")
	t.Radius = 6
	return &t
}

func darkAppTheme() *ui.Theme {
	t := *ui.DarkTheme()
	t.Background = s.Hex("#11131a")
	t.Surface = s.Hex("#181b25")
	t.SurfaceHover = s.Hex("#222634")
	t.SurfacePressed = s.Hex("#2b3042")
	t.Border = s.Hex("#272c3a")
	t.BorderStrong = s.Hex("#3a4154")
	t.Text = s.Hex("#f1f5f9")
	t.TextMuted = s.Hex("#94a3b8")
	t.Accent = s.Hex("#3b82f6")
	t.AccentHover = s.Hex("#2563eb")
	t.AccentPressed = s.Hex("#1d4ed8")
	t.AccentText = s.Hex("#ffffff")
	t.Selection = s.Hex("#1e3a5f")
	t.Focus = s.Hex("#60a5fa")
	t.Radius = 6
	return &t
}

func statusColors(status string) (bg, fg s.Color) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "paid", "active", "completed", "approved", "success":
		return paidBg, paidFg
	case "pending", "processing", "in progress", "waiting":
		return pendingBg, pendingFg
	case "overdue", "failed", "cancelled", "canceled", "rejected", "error":
		return overdueBg, overdueFg
	case "refunded", "info", "review":
		return refundedBg, refundedFg
	default:
		return draftBg, draftFg
	}
}

// App holds the reactive state for csvlens.
type App struct {
	win *mygo.Window

	dataset         *ui.Signal[*Dataset]
	tableVersion    *ui.Signal[int]
	searchQuery     *ui.Signal[string]
	statusFilter    *ui.Signal[string]
	sortOrder       *ui.Signal[ui.SortOrder]
	selectedRow     *ui.Signal[int]
	darkMode        *ui.Signal[bool]
	inspectorWidth  *ui.Signal[float32]
	inspectorHidden *ui.Signal[bool]
	loadError       *ui.Signal[string]

	filteredRows  *ui.Memo[[]int]
	statusOptions *ui.Memo[[]string]
	rowCountText  *ui.Memo[string]
}

// NewApp creates an App instance with its reactive signals and memos.
func NewApp() *App {
	a := &App{
		dataset:         ui.NewSignalFunc(EmptyDataset(), func(x, y *Dataset) bool { return x == y }),
		tableVersion:    ui.NewSignal(0),
		searchQuery:     ui.NewSignal(""),
		statusFilter:    ui.NewSignal("All"),
		sortOrder:       ui.NewSignal(ui.SortOrder{}),
		selectedRow:     ui.NewSignal(-1),
		darkMode:        ui.NewSignal(false),
		inspectorWidth:  ui.NewSignal[float32](280),
		inspectorHidden: ui.NewSignal(false),
		loadError:       ui.NewSignal(""),
	}

	a.filteredRows = ui.NewMemoFunc(func() []int {
		return FilterAndSort(a.dataset.Get(), a.searchQuery.Get(), a.statusFilter.Get(), a.sortOrder.Get())
	}, nil)

	a.statusOptions = ui.NewMemoFunc(func() []string {
		return a.dataset.Get().FilterOptions
	}, slices.Equal)

	a.rowCountText = ui.NewMemo(func() string {
		total := len(a.dataset.Get().Rows)
		shown := len(a.filteredRows.Get())
		return fmt.Sprintf("Showing %s of %s rows", FormatInt(shown), FormatInt(total))
	})

	return a
}

// LoadFile loads a CSV file into the app state and resets filters and selection.
func (a *App) LoadFile(path string) error {
	ds, err := LoadCSV(path)
	if err != nil {
		a.loadError.Set(err.Error())
		return err
	}
	a.applyDataset(ds)
	return nil
}

func (a *App) applyDataset(ds *Dataset) {
	a.loadError.Set("")
	a.searchQuery.Set("")
	a.statusFilter.Set("All")
	a.sortOrder.Set(ui.SortOrder{})
	a.dataset.Set(ds)
	if len(ds.Rows) > 0 {
		a.selectedRow.Set(0)
	} else {
		a.selectedRow.Set(-1)
	}
	a.tableVersion.Update(func(v int) int { return v + 1 })
}

func (a *App) openFileDialog(ctx *ui.Context) {
	win := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win,
			Title:  "Open CSV File",
			Filters: []mygo.FileFilter{
				{Name: "CSV Files", Extensions: []string{"csv", "tsv", "txt"}},
			},
		})
		if err != nil {
			ctx.Post(func() {
				ctx.Toast("Failed to open file dialog: " + err.Error())
			})
			return
		}
		if len(paths) == 0 {
			return
		}
		ds, err := LoadCSV(paths[0])
		ctx.Post(func() {
			if err != nil {
				a.loadError.Set(err.Error())
				ctx.Toast("Failed to load CSV: " + err.Error())
				return
			}
			a.applyDataset(ds)
			if win != nil {
				win.SetTitle("csvlens — " + ds.FileName)
			}
			ctx.Toast(fmt.Sprintf("Loaded %s rows from %s", FormatInt(len(ds.Rows)), ds.FileName))
		})
	}()
}

func (a *App) exportFileDialog(ctx *ui.Context) {
	ds := a.dataset.Peek()
	indices := slices.Clone(a.filteredRows.Peek())
	if ds == nil || len(ds.Headers) == 0 {
		ctx.Toast("No CSV loaded to export")
		return
	}
	defaultName := "filtered.csv"
	if ds.FileName != "" {
		base := strings.TrimSuffix(ds.FileName, filepath.Ext(ds.FileName))
		defaultName = base + "_filtered.csv"
	}
	win := a.win
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      win,
			Title:       "Export Filtered CSV",
			DefaultPath: defaultName,
			Filters: []mygo.FileFilter{
				{Name: "CSV Files", Extensions: []string{"csv"}},
			},
		})
		if err != nil {
			ctx.Post(func() {
				ctx.Toast("Export dialog error: " + err.Error())
			})
			return
		}
		if path == "" {
			return
		}
		if err := ExportCSV(path, ds, indices); err != nil {
			ctx.Post(func() {
				ctx.Toast("Export failed: " + err.Error())
			})
			return
		}
		ctx.Post(func() {
			ctx.Toast(fmt.Sprintf("Exported %s rows to %s", FormatInt(len(indices)), filepath.Base(path)))
		})
	}()
}

func (a *App) copySelectedRow(ctx *ui.Context) {
	ds := a.dataset.Peek()
	idx := a.selectedRow.Peek()
	if ds == nil || idx < 0 || idx >= len(ds.Rows) {
		return
	}
	row := ds.Rows[idx]
	var sb strings.Builder
	for i, h := range ds.Headers {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(h)
		sb.WriteString(": ")
		if i < len(row) {
			sb.WriteString(row[i])
		}
	}
	ctx.WriteClipboard(sb.String())
	ctx.Toast(fmt.Sprintf("Copied Row #%s to clipboard", FormatInt(idx+1)))
}

func (a *App) view() {
	ctx := ui.Current()

	// Synchronize window theme with darkMode signal.
	ui.Effect(func() {
		if a.darkMode.Get() {
			ctx.SetTheme(darkAppTheme())
		} else {
			ctx.SetTheme(lightAppTheme())
		}
	})

	var searchInput ui.Element

	ui.Shortcut(ui.Cmd, ui.KeyO, func() { a.openFileDialog(ctx) })
	ui.Shortcut(ui.Cmd, ui.KeyE, func() { a.exportFileDialog(ctx) })
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		searchInput.Focus()
	})
	ui.Shortcut(ui.Cmd, ui.KeyI, func() {
		a.inspectorHidden.Set(!a.inspectorHidden.Peek())
	})

	ui.Column().Style(rootStyle).Children(func() {
		// Top application toolbar.
		ui.Row().Style(toolbarStyle).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text("csvlens").Style(
					s.FontSize(15),
					s.FontWeight(s.Bold),
					s.TextColor(s.Palette.Text),
					s.NoWrap(true),
				)
				ui.Text(func() string {
					name := a.dataset.Get().FileName
					if name == "" {
						return "No file loaded"
					}
					return name
				}).Style(
					s.FontSize(12),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.TextMuted),
					s.Padding(2, 8),
					s.Radius(6),
					s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.NoWrap(true),
				)
			})

			ui.PrimaryButton("Open CSV...").OnClick(func() {
				a.openFileDialog(ctx)
			})

			ui.Button("Export Filtered CSV...").Disabled(func() bool {
				return len(a.dataset.Get().Headers) == 0
			}).OnClick(func() {
				a.exportFileDialog(ctx)
			})

			ui.Spacer()

			ui.Button(func() string {
				if a.inspectorHidden.Get() {
					return "Show Inspector"
				}
				return "Hide Inspector"
			}).OnClick(func() {
				a.inspectorHidden.Set(!a.inspectorHidden.Peek())
			})

			ui.Button(func() string {
				if a.darkMode.Get() {
					return "Light Mode"
				}
				return "Dark Mode"
			}).Label("Toggle Theme").OnClick(func() {
				a.darkMode.Set(!a.darkMode.Peek())
			})
		})

		// Search & filter bar.
		ui.Row().Style(filterBarStyle).Children(func() {
			searchInput = ui.SearchField(a.searchQuery).
				Placeholder("Search across all columns...").
				Label("Search CSV")
			searchInput.Style(s.Width(320), s.MinWidth(180))

			ui.Show(func() bool { return a.dataset.Get().FilterCol >= 0 }, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(func() string {
						name := a.dataset.Get().FilterColName
						if len(name) > 0 {
							return strings.ToUpper(name[:1]) + name[1:] + ":"
						}
						return "Filter:"
					}).Style(
						s.FontSize(12),
						s.FontWeight(s.Medium),
						s.TextColor(s.Palette.TextMuted),
						s.NoWrap(true),
					)
					ui.Select(a.statusFilter, a.statusOptions).
						Label("Status Filter").
						Style(s.MinWidth(120))
				})
			})

			ui.Show(func() bool {
				return strings.TrimSpace(a.searchQuery.Get()) != "" ||
					(a.statusFilter.Get() != "" && a.statusFilter.Get() != "All")
			}, func() {
				ui.Button("Clear Filters").OnClick(func() {
					a.searchQuery.Set("")
					a.statusFilter.Set("All")
				})
			})

			ui.Spacer()

			ui.Text(a.rowCountText).Label("Row Count").Style(
				s.FontSize(12),
				s.FontWeight(s.Semibold),
				s.TextColor(countBadgeFg),
				s.Background(countBadgeBg),
				s.Padding(4, 10),
				s.Radius(999),
				s.NoWrap(true),
			)
		})

		// Error banner if loading failed.
		ui.Show(func() bool { return a.loadError.Get() != "" }, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(8, 14),
				s.Gap(8),
				s.Align(s.Center),
				s.Background(overdueBg),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Text(func() string { return "Error: " + a.loadError.Get() }).
					Style(s.FontSize(12), s.TextColor(overdueFg), s.Grow(1))
				ui.Button("Dismiss").OnClick(func() { a.loadError.Set("") })
			})
		})

		// Main split workspace: Virtualized CSV Table + Row Detail Inspector Pane.
		ui.Split(a.inspectorWidth, func() {
			a.tablePane(ctx)
		}, func() {
			a.inspectorPane(ctx)
		}).Second().
			Collapsed(a.inspectorHidden).
			Reset(280).
			Limits(ui.SplitLimits{FirstMin: 420, SecondMin: 240, SecondMax: 520}).
			Label("Inspector Divider").
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))

		// Bottom status bar.
		ui.Row().Style(statusBarStyle).Children(func() {
			ui.Text(func() string {
				ds := a.dataset.Get()
				if ds.Path == "" {
					return "Ready — click Open CSV... to load a file"
				}
				return ds.Path
			}).Style(
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
				s.Grow(1),
			)

			ui.Text(func() string {
				ord := a.sortOrder.Get()
				if ord.Column == "" {
					return ""
				}
				arrow := "↑"
				if ord.Descending {
					arrow = "↓"
				}
				return fmt.Sprintf("Sorted by %s %s", ord.Column, arrow)
			}).Style(
				s.FontSize(11),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Accent),
				s.NoWrap(true),
			)

			ui.Text(func() string {
				cols := len(a.dataset.Get().Headers)
				if cols == 0 {
					return ""
				}
				return fmt.Sprintf("%d columns", cols)
			}).Style(
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
				s.NoWrap(true),
			)
		})
	})
}

func (a *App) tablePane(ctx *ui.Context) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.DynamicOn(a.tableVersion.Get, func(int) {
			ds := a.dataset.Peek()
			if len(ds.Headers) == 0 {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(12),
					s.Padding(24),
				).Children(func() {
					ui.Text("No CSV file loaded").Style(
						s.FontSize(18),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.Text),
					)
					ui.Text("Open a local .csv file to inspect, search, sort, and export rows.").Style(
						s.FontSize(13),
						s.TextColor(s.Palette.TextMuted),
					)
					ui.PrimaryButton("Open CSV...").OnClick(func() {
						a.openFileDialog(ctx)
					})
				})
				return
			}

			cols := make([]ui.TableColumn, len(ds.Columns))
			for i, cm := range ds.Columns {
				cols[i] = ui.TableColumn{
					Title:    cm.Name,
					ID:       cm.Name,
					Width:    cm.Width,
					MinWidth: cm.MinWidth,
					Align:    cm.Align,
					Sortable: true,
				}
			}

			tb := ui.Table(a.filteredRows, func(rowIdx int) int { return rowIdx }, cols, func(rowIdx int, col int) {
				if rowIdx < 0 || rowIdx >= len(ds.Rows) || col >= len(ds.Rows[rowIdx]) {
					return
				}
				val := ds.Rows[rowIdx][col]
				if col == ds.StatusCol {
					bg, fg := statusColors(val)
					ui.Text(val).Style(statusPillBase, s.Background(bg), s.TextColor(fg))
					return
				}
				if ds.Columns[col].IsNumeric {
					ui.Text(val).Style(s.SingleLine(true), s.FontSize(13), s.FontWeight(s.Medium))
					return
				}
				if col == 0 {
					ui.Text(val).Style(s.SingleLine(true), s.FontSize(13), s.FontWeight(s.Medium))
					return
				}
				ui.Text(val).Style(s.SingleLine(true), s.FontSize(13))
			}).
				Sort(a.sortOrder).
				Select(a.selectedRow).
				RowHeight(32).
				RowLabel(func(rowIdx int) string {
					if rowIdx >= 0 && rowIdx < len(ds.Rows) && len(ds.Rows[rowIdx]) > 0 {
						return ds.Rows[rowIdx][0]
					}
					return ""
				}).
				Label("CSV Table").
				Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			tb.Rows.KeepAccent()
		})
	})
}

func (a *App) inspectorPane(ctx *ui.Context) {
	ui.Column().Style(inspectorPaneStyle).Children(func() {
		// Inspector header.
		ui.Row().Style(inspectorHeaderStyle).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text("Row Inspector").Style(
					s.FontSize(13),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
				)
				ui.Text(func() string {
					ds := a.dataset.Get()
					idx := a.selectedRow.Get()
					if idx < 0 || idx >= len(ds.Rows) {
						return "No row selected"
					}
					if len(ds.Rows[idx]) > 0 && ds.Rows[idx][0] != "" {
						return fmt.Sprintf("Row #%s · %s", FormatInt(idx+1), ds.Rows[idx][0])
					}
					return fmt.Sprintf("Row #%s", FormatInt(idx+1))
				}).Label("Inspector Subtitle").Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				)
			})

			ui.Button("Copy").Disabled(func() bool {
				ds := a.dataset.Get()
				idx := a.selectedRow.Get()
				return idx < 0 || idx >= len(ds.Rows)
			}).OnClick(func() {
				a.copySelectedRow(ctx)
			})
		})

		// Inspector body.
		ui.Show(func() bool {
			ds := a.dataset.Get()
			idx := a.selectedRow.Get()
			return idx >= 0 && idx < len(ds.Rows)
		}, func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					ui.DynamicOn(a.tableVersion.Get, func(int) {
						ds := a.dataset.Peek()
						for cIdx, header := range ds.Headers {
							col := cIdx
							colName := header
							isStatus := col == ds.StatusCol

							ui.Column().Style(fieldCardStyle).Children(func() {
								ui.Text(colName).Style(fieldLabelStyle)
								if isStatus {
									ui.Row().Style(s.Padding(2, 0, 0, 0)).Children(func() {
										ui.Text(func() string {
											return a.cellValue(col)
										}).Style(
											statusPillBase,
											s.Dynamic(func() s.Attr {
												bg, fg := statusColors(a.cellValue(col))
												return s.Of(s.Background(bg), s.TextColor(fg))
											}),
										)
									})
								} else {
									ui.Text(func() string {
										v := a.cellValue(col)
										if v == "" {
											return "—"
										}
										return v
									}).Style(fieldValueStyle)
								}
							})
						}
					})
				})
			})
		}, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Padding(24),
				s.Gap(6),
			).Children(func() {
				ui.Text("No Row Selected").Style(
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
				)
				ui.Text("Click any row or use the Up / Down keys to inspect all fields.").Style(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.TextAlign(s.Center),
				)
			})
		})
	})
}

func (a *App) cellValue(col int) string {
	ds := a.dataset.Get()
	idx := a.selectedRow.Get()
	if idx < 0 || idx >= len(ds.Rows) || col < 0 || col >= len(ds.Rows[idx]) {
		return ""
	}
	return ds.Rows[idx][col]
}

func main() {
	app := NewApp()

	// Load CLI argument if given, otherwise auto-load the 50,000-row sample fixture if present.
	initialPath := ""
	if len(os.Args) > 1 && os.Args[1] != "" {
		initialPath = os.Args[1]
	} else {
		initialPath = DefaultFixturePath()
	}
	if initialPath != "" {
		if err := app.LoadFile(initialPath); err != nil {
			log.Printf("csvlens: failed to load %s: %v", initialPath, err)
		}
	}

	title := "csvlens"
	if name := app.dataset.Peek().FileName; name != "" {
		title = "csvlens — " + name
	}

	mygo.App.WhenReady(func() {
		app.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     title,
			Width:     1280,
			Height:    800,
			MinWidth:  840,
			MinHeight: 520,
			Content:   ui.View(app.view),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
