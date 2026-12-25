package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// csvTable embeds widget.Table to add direct keyboard row-selection
// (Up/Down/Home/End/PageUp/PageDown) while preserving Fyne's native
// virtualization, scrolling, and drag-to-resize column headers.
type csvTable struct {
	widget.Table
	onKeySelect func(row int)
	selectedRow func() int
}

func newCSVTable(
	length func() (int, int),
	createCell func() fyne.CanvasObject,
	updateCell func(widget.TableCellID, fyne.CanvasObject),
	selectedRow func() int,
	onKeySelect func(row int),
) *csvTable {
	t := &csvTable{
		onKeySelect: onKeySelect,
		selectedRow: selectedRow,
	}
	t.Length = length
	t.CreateCell = createCell
	t.UpdateCell = updateCell
	t.ShowHeaderRow = true
	t.ShowHeaderColumn = false
	t.ExtendBaseWidget(t)
	return t
}

func (t *csvTable) TypedKey(ev *fyne.KeyEvent) {
	if t.Length == nil || t.onKeySelect == nil {
		t.Table.TypedKey(ev)
		return
	}
	rows, _ := t.Length()
	if rows <= 0 {
		return
	}

	cur := 0
	if t.selectedRow != nil {
		cur = t.selectedRow()
	}
	if cur < 0 {
		cur = 0
	}

	next := cur
	switch ev.Name {
	case fyne.KeyDown:
		if cur < rows-1 {
			next = cur + 1
		}
	case fyne.KeyUp:
		if cur > 0 {
			next = cur - 1
		}
	case fyne.KeyHome:
		next = 0
	case fyne.KeyEnd:
		next = rows - 1
	case fyne.KeyPageDown:
		next = cur + 20
		if next >= rows {
			next = rows - 1
		}
	case fyne.KeyPageUp:
		next = cur - 20
		if next < 0 {
			next = 0
		}
	default:
		t.Table.TypedKey(ev)
		return
	}

	t.onKeySelect(next)
	t.ScrollTo(widget.TableCellID{Row: next, Col: 0})
}

// tableCell is a lightweight pooled cell widget rendered by csvTable.
// It supports full-row selection backgrounds, zebra striping, numeric right alignment,
// ellipsis truncation, and an optional semantic status indicator dot.
type tableCell struct {
	widget.BaseWidget
	bg    *canvas.Rectangle
	dot   *canvas.Circle
	label *widget.Label

	showDot bool
}

func newTableCell() *tableCell {
	lbl := widget.NewLabel("")
	lbl.Truncation = fyne.TextTruncateEllipsis

	c := &tableCell{
		bg:    canvas.NewRectangle(color.Transparent),
		dot:   canvas.NewCircle(color.Transparent),
		label: lbl,
	}
	c.dot.Hide()
	c.ExtendBaseWidget(c)
	return c
}

func (c *tableCell) Configure(text string, bgColor color.Color, align fyne.TextAlign, mono bool, dotColor color.Color, hasDot bool) {
	c.bg.FillColor = bgColor
	c.bg.Refresh()

	c.showDot = hasDot
	if hasDot {
		c.dot.FillColor = dotColor
		c.dot.Show()
		c.dot.Refresh()
	} else {
		c.dot.Hide()
	}

	c.label.Alignment = align
	c.label.TextStyle = fyne.TextStyle{Monospace: mono}
	c.label.SetText(text)
	c.Refresh()
}

func (c *tableCell) CreateRenderer() fyne.WidgetRenderer {
	return &tableCellRenderer{cell: c}
}

type tableCellRenderer struct {
	cell *tableCell
}

func (r *tableCellRenderer) Layout(size fyne.Size) {
	r.cell.bg.Move(fyne.NewPos(0, 0))
	r.cell.bg.Resize(size)

	const padX float32 = 4
	const dotSize float32 = 8
	left := padX

	if r.cell.showDot {
		dotY := (size.Height - dotSize) / 2
		r.cell.dot.Move(fyne.NewPos(left+4, dotY))
		r.cell.dot.Resize(fyne.NewSize(dotSize, dotSize))
		left += dotSize + 8
	}

	lblMinH := r.cell.label.MinSize().Height
	lblY := (size.Height - lblMinH) / 2
	if lblY < 0 {
		lblY = 0
	}
	lblW := size.Width - left - padX
	if lblW < 0 {
		lblW = 0
	}
	r.cell.label.Move(fyne.NewPos(left, lblY))
	r.cell.label.Resize(fyne.NewSize(lblW, lblMinH))
}

func (r *tableCellRenderer) MinSize() fyne.Size {
	return fyne.NewSize(90, 32)
}

func (r *tableCellRenderer) Refresh() {
	r.cell.bg.Refresh()
	if r.cell.showDot {
		r.cell.dot.Show()
		r.cell.dot.Refresh()
	} else {
		r.cell.dot.Hide()
	}
	r.cell.label.Refresh()
	r.Layout(r.cell.Size())
}

func (r *tableCellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.cell.bg, r.cell.dot, r.cell.label}
}

func (r *tableCellRenderer) Destroy() {}
