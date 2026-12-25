package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const (
	rowHeightDp       = 34
	headerHeightDp    = 38
	minColWidthDp     = 64
	maxColWidthDp     = 520
	inspectorWidthDp  = 330
	resizeHandleHitDp = 8
)

// AppState owns all UI widgets, view state, and dataset state for csvlens.
type AppState struct {
	shaper   *text.Shaper
	darkMode bool
	scheme   ColorScheme
	th       *material.Theme

	ds           *Dataset
	filtered     []int
	selectedPos  int
	sortCol      int
	sortAsc      bool
	statusFilter string
	lastQuery    string

	statusMsg string
	errMsg    string

	colWidths       []float32
	colHeaderClicks []widget.Clickable
	colResizeDrags  []gesture.Drag
	colResizeStartX []float32

	horizOffset    int
	hScroll        widget.Scrollbar
	tableScrollTag int

	tableList     widget.List
	rowClicks     map[int]*widget.Clickable
	inspectorList widget.List
	inspectorSels []widget.Selectable

	searchEditor   widget.Editor
	clearSearchBtn widget.Clickable
	openBtn        widget.Clickable
	exportBtn      widget.Clickable
	themeBtn       widget.Clickable
	statusBtns     []widget.Clickable
	statusList     layout.List

	// Callbacks wired by main.go for OS file dialogs.
	OnOpenCSV   func()
	OnExportCSV func()
}

// NewAppState constructs an initialized AppState in Light mode.
func NewAppState() *AppState {
	shaper := text.NewShaper(text.WithCollection(gofont.Collection()))
	scheme := LightScheme()
	a := &AppState{
		shaper:       shaper,
		darkMode:     false,
		scheme:       scheme,
		th:           BuildMaterialTheme(shaper, scheme),
		selectedPos:  -1,
		sortCol:      -1,
		sortAsc:      true,
		statusFilter: "All",
		rowClicks:    make(map[int]*widget.Clickable, 64),
	}
	a.tableList.Axis = layout.Vertical
	a.inspectorList.Axis = layout.Vertical
	a.statusList.Axis = layout.Horizontal
	a.searchEditor.SingleLine = true
	a.searchEditor.Submit = false
	return a
}

// SetDarkMode switches between light and dark themes cleanly.
func (a *AppState) SetDarkMode(dark bool) {
	a.darkMode = dark
	if dark {
		a.scheme = DarkScheme()
	} else {
		a.scheme = LightScheme()
	}
	a.th = BuildMaterialTheme(a.shaper, a.scheme)
}

// SetDataset replaces the active CSV dataset and resets view filters/widths.
func (a *AppState) SetDataset(ds *Dataset) {
	a.ds = ds
	a.sortCol = -1
	a.sortAsc = true
	a.statusFilter = "All"
	a.lastQuery = ""
	a.searchEditor.SetText("")
	a.horizOffset = 0
	a.tableList.Position = layout.Position{}
	a.inspectorList.Position = layout.Position{}
	a.rowClicks = make(map[int]*widget.Clickable, 64)
	a.errMsg = ""

	if ds == nil {
		a.filtered = nil
		a.selectedPos = -1
		a.colWidths = nil
		a.colHeaderClicks = nil
		a.colResizeDrags = nil
		a.colResizeStartX = nil
		a.statusBtns = nil
		a.inspectorSels = nil
		return
	}

	n := len(ds.Headers)
	a.colWidths = make([]float32, n)
	copy(a.colWidths, ds.DefaultWidths)
	a.colHeaderClicks = make([]widget.Clickable, n)
	a.colResizeDrags = make([]gesture.Drag, n)
	a.colResizeStartX = make([]float32, n)
	a.inspectorSels = make([]widget.Selectable, n)

	// Status filter buttons: index 0 is "All", followed by each unique value.
	if ds.FilterCol >= 0 && len(ds.FilterValues) > 0 {
		a.statusBtns = make([]widget.Clickable, len(ds.FilterValues)+1)
	} else {
		a.statusBtns = nil
	}

	a.recomputeView()
	a.statusMsg = fmt.Sprintf("Loaded %s rows (%d columns) from %s", FormatInt(len(ds.Rows)), n, ds.Name)
}

// SetSearchQuery programmatically sets the live search text and updates filtered rows.
func (a *AppState) SetSearchQuery(q string) {
	a.searchEditor.SetText(q)
	a.lastQuery = q
	a.recomputeView()
}

// SetStatusFilter sets the categorical filter value ("All" or a specific value).
func (a *AppState) SetStatusFilter(val string) {
	if a.statusFilter == val {
		return
	}
	a.statusFilter = val
	a.recomputeView()
}

// ToggleSort sorts by column col, toggling ascending/descending on repeated clicks.
func (a *AppState) ToggleSort(col int) {
	if a.ds == nil || col < 0 || col >= len(a.ds.Headers) {
		return
	}
	if a.sortCol == col {
		a.sortAsc = !a.sortAsc
	} else {
		a.sortCol = col
		a.sortAsc = true
	}
	a.recomputeView()
}

func (a *AppState) recomputeView() {
	if a.ds == nil {
		a.filtered = nil
		a.selectedPos = -1
		return
	}

	// Preserve selected original row if it remains visible after filter/sort.
	prevRowIdx := -1
	if a.selectedPos >= 0 && a.selectedPos < len(a.filtered) {
		prevRowIdx = a.filtered[a.selectedPos]
	}

	a.filtered = FilterAndSort(a.ds, a.lastQuery, a.statusFilter, a.sortCol, a.sortAsc)
	a.rowClicks = make(map[int]*widget.Clickable, 64)

	if len(a.filtered) == 0 {
		a.selectedPos = -1
		a.tableList.Position = layout.Position{}
		return
	}

	newPos := 0
	if prevRowIdx >= 0 {
		for i, rIdx := range a.filtered {
			if rIdx == prevRowIdx {
				newPos = i
				break
			}
		}
	}
	a.selectedPos = newPos
	a.tableList.Position = layout.Position{}
	a.ensureSelectedVisible()
}

func (a *AppState) ensureSelectedVisible() {
	if a.selectedPos < 0 || len(a.filtered) == 0 {
		return
	}
	pos := a.tableList.Position
	if a.selectedPos < pos.First {
		a.tableList.ScrollTo(a.selectedPos)
	} else if pos.Count > 2 && a.selectedPos >= pos.First+pos.Count-1 {
		target := a.selectedPos - pos.Count + 2
		if target < 0 {
			target = 0
		}
		a.tableList.ScrollTo(target)
	}
}

func (a *AppState) moveSelection(delta int) {
	if len(a.filtered) == 0 {
		return
	}
	if a.selectedPos < 0 {
		a.selectedPos = 0
	} else {
		a.selectedPos += delta
	}
	if a.selectedPos < 0 {
		a.selectedPos = 0
	}
	if a.selectedPos >= len(a.filtered) {
		a.selectedPos = len(a.filtered) - 1
	}
	a.ensureSelectedVisible()
}

// Layout renders the entire csvlens application frame.
func (a *AppState) Layout(gtx layout.Context) layout.Dimensions {
	a.handleGlobalEvents(gtx)

	// Fill window background.
	paint.FillShape(gtx.Ops, a.scheme.Bg, clip.Rect{Max: gtx.Constraints.Max}.Op())

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.layoutTopToolbar(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.drawHLine(gtx, a.scheme.Border)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.layoutFilterBar(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.drawHLine(gtx, a.scheme.Border)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return a.layoutMainSplit(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.drawHLine(gtx, a.scheme.Border)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.layoutFooter(gtx)
		}),
	)
}

func (a *AppState) handleGlobalEvents(gtx layout.Context) {
	// Toolbar buttons.
	if a.openBtn.Clicked(gtx) && a.OnOpenCSV != nil {
		a.OnOpenCSV()
	}
	if a.exportBtn.Clicked(gtx) && a.OnExportCSV != nil && a.ds != nil {
		a.OnExportCSV()
	}
	if a.themeBtn.Clicked(gtx) {
		a.SetDarkMode(!a.darkMode)
	}
	if a.clearSearchBtn.Clicked(gtx) {
		a.SetSearchQuery("")
	}

	// Search editor live filtering.
	for {
		_, ok := a.searchEditor.Update(gtx)
		if !ok {
			break
		}
	}
	if current := a.searchEditor.Text(); current != a.lastQuery {
		a.lastQuery = current
		a.recomputeView()
	}

	// Status segmented buttons.
	for i := range a.statusBtns {
		if a.statusBtns[i].Clicked(gtx) {
			if i == 0 {
				a.SetStatusFilter("All")
			} else if a.ds != nil && i-1 < len(a.ds.FilterValues) {
				a.SetStatusFilter(a.ds.FilterValues[i-1])
			}
		}
	}

	// Keyboard navigation for table rows.
	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameUpArrow},
			key.Filter{Name: key.NameDownArrow},
			key.Filter{Name: key.NamePageUp},
			key.Filter{Name: key.NamePageDown},
			key.Filter{Name: key.NameHome},
			key.Filter{Name: key.NameEnd},
		)
		if !ok {
			break
		}
		ke, ok := ev.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		switch ke.Name {
		case key.NameUpArrow:
			a.moveSelection(-1)
		case key.NameDownArrow:
			a.moveSelection(1)
		case key.NamePageUp:
			page := a.tableList.Position.Count - 1
			if page < 10 {
				page = 10
			}
			a.moveSelection(-page)
		case key.NamePageDown:
			page := a.tableList.Position.Count - 1
			if page < 10 {
				page = 10
			}
			a.moveSelection(page)
		case key.NameHome:
			if len(a.filtered) > 0 {
				a.selectedPos = 0
				a.tableList.ScrollTo(0)
			}
		case key.NameEnd:
			if len(a.filtered) > 0 {
				a.selectedPos = len(a.filtered) - 1
				a.tableList.ScrollTo(a.selectedPos)
			}
		}
	}
}

func (a *AppState) layoutTopToolbar(gtx layout.Context) layout.Dimensions {
	return a.fillBackground(gtx, a.scheme.ToolbarBg, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
				// Brand + loaded file badge.
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.layoutBadge(gtx, "CSV", a.scheme.Accent, a.scheme.AccentFg, font.Bold, unit.Sp(11))
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							lbl := material.Label(a.th, unit.Sp(16), "csvlens")
							lbl.Font.Weight = font.Bold
							lbl.Color = a.scheme.TextPrimary
							return lbl.Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							name := "No file loaded"
							if a.ds != nil && a.ds.Name != "" {
								name = a.ds.Name
							}
							return a.layoutBadge(gtx, name, a.scheme.AccentSoft, a.scheme.AccentSoftFg, font.Medium, unit.Sp(12))
						}),
					)
				}),
				// Right action buttons.
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					themeLabel := "Dark Mode"
					if a.darkMode {
						themeLabel = "Light Mode"
					}
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.layoutToolbarButton(gtx, &a.openBtn, "Open CSV...", true)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.layoutToolbarButton(gtx, &a.exportBtn, "Export Filtered CSV...", false)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.layoutToolbarButton(gtx, &a.themeBtn, themeLabel, false)
						}),
					)
				}),
			)
		})
	})
}

func (a *AppState) layoutFilterBar(gtx layout.Context) layout.Dimensions {
	return a.fillBackground(gtx, a.scheme.Surface, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				// Live search box.
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					searchW := gtx.Dp(unit.Dp(300))
					if gtx.Constraints.Max.X < gtx.Dp(unit.Dp(900)) {
						searchW = gtx.Dp(unit.Dp(210))
					}
					gtx.Constraints.Min.X = searchW
					gtx.Constraints.Max.X = searchW
					return a.layoutSearchInput(gtx)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(14)}.Layout),
				// Segmented status filter chips.
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if a.ds == nil || len(a.statusBtns) == 0 {
						return layout.Dimensions{}
					}
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							lbl := material.Label(a.th, unit.Sp(12), a.ds.FilterColName+":")
							lbl.Font.Weight = font.SemiBold
							lbl.Color = a.scheme.TextMuted
							return lbl.Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.statusList.Layout(gtx, len(a.statusBtns), func(gtx layout.Context, idx int) layout.Dimensions {
								label := "All"
								if idx > 0 {
									label = a.ds.FilterValues[idx-1]
								}
								active := a.statusFilter == label
								return layout.Inset{Right: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return a.layoutFilterChip(gtx, &a.statusBtns[idx], label, active)
								})
							})
						}),
					)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
				// Live row count readout.
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					total := 0
					if a.ds != nil {
						total = len(a.ds.Rows)
					}
					txt := fmt.Sprintf("Showing %s of %s rows", FormatInt(len(a.filtered)), FormatInt(total))
					lbl := material.Label(a.th, unit.Sp(12.5), txt)
					lbl.Font.Weight = font.SemiBold
					lbl.Color = a.scheme.TextSecondary
					return lbl.Layout(gtx)
				}),
			)
		})
	})
}

func (a *AppState) layoutSearchInput(gtx layout.Context) layout.Dimensions {
	borderColor := a.scheme.InputBorder
	if gtx.Focused(&a.searchEditor) {
		borderColor = a.scheme.InputFocusBorder
	}
	return widget.Border{
		Color:        borderColor,
		CornerRadius: unit.Dp(6),
		Width:        unit.Dp(1),
	}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return a.fillRoundedBackground(gtx, a.scheme.InputBg, unit.Dp(6), func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						ed := material.Editor(a.th, &a.searchEditor, "Search all columns...")
						ed.TextSize = unit.Sp(13)
						ed.Color = a.scheme.TextPrimary
						ed.HintColor = a.scheme.TextMuted
						ed.SelectionColor = a.scheme.RowSelectedBg
						return ed.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if a.lastQuery == "" {
							return layout.Dimensions{}
						}
						return a.clearSearchBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							pointer.CursorPointer.Add(gtx.Ops)
							return layout.Inset{Left: unit.Dp(6), Right: unit.Dp(2)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Label(a.th, unit.Sp(13), "×")
								lbl.Font.Weight = font.Bold
								lbl.Color = a.scheme.TextMuted
								return lbl.Layout(gtx)
							})
						})
					}),
				)
			})
		})
	})
}

func (a *AppState) layoutMainSplit(gtx layout.Context) layout.Dimensions {
	if a.ds == nil || len(a.ds.Headers) == 0 {
		return a.layoutEmptyState(gtx, "No CSV file loaded", "Click 'Open CSV...' to inspect a local CSV file.")
	}

	// Use side inspector on desktop widths, bottom inspector on narrow windows.
	narrow := gtx.Constraints.Max.X < gtx.Dp(unit.Dp(820))
	if narrow {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Flexed(0.65, func(gtx layout.Context) layout.Dimensions {
				return a.layoutTablePane(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.drawHLine(gtx, a.scheme.Border)
			}),
			layout.Flexed(0.35, func(gtx layout.Context) layout.Dimensions {
				return a.layoutInspectorPane(gtx)
			}),
		)
	}

	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return a.layoutTablePane(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.drawVLine(gtx, a.scheme.Border)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			w := gtx.Dp(unit.Dp(inspectorWidthDp))
			gtx.Constraints.Min.X = w
			gtx.Constraints.Max.X = w
			return a.layoutInspectorPane(gtx)
		}),
	)
}

func (a *AppState) layoutTablePane(gtx layout.Context) layout.Dimensions {
	// Calculate total column width in pixels.
	colPx := make([]int, len(a.colWidths))
	totalColsPx := 0
	for i, wDp := range a.colWidths {
		px := gtx.Dp(unit.Dp(wDp))
		if px < gtx.Dp(unit.Dp(minColWidthDp)) {
			px = gtx.Dp(unit.Dp(minColWidthDp))
		}
		colPx[i] = px
		totalColsPx += px
	}

	sbStyle := a.scrollbarStyle(&a.hScroll)
	vSbWidthPx := gtx.Dp(sbStyle.Width())
	viewportW := gtx.Constraints.Max.X - vSbWidthPx
	if viewportW < 100 {
		viewportW = gtx.Constraints.Max.X
	}

	maxHoriz := totalColsPx - viewportW
	if maxHoriz < 0 {
		maxHoriz = 0
	}

	// Handle horizontal scrollbar drag/click.
	if maxHoriz > 0 {
		if dist := a.hScroll.ScrollDistance(); dist != 0 {
			a.horizOffset += int(math.Round(float64(dist) * float64(totalColsPx)))
		}
	}

	// Handle horizontal trackpad/wheel scroll over the table area.
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  &a.tableScrollTag,
			Kinds:   pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -10000, Max: 10000},
		})
		if !ok {
			break
		}
		if pe, ok := ev.(pointer.Event); ok && pe.Scroll.X != 0 {
			a.horizOffset += int(math.Round(float64(pe.Scroll.X)))
		}
	}

	if a.horizOffset < 0 {
		a.horizOffset = 0
	}
	if a.horizOffset > maxHoriz {
		a.horizOffset = maxHoriz
	}

	// Register pass-through pointer area for horizontal scroll.
	area := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &a.tableScrollTag)
	pass.Pop()
	area.Pop()

	return a.fillBackground(gtx, a.scheme.Surface, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			// Sticky column header bar.
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.layoutTableHeader(gtx, colPx, viewportW)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.drawHLine(gtx, a.scheme.Border)
			}),
			// Virtualized rows list.
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if len(a.filtered) == 0 {
					return a.layoutEmptyState(gtx, "No matching rows", "Try adjusting your search query or status filter.")
				}
				return a.layoutTableRows(gtx, colPx)
			}),
			// Horizontal scrollbar when columns overflow viewport.
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if maxHoriz <= 0 {
					return layout.Dimensions{}
				}
				return a.fillBackground(gtx, a.scheme.HeaderBg, func(gtx layout.Context) layout.Dimensions {
					start := float32(a.horizOffset) / float32(totalColsPx)
					end := float32(a.horizOffset+viewportW) / float32(totalColsPx)
					if end > 1 {
						end = 1
					}
					sb := a.scrollbarStyle(&a.hScroll)
					return layout.Inset{Top: unit.Dp(1), Bottom: unit.Dp(1), Right: sb.Width()}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return sb.Layout(gtx, layout.Horizontal, start, end)
					})
				})
			}),
		)
	})
}

func (a *AppState) layoutTableHeader(gtx layout.Context, colPx []int, viewportW int) layout.Dimensions {
	hPx := gtx.Dp(unit.Dp(headerHeightDp))
	headerSize := image.Pt(gtx.Constraints.Max.X, hPx)

	// Header background across full pane width.
	paint.FillShape(gtx.Ops, a.scheme.HeaderBg, clip.Rect{Max: headerSize}.Op())

	// Clip header columns to viewportW (leave space above vertical scrollbar).
	clipArea := clip.Rect{Max: image.Pt(viewportW, hPx)}.Push(gtx.Ops)
	defer clipArea.Pop()

	x := -a.horizOffset
	handleW := gtx.Dp(unit.Dp(resizeHandleHitDp))

	for c, header := range a.ds.Headers {
		w := colPx[c]
		// Handle sort click.
		if a.colHeaderClicks[c].Clicked(gtx) {
			a.ToggleSort(c)
		}

		// Handle column resize drag.
		for {
			ev, ok := a.colResizeDrags[c].Update(gtx.Metric, gtx.Source, gesture.Horizontal)
			if !ok {
				break
			}
			switch ev.Kind {
			case pointer.Press:
				a.colResizeStartX[c] = ev.Position.X
			case pointer.Drag:
				deltaDp := (ev.Position.X - a.colResizeStartX[c]) / gtx.Metric.PxPerDp
				newW := a.colWidths[c] + deltaDp
				if newW < minColWidthDp {
					newW = minColWidthDp
				}
				if newW > maxColWidthDp {
					newW = maxColWidthDp
				}
				a.colWidths[c] = newW
			}
		}

		// Skip painting offscreen columns (keep event polling above).
		if x+w >= 0 && x <= viewportW {
			cellOff := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)

			// Clickable header cell (excluding right resize handle).
			clickW := w - handleW/2
			if clickW < 10 {
				clickW = w
			}
			cellClip := clip.Rect{Max: image.Pt(w, hPx)}.Push(gtx.Ops)

			if a.colHeaderClicks[c].Hovered() {
				paint.FillShape(gtx.Ops, a.scheme.HeaderHoverBg, clip.Rect{Max: image.Pt(w, hPx)}.Op())
			}

			// Sort click target.
			clickGtx := gtx
			clickGtx.Constraints = layout.Exact(image.Pt(clickW, hPx))
			a.colHeaderClicks[c].Layout(clickGtx, func(gtx layout.Context) layout.Dimensions {
				pointer.CursorPointer.Add(gtx.Ops)
				return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						title := header
						if a.sortCol == c {
							if a.sortAsc {
								title += " ▲"
							} else {
								title += " ▼"
							}
						}
						lbl := material.Label(a.th, unit.Sp(12), title)
						lbl.Font.Weight = font.Bold
						lbl.MaxLines = 1
						if a.sortCol == c {
							lbl.Color = a.scheme.Accent
						} else {
							lbl.Color = a.scheme.TextSecondary
						}
						if a.ds.IsNumeric[c] {
							lbl.Alignment = text.End
						}
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return lbl.Layout(gtx)
					})
				})
			})

			// Column vertical separator on the right edge.
			sepColor := a.scheme.Divider
			if a.colResizeDrags[c].Dragging() {
				sepColor = a.scheme.Accent
			}
			paint.FillShape(gtx.Ops, sepColor, clip.Rect{
				Min: image.Pt(w-1, gtx.Dp(unit.Dp(6))),
				Max: image.Pt(w, hPx-gtx.Dp(unit.Dp(6))),
			}.Op())

			cellClip.Pop()

			// Drag handle straddling the right edge of column c.
			hOff := op.Offset(image.Pt(w-handleW/2, 0)).Push(gtx.Ops)
			hRect := clip.Rect{Max: image.Pt(handleW, hPx)}.Push(gtx.Ops)
			pointer.CursorColResize.Add(gtx.Ops)
			a.colResizeDrags[c].Add(gtx.Ops)
			hRect.Pop()
			hOff.Pop()

			cellOff.Pop()
		}

		x += w
	}

	return layout.Dimensions{Size: headerSize}
}

func (a *AppState) layoutTableRows(gtx layout.Context, colPx []int) layout.Dimensions {
	listStyle := material.List(a.th, &a.tableList)
	listStyle.AnchorStrategy = material.Occupy
	listStyle.ScrollbarStyle = a.scrollbarStyle(&a.tableList.Scrollbar)

	dims := listStyle.Layout(gtx, len(a.filtered), func(gtx layout.Context, pos int) layout.Dimensions {
		return a.layoutTableRow(gtx, pos, colPx)
	})

	// Prune row Clickable cache to keep memory tiny for 50k+ rows.
	if len(a.rowClicks) > 120 {
		first := a.tableList.Position.First - 15
		last := a.tableList.Position.First + a.tableList.Position.Count + 15
		for k := range a.rowClicks {
			if k < first || k > last {
				delete(a.rowClicks, k)
			}
		}
	}

	return dims
}

func (a *AppState) layoutTableRow(gtx layout.Context, pos int, colPx []int) layout.Dimensions {
	rowIdx := a.filtered[pos]
	row := a.ds.Rows[rowIdx]

	click, ok := a.rowClicks[pos]
	if !ok {
		click = new(widget.Clickable)
		a.rowClicks[pos] = click
	}
	if click.Clicked(gtx) {
		a.selectedPos = pos
	}

	hPx := gtx.Dp(unit.Dp(rowHeightDp))
	rowW := gtx.Constraints.Max.X
	rowSize := image.Pt(rowW, hPx)

	selected := pos == a.selectedPos
	bg := a.scheme.Surface
	if pos%2 == 1 {
		bg = a.scheme.SurfaceAlt
	}
	if click.Hovered() && !selected {
		bg = a.scheme.RowHoverBg
	}
	if selected {
		bg = a.scheme.RowSelectedBg
	}

	gtx.Constraints = layout.Exact(rowSize)
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		rowClip := clip.Rect{Max: rowSize}.Push(gtx.Ops)
		defer rowClip.Pop()

		// Row background.
		paint.FillShape(gtx.Ops, bg, clip.Rect{Max: rowSize}.Op())

		// Left accent bar for selected row.
		if selected {
			paint.FillShape(gtx.Ops, a.scheme.RowSelectedAccent, clip.Rect{
				Max: image.Pt(gtx.Dp(unit.Dp(3)), hPx),
			}.Op())
		}

		// Subtle bottom divider.
		paint.FillShape(gtx.Ops, a.scheme.Divider, clip.Rect{
			Min: image.Pt(0, hPx-1),
			Max: rowSize,
		}.Op())

		x := -a.horizOffset
		for c, val := range row {
			w := colPx[c]
			if x+w >= 0 && x <= rowW {
				cOff := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)
				cClip := clip.Rect{Max: image.Pt(w, hPx)}.Push(gtx.Ops)

				cellGtx := gtx
				cellGtx.Constraints = layout.Exact(image.Pt(w, hPx))

				if c == a.ds.FilterCol && strings.TrimSpace(val) != "" {
					// Render status column as clean semantic badge pill.
					layout.Inset{Left: unit.Dp(10), Right: unit.Dp(8)}.Layout(cellGtx, func(gtx layout.Context) layout.Dimensions {
						return layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							pbg, pfg := a.scheme.StatusBadge(val)
							return a.layoutBadge(gtx, val, pbg, pfg, font.SemiBold, unit.Sp(11.5))
						})
					})
				} else {
					layout.Inset{Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(cellGtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							lbl := material.Label(a.th, unit.Sp(12.5), val)
							lbl.MaxLines = 1
							lbl.Color = a.scheme.TextPrimary
							if c == 0 {
								lbl.Font.Weight = font.Medium
							}
							if a.ds.IsNumeric[c] {
								lbl.Alignment = text.End
								lbl.Font.Weight = font.Medium
							}
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return lbl.Layout(gtx)
						})
					})
				}

				cClip.Pop()
				cOff.Pop()
			}
			x += w
		}

		return layout.Dimensions{Size: rowSize}
	})
}

func (a *AppState) layoutInspectorPane(gtx layout.Context) layout.Dimensions {
	return a.fillBackground(gtx, a.scheme.InspectorBg, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			// Inspector header.
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.fillBackground(gtx, a.scheme.HeaderBg, func(gtx layout.Context) layout.Dimensions {
					hPx := gtx.Dp(unit.Dp(headerHeightDp))
					gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, hPx))
					return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							gtx.Constraints.Min.Y = 0
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									lbl := material.Label(a.th, unit.Sp(13), "Row Inspector")
									lbl.Font.Weight = font.Bold
									lbl.Color = a.scheme.TextPrimary
									return lbl.Layout(gtx)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if a.selectedPos < 0 || a.selectedPos >= len(a.filtered) {
										return layout.Dimensions{}
									}
									tag := fmt.Sprintf("Row #%s", FormatInt(a.filtered[a.selectedPos]+1))
									return a.layoutBadge(gtx, tag, a.scheme.AccentSoft, a.scheme.AccentSoftFg, font.SemiBold, unit.Sp(11))
								}),
							)
						})
					})
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.drawHLine(gtx, a.scheme.Border)
			}),
			// Field details list.
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if a.ds == nil || a.selectedPos < 0 || a.selectedPos >= len(a.filtered) {
					return a.layoutEmptyState(gtx, "No row selected", "Click a row or use ↑ / ↓ keys to inspect fields.")
				}
				row := a.ds.Rows[a.filtered[a.selectedPos]]
				listStyle := material.List(a.th, &a.inspectorList)
				listStyle.AnchorStrategy = material.Occupy
				listStyle.ScrollbarStyle = a.scrollbarStyle(&a.inspectorList.Scrollbar)

				return listStyle.Layout(gtx, len(a.ds.Headers), func(gtx layout.Context, col int) layout.Dimensions {
					header := a.ds.Headers[col]
					val := ""
					if col < len(row) {
						val = row[col]
					}
					return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(2), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return widget.Border{
							Color:        a.scheme.Divider,
							CornerRadius: unit.Dp(6),
							Width:        unit.Dp(1),
						}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return a.fillRoundedBackground(gtx, a.scheme.Surface, unit.Dp(6), func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											lbl := material.Label(a.th, unit.Sp(11), strings.ToUpper(header))
											lbl.Font.Weight = font.Bold
											lbl.Color = a.scheme.TextMuted
											return lbl.Layout(gtx)
										}),
										layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if col == a.ds.FilterCol && strings.TrimSpace(val) != "" {
												pbg, pfg := a.scheme.StatusBadge(val)
												return a.layoutBadge(gtx, val, pbg, pfg, font.SemiBold, unit.Sp(12))
											}
											displayVal := val
											if displayVal == "" {
												displayVal = "—"
											}
											lbl := material.Label(a.th, unit.Sp(13), displayVal)
											lbl.Color = a.scheme.TextPrimary
											if val == "" {
												lbl.Color = a.scheme.TextMuted
											}
											if col < len(a.inspectorSels) {
												lbl.State = &a.inspectorSels[col]
												lbl.SelectionColor = a.scheme.RowSelectedBg
											}
											return lbl.Layout(gtx)
										}),
									)
								})
							})
						})
					})
				})
			}),
		)
	})
}

func (a *AppState) layoutFooter(gtx layout.Context) layout.Dimensions {
	return a.fillBackground(gtx, a.scheme.ToolbarBg, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					msg := a.statusMsg
					col := a.scheme.TextMuted
					if a.errMsg != "" {
						msg = "Error: " + a.errMsg
						col = a.scheme.DangerFg
					}
					if msg == "" {
						msg = "Ready"
					}
					lbl := material.Label(a.th, unit.Sp(11.5), msg)
					lbl.Color = col
					lbl.MaxLines = 1
					return lbl.Layout(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					hint := "Click header to sort  •  Drag header edge to resize  •  ↑/↓ to navigate"
					if a.ds != nil && a.sortCol >= 0 && a.sortCol < len(a.ds.Headers) {
						dir := "ASC"
						if !a.sortAsc {
							dir = "DESC"
						}
						hint = fmt.Sprintf("Sorted by %s (%s)  •  ↑/↓ to navigate", a.ds.Headers[a.sortCol], dir)
					}
					lbl := material.Label(a.th, unit.Sp(11.5), hint)
					lbl.Color = a.scheme.TextMuted
					lbl.MaxLines = 1
					return lbl.Layout(gtx)
				}),
			)
		})
	})
}

func (a *AppState) layoutToolbarButton(gtx layout.Context, click *widget.Clickable, label string, primary bool) layout.Dimensions {
	bg := a.scheme.ButtonBg
	fg := a.scheme.ButtonFg
	border := a.scheme.ButtonBorder
	if primary {
		bg = a.scheme.Accent
		fg = a.scheme.AccentFg
		border = a.scheme.Accent
	} else if click.Hovered() {
		bg = a.scheme.ButtonHoverBg
	}

	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		pointer.CursorPointer.Add(gtx.Ops)
		return widget.Border{
			Color:        border,
			CornerRadius: unit.Dp(6),
			Width:        unit.Dp(1),
		}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return a.fillRoundedBackground(gtx, bg, unit.Dp(6), func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(a.th, unit.Sp(12.5), label)
					lbl.Font.Weight = font.SemiBold
					lbl.Color = fg
					return lbl.Layout(gtx)
				})
			})
		})
	})
}

func (a *AppState) layoutFilterChip(gtx layout.Context, click *widget.Clickable, label string, active bool) layout.Dimensions {
	bg := a.scheme.ChipBg
	fg := a.scheme.ChipFg
	if active {
		bg = a.scheme.ChipActiveBg
		fg = a.scheme.ChipActiveFg
	} else if click.Hovered() {
		bg = a.scheme.ChipHoverBg
	}

	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		pointer.CursorPointer.Add(gtx.Ops)
		return a.fillRoundedBackground(gtx, bg, unit.Dp(12), func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Label(a.th, unit.Sp(12), label)
				lbl.Font.Weight = font.Medium
				lbl.Color = fg
				return lbl.Layout(gtx)
			})
		})
	})
}

func (a *AppState) layoutBadge(gtx layout.Context, txt string, bg, fg color.NRGBA, weight font.Weight, size unit.Sp) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	return a.fillRoundedBackground(gtx, bg, unit.Dp(5), func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(2.5), Bottom: unit.Dp(2.5), Left: unit.Dp(7), Right: unit.Dp(7)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			lbl := material.Label(a.th, size, txt)
			lbl.Font.Weight = weight
			lbl.Color = fg
			lbl.MaxLines = 1
			return lbl.Layout(gtx)
		})
	})
}

func (a *AppState) layoutEmptyState(gtx layout.Context, title, subtitle string) layout.Dimensions {
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(24), Bottom: unit.Dp(24), Left: unit.Dp(24), Right: unit.Dp(24)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(a.th, unit.Sp(15), title)
					lbl.Font.Weight = font.SemiBold
					lbl.Color = a.scheme.TextSecondary
					return lbl.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Label(a.th, unit.Sp(12.5), subtitle)
					lbl.Color = a.scheme.TextMuted
					return lbl.Layout(gtx)
				}),
			)
		})
	})
}

func (a *AppState) scrollbarStyle(sb *widget.Scrollbar) material.ScrollbarStyle {
	s := material.Scrollbar(a.th, sb)
	s.Track.Color = a.scheme.ScrollTrack
	s.Indicator.Color = a.scheme.ScrollThumb
	s.Indicator.HoverColor = a.scheme.ScrollThumbHover
	s.Indicator.MinorWidth = unit.Dp(7)
	s.Indicator.CornerRadius = unit.Dp(3.5)
	s.Indicator.MajorMinLen = unit.Dp(28)
	return s
}

func (a *AppState) fillBackground(gtx layout.Context, bg color.NRGBA, w layout.Widget) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	call := macro.Stop()
	paint.FillShape(gtx.Ops, bg, clip.Rect{Max: dims.Size}.Op())
	call.Add(gtx.Ops)
	return dims
}

func (a *AppState) fillRoundedBackground(gtx layout.Context, bg color.NRGBA, radius unit.Dp, w layout.Widget) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	call := macro.Stop()
	r := gtx.Dp(radius)
	paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: dims.Size}, r).Op(gtx.Ops))
	call.Add(gtx.Ops)
	return dims
}

func (a *AppState) drawHLine(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	h := 1
	size := image.Pt(gtx.Constraints.Max.X, h)
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
	return layout.Dimensions{Size: size}
}

func (a *AppState) drawVLine(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	w := 1
	size := image.Pt(w, gtx.Constraints.Max.Y)
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
	return layout.Dimensions{Size: size}
}
