package main

import (
	"fmt"
	"image/color"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// AppUI owns all widgets and interactive state for regexlab.
type AppUI struct {
	app     fyne.App
	window  fyne.Window
	presets []Preset

	variant fyne.ThemeVariant
	palette HighlightPalette
	flags   Flags

	result      EvalResult
	selectedIdx int
	suppressCB  bool

	// Top bar & pattern controls
	presetSelect *widget.Select
	themeBtn     *widget.Button
	patternEntry *widget.Entry
	flagIBtn     *widget.Button
	flagMBtn     *widget.Button
	flagSBtn     *widget.Button

	// Error banner
	errBanner *fyne.Container
	errBg     *canvas.Rectangle
	errText   *canvas.Text

	// Left workspace
	sampleEntry     *widget.Entry
	sampleMetaLabel *widget.Label
	previewGrid     *widget.TextGrid
	previewFrame    *panelFrame
	legendChips     []*legendChip

	// Right inspector
	inspectorTabs   *container.AppTabs
	matchesTab      *container.TabItem
	replaceTab      *container.TabItem
	matchesTable    *widget.Table
	matchesFrame    *panelFrame
	matchesEmptyLbl *widget.Label
	detailGrid      *widget.TextGrid
	detailFrame     *panelFrame
	detailTitle     *widget.Label

	replaceEntry    *widget.Entry
	replaceGrid     *widget.TextGrid
	replaceFrame    *panelFrame
	replaceCountLbl *widget.Label
	copyBtn         *widget.Button
	copyStatusLbl   *widget.Label

	// Status bar
	statusBg       *canvas.Rectangle
	statusDot      *canvas.Text
	statusState    *canvas.Text
	statusMatches  *canvas.Text
	statusGroups   *canvas.Text
	statusFlags    *canvas.Text
	statusDuration *canvas.Text
	statusSelected *canvas.Text

	// Theme-aware surface rectangles
	headerBg *canvas.Rectangle
	root     fyne.CanvasObject
}

// panelFrame wraps content with a subtle border and surface background.
type panelFrame struct {
	border *canvas.Rectangle
	bg     *canvas.Rectangle
	box    *fyne.Container
}

func newPanelFrame(content fyne.CanvasObject, borderCol, bgCol color.Color) *panelFrame {
	border := canvas.NewRectangle(borderCol)
	border.CornerRadius = 6
	bg := canvas.NewRectangle(bgCol)
	bg.CornerRadius = 5
	inner := container.NewStack(bg, container.NewPadded(content))
	// 1px border achieved via inset padding around inner stack
	box := container.NewStack(border, container.New(&insetLayout{inset: 1}, inner))
	return &panelFrame{border: border, bg: bg, box: box}
}

func (p *panelFrame) setColors(borderCol, bgCol color.Color) {
	p.border.FillColor = borderCol
	p.bg.FillColor = bgCol
	p.border.Refresh()
	p.bg.Refresh()
}

// insetLayout places child objects inset uniformly on all sides.
type insetLayout struct {
	inset float32
}

func (l *insetLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	pos := fyne.NewPos(l.inset, l.inset)
	innerSize := fyne.NewSize(
		fyne.Max(0, size.Width-2*l.inset),
		fyne.Max(0, size.Height-2*l.inset),
	)
	for _, o := range objects {
		o.Move(pos)
		o.Resize(innerSize)
	}
}

func (l *insetLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var maxW, maxH float32
	for _, o := range objects {
		s := o.MinSize()
		if s.Width > maxW {
			maxW = s.Width
		}
		if s.Height > maxH {
			maxH = s.Height
		}
	}
	return fyne.NewSize(maxW+2*l.inset, maxH+2*l.inset)
}

// legendChip renders a compact colored swatch label for the highlight legend.
type legendChip struct {
	bg   *canvas.Rectangle
	text *canvas.Text
	box  *fyne.Container
}

func newLegendChip(label string) *legendChip {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 4
	txt := canvas.NewText(label, color.Black)
	txt.TextSize = 11
	txt.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
	box := container.NewStack(bg, container.New(&insetLayout{inset: 3}, container.NewCenter(txt)))
	return &legendChip{bg: bg, text: txt, box: box}
}

func (c *legendChip) applyStyle(st *widget.CustomTextGridStyle) {
	if st == nil {
		return
	}
	if st.BGColor != nil {
		c.bg.FillColor = st.BGColor
	}
	if st.FGColor != nil {
		c.text.Color = st.FGColor
	}
	c.bg.Refresh()
	c.text.Refresh()
}

// NewAppUI builds and initializes the regexlab UI loaded with the default preset.
func NewAppUI(a fyne.App, w fyne.Window) *AppUI {
	ui := &AppUI{
		app:         a,
		window:      w,
		presets:     BuiltinPresets(),
		variant:     theme.VariantLight,
		selectedIdx: -1,
	}
	ui.palette = paletteForVariant(ui.variant)
	a.Settings().SetTheme(newRegexLabTheme(ui.variant))

	ui.buildWidgets()
	ui.root = ui.buildLayout()
	w.SetContent(ui.root)

	// Load initial preset ("HTTP Access Logs")
	ui.ApplyPreset(0)
	return ui
}

func (ui *AppUI) buildWidgets() {
	// Preset selector
	presetNames := make([]string, len(ui.presets))
	for i, p := range ui.presets {
		presetNames[i] = p.Name
	}
	ui.presetSelect = widget.NewSelect(presetNames, func(selected string) {
		if ui.suppressCB {
			return
		}
		for i, p := range ui.presets {
			if p.Name == selected {
				ui.ApplyPreset(i)
				return
			}
		}
	})
	ui.presetSelect.PlaceHolder = "Select preset..."

	// Light / Dark theme toggle
	ui.themeBtn = widget.NewButtonWithIcon("Dark Mode", theme.ColorPaletteIcon(), func() {
		if ui.variant == theme.VariantLight {
			ui.SetThemeVariant(theme.VariantDark)
		} else {
			ui.SetThemeVariant(theme.VariantLight)
		}
	})

	// Monospace pattern entry
	ui.patternEntry = widget.NewEntry()
	ui.patternEntry.TextStyle = fyne.TextStyle{Monospace: true}
	ui.patternEntry.PlaceHolder = "Enter regular expression pattern..."
	ui.patternEntry.OnChanged = func(_ string) {
		if ui.suppressCB {
			return
		}
		ui.selectedIdx = -1
		ui.EvaluateAndRender()
	}

	// Flag toggle buttons
	ui.flagIBtn = widget.NewButton(" i ", func() {
		ui.flags.IgnoreCase = !ui.flags.IgnoreCase
		ui.syncFlagButtons()
		ui.EvaluateAndRender()
	})
	ui.flagMBtn = widget.NewButton(" m ", func() {
		ui.flags.Multiline = !ui.flags.Multiline
		ui.syncFlagButtons()
		ui.EvaluateAndRender()
	})
	ui.flagSBtn = widget.NewButton(" s ", func() {
		ui.flags.DotAll = !ui.flags.DotAll
		ui.syncFlagButtons()
		ui.EvaluateAndRender()
	})

	// Inline error banner
	ui.errBg = canvas.NewRectangle(ui.palette.ErrorBg)
	ui.errBg.CornerRadius = 5
	ui.errBg.StrokeColor = ui.palette.ErrorBorder
	ui.errBg.StrokeWidth = 1
	ui.errText = canvas.NewText("", ui.palette.ErrorFg)
	ui.errText.TextStyle = fyne.TextStyle{Monospace: true}
	ui.errText.TextSize = 12
	errIcon := widget.NewIcon(theme.ErrorIcon())
	ui.errBanner = container.NewStack(
		ui.errBg,
		container.New(&insetLayout{inset: 6},
			container.NewBorder(nil, nil, errIcon, nil, ui.errText),
		),
	)
	ui.errBanner.Hide()

	// Sample text multiline entry
	ui.sampleEntry = widget.NewMultiLineEntry()
	ui.sampleEntry.TextStyle = fyne.TextStyle{Monospace: true}
	ui.sampleEntry.Wrapping = fyne.TextWrapOff
	ui.sampleEntry.PlaceHolder = "Paste or type sample text / log lines here..."
	ui.sampleEntry.OnChanged = func(_ string) {
		if ui.suppressCB {
			return
		}
		ui.selectedIdx = -1
		ui.EvaluateAndRender()
	}
	ui.sampleMetaLabel = widget.NewLabel("")
	ui.sampleMetaLabel.SizeName = theme.SizeNameCaptionText
	ui.sampleMetaLabel.Importance = widget.LowImportance

	// Live highlighted preview TextGrid
	ui.previewGrid = widget.NewTextGrid()
	ui.previewGrid.ShowLineNumbers = true
	ui.previewGrid.Scroll = fyne.ScrollBoth

	ui.legendChips = []*legendChip{
		newLegendChip("Match"),
		newLegendChip("$1"),
		newLegendChip("$2"),
		newLegendChip("$3"),
		newLegendChip("$4"),
		newLegendChip("Selected"),
	}
	ui.refreshLegendChips()

	// Matches table
	ui.matchesTable = widget.NewTable(
		func() (int, int) {
			return len(ui.result.Matches), 3 + ui.result.GroupCount
		},
		func() fyne.CanvasObject {
			bg := canvas.NewRectangle(color.Transparent)
			lbl := widget.NewLabel("")
			lbl.TextStyle = fyne.TextStyle{Monospace: true}
			lbl.Truncation = fyne.TextTruncateEllipsis
			return container.NewStack(bg, lbl)
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			stack := obj.(*fyne.Container)
			bg := stack.Objects[0].(*canvas.Rectangle)
			lbl := stack.Objects[1].(*widget.Label)

			if id.Row < 0 || id.Row >= len(ui.result.Matches) {
				bg.FillColor = color.Transparent
				lbl.SetText("")
				bg.Refresh()
				return
			}

			m := ui.result.Matches[id.Row]
			if id.Row == ui.selectedIdx {
				bg.FillColor = ui.palette.SelectedRowBg
				lbl.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
			} else if id.Row%2 == 1 {
				bg.FillColor = ui.palette.ZebraRowBg
				lbl.TextStyle = fyne.TextStyle{Monospace: true}
			} else {
				bg.FillColor = color.Transparent
				lbl.TextStyle = fyne.TextStyle{Monospace: true}
			}
			bg.Refresh()

			switch id.Col {
			case 0:
				lbl.Alignment = fyne.TextAlignTrailing
				lbl.SetText(fmt.Sprintf("%d", id.Row+1))
			case 1:
				lbl.Alignment = fyne.TextAlignLeading
				lbl.SetText(fmt.Sprintf("[%d:%d]", m.Start, m.End))
			case 2:
				lbl.Alignment = fyne.TextAlignLeading
				lbl.SetText(EscapeInline(m.Text))
			default:
				lbl.Alignment = fyne.TextAlignLeading
				gIdx := id.Col - 3
				if gIdx >= 0 && gIdx < len(m.Groups) && m.Groups[gIdx].Matched {
					lbl.SetText(EscapeInline(m.Groups[gIdx].Text))
				} else {
					lbl.SetText("—")
				}
			}
		},
	)
	ui.matchesTable.ShowHeaderRow = true
	ui.matchesTable.ShowHeaderColumn = false
	ui.matchesTable.CreateHeader = func() fyne.CanvasObject {
		lbl := widget.NewLabel("")
		lbl.TextStyle = fyne.TextStyle{Bold: true}
		lbl.Truncation = fyne.TextTruncateEllipsis
		return lbl
	}
	ui.matchesTable.UpdateHeader = func(id widget.TableCellID, obj fyne.CanvasObject) {
		lbl := obj.(*widget.Label)
		switch id.Col {
		case 0:
			lbl.Alignment = fyne.TextAlignTrailing
			lbl.SetText("#")
		case 1:
			lbl.Alignment = fyne.TextAlignLeading
			lbl.SetText("Span")
		case 2:
			lbl.Alignment = fyne.TextAlignLeading
			lbl.SetText("Full Match")
		default:
			lbl.Alignment = fyne.TextAlignLeading
			gIdx := id.Col - 3
			if gIdx >= 0 && gIdx < len(ui.result.GroupNames) && ui.result.GroupNames[gIdx] != "" {
				lbl.SetText(fmt.Sprintf("$%d %s", gIdx+1, ui.result.GroupNames[gIdx]))
			} else {
				lbl.SetText(fmt.Sprintf("$%d", gIdx+1))
			}
		}
	}
	ui.matchesTable.OnSelected = func(id widget.TableCellID) {
		if id.Row < 0 || id.Row >= len(ui.result.Matches) {
			return
		}
		ui.SelectMatch(id.Row)
	}

	ui.matchesEmptyLbl = widget.NewLabel("No matches found for the current pattern and sample text.")
	ui.matchesEmptyLbl.Alignment = fyne.TextAlignCenter
	ui.matchesEmptyLbl.Importance = widget.LowImportance
	ui.matchesEmptyLbl.Hide()

	// Selected match inspector detail
	ui.detailTitle = widget.NewLabel("SELECTED MATCH")
	ui.detailTitle.TextStyle = fyne.TextStyle{Bold: true}
	ui.detailTitle.SizeName = theme.SizeNameCaptionText
	ui.detailGrid = widget.NewTextGrid()
	ui.detailGrid.Scroll = fyne.ScrollBoth

	// Replace tab widgets
	ui.replaceEntry = widget.NewEntry()
	ui.replaceEntry.TextStyle = fyne.TextStyle{Monospace: true}
	ui.replaceEntry.PlaceHolder = "Replacement template (e.g. [$4] $5 -> $6)..."
	ui.replaceEntry.OnChanged = func(_ string) {
		if ui.suppressCB {
			return
		}
		ui.EvaluateAndRender()
	}

	ui.replaceCountLbl = widget.NewLabel("")
	ui.replaceCountLbl.SizeName = theme.SizeNameCaptionText
	ui.replaceCountLbl.Importance = widget.LowImportance

	ui.copyStatusLbl = widget.NewLabel("")
	ui.copyStatusLbl.SizeName = theme.SizeNameCaptionText
	ui.copyStatusLbl.Importance = widget.SuccessImportance

	ui.copyBtn = widget.NewButtonWithIcon("Copy Result", theme.ContentCopyIcon(), func() {
		ui.CopyReplacedResult()
	})
	ui.copyBtn.Importance = widget.HighImportance

	ui.replaceGrid = widget.NewTextGrid()
	ui.replaceGrid.ShowLineNumbers = true
	ui.replaceGrid.Scroll = fyne.ScrollBoth

	// Status bar texts
	ui.statusBg = canvas.NewRectangle(ui.palette.StatusBarBg)
	ui.statusDot = newStatusText("●", ui.palette.SuccessFg, false)
	ui.statusState = newStatusText("Ready", ui.palette.SuccessFg, true)
	ui.statusMatches = newStatusText("0 matches", ui.palette.NormalStyle.FGColor, true)
	ui.statusGroups = newStatusText("0 groups", ui.palette.MutedFg, false)
	ui.statusFlags = newStatusText("Flags: none", ui.palette.MutedFg, false)
	ui.statusDuration = newStatusText("0 µs", ui.palette.AccentFg, true)
	ui.statusSelected = newStatusText("Click a match to inspect", ui.palette.MutedFg, false)
}

func newStatusText(text string, col color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(text, col)
	t.TextSize = 12
	t.TextStyle = fyne.TextStyle{Monospace: true, Bold: bold}
	return t
}

func (ui *AppUI) buildLayout() fyne.CanvasObject {
	// --- Top Toolbar ---
	brandTitle := widget.NewLabel("regexlab")
	brandTitle.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
	brandSub := widget.NewLabel("Live Regex & Replacement Scratchpad")
	brandSub.SizeName = theme.SizeNameCaptionText
	brandSub.Importance = widget.LowImportance

	presetLbl := widget.NewLabel("Preset:")
	presetLbl.TextStyle = fyne.TextStyle{Bold: true}

	presetBox := container.NewGridWrap(
		fyne.NewSize(185, ui.presetSelect.MinSize().Height),
		ui.presetSelect,
	)

	toolbarRow := container.NewHBox(
		brandTitle,
		brandSub,
		layout.NewSpacer(),
		presetLbl,
		presetBox,
		ui.themeBtn,
	)

	// --- Pattern & Flags Row ---
	slashLeft := widget.NewLabel("/")
	slashLeft.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
	slashRight := widget.NewLabel("/")
	slashRight.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}

	flagsLbl := widget.NewLabel("Flags:")
	flagsLbl.SizeName = theme.SizeNameCaptionText
	flagsLbl.Importance = widget.LowImportance

	flagsGroup := container.NewHBox(
		slashRight,
		flagsLbl,
		ui.flagIBtn,
		ui.flagMBtn,
		ui.flagSBtn,
	)
	patternRow := container.NewBorder(nil, nil, slashLeft, flagsGroup, ui.patternEntry)

	ui.headerBg = canvas.NewRectangle(ui.palette.HeaderBarBg)
	headerContent := container.NewVBox(toolbarRow, patternRow, ui.errBanner)
	topArea := container.NewVBox(
		container.NewStack(ui.headerBg, container.NewPadded(headerContent)),
		widget.NewSeparator(),
	)

	// --- Left Workspace (Sample Input + Highlighted Preview) ---
	sampleHeaderLbl := widget.NewLabel("SAMPLE TEXT")
	sampleHeaderLbl.TextStyle = fyne.TextStyle{Bold: true}
	sampleHeaderLbl.SizeName = theme.SizeNameCaptionText
	clearSampleBtn := widget.NewButton("Clear", func() {
		ui.sampleEntry.SetText("")
	})
	clearSampleBtn.Importance = widget.LowImportance

	sampleTopBar := container.NewHBox(
		sampleHeaderLbl,
		ui.sampleMetaLabel,
		layout.NewSpacer(),
		clearSampleBtn,
	)
	samplePane := container.NewBorder(sampleTopBar, nil, nil, nil, ui.sampleEntry)

	previewHeaderLbl := widget.NewLabel("HIGHLIGHTED PREVIEW")
	previewHeaderLbl.TextStyle = fyne.TextStyle{Bold: true}
	previewHeaderLbl.SizeName = theme.SizeNameCaptionText

	legendRow := container.NewHBox(previewHeaderLbl, layout.NewSpacer())
	for _, chip := range ui.legendChips {
		legendRow.Add(chip.box)
	}
	ui.previewFrame = newPanelFrame(ui.previewGrid, ui.palette.SurfaceBorder, ui.palette.SurfaceBg)
	previewPane := container.NewBorder(legendRow, nil, nil, nil, ui.previewFrame.box)

	leftSplit := container.NewVSplit(
		container.NewPadded(samplePane),
		container.NewPadded(previewPane),
	)
	leftSplit.SetOffset(0.40)

	// --- Right Inspector Tabs ---
	matchesStack := container.NewStack(ui.matchesTable, container.NewCenter(ui.matchesEmptyLbl))
	ui.matchesFrame = newPanelFrame(matchesStack, ui.palette.SurfaceBorder, ui.palette.SurfaceBg)

	ui.detailFrame = newPanelFrame(ui.detailGrid, ui.palette.SurfaceBorder, ui.palette.SurfaceBg)
	detailPane := container.NewBorder(ui.detailTitle, nil, nil, nil, ui.detailFrame.box)

	matchesSplit := container.NewVSplit(
		container.NewPadded(ui.matchesFrame.box),
		container.NewPadded(detailPane),
	)
	matchesSplit.SetOffset(0.64)

	// Replace tab
	replaceTplLbl := widget.NewLabel("REPLACEMENT TEMPLATE")
	replaceTplLbl.TextStyle = fyne.TextStyle{Bold: true}
	replaceTplLbl.SizeName = theme.SizeNameCaptionText
	replaceHint := widget.NewLabel("Supports $0, $1, $2, ${name}, $$")
	replaceHint.SizeName = theme.SizeNameCaptionText
	replaceHint.Importance = widget.LowImportance

	replaceTplHeader := container.NewHBox(replaceTplLbl, layout.NewSpacer(), replaceHint)
	replaceTop := container.NewVBox(
		replaceTplHeader,
		ui.replaceEntry,
	)

	replaceOutLbl := widget.NewLabel("REPLACED OUTPUT")
	replaceOutLbl.TextStyle = fyne.TextStyle{Bold: true}
	replaceOutLbl.SizeName = theme.SizeNameCaptionText
	replaceOutHeader := container.NewHBox(
		replaceOutLbl,
		ui.replaceCountLbl,
		layout.NewSpacer(),
		ui.copyStatusLbl,
		ui.copyBtn,
	)
	ui.replaceFrame = newPanelFrame(ui.replaceGrid, ui.palette.SurfaceBorder, ui.palette.SurfaceBg)
	replaceOutPane := container.NewBorder(replaceOutHeader, nil, nil, nil, ui.replaceFrame.box)

	replaceContent := container.NewPadded(
		container.NewBorder(
			container.NewVBox(replaceTop, widget.NewSeparator()),
			nil, nil, nil,
			replaceOutPane,
		),
	)

	ui.matchesTab = container.NewTabItemWithIcon("Matches", theme.ListIcon(), matchesSplit)
	ui.replaceTab = container.NewTabItemWithIcon("Replace", theme.DocumentCreateIcon(), replaceContent)
	ui.inspectorTabs = container.NewAppTabs(ui.matchesTab, ui.replaceTab)
	ui.inspectorTabs.SetTabLocation(container.TabLocationTop)

	// Main horizontal split pane
	mainSplit := container.NewHSplit(leftSplit, ui.inspectorTabs)
	mainSplit.SetOffset(0.52)

	// --- Bottom Summary Status Bar ---
	sep1 := newStatusText("│", ui.palette.SurfaceBorder, false)
	sep2 := newStatusText("│", ui.palette.SurfaceBorder, false)
	sep3 := newStatusText("│", ui.palette.SurfaceBorder, false)
	sep4 := newStatusText("│", ui.palette.SurfaceBorder, false)

	statusRow := container.NewHBox(
		ui.statusDot,
		ui.statusState,
		sep1,
		ui.statusMatches,
		sep2,
		ui.statusGroups,
		sep3,
		ui.statusFlags,
		sep4,
		ui.statusDuration,
		layout.NewSpacer(),
		ui.statusSelected,
	)
	bottomArea := container.NewVBox(
		widget.NewSeparator(),
		container.NewStack(ui.statusBg, container.New(&insetLayout{inset: 6}, statusRow)),
	)

	return container.NewBorder(topArea, bottomArea, nil, nil, mainSplit)
}

// ApplyPreset loads preset index idx into the UI and runs evaluation.
func (ui *AppUI) ApplyPreset(idx int) {
	if idx < 0 || idx >= len(ui.presets) {
		return
	}
	p := ui.presets[idx]
	ui.suppressCB = true
	ui.flags = p.Flags
	ui.presetSelect.SetSelected(p.Name)
	ui.patternEntry.SetText(p.Pattern)
	ui.sampleEntry.SetText(p.Sample)
	ui.replaceEntry.SetText(p.Replacement)
	ui.selectedIdx = -1
	ui.copyStatusLbl.SetText("")
	ui.suppressCB = false

	ui.syncFlagButtons()
	ui.EvaluateAndRender()

	// Pre-select the first match if available so the inspector is immediately informative.
	if len(ui.result.Matches) > 0 {
		ui.SelectMatch(0)
	}
}

// SetThemeVariant switches between Light and Dark theme variants live.
func (ui *AppUI) SetThemeVariant(v fyne.ThemeVariant) {
	ui.variant = v
	ui.palette = paletteForVariant(v)
	ui.app.Settings().SetTheme(newRegexLabTheme(v))

	if v == theme.VariantDark {
		ui.themeBtn.SetText("Light Mode")
	} else {
		ui.themeBtn.SetText("Dark Mode")
	}

	ui.headerBg.FillColor = ui.palette.HeaderBarBg
	ui.headerBg.Refresh()
	ui.statusBg.FillColor = ui.palette.StatusBarBg
	ui.statusBg.Refresh()

	ui.errBg.FillColor = ui.palette.ErrorBg
	ui.errBg.StrokeColor = ui.palette.ErrorBorder
	ui.errBg.Refresh()
	ui.errText.Color = ui.palette.ErrorFg
	ui.errText.Refresh()

	ui.previewFrame.setColors(ui.palette.SurfaceBorder, ui.palette.SurfaceBg)
	ui.matchesFrame.setColors(ui.palette.SurfaceBorder, ui.palette.SurfaceBg)
	ui.detailFrame.setColors(ui.palette.SurfaceBorder, ui.palette.SurfaceBg)
	ui.replaceFrame.setColors(ui.palette.SurfaceBorder, ui.palette.SurfaceBg)

	ui.refreshLegendChips()
	ui.renderPreview()
	ui.renderDetail()
	ui.renderReplaceOutput()
	ui.matchesTable.Refresh()
	ui.updateStatusBar()
}

func (ui *AppUI) syncFlagButtons() {
	setImp := func(btn *widget.Button, active bool) {
		if active {
			btn.Importance = widget.HighImportance
		} else {
			btn.Importance = widget.MediumImportance
		}
		btn.Refresh()
	}
	setImp(ui.flagIBtn, ui.flags.IgnoreCase)
	setImp(ui.flagMBtn, ui.flags.Multiline)
	setImp(ui.flagSBtn, ui.flags.DotAll)
}

func (ui *AppUI) refreshLegendChips() {
	if len(ui.legendChips) < 6 {
		return
	}
	ui.legendChips[0].applyStyle(ui.palette.FullMatch)
	ui.legendChips[1].applyStyle(ui.palette.Groups[0])
	ui.legendChips[2].applyStyle(ui.palette.Groups[1])
	ui.legendChips[3].applyStyle(ui.palette.Groups[2])
	ui.legendChips[4].applyStyle(ui.palette.Groups[3])
	ui.legendChips[5].applyStyle(ui.palette.SelectedMatch)
}

// EvaluateAndRender runs regex evaluation and updates all views.
func (ui *AppUI) EvaluateAndRender() {
	sample := ui.sampleEntry.Text
	ui.result = Evaluate(ui.patternEntry.Text, ui.flags, sample, ui.replaceEntry.Text)

	if ui.selectedIdx >= len(ui.result.Matches) {
		ui.selectedIdx = -1
	}

	// Update sample metadata
	lines := 0
	if len(sample) > 0 {
		lines = strings.Count(sample, "\n") + 1
	}
	ui.sampleMetaLabel.SetText(fmt.Sprintf("%d lines · %d chars", lines, utf8.RuneCountInString(sample)))

	// Update inline error banner
	if !ui.result.Valid {
		ui.errText.Text = "Regex syntax error: " + ui.result.Err
		ui.errText.Refresh()
		ui.errBanner.Show()
	} else {
		ui.errBanner.Hide()
	}

	// Update tab titles with live counts
	ui.matchesTab.Text = fmt.Sprintf("Matches (%d)", len(ui.result.Matches))
	ui.inspectorTabs.Refresh()

	// Update Matches table column widths and empty state
	ui.configureTableColumns()
	if len(ui.result.Matches) == 0 {
		if !ui.result.Valid {
			ui.matchesEmptyLbl.SetText("Fix the regex syntax error above to inspect matches.")
		} else {
			ui.matchesEmptyLbl.SetText("No matches found for the current pattern and sample text.")
		}
		ui.matchesEmptyLbl.Show()
	} else {
		ui.matchesEmptyLbl.Hide()
	}
	ui.matchesTable.Refresh()

	// Update Replace summary & output
	if ui.result.Valid {
		ui.replaceCountLbl.SetText(fmt.Sprintf("· %d replacements", len(ui.result.Matches)))
	} else {
		ui.replaceCountLbl.SetText("· invalid pattern")
	}

	ui.renderPreview()
	ui.renderDetail()
	ui.renderReplaceOutput()
	ui.updateStatusBar()
}

// SelectMatch highlights the match at idx in both the table and live preview.
func (ui *AppUI) SelectMatch(idx int) {
	if idx < 0 || idx >= len(ui.result.Matches) {
		ui.selectedIdx = -1
	} else {
		ui.selectedIdx = idx
	}
	ui.matchesTable.Refresh()
	ui.renderPreview()
	ui.renderDetail()
	ui.updateStatusBar()
}

// CopyReplacedResult copies the live replaced output to the app clipboard.
func (ui *AppUI) CopyReplacedResult() {
	if ui.app != nil && ui.app.Clipboard() != nil {
		ui.app.Clipboard().SetContent(ui.result.Replaced)
	}
	ui.copyStatusLbl.SetText("Copied!")
}

func (ui *AppUI) configureTableColumns() {
	ui.matchesTable.SetColumnWidth(0, 38)  // #
	ui.matchesTable.SetColumnWidth(1, 98)  // Span
	ui.matchesTable.SetColumnWidth(2, 165) // Full Match
	for g := 0; g < ui.result.GroupCount; g++ {
		w := float32(125)
		if g < len(ui.result.GroupNames) {
			switch ui.result.GroupNames[g] {
			case "method", "status", "bytes", "tld", "port", "year", "month", "day", "hour", "min", "sec", "major", "minor", "patch":
				w = 82
			case "ip":
				w = 132
			case "user":
				w = 90
			case "path", "time", "query", "quoted", "value":
				w = 165
			}
		}
		ui.matchesTable.SetColumnWidth(3+g, w)
	}
}

func (ui *AppUI) styleForHighlight(h ByteHighlight) widget.TextGridStyle {
	switch h.Kind {
	case HighlightFullMatch:
		if h.Selected {
			return ui.palette.SelectedMatch
		}
		return ui.palette.FullMatch
	case HighlightGroup:
		if h.GroupIndex > 0 && len(ui.palette.Groups) > 0 {
			idx := (h.GroupIndex - 1) % len(ui.palette.Groups)
			if h.Selected {
				return ui.palette.SelectedGroup[idx]
			}
			return ui.palette.Groups[idx]
		}
		if h.Selected {
			return ui.palette.SelectedMatch
		}
		return ui.palette.FullMatch
	default:
		return ui.palette.NormalStyle
	}
}

func (ui *AppUI) renderPreview() {
	sample := ui.sampleEntry.Text
	var matches []MatchResult
	if ui.result.Valid {
		matches = ui.result.Matches
	}
	highlights := ComputeByteHighlights(len(sample), matches, ui.selectedIdx)

	rows := make([]widget.TextGridRow, 0, strings.Count(sample, "\n")+1)
	var cells []widget.TextGridCell

	for bytePos, r := range sample {
		if r == '\r' {
			continue
		}
		if r == '\n' {
			rows = append(rows, widget.TextGridRow{Cells: cells})
			cells = nil
			continue
		}

		var st widget.TextGridStyle = ui.palette.NormalStyle
		if bytePos < len(highlights) {
			st = ui.styleForHighlight(highlights[bytePos])
		}

		if r == '\t' {
			// Expand tab to 4-column tab stop preserving highlight style
			spaces := 4 - (len(cells) % 4)
			for s := 0; s < spaces; s++ {
				cells = append(cells, widget.TextGridCell{Rune: ' ', Style: st})
			}
			continue
		}
		cells = append(cells, widget.TextGridCell{Rune: r, Style: st})
	}
	rows = append(rows, widget.TextGridRow{Cells: cells})

	ui.previewGrid.Rows = rows
	ui.previewGrid.Refresh()
}

func (ui *AppUI) renderDetail() {
	if !ui.result.Valid {
		ui.detailTitle.SetText("SELECTED MATCH")
		ui.setStyledPlainRows(ui.detailGrid, "Pattern syntax error — fix the regular expression to inspect matches.")
		return
	}
	if ui.selectedIdx < 0 || ui.selectedIdx >= len(ui.result.Matches) {
		ui.detailTitle.SetText("SELECTED MATCH")
		ui.setStyledPlainRows(ui.detailGrid, "Click any row in the Matches table above to inspect its full text and capture groups.")
		return
	}

	m := ui.result.Matches[ui.selectedIdx]
	ui.detailTitle.SetText(fmt.Sprintf("SELECTED MATCH #%d  [%d:%d]", m.Index+1, m.Start, m.End))

	rows := make([]widget.TextGridRow, 0, len(m.Groups)+1)
	rows = append(rows, ui.makeDetailRow("$0", "full", fmt.Sprintf("[%d:%d]", m.Start, m.End), EscapeInline(m.Text), ui.palette.FullMatch))
	for _, g := range m.Groups {
		label := fmt.Sprintf("$%d", g.Index)
		name := g.Name
		if name == "" {
			name = "group"
		}
		span := "[—]"
		val := "(unmatched)"
		if g.Matched {
			span = fmt.Sprintf("[%d:%d]", g.Start, g.End)
			val = EscapeInline(g.Text)
		}
		groupStyle := ui.palette.Groups[(g.Index-1)%len(ui.palette.Groups)]
		rows = append(rows, ui.makeDetailRow(label, name, span, val, groupStyle))
	}

	ui.detailGrid.Rows = rows
	ui.detailGrid.Refresh()
}

func (ui *AppUI) makeDetailRow(tag, name, span, val string, tagStyle *widget.CustomTextGridStyle) widget.TextGridRow {
	var cells []widget.TextGridCell
	appendStyled := func(s string, st widget.TextGridStyle) {
		for _, r := range s {
			cells = append(cells, widget.TextGridCell{Rune: r, Style: st})
		}
	}
	muted := &widget.CustomTextGridStyle{
		TextStyle: fyne.TextStyle{Monospace: true},
		FGColor:   ui.palette.MutedFg,
	}

	appendStyled(fmt.Sprintf(" %-3s", tag), tagStyle)
	appendStyled(" ", ui.palette.NormalStyle)
	appendStyled(fmt.Sprintf("%-10s ", name), muted)
	appendStyled(fmt.Sprintf("%-9s ", span), muted)
	appendStyled(val, ui.palette.NormalStyle)
	return widget.TextGridRow{Cells: cells}
}

func (ui *AppUI) renderReplaceOutput() {
	ui.setStyledPlainRows(ui.replaceGrid, ui.result.Replaced)
}

func (ui *AppUI) setStyledPlainRows(grid *widget.TextGrid, text string) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	rows := make([]widget.TextGridRow, len(lines))
	for i, line := range lines {
		cells := make([]widget.TextGridCell, 0, len(line))
		for _, r := range line {
			if r == '\t' {
				spaces := 4 - (len(cells) % 4)
				for s := 0; s < spaces; s++ {
					cells = append(cells, widget.TextGridCell{Rune: ' ', Style: ui.palette.NormalStyle})
				}
				continue
			}
			cells = append(cells, widget.TextGridCell{Rune: r, Style: ui.palette.NormalStyle})
		}
		rows[i] = widget.TextGridRow{Cells: cells}
	}
	grid.Rows = rows
	grid.Refresh()
}

func (ui *AppUI) updateStatusBar() {
	if !ui.result.Valid {
		ui.statusDot.Color = ui.palette.ErrorBorder
		ui.statusState.Text = "Syntax Error"
		ui.statusState.Color = ui.palette.ErrorBorder
	} else if len(ui.result.Matches) == 0 {
		ui.statusDot.Color = ui.palette.WarnFg
		ui.statusState.Text = "No Matches"
		ui.statusState.Color = ui.palette.WarnFg
	} else {
		ui.statusDot.Color = ui.palette.SuccessFg
		ui.statusState.Text = "Matched"
		ui.statusState.Color = ui.palette.SuccessFg
	}
	ui.statusDot.Refresh()
	ui.statusState.Refresh()

	matchWord := "matches"
	if len(ui.result.Matches) == 1 {
		matchWord = "match"
	}
	ui.statusMatches.Text = fmt.Sprintf("%d %s", len(ui.result.Matches), matchWord)
	ui.statusMatches.Color = ui.palette.NormalStyle.FGColor
	ui.statusMatches.Refresh()

	groupWord := "groups"
	if ui.result.GroupCount == 1 {
		groupWord = "group"
	}
	ui.statusGroups.Text = fmt.Sprintf("%d %s", ui.result.GroupCount, groupWord)
	ui.statusGroups.Color = ui.palette.MutedFg
	ui.statusGroups.Refresh()

	ui.statusFlags.Text = "Flags: " + ui.flags.Label()
	ui.statusFlags.Color = ui.palette.MutedFg
	ui.statusFlags.Refresh()

	ui.statusDuration.Text = "Time: " + FormatDuration(ui.result.Duration)
	ui.statusDuration.Color = ui.palette.AccentFg
	ui.statusDuration.Refresh()

	if ui.selectedIdx >= 0 && ui.selectedIdx < len(ui.result.Matches) {
		m := ui.result.Matches[ui.selectedIdx]
		ui.statusSelected.Text = fmt.Sprintf("Selected: #%d [%d:%d]", m.Index+1, m.Start, m.End)
		ui.statusSelected.Color = ui.palette.AccentFg
	} else {
		ui.statusSelected.Text = "Click a match row to highlight"
		ui.statusSelected.Color = ui.palette.MutedFg
	}
	ui.statusSelected.Refresh()
}
