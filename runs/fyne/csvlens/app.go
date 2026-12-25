package main

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// CSVLensApp holds the application state, UI widgets, and interactions.
type CSVLensApp struct {
	fyneApp fyne.App
	window  fyne.Window
	theme   *lensTheme

	dataset        *Dataset
	filtered       []int
	searchQuery    string
	categoryFilter string
	sortCol        int
	sortOrder      SortOrder
	selectedRow    int // index into filtered, or -1 if none

	// Toolbar & status widgets
	fileLabel      *widget.Label
	searchEntry    *widget.Entry
	clearSearchBtn *widget.Button
	categoryLabel  *widget.Label
	categorySelect *widget.Select
	openBtn        *widget.Button
	exportBtn      *widget.Button
	themeBtn       *widget.Button
	rowCountLabel  *widget.Label
	sortInfoLabel  *widget.Label
	statusMsgLabel *widget.Label

	// Background rectangles refreshed on theme switch
	toolbarBG   *canvas.Rectangle
	statusBarBG *canvas.Rectangle
	inspectorBG *canvas.Rectangle

	// Main panes
	table          *csvTable
	inspectorTitle *widget.Label
	inspectorSub   *widget.Label
	inspectorBody  *fyne.Container
	inspectorScrl  *container.Scroll
	split          *container.Split
	root           fyne.CanvasObject

	suppressCallbacks bool
}

// NewCSVLensApp builds the full csvlens UI and attaches it to win.
func NewCSVLensApp(a fyne.App, win fyne.Window) *CSVLensApp {
	th := newLensTheme(theme.VariantLight)
	a.Settings().SetTheme(th)

	ui := &CSVLensApp{
		fyneApp:        a,
		window:         win,
		theme:          th,
		categoryFilter: "All",
		sortCol:        -1,
		sortOrder:      SortNone,
		selectedRow:    -1,
	}
	ui.buildUI()
	win.SetContent(ui.root)
	return ui
}

func (ui *CSVLensApp) buildUI() {
	// Open CSV button
	ui.openBtn = widget.NewButtonWithIcon("Open CSV...", theme.FolderOpenIcon(), ui.showOpenDialog)

	// Export Filtered CSV button
	ui.exportBtn = widget.NewButtonWithIcon("Export Filtered CSV...", theme.DocumentSaveIcon(), ui.showExportDialog)

	// Theme toggle button
	ui.themeBtn = widget.NewButtonWithIcon("Dark Mode", theme.ColorChromaticIcon(), ui.ToggleTheme)

	// Live search entry with icon and inline clear action
	ui.searchEntry = widget.NewEntry()
	ui.searchEntry.SetPlaceHolder("Search all columns...")
	ui.searchEntry.Icon = theme.SearchIcon()
	ui.clearSearchBtn = widget.NewButtonWithIcon("", theme.CancelIcon(), func() {
		ui.searchEntry.SetText("")
	})
	ui.clearSearchBtn.Importance = widget.LowImportance
	ui.clearSearchBtn.Hide()
	ui.searchEntry.ActionItem = ui.clearSearchBtn
	ui.searchEntry.OnChanged = func(text string) {
		if ui.suppressCallbacks {
			return
		}
		if text == "" {
			ui.clearSearchBtn.Hide()
		} else {
			ui.clearSearchBtn.Show()
		}
		ui.searchQuery = text
		ui.applyFilterAndSort()
	}

	// Category / Status dropdown filter
	ui.categoryLabel = widget.NewLabel("Status:")
	ui.categoryLabel.TextStyle = fyne.TextStyle{Bold: true}
	ui.categorySelect = widget.NewSelect([]string{"All"}, nil)
	ui.categorySelect.SetSelected("All")
	ui.categorySelect.OnChanged = func(val string) {
		if ui.suppressCallbacks {
			return
		}
		if val == "" {
			val = "All"
		}
		ui.categoryFilter = val
		ui.applyFilterAndSort()
	}

	// File badge and status readouts
	ui.fileLabel = widget.NewLabelWithStyle("csvlens", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	ui.rowCountLabel = widget.NewLabelWithStyle("Showing 0 of 0 rows", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	ui.sortInfoLabel = widget.NewLabel("")
	ui.statusMsgLabel = widget.NewLabel("Open a CSV file to inspect")

	// Top toolbar layout: left actions | expanding search | right filter + export + theme
	leftTools := container.NewHBox(
		ui.openBtn,
		widget.NewSeparator(),
		ui.fileLabel,
	)
	rightTools := container.NewHBox(
		ui.categoryLabel,
		ui.categorySelect,
		widget.NewSeparator(),
		ui.exportBtn,
		ui.themeBtn,
	)
	toolbarRow := container.NewBorder(nil, nil, leftTools, rightTools, ui.searchEntry)
	ui.toolbarBG = canvas.NewRectangle(ui.theme.ToolbarColor())
	toolbar := container.NewVBox(
		container.NewStack(ui.toolbarBG, container.NewPadded(toolbarRow)),
		widget.NewSeparator(),
	)

	// Virtualized table
	ui.table = newCSVTable(
		func() (int, int) {
			if ui.dataset == nil {
				return 0, 0
			}
			return len(ui.filtered), len(ui.dataset.Headers)
		},
		func() fyne.CanvasObject {
			return newTableCell()
		},
		ui.updateTableCell,
		func() int {
			return ui.selectedRow
		},
		func(row int) {
			ui.SelectRow(row)
		},
	)
	ui.table.CreateHeader = func() fyne.CanvasObject {
		btn := widget.NewButton("", nil)
		btn.Importance = widget.LowImportance
		btn.Alignment = widget.ButtonAlignLeading
		return btn
	}
	ui.table.UpdateHeader = ui.updateTableHeader
	ui.table.SetRowHeight(-1, 36)
	ui.table.OnSelected = func(id widget.TableCellID) {
		if id.Row >= 0 && id.Row < len(ui.filtered) {
			ui.SelectRow(id.Row)
		}
	}

	// Row Detail Inspector Pane
	ui.inspectorTitle = widget.NewLabelWithStyle("Row Inspector", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	ui.inspectorTitle.SizeName = theme.SizeNameSubHeadingText
	ui.inspectorSub = widget.NewLabel("Select a row to inspect all fields")
	ui.inspectorSub.SizeName = theme.SizeNameCaptionText
	ui.inspectorBody = container.NewVBox()
	ui.inspectorScrl = container.NewVScroll(container.NewPadded(ui.inspectorBody))

	inspectorHeader := container.NewVBox(
		container.NewPadded(container.NewVBox(ui.inspectorTitle, ui.inspectorSub)),
		widget.NewSeparator(),
	)
	ui.inspectorBG = canvas.NewRectangle(ui.theme.SurfaceColor())
	inspectorPane := container.NewStack(
		ui.inspectorBG,
		container.NewBorder(inspectorHeader, nil, nil, nil, ui.inspectorScrl),
	)

	// Split pane: table on left (73%), detail inspector on right (27%)
	ui.split = container.NewHSplit(ui.table, inspectorPane)
	ui.split.SetOffset(0.73)

	// Bottom status bar
	statusRow := container.NewHBox(
		ui.rowCountLabel,
		widget.NewSeparator(),
		ui.sortInfoLabel,
		layout.NewSpacer(),
		ui.statusMsgLabel,
	)
	ui.statusBarBG = canvas.NewRectangle(ui.theme.ToolbarColor())
	statusBar := container.NewVBox(
		widget.NewSeparator(),
		container.NewStack(ui.statusBarBG, container.NewPadded(statusRow)),
	)

	ui.root = container.NewBorder(toolbar, statusBar, nil, nil, ui.split)
	ui.refreshInspector()
}

func (ui *CSVLensApp) updateTableHeader(id widget.TableCellID, obj fyne.CanvasObject) {
	btn, ok := obj.(*widget.Button)
	if !ok || ui.dataset == nil || id.Col < 0 || id.Col >= len(ui.dataset.Headers) {
		return
	}
	col := id.Col
	title := ui.dataset.Headers[col]
	if col == ui.sortCol {
		switch ui.sortOrder {
		case SortAsc:
			title += " ▲"
		case SortDesc:
			title += " ▼"
		}
	}
	btn.SetText(title)
	btn.OnTapped = func() {
		ui.ToggleSort(col)
	}
}

func (ui *CSVLensApp) updateTableCell(id widget.TableCellID, obj fyne.CanvasObject) {
	cell, ok := obj.(*tableCell)
	if !ok || ui.dataset == nil {
		return
	}
	if id.Row < 0 || id.Row >= len(ui.filtered) || id.Col < 0 || id.Col >= len(ui.dataset.Headers) {
		cell.Configure("", color.Transparent, fyne.TextAlignLeading, false, nil, false)
		return
	}

	rowIdx := ui.filtered[id.Row]
	val := ui.dataset.Rows[rowIdx][id.Col]

	var bg color.Color = color.Transparent
	if id.Row == ui.selectedRow {
		bg = ui.theme.SelectedRowColor()
	} else if id.Row%2 == 1 {
		bg = ui.theme.ZebraRowColor()
	}

	align := fyne.TextAlignLeading
	mono := false
	if ui.dataset.NumericCols[id.Col] {
		align = fyne.TextAlignTrailing
		mono = true
	}

	var dotCol color.Color
	hasDot := false
	if id.Col == ui.dataset.CategoryCol {
		dotCol, hasDot = statusDotColor(val, ui.theme.variant)
	}

	cell.Configure(val, bg, align, mono, dotCol, hasDot)
}

// LoadFile loads a CSV file from disk into the viewer.
func (ui *CSVLensApp) LoadFile(path string) error {
	start := time.Now()
	ds, err := LoadCSVFile(path)
	if err != nil {
		return err
	}
	elapsed := time.Since(start)
	ui.LoadDataset(ds)
	ui.statusMsgLabel.SetText(fmt.Sprintf("Loaded %s in %dms", filepath.Base(path), elapsed.Milliseconds()))
	return nil
}

// LoadDataset replaces the active dataset and resets filters, sort, and selection.
func (ui *CSVLensApp) LoadDataset(ds *Dataset) {
	ui.dataset = ds
	ui.searchQuery = ""
	ui.categoryFilter = "All"
	ui.sortCol = -1
	ui.sortOrder = SortNone
	ui.selectedRow = -1

	ui.suppressCallbacks = true
	ui.searchEntry.SetText("")
	ui.clearSearchBtn.Hide()

	if ds != nil && ds.CategoryCol >= 0 && len(ds.CategoryValues) > 0 {
		opts := make([]string, 0, len(ds.CategoryValues)+1)
		opts = append(opts, "All")
		opts = append(opts, ds.CategoryValues...)
		colName := ds.Headers[ds.CategoryCol]
		if len(colName) > 0 {
			colName = strings.ToUpper(colName[:1]) + colName[1:]
		}
		ui.categoryLabel.SetText(colName + ":")
		ui.categorySelect.Options = opts
		ui.categorySelect.SetSelected("All")
		ui.categoryLabel.Show()
		ui.categorySelect.Show()
	} else {
		ui.categorySelect.Options = []string{"All"}
		ui.categorySelect.SetSelected("All")
		ui.categoryLabel.Hide()
		ui.categorySelect.Hide()
	}
	ui.suppressCallbacks = false

	if ds != nil {
		ui.fileLabel.SetText(ds.Name)
		ui.window.SetTitle(fmt.Sprintf("csvlens — %s (%s rows)", ds.Name, formatInt(len(ds.Rows))))
		for c, w := range ds.ColWidths {
			ui.table.SetColumnWidth(c, w)
		}
	} else {
		ui.fileLabel.SetText("csvlens")
		ui.window.SetTitle("csvlens — Fast CSV Inspector")
	}

	ui.applyFilterAndSort()
}

// SetSearch sets the search query programmatically and updates the view.
func (ui *CSVLensApp) SetSearch(query string) {
	ui.searchEntry.SetText(query)
}

// SetCategoryFilter sets the categorical dropdown filter programmatically.
func (ui *CSVLensApp) SetCategoryFilter(val string) {
	ui.categorySelect.SetSelected(val)
}

// ToggleSort toggles ascending/descending sort on col.
func (ui *CSVLensApp) ToggleSort(col int) {
	if ui.dataset == nil || col < 0 || col >= len(ui.dataset.Headers) {
		return
	}
	if ui.sortCol == col {
		if ui.sortOrder == SortAsc {
			ui.sortOrder = SortDesc
		} else {
			ui.sortOrder = SortAsc
		}
	} else {
		ui.sortCol = col
		ui.sortOrder = SortAsc
	}
	ui.applyFilterAndSort()
}

// SelectRow selects a row by its index in the filtered list and updates the inspector.
func (ui *CSVLensApp) SelectRow(filteredIdx int) {
	if ui.dataset == nil || len(ui.filtered) == 0 {
		ui.selectedRow = -1
		ui.refreshInspector()
		return
	}
	if filteredIdx < 0 {
		filteredIdx = 0
	}
	if filteredIdx >= len(ui.filtered) {
		filteredIdx = len(ui.filtered) - 1
	}
	ui.selectedRow = filteredIdx
	ui.table.Refresh()
	ui.refreshInspector()
}

// ToggleTheme switches between Light and Dark mode.
func (ui *CSVLensApp) ToggleTheme() {
	if ui.theme.variant == theme.VariantLight {
		ui.SetThemeVariant(theme.VariantDark)
	} else {
		ui.SetThemeVariant(theme.VariantLight)
	}
}

// SetThemeVariant explicitly applies Light or Dark mode across the whole app.
func (ui *CSVLensApp) SetThemeVariant(variant fyne.ThemeVariant) {
	ui.theme = newLensTheme(variant)
	ui.fyneApp.Settings().SetTheme(ui.theme)
	if variant == theme.VariantDark {
		ui.themeBtn.SetText("Light Mode")
	} else {
		ui.themeBtn.SetText("Dark Mode")
	}
	ui.toolbarBG.FillColor = ui.theme.ToolbarColor()
	ui.toolbarBG.Refresh()
	ui.statusBarBG.FillColor = ui.theme.ToolbarColor()
	ui.statusBarBG.Refresh()
	ui.inspectorBG.FillColor = ui.theme.SurfaceColor()
	ui.inspectorBG.Refresh()
	ui.table.Refresh()
	ui.refreshInspector()
}

func (ui *CSVLensApp) applyFilterAndSort() {
	if ui.dataset == nil {
		ui.filtered = nil
		ui.selectedRow = -1
		ui.rowCountLabel.SetText("Showing 0 of 0 rows")
		ui.sortInfoLabel.SetText("")
		ui.table.Refresh()
		ui.refreshInspector()
		return
	}

	// Preserve currently selected underlying row if still present after filter/sort.
	prevRowIdx := -1
	if ui.selectedRow >= 0 && ui.selectedRow < len(ui.filtered) {
		prevRowIdx = ui.filtered[ui.selectedRow]
	}

	ui.filtered = ui.dataset.FilterAndSort(ui.searchQuery, ui.categoryFilter, ui.sortCol, ui.sortOrder)

	if len(ui.filtered) == 0 {
		ui.selectedRow = -1
	} else {
		ui.selectedRow = 0
		if prevRowIdx >= 0 {
			for i, idx := range ui.filtered {
				if idx == prevRowIdx {
					ui.selectedRow = i
					break
				}
			}
		}
	}

	ui.rowCountLabel.SetText(fmt.Sprintf("Showing %s of %s rows", formatInt(len(ui.filtered)), formatInt(len(ui.dataset.Rows))))
	if ui.sortCol >= 0 && ui.sortCol < len(ui.dataset.Headers) && ui.sortOrder != SortNone {
		dir := "asc"
		if ui.sortOrder == SortDesc {
			dir = "desc"
		}
		kind := "text"
		if ui.dataset.NumericCols[ui.sortCol] {
			kind = "numeric"
		}
		ui.sortInfoLabel.SetText(fmt.Sprintf("Sorted by %s (%s, %s)", ui.dataset.Headers[ui.sortCol], dir, kind))
	} else {
		ui.sortInfoLabel.SetText("Click any column header to sort")
	}

	ui.table.ScrollToTop()
	ui.table.Refresh()
	ui.refreshInspector()
}

func (ui *CSVLensApp) refreshInspector() {
	ui.inspectorBody.Objects = nil

	if ui.dataset == nil || ui.selectedRow < 0 || ui.selectedRow >= len(ui.filtered) {
		ui.inspectorTitle.SetText("Row Inspector")
		if ui.dataset != nil && len(ui.filtered) == 0 {
			ui.inspectorSub.SetText("No rows match the current filter")
		} else {
			ui.inspectorSub.SetText("Select a row to inspect all fields")
		}
		empty := widget.NewLabel("Click a row or press ↑ / ↓ to inspect its values.")
		empty.Wrapping = fyne.TextWrapWord
		ui.inspectorBody.Add(empty)
		ui.inspectorBody.Refresh()
		return
	}

	rawIdx := ui.filtered[ui.selectedRow]
	row := ui.dataset.Rows[rawIdx]

	title := fmt.Sprintf("Row #%s", formatInt(rawIdx+1))
	if len(row) > 0 && strings.TrimSpace(row[0]) != "" {
		title = row[0]
	}
	ui.inspectorTitle.SetText(title)
	ui.inspectorSub.SetText(fmt.Sprintf("Source row %s  •  Match %s of %s",
		formatInt(rawIdx+1),
		formatInt(ui.selectedRow+1),
		formatInt(len(ui.filtered)),
	))

	for c, colName := range ui.dataset.Headers {
		keyText := canvas.NewText(strings.ToUpper(colName), ui.theme.MutedTextColor())
		keyText.TextSize = 11
		keyText.TextStyle = fyne.TextStyle{Bold: true}
		keyPad := canvas.NewRectangle(color.Transparent)
		keyPad.SetMinSize(fyne.NewSize(4, 1))
		keyRow := container.NewHBox(keyPad, keyText)

		val := ""
		if c < len(row) {
			val = row[c]
		}
		if val == "" {
			val = "—"
		}

		valLabel := widget.NewLabel(val)
		valLabel.Wrapping = fyne.TextWrapWord
		valLabel.Selectable = true
		if ui.dataset.NumericCols[c] {
			valLabel.TextStyle = fyne.TextStyle{Monospace: true}
		}

		var valObj fyne.CanvasObject = valLabel
		if c == ui.dataset.CategoryCol {
			if dotCol, ok := statusDotColor(val, ui.theme.variant); ok {
				dot := canvas.NewCircle(dotCol)
				dotBox := container.NewGridWrap(fyne.NewSize(9, 9), dot)
				spacer := canvas.NewRectangle(color.Transparent)
				spacer.SetMinSize(fyne.NewSize(4, 1))
				valObj = container.NewHBox(spacer, container.NewCenter(dotBox), valLabel)
			}
		}

		fieldBlock := container.NewVBox(keyRow, valObj)
		ui.inspectorBody.Add(fieldBlock)
		if c < len(ui.dataset.Headers)-1 {
			ui.inspectorBody.Add(widget.NewSeparator())
		}
	}

	ui.inspectorBody.Refresh()
	ui.inspectorScrl.ScrollToTop()
}

// ExportFilteredToFile writes the currently filtered and sorted rows to path.
func (ui *CSVLensApp) ExportFilteredToFile(path string) error {
	if ui.dataset == nil {
		return fmt.Errorf("no CSV loaded")
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := ui.dataset.ExportCSV(f, ui.filtered); err != nil {
		return err
	}
	ui.statusMsgLabel.SetText(fmt.Sprintf("Exported %s rows to %s", formatInt(len(ui.filtered)), filepath.Base(path)))
	return nil
}

func (ui *CSVLensApp) showOpenDialog() {
	fd := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, ui.window)
			return
		}
		if r == nil {
			return
		}
		defer r.Close()

		start := time.Now()
		name := r.URI().Name()
		ds, loadErr := LoadCSV(r, name)
		if loadErr != nil {
			dialog.ShowError(loadErr, ui.window)
			return
		}
		ds.Path = r.URI().Path()
		ui.LoadDataset(ds)
		ui.statusMsgLabel.SetText(fmt.Sprintf("Loaded %s in %dms", name, time.Since(start).Milliseconds()))
	}, ui.window)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{".csv", ".CSV"}))
	fd.Resize(fyne.NewSize(820, 560))
	fd.Show()
}

func (ui *CSVLensApp) showExportDialog() {
	if ui.dataset == nil {
		dialog.ShowInformation("Export CSV", "Load a CSV file before exporting.", ui.window)
		return
	}
	fd := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, ui.window)
			return
		}
		if w == nil {
			return
		}
		defer w.Close()

		if exportErr := ui.dataset.ExportCSV(w, ui.filtered); exportErr != nil {
			dialog.ShowError(exportErr, ui.window)
			return
		}
		ui.statusMsgLabel.SetText(fmt.Sprintf("Exported %s rows to %s", formatInt(len(ui.filtered)), w.URI().Name()))
	}, ui.window)
	fd.SetFileName("filtered.csv")
	fd.SetFilter(storage.NewExtensionFileFilter([]string{".csv"}))
	fd.Resize(fyne.NewSize(820, 560))
	fd.Show()
}
