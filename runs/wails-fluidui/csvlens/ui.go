package main

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// csvLensApp owns the reactive state, dataset, virtual table, and inspector for csvlens.
type csvLensApp struct {
	dataset          *CSVDataset
	filtered         []int
	searchQuery      string
	filterValue      string
	sortState        SortState
	selectedFiltered int

	colWidths      []float64
	scrollX        float64
	tableViewportW float64

	darkMode bool

	// Reactive properties bound to FluidUI controls.
	fileNameProp     *fluidui.Property[string]
	rowCountProp     *fluidui.Property[string]
	sortSummaryProp  *fluidui.Property[string]
	themeLabelProp   *fluidui.Property[string]
	statusMsgProp    *fluidui.Property[string]
	filterLabelProp  *fluidui.Property[string]
	filterOptsProp   *fluidui.Property[[]fluidui.SelectOption]
	filterChoiceProp *fluidui.Property[string]
	searchProp       *fluidui.Property[string]

	// FluidUI controllers & custom elements.
	view      *window.View
	list      *fluidui.VirtualList
	header    *tableHeader
	hScroll   *hScrollBar
	inspector *rowInspector

	// Callbacks wired by main.go for native Wails dialogs.
	onOpenCSV   func()
	onExportCSV func()

	// Thread-safe queue for applying background file I/O results on the render thread.
	mu      sync.Mutex
	pending []func()
}

func newCSVLensApp(initial *CSVDataset) *csvLensApp {
	app := &csvLensApp{
		filterValue:      "All",
		sortState:        SortState{Column: -1},
		selectedFiltered: -1,
		fileNameProp:     fluidui.NewProperty("No file loaded"),
		rowCountProp:     fluidui.NewProperty("Showing 0 of 0 rows"),
		sortSummaryProp:  fluidui.NewProperty("Order: Original"),
		themeLabelProp:   fluidui.NewProperty("Dark Mode"),
		statusMsgProp:    fluidui.NewProperty("Ready"),
		filterLabelProp:  fluidui.NewProperty("Status:"),
		filterOptsProp:   fluidui.NewProperty([]fluidui.SelectOption{{Value: "All", Label: "All"}}),
		filterChoiceProp: fluidui.NewProperty("All"),
		searchProp:       fluidui.NewProperty(""),
	}
	app.header = newTableHeader(app)
	app.hScroll = newHScrollBar(app)
	app.inspector = newRowInspector(app)

	if initial != nil {
		app.setDataset(initial)
	}
	return app
}

func buildTheme(dark bool) fluidui.Theme {
	mode := fluidui.LightMode
	if dark {
		mode = fluidui.DarkMode
	}
	t, err := fluidui.NewTheme(fluidui.ThemeZinc, mode)
	if err != nil {
		if dark {
			return fluidui.NeutralDark()
		}
		return fluidui.NeutralLight()
	}
	// Slight crispness tweak on primary accent so selection and active sort pop cleanly.
	if dark {
		t.Primary = fluidui.RGB(0x60A5FA)
		t.PrimaryForeground = fluidui.RGB(0x09090B)
	} else {
		t.Primary = fluidui.RGB(0x2563EB)
		t.PrimaryForeground = fluidui.RGB(0xFFFFFF)
	}
	return t
}

func (a *csvLensApp) enqueue(fn func()) {
	a.mu.Lock()
	a.pending = append(a.pending, fn)
	v := a.view
	a.mu.Unlock()
	if v != nil {
		v.Invalidate()
	}
}

func (a *csvLensApp) drainPending() bool {
	a.mu.Lock()
	if len(a.pending) == 0 {
		a.mu.Unlock()
		return false
	}
	jobs := a.pending
	a.pending = nil
	a.mu.Unlock()

	for _, job := range jobs {
		job()
	}
	return true
}

func (a *csvLensApp) invalidateView() {
	if a.view != nil {
		a.view.Invalidate()
	}
}

func (a *csvLensApp) setDataset(ds *CSVDataset) {
	a.dataset = ds
	a.searchQuery = ""
	a.filterValue = "All"
	a.sortState = SortState{Column: -1}
	a.scrollX = 0

	a.searchProp.Set("")
	a.filterChoiceProp.Set("All")

	if ds == nil {
		a.colWidths = nil
		a.filtered = nil
		a.selectedFiltered = -1
		a.fileNameProp.Set("No file loaded")
		a.filterLabelProp.Set("Filter:")
		a.filterOptsProp.Set([]fluidui.SelectOption{{Value: "All", Label: "All"}})
		a.statusMsgProp.Set("Open a local .csv file to begin")
		a.syncDerivedState()
		return
	}

	a.colWidths = ds.DefaultColumnWidths()
	a.fileNameProp.Set(ds.FileName)

	opts := make([]fluidui.SelectOption, 0, len(ds.FilterValues)+1)
	opts = append(opts, fluidui.SelectOption{Value: "All", Label: "All"})
	for _, v := range ds.FilterValues {
		opts = append(opts, fluidui.SelectOption{Value: v, Label: v})
	}
	if ds.FilterCol >= 0 {
		label := ds.FilterColName
		if len(label) > 0 {
			label = strings.ToUpper(label[:1]) + label[1:]
		}
		a.filterLabelProp.Set(label + ":")
	} else {
		a.filterLabelProp.Set("Filter:")
	}
	a.filterOptsProp.Set(opts)

	numCount := 0
	for _, isNum := range ds.NumericCols {
		if isNum {
			numCount++
		}
	}
	a.statusMsgProp.Set(fmt.Sprintf("%s  ·  %d columns (%d numeric)  ·  Up/Down: select  ·  Click header: sort  ·  Drag edge: resize",
		ds.Path, len(ds.Headers), numCount))

	a.recomputeRows(true)
}

func (a *csvLensApp) setSearchQuery(q string) {
	if q == a.searchQuery {
		return
	}
	a.searchQuery = q
	a.recomputeRows(false)
}

func (a *csvLensApp) setFilterValue(v string) {
	if v == "" {
		v = "All"
	}
	if v == a.filterValue {
		return
	}
	a.filterValue = v
	a.filterChoiceProp.Set(v)
	a.recomputeRows(false)
}

func (a *csvLensApp) toggleSort(col int) {
	if a.dataset == nil || col < 0 || col >= len(a.dataset.Headers) {
		return
	}
	if a.sortState.Column == col {
		a.sortState.Descending = !a.sortState.Descending
	} else {
		a.sortState = SortState{Column: col, Descending: false}
	}
	a.recomputeRows(false)
}

func (a *csvLensApp) clearFilters() {
	changed := a.searchQuery != "" || a.filterValue != "All" || a.sortState.Column != -1
	a.searchQuery = ""
	a.filterValue = "All"
	a.sortState = SortState{Column: -1}
	a.searchProp.Set("")
	a.filterChoiceProp.Set("All")
	if changed {
		a.recomputeRows(false)
	}
}

func (a *csvLensApp) recomputeRows(resetSelection bool) {
	// Try to preserve the currently selected underlying CSV row across sorts/filters.
	prevOrig := -1
	if !resetSelection && a.selectedFiltered >= 0 && a.selectedFiltered < len(a.filtered) {
		prevOrig = a.filtered[a.selectedFiltered]
	}

	if a.dataset == nil {
		a.filtered = nil
	} else {
		a.filtered = a.dataset.FilterAndSort(a.searchQuery, a.filterValue, a.sortState)
	}

	nextSel := -1
	if len(a.filtered) > 0 {
		nextSel = 0
		if prevOrig >= 0 {
			for i, idx := range a.filtered {
				if idx == prevOrig {
					nextSel = i
					break
				}
			}
		}
	}
	a.selectedFiltered = nextSel
	a.inspector.resetScroll()
	a.syncDerivedState()
}

func (a *csvLensApp) syncDerivedState() {
	total := 0
	if a.dataset != nil {
		total = len(a.dataset.Rows)
	}
	shown := len(a.filtered)
	a.rowCountProp.Set(fmt.Sprintf("Showing %s of %s rows", FormatIntWithCommas(shown), FormatIntWithCommas(total)))

	if a.dataset != nil && a.sortState.Column >= 0 && a.sortState.Column < len(a.dataset.Headers) {
		dir := "ASC"
		if a.sortState.Descending {
			dir = "DESC"
		}
		kind := "text"
		if a.dataset.NumericCols[a.sortState.Column] {
			kind = "numeric"
		}
		a.sortSummaryProp.Set(fmt.Sprintf("Sort: %s (%s, %s)", a.dataset.Headers[a.sortState.Column], dir, kind))
	} else {
		a.sortSummaryProp.Set("Sort: Original order")
	}

	if a.list != nil {
		a.list.SetCount(shown)
		if a.selectedFiltered >= 0 && a.selectedFiltered < shown {
			a.list.Select(a.selectedFiltered)
		} else {
			a.list.Select(-1)
		}
	}
	a.invalidateView()
}

func (a *csvLensApp) selectFilteredRow(index int) {
	if index < 0 || index >= len(a.filtered) {
		index = -1
	}
	if a.selectedFiltered == index {
		return
	}
	a.selectedFiltered = index
	a.inspector.resetScroll()
	a.invalidateView()
}

func (a *csvLensApp) toggleTheme() {
	a.darkMode = !a.darkMode
	if a.darkMode {
		a.themeLabelProp.Set("Light Mode")
	} else {
		a.themeLabelProp.Set("Dark Mode")
	}
	if a.view != nil {
		a.view.ShowTheme(buildTheme(a.darkMode))
	}
}

func (a *csvLensApp) totalColumnsWidth() float64 {
	var total float64
	for _, w := range a.colWidths {
		total += w
	}
	return total
}

func (a *csvLensApp) setTableViewportWidth(w float64) {
	if w <= 0 {
		return
	}
	a.tableViewportW = w
	a.clampScrollX()
}

func (a *csvLensApp) setColumnWidth(col int, width float64) bool {
	if col < 0 || col >= len(a.colWidths) {
		return false
	}
	width = clampFloat(width, minColWidth, maxColWidth)
	if a.colWidths[col] == width {
		return false
	}
	a.colWidths[col] = width
	a.clampScrollX()
	a.invalidateView()
	return true
}

func (a *csvLensApp) setScrollX(x float64) bool {
	old := a.scrollX
	a.scrollX = x
	a.clampScrollX()
	if a.scrollX != old {
		a.invalidateView()
		return true
	}
	return false
}

func (a *csvLensApp) scrollHorizBy(dx float64) bool {
	return a.setScrollX(a.scrollX + dx)
}

func (a *csvLensApp) clampScrollX() {
	maxX := a.totalColumnsWidth() - a.tableViewportW
	if maxX < 0 {
		maxX = 0
	}
	a.scrollX = clampFloat(a.scrollX, 0, maxX)
}

// buildElement constructs the retained FluidUI widget tree for csvlens.
func (a *csvLensApp) buildElement() fluidui.Element {
	headerBar := fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("csvlens").FontSize(16).Weight(700).NoShrink(),
			fluidui.NewBadge("No file", fluidui.Secondary).BindText(a.fileNameProp).NoShrink(),
		).Align(fluidui.AlignCenter).Gap(10).Grow(1),
		fluidui.FlexRow(
			fluidui.NewButton("Open CSV...", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: func() {
					if a.onOpenCSV != nil {
						a.onOpenCSV()
					}
				},
			}).ID("btn-open").NoShrink(),
			fluidui.NewButton("Export Filtered CSV...", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: func() {
					if a.onExportCSV != nil {
						a.onExportCSV()
					}
				},
			}).ID("btn-export").NoShrink(),
			fluidui.NewButton("Dark Mode", fluidui.ButtonProps{
				Variant: fluidui.Secondary,
				OnClick: a.toggleTheme,
			}).ID("btn-theme").BindText(a.themeLabelProp).NoShrink(),
		).Align(fluidui.AlignCenter).Gap(8).NoShrink(),
	).Align(fluidui.AlignCenter).
		Padding(10, 14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		NoShrink()

	filterBar := fluidui.FlexRow(
		fluidui.NewInput(fluidui.InputProps{
			Placeholder: "Search across all columns...",
			OnChange:    a.setSearchQuery,
		}).ID("search-input").BindValue(a.searchProp).Grow(1).MinWidth(fluidui.Px(220)),
		fluidui.FlexRow(
			fluidui.Text("Status:").FontSize(12.5).Weight(500).Muted().BindText(a.filterLabelProp).NoShrink(),
			fluidui.NewSelect(fluidui.SelectProps{
				Value:       "All",
				Placeholder: "All",
				Options:     a.filterOptsProp.Get(),
				OnChange:    a.setFilterValue,
			}).ID("status-filter").BindOptions(a.filterOptsProp).BindValue(a.filterChoiceProp).Width(fluidui.Px(148)).NoShrink(),
		).Align(fluidui.AlignCenter).Gap(8).NoShrink(),
		fluidui.NewButton("Reset", fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			OnClick: a.clearFilters,
		}).ID("btn-reset").NoShrink(),
		fluidui.FlexRow(
			fluidui.Text("Showing 0 of 0 rows").ID("row-count").FontSize(12.5).Weight(600).BindText(a.rowCountProp).NoShrink(),
			fluidui.Text("Sort: Original order").ID("sort-summary").FontSize(12).Muted().BindText(a.sortSummaryProp).NoShrink(),
		).Align(fluidui.AlignCenter).Gap(14).NoShrink(),
	).Align(fluidui.AlignCenter).
		Gap(12).
		Padding(8, 14).
		Background(fluidui.Solid(fluidui.ColorBackground)).
		NoShrink()

	tablePane := fluidui.FlexColumn(
		fluidui.NewCustomElement(a.header, fluidui.CustomElementOptions{
			KeepWheelAxis: true,
		}).ID("table-header").Height(fluidui.Px(tableHeaderHeight)).NoShrink(),
		fluidui.NewVirtualList(fluidui.VirtualListOptions{
			ID:             "table-rows",
			RowHeight:      tableRowHeight,
			FixedRowHeight: true,
			Count:          len(a.filtered),
			Paint:          a.paintTableRow,
			OnSelect:       a.selectFilteredRow,
			AccessibleLabel: func(index int) string {
				if a.dataset == nil || index < 0 || index >= len(a.filtered) {
					return ""
				}
				return strings.Join(a.dataset.Rows[a.filtered[index]], ", ")
			},
			OnKey: func(_ int, key fluidui.Key, _ fluidui.Modifiers) bool {
				switch key {
				case fluidui.KeyLeft:
					return a.scrollHorizBy(-80)
				case fluidui.KeyRight:
					return a.scrollHorizBy(80)
				}
				return false
			},
		}).Into(&a.list).Grow(1),
		fluidui.NewCustomElement(a.hScroll, fluidui.CustomElementOptions{
			KeepWheelAxis: true,
		}).ID("table-hscroll").Height(fluidui.Px(hScrollBarHeight)).NoShrink(),
	).ID("table-pane").
		Background(fluidui.Solid(fluidui.ColorBackground)).
		Grow(1)

	inspectorPane := fluidui.FlexColumn(
		fluidui.NewCustomElement(a.inspector, fluidui.CustomElementOptions{
			KeepWheelAxis: true,
		}).ID("row-inspector").Grow(1),
	).ID("inspector-pane").
		Background(fluidui.Solid(fluidui.ColorCard)).
		Grow(1)

	workspace := fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			Panels: map[string]fluidui.ResizablePanelOptions{
				"table-pane":     {Size: 72, MinSize: 45, MaxSize: 88},
				"inspector-pane": {Size: 28, MinSize: 16, MaxSize: 55},
			},
		},
	}, tablePane, inspectorPane).ID("main-split").Grow(1)

	statusFooter := fluidui.FlexRow(
		fluidui.Text("Ready").ID("status-footer").FontSize(11.5).Muted().Truncate(true).BindText(a.statusMsgProp).Grow(1),
	).Align(fluidui.AlignCenter).
		Padding(6, 14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		NoShrink()

	root := fluidui.FlexColumn(
		headerBar,
		filterBar,
		fluidui.NewSeparator().NoShrink(),
		workspace,
		statusFooter,
	).ID("app-root").
		Background(fluidui.Solid(fluidui.ColorBackground)).
		OnFileDrop(func(paths []string) error {
			for _, p := range paths {
				if strings.EqualFold(filepath.Ext(p), ".csv") {
					a.loadFileAsync(p)
					break
				}
			}
			return nil
		})

	return root
}

func (a *csvLensApp) loadFileAsync(path string) {
	a.enqueue(func() {
		a.statusMsgProp.Set("Loading " + filepath.Base(path) + "...")
	})
	go func() {
		ds, err := LoadCSVFile(path)
		a.enqueue(func() {
			if err != nil {
				a.statusMsgProp.Set("Load failed: " + err.Error())
				return
			}
			a.setDataset(ds)
		})
	}()
}

// buildHeadlessUI constructs a standalone *fluidui.UI wired to this csvLensApp
// for automated tests and built-in headless PNG screenshot capture.
// width and height are logical window dimensions; the backing renderer scales them by scale.
func (a *csvLensApp) buildHeadlessUI(width, height int, scale float64) (*fluidui.UI, *fluidui.Renderer, error) {
	if scale <= 0 {
		scale = 1.0
	}
	physW := int(math.Round(float64(width) * scale))
	physH := int(math.Round(float64(height) * scale))
	theme := buildTheme(a.darkMode)
	r, err := fluidui.NewRenderer(physW, physH, scale, theme)
	if err != nil {
		return nil, nil, err
	}
	ui := fluidui.NewUI()
	ui.SetRendererMeasurer(r)
	if err := ui.AddTree(a.buildElement()); err != nil {
		r.Close()
		return nil, nil, err
	}
	if a.list != nil && a.selectedFiltered >= 0 {
		a.list.Select(a.selectedFiltered)
	}
	if err := ui.Layout(fluidui.Rect{X: 0, Y: 0, W: float64(width), H: float64(height)}); err != nil {
		r.Close()
		return nil, nil, err
	}
	ui.SnapLayout()
	return ui, r, nil
}

// renderHeadlessPNG renders the live FluidUI tree to a PNG file using FluidUI's
// built-in CPU reference renderer without opening a window or stealing focus.
func (a *csvLensApp) renderHeadlessPNG(outPath string, width, height int, scale float64) error {
	ui, r, err := a.buildHeadlessUI(width, height, scale)
	if err != nil {
		return err
	}
	defer r.Close()

	r.Clear()
	ui.Draw(r)
	r.Flush()

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, r.Image())
}
