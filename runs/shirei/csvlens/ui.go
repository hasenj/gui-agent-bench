package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

// AppState holds all durable application state for csvlens.
type AppState struct {
	Dataset       *Dataset
	LoadErr       string
	SearchQuery   string
	StatusFilter  string
	DarkMode      bool
	ShowInspector bool
	SplitRatio    float32

	SortState     TableSortState
	Selection     TableSelection
	ScrollOffset  float32
	ScrollOffsetX float32
	ColWidths     []float32

	// Cached filtered & sorted slices so 50k+ row frames stay O(visible rows).
	cachedDataset *Dataset
	cachedQuery   string
	cachedStatus  string
	filteredRows  []*CSVRow
	filterGen     uint64

	sortedRows []*CSVRow
	sortedGen  uint64
	sortedCol  int
	sortedDesc bool

	// Cached table column definitions per dataset.
	columnsDataset *Dataset
	columnsCache   []TableColumn[*CSVRow]

	// Open CSV file picker modal state.
	openModalOpen    bool
	openSelectedPath string

	// Export Filtered CSV modal state.
	exportModalOpen bool
	exportDir       string
	exportFileName  string
	exportErr       string

	// Stable identity key for the main table.
	tableKey struct{}
}

// NewAppState initializes default UI state.
func NewAppState() *AppState {
	return &AppState{
		ShowInspector: true,
		SplitRatio:    0.76,
		SortState:     TableSortState{Column: -1},
		Selection:     TableSelection{Multi: false},
		sortedCol:     -2,
	}
}

// LoadFile loads a CSV file into the application state and selects its first row.
func (a *AppState) LoadFile(path string) error {
	ds, err := LoadCSV(path)
	if err != nil {
		a.LoadErr = err.Error()
		return err
	}
	a.Dataset = ds
	a.LoadErr = ""
	a.SearchQuery = ""
	a.StatusFilter = ""
	a.SortState = TableSortState{Column: -1}
	a.ScrollOffset = 0
	a.ScrollOffsetX = 0
	a.ColWidths = nil
	a.columnsDataset = nil
	a.columnsCache = nil
	a.cachedDataset = nil
	a.filteredRows = ds.Rows
	a.sortedRows = ds.Rows
	a.filterGen++
	a.sortedGen = a.filterGen
	a.sortedCol = -1
	a.sortedDesc = false

	a.Selection.Clear()
	if len(ds.Rows) > 0 {
		a.Selection.Select(ds.Rows[0].Index)
	}
	return nil
}

// ensureFiltered recomputes filteredRows only when dataset, search, or status changed.
func (a *AppState) ensureFiltered() []*CSVRow {
	if a.Dataset == nil {
		a.filteredRows = nil
		a.sortedRows = nil
		return nil
	}
	if a.cachedDataset != a.Dataset || a.cachedQuery != a.SearchQuery || a.cachedStatus != a.StatusFilter {
		a.cachedDataset = a.Dataset
		a.cachedQuery = a.SearchQuery
		a.cachedStatus = a.StatusFilter
		a.filteredRows = FilterRows(a.Dataset, a.SearchQuery, a.StatusFilter)
		a.filterGen++
		a.sortedGen = 0 // invalidate sort cache
		a.ScrollOffset = 0
	}
	return a.filteredRows
}

// orderRows supplies TableAttrs.OrderRows with memoized sorting over filteredRows.
func (a *AppState) orderRows(rows []*CSVRow, col int, desc bool) []*CSVRow {
	if a.sortedGen == a.filterGen && a.sortedCol == col && a.sortedDesc == desc {
		return a.sortedRows
	}
	a.sortedRows = SortRows(rows, a.Dataset, col, desc)
	a.sortedGen = a.filterGen
	a.sortedCol = col
	a.sortedDesc = desc
	return a.sortedRows
}

// CurrentViewRows returns the currently filtered and sorted rows.
func (a *AppState) CurrentViewRows() []*CSVRow {
	filtered := a.ensureFiltered()
	return a.orderRows(filtered, a.SortState.Column, a.SortState.Desc)
}

// SelectedRow returns the currently selected CSVRow, or nil if none.
func (a *AppState) SelectedRow() *CSVRow {
	if a.Dataset == nil || a.Selection.Active == nil {
		return nil
	}
	idx, ok := a.Selection.Active.(int)
	if !ok {
		return nil
	}
	return a.Dataset.RowByIndex[idx]
}

// buildColumns builds and caches TableColumn definitions for the current dataset.
func (a *AppState) buildColumns() []TableColumn[*CSVRow] {
	if a.Dataset == nil {
		return nil
	}
	if a.columnsDataset == a.Dataset && a.columnsCache != nil {
		return a.columnsCache
	}
	cols := make([]TableColumn[*CSVRow], len(a.Dataset.Columns))
	for i, meta := range a.Dataset.Columns {
		colIdx := i
		colMeta := meta
		align := AlignStart
		if colMeta.Numeric {
			align = AlignEnd
		}
		accessName := "col-" + sanitizeAccessToken(colMeta.Name)
		minW := float32(64)
		if colMeta.SuggestedWidth == 0 {
			minW = 180
		}
		cols[i] = TableColumn[*CSVRow]{
			Label:       colMeta.Name,
			AccessName:  accessName,
			Alignment:   align,
			Width:       colMeta.SuggestedWidth,
			MinWidth:    minW,
			Resizable:   true,
			DefaultDesc: colMeta.Numeric,
			Cell: func(row *CSVRow) {
				val := row.Fields[colIdx]
				if colMeta.IsStatus && val != "" {
					Badge(NoIcon, val, statusTone(val))
					return
				}
				if colMeta.IsMono {
					Label(val, Fonts(Monospace...), FontSize(12), MaxLines(1), TextEllipsis())
					return
				}
				Label(val, FontSize(12), MaxLines(1), TextEllipsis())
			},
			// Less marks the column sortable; actual sorting is cached in orderRows.
			Less: func(x, y *CSVRow) bool {
				if colMeta.Numeric {
					return compareNumeric(x.Nums[colIdx], y.Nums[colIdx], x.Fields[colIdx], y.Fields[colIdx]) < 0
				}
				return compareFoldASCII(x.Fields[colIdx], y.Fields[colIdx]) < 0
			},
		}
	}
	a.columnsDataset = a.Dataset
	a.columnsCache = cols
	return cols
}

// RootView renders the full csvlens desktop interface.
func (a *AppState) RootView() {
	SetDarkMode(a.DarkMode)

	// Handle OS file drag-and-drop onto the window.
	if dropped := GetFrameInput().DroppedFiles; len(dropped) > 0 {
		for _, p := range dropped {
			if strings.HasSuffix(strings.ToLower(p), ".csv") || strings.HasSuffix(strings.ToLower(p), ".tsv") {
				if err := a.LoadFile(p); err != nil {
					Toast(IcoInfo, "Could not open CSV", err.Error())
				} else {
					Toast(IcoCheck, "Loaded CSV", fmt.Sprintf("%s (%s rows)", filepath.Base(p), FormatInt(len(a.Dataset.Rows))))
				}
				break
			}
		}
	}

	// Ensure filtered list is up to date before rendering toolbar counts & table.
	filtered := a.ensureFiltered()

	Container(Attrs(Viewport, UseSurface(SurfaceCanvas)), func() {
		a.toolbarView()
		HDivider()
		a.filterBarView(len(filtered))
		HDivider()

		Container(Attrs(Grow(1), Expand, Extrinsic), func() {
			if a.Dataset == nil {
				a.emptyStateView()
			} else if a.ShowInspector {
				SplitPaneExt(&a.SplitRatio, SplitPaneAttrs{
					DefaultRatio: 0.76,
					MinFirst:     420,
					MinSecond:    260,
				}, func() {
					a.tablePaneView(filtered)
				}, func() {
					a.inspectorPaneView()
				})
			} else {
				a.tablePaneView(filtered)
			}
		})

		HDivider()
		a.statusBarView(len(filtered))
	})

	a.openFileModalView()
	a.exportModalView()
}

func (a *AppState) toolbarView() {
	Container(Attrs(Row, Expand, CrossMid, Pad2(8, 14), Gap(10), UseSurface(SurfaceToolbar)), func() {
		// App brand + active file info
		Container(Attrs(Row, CrossMid, Gap(8)), func() {
			Container(Attrs(FixSize(26, 26), Corners(6), Center, UseTone(ToneAccent)), func() {
				Icon(IcoFileSpreadsheet, FontSize(14))
			})
			Label("csvlens", FontWeight(WeightBold), FontSize(14))
			if a.Dataset != nil {
				VDivider()
				Label(filepath.Base(a.Dataset.Path), FontWeight(WeightMedium), FontSize(13), MaxLines(1), TextEllipsis())
				Container(Attrs(Pad2(2, 7), Corners(4), UseSurface(SurfaceSubtle)), func() {
					Label(
						fmt.Sprintf("%s · %d cols", FormatBytes(a.Dataset.FileSize), len(a.Dataset.Headers)),
						FontSize(11), MutedText,
					)
				})
			}
		})

		Filler(1)

		// Action buttons
		NextAccessName("open-csv")
		if Button(IcoFolderOpen, "Open CSV...") {
			a.openSelectedPath = ""
			a.openModalOpen = true
		}

		NextAccessName("export-csv")
		NextButtonDisabled(a.Dataset == nil || len(a.filteredRows) == 0)
		if Button(IcoDownload, "Export Filtered CSV...") {
			a.prepareExportModal()
		}

		VDivider()

		NextAccessName("toggle-inspector")
		if a.ShowInspector {
			NextButtonType(ButtonSubtle)
		} else {
			NextButtonType(ButtonGhost)
		}
		if Button(IcoPanelRight, "Inspector") {
			a.ShowInspector = !a.ShowInspector
		}

		NextAccessName("toggle-theme")
		NextButtonType(ButtonSubtle)
		themeIcon := IcoMoon
		themeLabel := "Dark"
		if a.DarkMode {
			themeIcon = IcoSun
			themeLabel = "Light"
		}
		if Button(themeIcon, themeLabel) {
			a.DarkMode = !a.DarkMode
		}
	})
}

func (a *AppState) filterBarView(filteredCount int) {
	totalCount := 0
	if a.Dataset != nil {
		totalCount = len(a.Dataset.Rows)
	}

	Container(Attrs(Row, Expand, CrossMid, Pad2(8, 14), Gap(10), UseSurface(SurfacePanel)), func() {
		// Live search box
		NextAccessName("search-input")
		searchAttrs := DefaultTextInputAttrs()
		searchAttrs.NoAutoFocus = true
		searchAttrs.Clearable = true
		searchAttrs.MinWidth = 200
		searchAttrs.Placeholder = "Search across all columns..."
		searchAttrs.Prefix = func() {
			Icon(IcoSearch, FontSize(13), MutedText)
		}
		TextInputExt(&a.SearchQuery, searchAttrs)

		// Status / categorical filter
		if a.Dataset != nil && a.Dataset.FilterCol >= 0 && len(a.Dataset.FilterValues) > 0 {
			colLabel := titleCaseLabel(a.Dataset.Headers[a.Dataset.FilterCol])
			Container(Attrs(Row, CrossMid, Gap(6)), func() {
				Icon(IcoFilter, FontSize(12), MutedText)
				Label(colLabel+":", FontSize(12), FontWeight(WeightMedium), MutedText)

				if len(a.Dataset.FilterValues) <= 6 {
					NextAccessName("status-filter")
					SegmentedControl(&a.StatusFilter, func() {
						NextAccessName("status-all")
						SegmentedCell("All", "")
						for _, v := range a.Dataset.FilterValues {
							NextAccessName("status-" + sanitizeAccessToken(v))
							SegmentedCell(v, v)
						}
					})
				} else {
					opts := make([]SelectOption[string], 0, len(a.Dataset.FilterValues)+1)
					opts = append(opts, SelectOption[string]{Value: "", Label: "All"})
					for _, v := range a.Dataset.FilterValues {
						opts = append(opts, SelectOption[string]{Value: v, Label: v})
					}
					NextAccessName("status-filter")
					SelectExt(&a.StatusFilter, opts, SelectAttrs{MinWidth: 140})
				}
			})
		}

		if a.SearchQuery != "" || a.StatusFilter != "" {
			NextAccessName("clear-filters")
			NextButtonType(ButtonGhost)
			if CtrlButton(IcoX, "Reset", true) {
				a.SearchQuery = ""
				a.StatusFilter = ""
			}
		}

		// Instant row count readout
		countText := fmt.Sprintf("Showing %s of %s rows", FormatInt(filteredCount), FormatInt(totalCount))
		tone := ToneNeutral
		if a.Dataset != nil && filteredCount < totalCount {
			tone = ToneAccent
		}
		NextAccessName("row-count")
		NextAccessLabel(countText)
		Container(Attrs(Pad2(4, 10), Corners(6), BorderWidth(1), UseTone(tone)), func() {
			AssignAccess()
			Label(countText, FontSize(12), FontWeight(WeightMedium), Fonts(Monospace...))
		})
	})
}

func (a *AppState) tablePaneView(filtered []*CSVRow) {
	Container(Attrs(Viewport), func() {
		if len(filtered) == 0 {
			Container(Attrs(Viewport, Center, Gap(10), Pad(24)), func() {
				Icon(IcoSearch, FontSize(28), MutedText)
				Label("No matching rows", FontSize(15), FontWeight(WeightSemibold))
				Label("Try adjusting your search query or clearing the active filter.", FontSize(12), MutedText)
				if a.SearchQuery != "" || a.StatusFilter != "" {
					if Button(IcoRotateCcw, "Clear Filters") {
						a.SearchQuery = ""
						a.StatusFilter = ""
					}
				}
			})
			return
		}

		cols := a.buildColumns()
		NextAccessName("csv-table")
		TableExt(&a.tableKey, TableAttrs[*CSVRow]{
			RowHeight:     30,
			SortState:     &a.SortState,
			OrderRows:     a.orderRows,
			Selection:     &a.Selection,
			ScrollOffset:  &a.ScrollOffset,
			ScrollOffsetX: &a.ScrollOffsetX,
			ColumnWidths:  &a.ColWidths,
			OnRow: func(_ int, row *CSVRow) {
				ContextMenu(func() {
					if MenuItem(IcoCopy, "Copy Row as JSON") {
						RequestTextCopy(RowToJSON(a.Dataset.Headers, row))
						Toast(IcoCopy, "Copied Row", fmt.Sprintf("Row #%s copied as JSON", FormatInt(row.Index)))
					}
					if len(row.Fields) > 0 {
						if MenuItem(IcoCopy, fmt.Sprintf("Copy %s", a.Dataset.Headers[0])) {
							RequestTextCopy(row.Fields[0])
						}
					}
				})
			},
		}, cols, filtered, func(r *CSVRow) any { return r.Index })
	})
}

func (a *AppState) inspectorPaneView() {
	Container(Attrs(Viewport, UseSurface(SurfaceSidebar)), func() {
		row := a.SelectedRow()

		// Inspector header
		Container(Attrs(Row, Expand, CrossMid, FixHeight(34), Pad2(0, 12), Gap(8), UseSurface(SurfacePanel)), func() {
			Icon(IcoInfo, FontSize(14), MutedText)
			Label("Row Inspector", FontWeight(WeightSemibold), FontSize(13))
			Filler(1)
			if row != nil {
				Container(Attrs(Pad2(2, 7), Corners(4), UseTone(ToneAccent)), func() {
					Label(fmt.Sprintf("#%s", FormatInt(row.Index)), FontSize(11), FontWeight(WeightSemibold), Fonts(Monospace...))
				})
				NextAccessName("copy-row-json")
				NextButtonType(ButtonGhost)
				if CtrlButton(IcoCopy, "Copy", true) {
					RequestTextCopy(RowToJSON(a.Dataset.Headers, row))
					Toast(IcoCopy, "Copied Row", fmt.Sprintf("Row #%s copied as JSON", FormatInt(row.Index)))
				}
			}
		})
		HDivider()

		if row == nil {
			Container(Attrs(Viewport, Center, Gap(8), Pad(20)), func() {
				Icon(IcoTable, FontSize(24), MutedText)
				Label("No row selected", FontSize(13), FontWeight(WeightMedium))
				Label("Click any row or use Up / Down keys to inspect its fields.", FontSize(12), MutedText)
			})
			return
		}

		// Scrollable field list
		NextAccessName("inspector-fields")
		Container(Attrs(Viewport, Pad(12), Gap(8)), func() {
			AssignAccess()
			ScrollOnInput()
			ScrollBars()

			for i, col := range a.Dataset.Columns {
				val := row.Fields[i]
				ContainerWithKey(col.Name, Attrs(
					Expand, Pad2(8, 10), Gap(4), Corners(6), BorderWidth(1),
					UseSurface(SurfacePanel),
				), func() {
					// Field label row + copy button
					Container(Attrs(Row, Expand, CrossMid, Gap(6)), func() {
						Label(col.Name, FontSize(11), FontWeight(WeightSemibold), MutedText)
						if col.Numeric {
							Container(Attrs(Pad2(1, 5), Corners(3), UseSurface(SurfaceSubtle)), func() {
								Label("num", FontSize(9), SubtleText, Fonts(Monospace...))
							})
						}
						Filler(1)
						NextButtonType(ButtonGhost)
						if CtrlButton(IcoCopy, "", val != "") {
							RequestTextCopy(val)
							Toast(IcoCopy, "Copied", col.Name)
						}
					})

					// Field value
					if val == "" {
						Label("(empty)", FontSize(12), SubtleText)
					} else if col.IsStatus {
						Container(Attrs(Row, CrossMid, Gap(6)), func() {
							Badge(NoIcon, val, statusTone(val))
						})
					} else if col.IsMono {
						SelectableText(val, FontSize(12), Fonts(Monospace...))
					} else {
						SelectableText(val, FontSize(12))
					}
				})
			}
		})
	})
}

func (a *AppState) emptyStateView() {
	Container(Attrs(Viewport, Center, Gap(12), Pad(32)), func() {
		Icon(IcoFileSpreadsheet, FontSize(40), MutedText)
		Label("Open a CSV file to inspect", FontSize(16), FontWeight(WeightSemibold))
		if a.LoadErr != "" {
			Container(Attrs(Pad2(8, 12), Corners(6), BorderWidth(1), UseTone(ToneDanger)), func() {
				Label(a.LoadErr, FontSize(12))
			})
		} else {
			Label("Select a local .csv file or drag and drop it onto this window.", FontSize(12), MutedText)
		}
		NextButtonType(ButtonPrimary)
		if Button(IcoFolderOpen, "Open CSV...") {
			a.openSelectedPath = ""
			a.openModalOpen = true
		}
	})
}

func (a *AppState) statusBarView(filteredCount int) {
	Container(Attrs(Row, Expand, CrossMid, Pad2(5, 14), Gap(12), UseSurface(SurfaceToolbar)), func() {
		if a.Dataset != nil {
			Container(Attrs(Grow(1), ExtrinsicWidth, Clip), func() {
				Label(a.Dataset.Path, FontSize(11), MutedText, MaxLines(1), TextEllipsis())
			})
			if a.SortState.Column >= 0 && a.SortState.Column < len(a.Dataset.Headers) {
				dir := "ASC"
				if a.SortState.Desc {
					dir = "DESC"
				}
				Label(fmt.Sprintf("Sort: %s (%s)", a.Dataset.Headers[a.SortState.Column], dir), FontSize(11), MutedText)
			} else {
				Label("Sort: source order", FontSize(11), SubtleText)
			}
			VDivider()
			if row := a.SelectedRow(); row != nil {
				Label(fmt.Sprintf("Selected: #%s", FormatInt(row.Index)), FontSize(11), MutedText, Fonts(Monospace...))
			} else {
				Label("No selection", FontSize(11), SubtleText)
			}
			if !GetHost().HeadlessRender && a.Dataset.LoadDuration > 0 {
				VDivider()
				Label(fmt.Sprintf("Loaded in %dms", a.Dataset.LoadDuration.Milliseconds()), FontSize(11), SubtleText)
			}
		} else {
			Label("Ready — no file loaded", FontSize(11), MutedText)
		}
	})
}

func (a *AppState) openFileModalView() {
	startDir := ""
	if a.Dataset != nil {
		startDir = filepath.Dir(a.Dataset.Path)
	} else if wd, err := os.Getwd(); err == nil {
		startDir = wd
	}

	if FileBrowserModal(&a.openModalOpen, &a.openSelectedPath, FileBrowserAttrs{
		Title: "Open CSV File",
		Width: 620,
		Files: true,
		Exts:  []string{".csv", ".tsv"},
		Start: startDir,
	}) {
		if err := a.LoadFile(a.openSelectedPath); err != nil {
			Toast(IcoInfo, "Failed to load CSV", err.Error())
		} else {
			Toast(IcoCheck, "Loaded CSV", fmt.Sprintf("%s (%s rows)", filepath.Base(a.openSelectedPath), FormatInt(len(a.Dataset.Rows))))
		}
	}
}

func (a *AppState) prepareExportModal() {
	a.exportErr = ""
	if a.Dataset != nil {
		a.exportDir = filepath.Dir(a.Dataset.Path)
		base := filepath.Base(a.Dataset.Path)
		ext := filepath.Ext(base)
		stem := strings.TrimSuffix(base, ext)
		a.exportFileName = stem + "_filtered.csv"
	} else {
		if wd, err := os.Getwd(); err == nil {
			a.exportDir = wd
		}
		a.exportFileName = "export.csv"
	}
	a.exportModalOpen = true
}

func (a *AppState) exportModalView() {
	if !a.exportModalOpen || a.Dataset == nil {
		return
	}
	dismiss := func() {
		a.exportModalOpen = false
		a.exportErr = ""
	}
	Modal(520, dismiss, func() {
		Container(Attrs(Expand, Pad(18), Gap(12), UseSurface(SurfaceElevated)), func() {
			// Title
			Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
				Icon(IcoDownload, FontSize(16))
				Label("Export Filtered CSV", FontSize(15), FontWeight(WeightSemibold))
				Filler(1)
				NextButtonType(ButtonGhost)
				if CtrlButton(IcoX, "", true) {
					dismiss()
				}
			})

			rows := a.CurrentViewRows()
			Label(
				fmt.Sprintf("Writes %s filtered & sorted rows (%d columns) to a new CSV file.", FormatInt(len(rows)), len(a.Dataset.Headers)),
				FontSize(12), MutedText,
			)

			// Directory picker
			Container(Attrs(Expand, Gap(4)), func() {
				Label("Output folder", FontSize(12), FontWeight(WeightMedium))
				DirectoryBrowse(&a.exportDir)
			})

			// File name input
			Container(Attrs(Expand, Gap(4)), func() {
				Label("File name", FontSize(12), FontWeight(WeightMedium))
				nameAttrs := DefaultTextInputAttrs()
				nameAttrs.Placeholder = "filtered.csv"
				TextInputExt(&a.exportFileName, nameAttrs)
			})

			if a.exportErr != "" {
				Container(Attrs(Expand, Pad2(6, 10), Corners(6), BorderWidth(1), UseTone(ToneDanger)), func() {
					Label(a.exportErr, FontSize(12))
				})
			}

			// Footer actions
			Container(Attrs(Row, Expand, CrossMid, Gap(8)), func() {
				Filler(1)
				if Button(NoIcon, "Cancel") {
					dismiss()
				}
				NextAccessName("confirm-export")
				NextButtonType(ButtonPrimary)
				if Button(IcoDownload, "Export CSV") {
					name := strings.TrimSpace(a.exportFileName)
					dir := strings.TrimSpace(a.exportDir)
					if name == "" {
						a.exportErr = "Please enter a file name."
						return
					}
					if !strings.HasSuffix(strings.ToLower(name), ".csv") {
						name += ".csv"
					}
					if dir == "" {
						dir = "."
					}
					dest := filepath.Join(dir, name)
					if err := ExportCSV(dest, a.Dataset.Headers, rows); err != nil {
						a.exportErr = err.Error()
						return
					}
					a.exportModalOpen = false
					a.exportErr = ""
					Toast(IcoCheck, "Exported CSV", fmt.Sprintf("Wrote %s rows to %s", FormatInt(len(rows)), filepath.Base(dest)))
				}
			})
		})
	})
}

func statusTone(val string) ToneRole {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "paid", "active", "completed", "success", "ok", "approved", "verified":
		return ToneSuccess
	case "pending", "processing", "in progress", "queued", "review":
		return ToneWarning
	case "overdue", "failed", "error", "cancelled", "canceled", "rejected", "blocked":
		return ToneDanger
	case "refunded", "info", "new":
		return ToneAccent
	default:
		return ToneNeutral
	}
}

func titleCaseLabel(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "_", " ")
	if s == "" {
		return "Filter"
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func sanitizeAccessToken(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteByte('-')
		}
	}
	if b.Len() == 0 {
		return "item"
	}
	return b.String()
}
