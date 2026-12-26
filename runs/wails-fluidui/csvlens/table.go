package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	tableHeaderHeight = 34.0
	tableRowHeight    = 30.0
	hScrollBarHeight  = 12.0
	minColWidth       = 64.0
	maxColWidth       = 560.0
	resizeHitRadius   = 5.0
)

// tableHeader is a custom FluidUI element rendering sortable, resizable column headers.
type tableHeader struct {
	app *csvLensApp

	size        fluidui.ElementSize
	hoverCol    int
	hoverResize int // column index whose right border is hovered (-1 if none)
	dragCol     int // active column being resized (-1 if none)
	dragStartX  float64
	dragStartW  float64
	pressCol    int // column pressed for click-to-sort (-1 if none)
}

func newTableHeader(app *csvLensApp) *tableHeader {
	return &tableHeader{
		app:         app,
		hoverCol:    -1,
		hoverResize: -1,
		dragCol:     -1,
		pressCol:    -1,
	}
}

func (h *tableHeader) Measure(c fluidui.ElementConstraints) fluidui.ElementSize {
	w := c.AvailableWidth
	if math.IsInf(w, 0) || math.IsNaN(w) || w <= 0 {
		w = 600
	}
	return fluidui.ElementSize{Width: w, Height: tableHeaderHeight}
}

func (h *tableHeader) Layout(size fluidui.ElementSize) {
	h.size = size
	h.app.setTableViewportWidth(size.Width)
}

func (h *tableHeader) hitTest(localX float64) (colIdx int, resizeIdx int) {
	ds := h.app.dataset
	if ds == nil {
		return -1, -1
	}
	x := -h.app.scrollX
	for i, w := range h.app.colWidths {
		right := x + w
		if math.Abs(localX-right) <= resizeHitRadius {
			return i, i
		}
		if localX >= x && localX < right {
			return i, -1
		}
		x = right
	}
	return -1, -1
}

func (h *tableHeader) HandleEvent(ctx fluidui.CustomElementContext, ev fluidui.CustomElementEvent) bool {
	switch ev.Kind {
	case fluidui.CustomPointerLeave:
		if h.dragCol < 0 && (h.hoverCol != -1 || h.hoverResize != -1) {
			h.hoverCol = -1
			h.hoverResize = -1
			ctx.Invalidate()
		}
		return false

	case fluidui.CustomWheel:
		dx := ev.DeltaX
		if dx == 0 && ev.Modifiers.Shift {
			dx = ev.DeltaY
		}
		if dx != 0 && h.app.scrollHorizBy(dx) {
			ctx.Invalidate()
			return true
		}
		return false

	case fluidui.CustomPointer:
		switch ev.Pointer.Phase {
		case fluidui.PointerMove:
			if h.dragCol >= 0 {
				delta := ev.Pointer.X - h.dragStartX
				newW := clampFloat(math.Round(h.dragStartW+delta), minColWidth, maxColWidth)
				if h.app.setColumnWidth(h.dragCol, newW) {
					ctx.Invalidate()
				}
				return true
			}
			col, rsz := h.hitTest(ev.Pointer.X)
			if col != h.hoverCol || rsz != h.hoverResize {
				h.hoverCol = col
				h.hoverResize = rsz
				ctx.Invalidate()
			}
			return false

		case fluidui.PointerPress:
			col, rsz := h.hitTest(ev.Pointer.X)
			if rsz >= 0 && rsz < len(h.app.colWidths) {
				h.dragCol = rsz
				h.dragStartX = ev.Pointer.X
				h.dragStartW = h.app.colWidths[rsz]
				h.pressCol = -1
				ctx.Invalidate()
				return true
			}
			if col >= 0 {
				h.pressCol = col
				ctx.Invalidate()
				return true
			}
			return false

		case fluidui.PointerRelease:
			if h.dragCol >= 0 {
				h.dragCol = -1
				ctx.Invalidate()
				return true
			}
			if h.pressCol >= 0 {
				col, rsz := h.hitTest(ev.Pointer.X)
				pressed := h.pressCol
				h.pressCol = -1
				if rsz < 0 && col == pressed {
					h.app.toggleSort(col)
				}
				ctx.Invalidate()
				return true
			}
			return false

		case fluidui.PointerCancel:
			h.dragCol = -1
			h.pressCol = -1
			ctx.Invalidate()
			return false
		}
	}
	return false
}

func (h *tableHeader) Paint(r *fluidui.Renderer, ctx fluidui.CustomPaintContext) {
	b := ctx.Bounds
	th := r.Theme

	headerBg := mixColor(th.Background, th.Muted, 0.72)
	r.Fill(b, 0, headerBg)

	ds := h.app.dataset
	if ds == nil {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, th.Border)
		return
	}

	x := b.X - h.app.scrollX
	for c, title := range ds.Headers {
		if c >= len(h.app.colWidths) {
			break
		}
		w := h.app.colWidths[c]
		cell := fluidui.Rect{X: x, Y: b.Y, W: w, H: b.H}
		x += w

		if cell.X+cell.W < b.X || cell.X > b.X+b.W {
			continue
		}

		isSorted := h.app.sortState.Column == c
		if c == h.pressCol {
			r.Fill(cell, 0, mixColor(headerBg, th.Accent, 0.8))
		} else if c == h.hoverCol && h.hoverResize < 0 {
			r.Fill(cell, 0, mixColor(headerBg, th.Accent, 0.45))
		} else if isSorted {
			r.Fill(cell, 0, mixColor(headerBg, th.Primary, 0.08))
		}

		label := title
		indicator := ""
		if isSorted {
			if h.app.sortState.Descending {
				indicator = "▼"
			} else {
				indicator = "▲"
			}
		}

		ink := th.MutedForeground
		weight := 600
		if isSorted {
			ink = th.Foreground
		}

		r.Clip(cell, 0, func() {
			padX := 10.0
			avail := w - padX*2
			if indicator != "" {
				avail -= 14
			}
			shown := ellipsize(r, label, avail, 12, weight)
			textRect := fluidui.Rect{X: cell.X + padX, Y: cell.Y, W: math.Max(0, avail), H: cell.H}
			if c < len(ds.NumericCols) && ds.NumericCols[c] {
				tw, _ := r.Measure(shown, 12, weight)
				rx := cell.X + w - padX - tw
				if indicator != "" {
					rx -= 14
				}
				if rx < cell.X+padX {
					rx = cell.X + padX
				}
				r.Text(fluidui.Rect{X: rx, Y: cell.Y, W: tw + 2, H: cell.H}, shown, 12, weight, ink, false)
			} else {
				r.Text(textRect, shown, 12, weight, ink, false)
			}

			if indicator != "" {
				indRect := fluidui.Rect{X: cell.X + w - padX - 10, Y: cell.Y, W: 12, H: cell.H}
				r.Text(indRect, indicator, 10, 700, th.Primary, false)
			}
		})

		// Vertical column divider / resize grip indicator.
		divColor := withAlpha(th.Border, 0.85)
		divW := 1.0
		if c == h.dragCol || c == h.hoverResize {
			divColor = th.Primary
			divW = 2.0
		}
		r.Fill(fluidui.Rect{X: cell.X + cell.W - divW, Y: cell.Y + 6, W: divW, H: cell.H - 12}, 0, divColor)
	}

	// Bottom border line.
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, th.Border)
}

// paintTableRow draws one virtualized row inside fluidui.VirtualList.
func (app *csvLensApp) paintTableRow(r *fluidui.Renderer, index int, b fluidui.Rect, s fluidui.VirtualRowState) {
	ds := app.dataset
	if ds == nil || index < 0 || index >= len(app.filtered) {
		return
	}
	rowIdx := app.filtered[index]
	row := ds.Rows[rowIdx]
	th := r.Theme

	// Row background: selected > hovered > zebra stripe > default.
	var bg color.NRGBA
	switch {
	case s.Selected:
		bg = mixColor(th.Background, th.Primary, 0.16)
	case s.Hovered:
		bg = mixColor(th.Background, th.Accent, 0.55)
	case index%2 == 1:
		bg = mixColor(th.Background, th.Muted, 0.34)
	default:
		bg = th.Background
	}
	r.Fill(b, 0, bg)

	// Left selection accent bar.
	if s.Selected {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: 3, H: b.H}, 0, th.Primary)
	}

	// Row cells clipped to each column width with horizontal scroll offset.
	x := b.X - app.scrollX
	for c, val := range row {
		if c >= len(app.colWidths) {
			break
		}
		w := app.colWidths[c]
		cell := fluidui.Rect{X: x, Y: b.Y, W: w, H: b.H}
		x += w

		if cell.X+cell.W < b.X || cell.X > b.X+b.W {
			continue
		}

		isNum := c < len(ds.NumericCols) && ds.NumericCols[c]
		isStatus := c == ds.FilterCol && strings.EqualFold(ds.FilterColName, "status")

		r.Clip(cell, 0, func() {
			padX := 10.0
			avail := w - padX*2
			if avail <= 4 {
				return
			}

			if isStatus && val != "" {
				paintStatusPill(r, cell, val, th.Dark)
				return
			}

			ink := th.Foreground
			weight := 400
			if c == 0 {
				ink = th.MutedForeground
				if s.Selected {
					ink = th.Foreground
				}
				weight = 500
			}

			if isNum {
				r.WithFontFamily(fluidui.MonospaceFont, func() {
					shown := ellipsize(r, val, avail, 12.5, 500)
					tw, _ := r.Measure(shown, 12.5, 500)
					rx := cell.X + w - padX - tw
					if rx < cell.X+padX {
						rx = cell.X + padX
					}
					r.Text(fluidui.Rect{X: rx, Y: cell.Y, W: tw + 2, H: cell.H}, shown, 12.5, 500, ink, false)
				})
			} else if c == 0 {
				r.WithFontFamily(fluidui.MonospaceFont, func() {
					shown := ellipsize(r, val, avail, 12, weight)
					r.Text(fluidui.Rect{X: cell.X + padX, Y: cell.Y, W: avail, H: cell.H}, shown, 12, weight, ink, false)
				})
			} else {
				shown := ellipsize(r, val, avail, 12.5, weight)
				r.Text(fluidui.Rect{X: cell.X + padX, Y: cell.Y, W: avail, H: cell.H}, shown, 12.5, weight, ink, false)
			}
		})

		// Subtle column separator.
		r.Fill(fluidui.Rect{X: cell.X + cell.W - 1, Y: cell.Y, W: 1, H: cell.H}, 0, withAlpha(th.Border, 0.32))
	}

	// Bottom row hairline.
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, withAlpha(th.Border, 0.55))
}

// hScrollBar provides smooth horizontal scrolling when columns exceed the table viewport width.
type hScrollBar struct {
	app        *csvLensApp
	size       fluidui.ElementSize
	dragging   bool
	dragStartX float64
	dragStartS float64
	hovered    bool
}

func newHScrollBar(app *csvLensApp) *hScrollBar {
	return &hScrollBar{app: app}
}

func (s *hScrollBar) Measure(c fluidui.ElementConstraints) fluidui.ElementSize {
	w := c.AvailableWidth
	if math.IsInf(w, 0) || math.IsNaN(w) || w <= 0 {
		w = 400
	}
	return fluidui.ElementSize{Width: w, Height: hScrollBarHeight}
}

func (s *hScrollBar) Layout(size fluidui.ElementSize) {
	s.size = size
}

func (s *hScrollBar) thumbGeometry(trackW float64) (thumbX, thumbW, maxScroll float64) {
	total := s.app.totalColumnsWidth()
	vp := s.app.tableViewportW
	if vp <= 0 {
		vp = trackW
	}
	maxScroll = total - vp
	if maxScroll <= 1 || total <= 0 {
		return 0, trackW, 0
	}
	thumbW = math.Max(36, trackW*(vp/total))
	if thumbW > trackW {
		thumbW = trackW
	}
	avail := trackW - thumbW
	if avail <= 0 {
		return 0, trackW, maxScroll
	}
	thumbX = (s.app.scrollX / maxScroll) * avail
	return thumbX, thumbW, maxScroll
}

func (s *hScrollBar) HandleEvent(ctx fluidui.CustomElementContext, ev fluidui.CustomElementEvent) bool {
	switch ev.Kind {
	case fluidui.CustomPointerEnter:
		s.hovered = true
		ctx.Invalidate()
	case fluidui.CustomPointerLeave:
		s.hovered = false
		ctx.Invalidate()
	case fluidui.CustomWheel:
		dx := ev.DeltaX
		if dx == 0 {
			dx = ev.DeltaY
		}
		if dx != 0 && s.app.scrollHorizBy(dx) {
			ctx.Invalidate()
			return true
		}
	case fluidui.CustomPointer:
		trackW := s.size.Width
		tx, tw, maxScroll := s.thumbGeometry(trackW)
		if maxScroll <= 0 {
			return false
		}
		switch ev.Pointer.Phase {
		case fluidui.PointerPress:
			if ev.Pointer.X >= tx && ev.Pointer.X <= tx+tw {
				s.dragging = true
				s.dragStartX = ev.Pointer.X
				s.dragStartS = s.app.scrollX
			} else {
				avail := trackW - tw
				if avail > 0 {
					ratio := clampFloat((ev.Pointer.X-tw/2)/avail, 0, 1)
					s.app.setScrollX(ratio * maxScroll)
				}
			}
			ctx.Invalidate()
			return true
		case fluidui.PointerMove:
			if s.dragging {
				avail := trackW - tw
				if avail > 0 {
					delta := ev.Pointer.X - s.dragStartX
					s.app.setScrollX(s.dragStartS + (delta/avail)*maxScroll)
					ctx.Invalidate()
				}
				return true
			}
		case fluidui.PointerRelease, fluidui.PointerCancel:
			if s.dragging {
				s.dragging = false
				ctx.Invalidate()
				return true
			}
		}
	}
	return false
}

func (s *hScrollBar) Paint(r *fluidui.Renderer, ctx fluidui.CustomPaintContext) {
	b := ctx.Bounds
	th := r.Theme

	trackBg := mixColor(th.Background, th.Muted, 0.5)
	r.Fill(b, 0, trackBg)
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, withAlpha(th.Border, 0.6))

	tx, tw, maxScroll := s.thumbGeometry(b.W)
	if maxScroll <= 0 {
		return
	}
	thumbColor := withAlpha(th.MutedForeground, 0.42)
	if s.dragging {
		thumbColor = withAlpha(th.Primary, 0.85)
	} else if s.hovered {
		thumbColor = withAlpha(th.MutedForeground, 0.68)
	}
	thumbRect := fluidui.Rect{
		X: b.X + tx + 2,
		Y: b.Y + 3,
		W: math.Max(20, tw-4),
		H: math.Max(4, b.H-5),
	}
	r.Fill(thumbRect, 3, thumbColor)
}

// rowInspector paints a scrollable, word-wrapped detail pane for the selected row.
type rowInspector struct {
	app      *csvLensApp
	size     fluidui.ElementSize
	scrollY  float64
	contentH float64
}

func newRowInspector(app *csvLensApp) *rowInspector {
	return &rowInspector{app: app}
}

func (p *rowInspector) Measure(c fluidui.ElementConstraints) fluidui.ElementSize {
	w := c.AvailableWidth
	if math.IsInf(w, 0) || math.IsNaN(w) || w <= 0 {
		w = 300
	}
	h := c.AvailableHeight
	if math.IsInf(h, 0) || math.IsNaN(h) || h <= 0 {
		h = 400
	}
	return fluidui.ElementSize{Width: w, Height: h}
}

func (p *rowInspector) Layout(size fluidui.ElementSize) {
	p.size = size
	p.clampScroll()
}

func (p *rowInspector) clampScroll() {
	maxY := p.contentH - p.size.Height
	if maxY < 0 {
		maxY = 0
	}
	p.scrollY = clampFloat(p.scrollY, 0, maxY)
}

func (p *rowInspector) resetScroll() {
	p.scrollY = 0
}

func (p *rowInspector) HandleEvent(ctx fluidui.CustomElementContext, ev fluidui.CustomElementEvent) bool {
	if ev.Kind == fluidui.CustomWheel && ev.DeltaY != 0 {
		old := p.scrollY
		p.scrollY += ev.DeltaY
		p.clampScroll()
		if p.scrollY != old {
			ctx.Invalidate()
			return true
		}
	}
	return false
}

func (p *rowInspector) Paint(r *fluidui.Renderer, ctx fluidui.CustomPaintContext) {
	b := ctx.Bounds
	th := r.Theme

	panelBg := mixColor(th.Background, th.Card, 0.65)
	r.Fill(b, 0, panelBg)

	// Header section of inspector pane.
	headerH := 52.0
	headerRect := fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: headerH}
	r.Fill(headerRect, 0, mixColor(th.Background, th.Muted, 0.5))
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y + headerH - 1, W: b.W, H: 1}, 0, th.Border)

	r.Text(fluidui.Rect{X: b.X + 14, Y: b.Y + 8, W: b.W - 28, H: 18}, "Row Inspector", 13.5, 600, th.Foreground, false)

	ds := p.app.dataset
	sel := p.app.selectedFiltered
	if ds == nil || sel < 0 || sel >= len(p.app.filtered) {
		r.Text(fluidui.Rect{X: b.X + 14, Y: b.Y + 27, W: b.W - 28, H: 16}, "No row selected", 11.5, 400, th.MutedForeground, false)
		r.Text(fluidui.Rect{X: b.X + 14, Y: b.Y + headerH + 20, W: b.W - 28, H: 20}, "Select any row to inspect all fields.", 12.5, 400, th.MutedForeground, false)
		return
	}

	origIdx := p.app.filtered[sel]
	row := ds.Rows[origIdx]
	sub := fmt.Sprintf("Row #%s (CSV line %s)", FormatIntWithCommas(sel+1), FormatIntWithCommas(origIdx+2))
	r.Text(fluidui.Rect{X: b.X + 14, Y: b.Y + 27, W: b.W - 28, H: 16}, sub, 11.5, 400, th.MutedForeground, false)

	// Scrollable field cards area.
	bodyRect := fluidui.Rect{X: b.X, Y: b.Y + headerH, W: b.W, H: math.Max(0, b.H-headerH)}
	cardW := math.Max(80, bodyRect.W-24)
	innerTextW := math.Max(60, cardW-20)

	// Draw clipped cards.
	totalH := 12.0
	r.Clip(bodyRect, 0, func() {
		y := bodyRect.Y + 12 - p.scrollY
		for c, colName := range ds.Headers {
			val := ""
			if c < len(row) {
				val = row[c]
			}
			displayVal := val
			emptyVal := strings.TrimSpace(val) == ""
			if emptyVal {
				displayVal = "(empty)"
			}

			isNum := c < len(ds.NumericCols) && ds.NumericCols[c]
			isStatus := c == ds.FilterCol && strings.EqualFold(ds.FilterColName, "status") && !emptyVal

			var lines []string
			if isStatus {
				lines = []string{displayVal}
			} else if isNum || c == 0 {
				r.WithFontFamily(fluidui.MonospaceFont, func() {
					lines = r.WrapText(displayVal, innerTextW, 12.5, 500)
				})
			} else {
				lines = r.WrapText(displayVal, innerTextW, 12.5, 400)
			}
			if len(lines) == 0 {
				lines = []string{displayVal}
			}

			lineH := 17.0
			valBlockH := float64(len(lines)) * lineH
			if isStatus {
				valBlockH = 22
			}
			cardH := 24 + valBlockH + 8
			cardRect := fluidui.Rect{X: bodyRect.X + 12, Y: y, W: cardW, H: cardH}

			if cardRect.Y+cardRect.H >= bodyRect.Y && cardRect.Y <= bodyRect.Y+bodyRect.H {
				cardBg := mixColor(th.Card, th.Background, 0.25)
				r.Fill(cardRect, 6, cardBg)
				r.Border(cardRect, 6, 1, withAlpha(th.Border, 0.75))

				// Column label + type hint.
				r.Text(fluidui.Rect{X: cardRect.X + 10, Y: cardRect.Y + 5, W: innerTextW - 44, H: 15}, colName, 11, 600, th.MutedForeground, false)
				if isNum {
					r.Text(fluidui.Rect{X: cardRect.X + cardRect.W - 44, Y: cardRect.Y + 5, W: 34, H: 15}, "NUM", 9.5, 600, withAlpha(th.MutedForeground, 0.75), true)
				}

				if isStatus {
					pillArea := fluidui.Rect{X: cardRect.X + 2, Y: cardRect.Y + 22, W: cardRect.W - 4, H: 24}
					paintStatusPill(r, pillArea, val, th.Dark)
				} else {
					valColor := th.Foreground
					if emptyVal {
						valColor = th.MutedForeground
					}
					drawLines := func(weight int) {
						ly := cardRect.Y + 23
						for _, line := range lines {
							r.Text(fluidui.Rect{X: cardRect.X + 10, Y: ly, W: innerTextW, H: lineH}, line, 12.5, weight, valColor, false)
							ly += lineH
						}
					}
					if isNum || c == 0 {
						r.WithFontFamily(fluidui.MonospaceFont, func() {
							drawLines(500)
						})
					} else {
						drawLines(400)
					}
				}
			}

			y += cardH + 6
			totalH += cardH + 6
		}
	})

	p.contentH = totalH + 12

	// Slim vertical scrollbar indicator if inspector content overflows.
	if p.contentH > bodyRect.H && bodyRect.H > 20 {
		maxScroll := p.contentH - bodyRect.H
		thumbH := math.Max(28, bodyRect.H*(bodyRect.H/p.contentH))
		thumbY := bodyRect.Y + (p.scrollY/maxScroll)*(bodyRect.H-thumbH)
		r.Fill(fluidui.Rect{X: bodyRect.X + bodyRect.W - 6, Y: thumbY, W: 4, H: thumbH}, 2, withAlpha(th.MutedForeground, 0.35))
	}
}

// paintStatusPill draws a semantic rounded badge for common status labels.
func paintStatusPill(r *fluidui.Renderer, cell fluidui.Rect, status string, dark bool) {
	bg, fg := statusPillColors(status, dark)
	tw, _ := r.Measure(status, 11.5, 600)
	pillW := math.Min(cell.W-16, tw+16)
	if pillW < 24 {
		pillW = math.Max(16, cell.W-8)
	}
	pillH := 20.0
	pillRect := fluidui.Rect{
		X: cell.X + 10,
		Y: cell.Y + (cell.H-pillH)/2,
		W: pillW,
		H: pillH,
	}
	r.Fill(pillRect, 10, bg)
	r.Text(pillRect, status, 11.5, 600, fg, true)
}

func statusPillColors(status string, dark bool) (bg, fg color.NRGBA) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "paid", "active", "completed", "success", "approved":
		if dark {
			return color.NRGBA{R: 22, G: 78, B: 48, A: 255}, color.NRGBA{R: 134, G: 239, B: 172, A: 255}
		}
		return color.NRGBA{R: 220, G: 252, B: 231, A: 255}, color.NRGBA{R: 21, G: 128, B: 61, A: 255}
	case "pending", "processing", "open":
		if dark {
			return color.NRGBA{R: 92, G: 62, B: 16, A: 255}, color.NRGBA{R: 253, G: 224, B: 71, A: 255}
		}
		return color.NRGBA{R: 254, G: 243, B: 199, A: 255}, color.NRGBA{R: 161, G: 98, B: 7, A: 255}
	case "overdue", "failed", "error", "cancelled", "canceled":
		if dark {
			return color.NRGBA{R: 102, G: 26, B: 32, A: 255}, color.NRGBA{R: 252, G: 165, B: 165, A: 255}
		}
		return color.NRGBA{R: 254, G: 226, B: 226, A: 255}, color.NRGBA{R: 185, G: 28, B: 28, A: 255}
	case "refunded", "info":
		if dark {
			return color.NRGBA{R: 30, G: 58, B: 104, A: 255}, color.NRGBA{R: 147, G: 197, B: 253, A: 255}
		}
		return color.NRGBA{R: 219, G: 234, B: 254, A: 255}, color.NRGBA{R: 29, G: 78, B: 216, A: 255}
	default: // Draft or other values
		if dark {
			return color.NRGBA{R: 54, G: 58, B: 66, A: 255}, color.NRGBA{R: 212, G: 216, B: 224, A: 255}
		}
		return color.NRGBA{R: 241, G: 245, B: 249, A: 255}, color.NRGBA{R: 71, G: 85, B: 105, A: 255}
	}
}

func ellipsize(r *fluidui.Renderer, text string, maxW, size float64, weight int) string {
	if maxW <= 8 || text == "" {
		return ""
	}
	w, _ := r.Measure(text, size, weight)
	if w <= maxW {
		return text
	}
	const ellipsis = "…"
	ew, _ := r.Measure(ellipsis, size, weight)
	if ew >= maxW {
		return ""
	}
	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		cw, _ := r.Measure(string(runes[:mid]), size, weight)
		if cw+ew <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo <= 0 {
		return ellipsis
	}
	return string(runes[:lo]) + ellipsis
}

func mixColor(a, b color.NRGBA, t float64) color.NRGBA {
	t = clampFloat(t, 0, 1)
	lerp := func(x, y uint8) uint8 {
		return uint8(math.Round(float64(x)*(1-t) + float64(y)*t))
	}
	return color.NRGBA{
		R: lerp(a.R, b.R),
		G: lerp(a.G, b.G),
		B: lerp(a.B, b.B),
		A: lerp(a.A, b.A),
	}
}

func withAlpha(c color.NRGBA, scale float64) color.NRGBA {
	scale = clampFloat(scale, 0, 1)
	c.A = uint8(math.Round(float64(c.A) * scale))
	return c
}

func clampFloat(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}
