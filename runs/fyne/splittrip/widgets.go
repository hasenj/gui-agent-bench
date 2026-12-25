package main

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// BalanceBar is a diverging horizontal bar showing positive (owed, green, right)
// and negative (owes, red, left) balances relative to a centered zero axis.
type BalanceBar struct {
	widget.BaseWidget
	net    int64
	maxAbs int64
	theme  *SplitTripTheme
}

func NewBalanceBar(net, maxAbs int64, th *SplitTripTheme) *BalanceBar {
	b := &BalanceBar{
		net:    net,
		maxAbs: maxAbs,
		theme:  th,
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *BalanceBar) SetValues(net, maxAbs int64, th *SplitTripTheme) {
	b.net = net
	b.maxAbs = maxAbs
	b.theme = th
	b.Refresh()
}

func (b *BalanceBar) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(color.Transparent)
	track.CornerRadius = 5
	fill := canvas.NewRectangle(color.Transparent)
	fill.CornerRadius = 4
	axis := canvas.NewRectangle(color.Transparent)
	axis.CornerRadius = 1

	r := &balanceBarRenderer{
		bar:   b,
		track: track,
		fill:  fill,
		axis:  axis,
		objs:  []fyne.CanvasObject{track, fill, axis},
	}
	r.Refresh()
	return r
}

type balanceBarRenderer struct {
	bar   *BalanceBar
	track *canvas.Rectangle
	fill  *canvas.Rectangle
	axis  *canvas.Rectangle
	objs  []fyne.CanvasObject
}

func (r *balanceBarRenderer) Destroy() {}

func (r *balanceBarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(120, 14)
}

func (r *balanceBarRenderer) Objects() []fyne.CanvasObject {
	return r.objs
}

func (r *balanceBarRenderer) Layout(size fyne.Size) {
	trackH := float32(8)
	trackY := (size.Height - trackH) / 2
	r.track.Move(fyne.NewPos(0, trackY))
	r.track.Resize(fyne.NewSize(size.Width, trackH))

	midX := size.Width / 2
	axisW := float32(2)
	axisH := float32(14)
	r.axis.Move(fyne.NewPos(midX-axisW/2, (size.Height-axisH)/2))
	r.axis.Resize(fyne.NewSize(axisW, axisH))

	if r.bar.net == 0 || r.bar.maxAbs <= 0 {
		r.fill.Hide()
		return
	}
	r.fill.Show()

	halfW := size.Width/2 - 2
	ratio := float32(math.Abs(float64(r.bar.net))) / float32(r.bar.maxAbs)
	if ratio > 1 {
		ratio = 1
	}
	fillW := halfW * ratio
	if fillW < 5 {
		fillW = 5
	}
	if fillW > halfW {
		fillW = halfW
	}

	if r.bar.net > 0 {
		r.fill.Move(fyne.NewPos(midX+1, trackY))
		r.fill.Resize(fyne.NewSize(fillW, trackH))
	} else {
		r.fill.Move(fyne.NewPos(midX-1-fillW, trackY))
		r.fill.Resize(fyne.NewSize(fillW, trackH))
	}
}

func (r *balanceBarRenderer) Refresh() {
	p := lightPalette
	if r.bar.theme != nil {
		p = r.bar.theme.Palette()
	}
	r.track.FillColor = p.BarTrack
	r.axis.FillColor = p.BarAxis
	if r.bar.net > 0 {
		r.fill.FillColor = p.Positive
	} else if r.bar.net < 0 {
		r.fill.FillColor = p.Negative
	} else {
		r.fill.FillColor = color.Transparent
	}
	r.Layout(r.bar.Size())
	r.track.Refresh()
	r.fill.Refresh()
	r.axis.Refresh()
}

// Badge is a compact rounded pill for categories, counts, and status tags.
type Badge struct {
	widget.BaseWidget
	label    string
	bg       color.Color
	fg       color.Color
	textSize float32
	padH     float32
	padV     float32
	mono     bool
}

func NewBadge(label string, bg, fg color.Color) *Badge {
	b := &Badge{
		label:    label,
		bg:       bg,
		fg:       fg,
		textSize: 11,
		padH:     8,
		padV:     3,
	}
	b.ExtendBaseWidget(b)
	return b
}

func NewAvatarBadge(initial string, bg, fg color.Color) *Badge {
	b := &Badge{
		label:    initial,
		bg:       bg,
		fg:       fg,
		textSize: 12,
		padH:     8,
		padV:     4,
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *Badge) CreateRenderer() fyne.WidgetRenderer {
	rect := canvas.NewRectangle(b.bg)
	rect.CornerRadius = 6
	txt := canvas.NewText(b.label, b.fg)
	txt.TextSize = b.textSize
	txt.TextStyle = fyne.TextStyle{Bold: true, Monospace: b.mono}
	txt.Alignment = fyne.TextAlignCenter
	return &badgeRenderer{
		badge: b,
		rect:  rect,
		txt:   txt,
		objs:  []fyne.CanvasObject{rect, txt},
	}
}

type badgeRenderer struct {
	badge *Badge
	rect  *canvas.Rectangle
	txt   *canvas.Text
	objs  []fyne.CanvasObject
}

func (r *badgeRenderer) Destroy() {}

func (r *badgeRenderer) Objects() []fyne.CanvasObject { return r.objs }

func (r *badgeRenderer) MinSize() fyne.Size {
	ts := r.txt.MinSize()
	return fyne.NewSize(ts.Width+r.badge.padH*2, ts.Height+r.badge.padV*2)
}

func (r *badgeRenderer) Layout(size fyne.Size) {
	r.rect.Move(fyne.NewPos(0, 0))
	r.rect.Resize(size)
	ts := r.txt.MinSize()
	r.txt.Move(fyne.NewPos((size.Width-ts.Width)/2, (size.Height-ts.Height)/2))
	r.txt.Resize(ts)
}

func (r *badgeRenderer) Refresh() {
	r.rect.FillColor = r.badge.bg
	r.txt.Text = r.badge.label
	r.txt.Color = r.badge.fg
	r.txt.TextSize = r.badge.textSize
	r.rect.Refresh()
	r.txt.Refresh()
}

// TwoColumnLayout places two panels side by side with a proportional split and fixed gutter.
type TwoColumnLayout struct {
	LeftRatio float32
	Gutter    float32
}

func (l *TwoColumnLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) < 2 {
		if len(objects) == 1 {
			return objects[0].MinSize()
		}
		return fyne.NewSize(0, 0)
	}
	m0 := objects[0].MinSize()
	m1 := objects[1].MinSize()
	h := m0.Height
	if m1.Height > h {
		h = m1.Height
	}
	return fyne.NewSize(m0.Width+m1.Width+l.Gutter, h)
}

func (l *TwoColumnLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 {
		if len(objects) == 1 {
			objects[0].Move(fyne.NewPos(0, 0))
			objects[0].Resize(size)
		}
		return
	}
	availW := size.Width - l.Gutter
	if availW < 0 {
		availW = 0
	}
	leftW := availW * l.LeftRatio
	rightW := availW - leftW

	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(leftW, size.Height))

	objects[1].Move(fyne.NewPos(leftW+l.Gutter, 0))
	objects[1].Resize(fyne.NewSize(rightW, size.Height))
}

// minSizeBox enforces a minimum size on its wrapped child (useful for crisp modal sizing).
type minSizeBox struct {
	min fyne.Size
}

func (m *minSizeBox) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w, h := m.min.Width, m.min.Height
	for _, o := range objects {
		ms := o.MinSize()
		if ms.Width > w {
			w = ms.Width
		}
		if ms.Height > h {
			h = ms.Height
		}
	}
	return fyne.NewSize(w, h)
}

func (m *minSizeBox) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(size)
	}
}

func newMinSizeWrap(min fyne.Size, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&minSizeBox{min: min}, obj)
}

// newCard wraps content in a warm rounded card surface with hairline border.
func newCard(p Palette, pad float32, content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(p.Surface)
	bg.CornerRadius = 11
	bg.StrokeColor = p.Border
	bg.StrokeWidth = 1
	padded := container.New(layout.NewCustomPaddedLayout(pad, pad, pad, pad), content)
	return container.NewStack(bg, padded)
}

// newInsetRow wraps a list item in a subtle rounded inset surface.
func newInsetRow(p Palette, padV, padH float32, content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(p.SurfaceAlt)
	bg.CornerRadius = 8
	padded := container.New(layout.NewCustomPaddedLayout(padV, padV, padH, padH), content)
	return container.NewStack(bg, padded)
}

func newStyledText(str string, col color.Color, size float32, bold, mono bool) *canvas.Text {
	t := canvas.NewText(str, col)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Bold: bold, Monospace: mono}
	return t
}

func newHairline(col color.Color) *canvas.Rectangle {
	r := canvas.NewRectangle(col)
	r.SetMinSize(fyne.NewSize(1, 1))
	return r
}
