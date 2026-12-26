package main

import (
	"fmt"
	"hash/fnv"
	"image/color"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// groupPalette defines high-contrast capture group colors (background, border/accent, ink)
// tuned separately for light and dark developer themes.
type spanPalette struct {
	bg     color.NRGBA
	border color.NRGBA
	ink    color.NRGBA
}

var lightGroupPalettes = []spanPalette{
	// $1 Blue
	{bg: color.NRGBA{R: 59, G: 130, B: 246, A: 42}, border: color.NRGBA{R: 37, G: 99, B: 235, A: 200}, ink: color.NRGBA{R: 29, G: 78, B: 216, A: 255}},
	// $2 Emerald
	{bg: color.NRGBA{R: 16, G: 185, B: 129, A: 42}, border: color.NRGBA{R: 5, G: 150, B: 105, A: 200}, ink: color.NRGBA{R: 4, G: 120, B: 87, A: 255}},
	// $3 Amber
	{bg: color.NRGBA{R: 245, G: 158, B: 11, A: 48}, border: color.NRGBA{R: 217, G: 119, B: 6, A: 210}, ink: color.NRGBA{R: 180, G: 83, B: 9, A: 255}},
	// $4 Violet
	{bg: color.NRGBA{R: 139, G: 92, B: 246, A: 42}, border: color.NRGBA{R: 124, G: 58, B: 237, A: 200}, ink: color.NRGBA{R: 109, G: 40, B: 217, A: 255}},
	// $5 Rose
	{bg: color.NRGBA{R: 244, G: 63, B: 94, A: 40}, border: color.NRGBA{R: 225, G: 29, B: 72, A: 200}, ink: color.NRGBA{R: 190, G: 18, B: 60, A: 255}},
	// $6 Cyan
	{bg: color.NRGBA{R: 6, G: 182, B: 212, A: 42}, border: color.NRGBA{R: 8, G: 145, B: 178, A: 200}, ink: color.NRGBA{R: 14, G: 116, B: 144, A: 255}},
}

var darkGroupPalettes = []spanPalette{
	// $1 Sky/Blue
	{bg: color.NRGBA{R: 56, G: 189, B: 248, A: 52}, border: color.NRGBA{R: 56, G: 189, B: 248, A: 220}, ink: color.NRGBA{R: 186, G: 230, B: 253, A: 255}},
	// $2 Emerald
	{bg: color.NRGBA{R: 52, G: 211, B: 153, A: 50}, border: color.NRGBA{R: 52, G: 211, B: 153, A: 220}, ink: color.NRGBA{R: 167, G: 243, B: 208, A: 255}},
	// $3 Amber
	{bg: color.NRGBA{R: 251, G: 191, B: 36, A: 52}, border: color.NRGBA{R: 251, G: 191, B: 36, A: 220}, ink: color.NRGBA{R: 254, G: 240, B: 138, A: 255}},
	// $4 Violet
	{bg: color.NRGBA{R: 167, G: 139, B: 250, A: 54}, border: color.NRGBA{R: 167, G: 139, B: 250, A: 220}, ink: color.NRGBA{R: 221, G: 214, B: 254, A: 255}},
	// $5 Rose
	{bg: color.NRGBA{R: 251, G: 113, B: 133, A: 52}, border: color.NRGBA{R: 251, G: 113, B: 133, A: 220}, ink: color.NRGBA{R: 254, G: 205, B: 211, A: 255}},
	// $6 Teal
	{bg: color.NRGBA{R: 45, G: 212, B: 191, A: 50}, border: color.NRGBA{R: 45, G: 212, B: 191, A: 220}, ink: color.NRGBA{R: 153, G: 246, B: 228, A: 255}},
}

func groupColor(groupIndex int, dark bool) spanPalette {
	if groupIndex <= 0 {
		if dark {
			return spanPalette{
				bg:     color.NRGBA{R: 250, G: 204, B: 21, A: 30},
				border: color.NRGBA{R: 250, G: 204, B: 21, A: 130},
				ink:    color.NRGBA{R: 248, G: 250, B: 252, A: 255},
			}
		}
		return spanPalette{
			bg:     color.NRGBA{R: 250, G: 204, B: 21, A: 48},
			border: color.NRGBA{R: 202, G: 138, B: 4, A: 145},
			ink:    color.NRGBA{R: 24, G: 24, B: 27, A: 255},
		}
	}
	idx := (groupIndex - 1) % len(lightGroupPalettes)
	if dark {
		return darkGroupPalettes[idx]
	}
	return lightGroupPalettes[idx]
}

func selectedMatchColors(dark bool) (bg, border color.NRGBA) {
	if dark {
		return color.NRGBA{R: 250, G: 204, B: 21, A: 56}, color.NRGBA{R: 250, G: 204, B: 21, A: 245}
	}
	return color.NRGBA{R: 253, G: 224, B: 71, A: 96}, color.NRGBA{R: 202, G: 138, B: 4, A: 240}
}

type matchHitRect struct {
	matchIndex int // 1-based
	rect       fluidui.Rect
}

type lineSlice struct {
	text  string
	start int // byte offset in sample
	end   int // byte offset in sample (excluding '\n')
}

// HighlightPreview renders the sample text with inline full-match and capture-group
// highlight spans, line numbers, and click-to-select match hit testing.
type HighlightPreview struct {
	mu            sync.RWMutex
	sample        string
	lines         []lineSlice
	matches       []Match
	groupNames    []string
	selectedIndex int // 1-based match index, 0 if none
	version       uint64
	hits          []matchHitRect
	onSelectMatch func(matchIndex int)
}

func NewHighlightPreview(onSelect func(int)) *HighlightPreview {
	return &HighlightPreview{
		onSelectMatch: onSelect,
	}
}

func (p *HighlightPreview) SetState(sample string, matches []Match, groupNames []string, selectedIndex int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sample = sample
	p.lines = splitLineSlices(sample)
	p.matches = matches
	p.groupNames = groupNames
	p.selectedIndex = selectedIndex
	p.version++
}

func (p *HighlightPreview) SetSelectedIndex(selectedIndex int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.selectedIndex != selectedIndex {
		p.selectedIndex = selectedIndex
		p.version++
	}
}

func splitLineSlices(s string) []lineSlice {
	if s == "" {
		return []lineSlice{{text: "", start: 0, end: 0}}
	}
	var out []lineSlice
	offset := 0
	for {
		idx := strings.IndexByte(s[offset:], '\n')
		if idx < 0 {
			out = append(out, lineSlice{text: s[offset:], start: offset, end: len(s)})
			break
		}
		lineEnd := offset + idx
		text := s[offset:lineEnd]
		text = strings.TrimSuffix(text, "\r")
		out = append(out, lineSlice{text: text, start: offset, end: offset + len(text)})
		offset = lineEnd + 1
	}
	return out
}

const (
	previewFontSize   = 11.2
	previewLineHeight = 21.0
	previewPadY       = 10.0
	previewGutterW    = 34.0
	previewTextPadX   = 10.0
)

// ContentSize returns the natural logical size needed to render all lines without clipping.
func (p *HighlightPreview) ContentSize() (float64, float64) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	maxChars := 0
	for _, l := range p.lines {
		if len(l.text) > maxChars {
			maxChars = len(l.text)
		}
	}
	w := previewGutterW + previewTextPadX*2 + float64(maxChars)*6.9 + 20
	if w < 640 {
		w = 640
	}
	h := previewPadY*2 + float64(len(p.lines))*previewLineHeight
	if h < 280 {
		h = 280
	}
	return w, h
}

// PaintKey produces a cache key that invalidates when state or theme changes.
func (p *HighlightPreview) PaintKey(dark bool) uint64 {
	p.mu.RLock()
	v := p.version
	sel := p.selectedIndex
	p.mu.RUnlock()
	h := fnv.New64a()
	var buf [17]byte
	for i := 0; i < 8; i++ {
		buf[i] = byte(v >> (i * 8))
		buf[8+i] = byte(uint64(sel) >> (i * 8))
	}
	if dark {
		buf[16] = 1
	}
	_, _ = h.Write(buf[:])
	return h.Sum64()
}

// HandlePointer checks whether a pointer press landed on a highlighted match.
func (p *HighlightPreview) HandlePointer(ev fluidui.PointerEvent) bool {
	if ev.Phase != fluidui.PointerPress {
		return false
	}
	p.mu.RLock()
	var hitIdx int
	for _, hr := range p.hits {
		if hr.rect.Contains(ev.X, ev.Y) {
			hitIdx = hr.matchIndex
			break
		}
	}
	cb := p.onSelectMatch
	p.mu.RUnlock()
	if hitIdx > 0 && cb != nil {
		cb(hitIdx)
		return true
	}
	return false
}

// Paint draws the gutter, full-match highlights, capture group spans, and monospace text.
func (p *HighlightPreview) Paint(r *fluidui.Renderer, bounds fluidui.Rect) {
	p.mu.RLock()
	lines := p.lines
	matches := p.matches
	selectedIdx := p.selectedIndex
	p.mu.RUnlock()

	dark := r.Theme.Dark

	// Background & gutter
	bg := r.Theme.Card
	gutterBg := r.Theme.Muted
	if dark {
		gutterBg = color.NRGBA{R: 24, G: 27, B: 34, A: 255}
		bg = color.NRGBA{R: 18, G: 21, B: 27, A: 255}
	} else {
		gutterBg = color.NRGBA{R: 244, G: 246, B: 250, A: 255}
		bg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}
	r.Fill(bounds, 6, bg)

	var newHits []matchHitRect

	r.Clip(bounds, 6, func() {
		gutterRect := fluidui.Rect{X: bounds.X, Y: bounds.Y, W: previewGutterW, H: bounds.H}
		r.Fill(gutterRect, 0, gutterBg)
		r.Fill(fluidui.Rect{X: bounds.X + previewGutterW - 1, Y: bounds.Y, W: 1, H: bounds.H}, 0, r.Theme.Border)

		textStartX := bounds.X + previewGutterW + previewTextPadX
		fg := r.Theme.Foreground
		mutedInk := r.Theme.MutedForeground

		r.WithFontFamily(fluidui.MonospaceFont, func() {
			for lineIdx, ls := range lines {
				lineY := bounds.Y + previewPadY + float64(lineIdx)*previewLineHeight

				// Draw line number in gutter
				numStr := fmt.Sprintf("%d", lineIdx+1)
				numRect := fluidui.Rect{X: bounds.X + 4, Y: lineY, W: previewGutterW - 10, H: previewLineHeight}
				r.Text(numRect, numStr, 11, 400, mutedInk, true)

				if ls.text == "" {
					continue
				}

				// Helper to measure byte offset within this line
				measureX := func(byteOffset int) float64 {
					rel := byteOffset - ls.start
					if rel <= 0 {
						return 0
					}
					if rel > len(ls.text) {
						rel = len(ls.text)
					}
					w, _ := r.Measure(ls.text[:rel], previewFontSize, 400)
					return w
				}

				// 1. Paint full-match highlight pills overlapping this line
				for _, m := range matches {
					segStart := maxInt(m.Start, ls.start)
					segEnd := minInt(m.End, ls.end)
					if segStart >= segEnd {
						// Also handle zero-width matches on this line
						if m.Start == m.End && m.Start >= ls.start && m.Start <= ls.end {
							x0 := textStartX + measureX(m.Start)
							caret := fluidui.Rect{X: x0 - 1, Y: lineY + 2, W: 2.5, H: previewLineHeight - 4}
							_, bCol := selectedMatchColors(dark)
							r.Fill(caret, 1, bCol)
						}
						continue
					}

					x0 := textStartX + measureX(segStart)
					x1 := textStartX + measureX(segEnd)
					pill := fluidui.Rect{
						X: x0 - 1,
						Y: lineY + 1.5,
						W: maxFloat(x1-x0+2, 4),
						H: previewLineHeight - 3,
					}

					if m.Index == selectedIdx {
						sBg, sBorder := selectedMatchColors(dark)
						r.Fill(pill, 4, sBg)
						r.Border(pill, 4, 1.5, sBorder)
					} else {
						pal := groupColor(0, dark)
						r.Fill(pill, 4, pal.bg)
						r.Border(pill, 4, 0.75, pal.border)
					}

					newHits = append(newHits, matchHitRect{
						matchIndex: m.Index,
						rect: fluidui.Rect{
							X: pill.X - bounds.X,
							Y: pill.Y - bounds.Y,
							W: pill.W,
							H: pill.H,
						},
					})
				}

				// 2. Paint capture group pills + collect TextSpans for crisp colored ink
				// We assign per-byte color ownership so inner groups win over outer groups.
				byteColors := make([]color.NRGBA, len(ls.text))
				byteColored := make([]bool, len(ls.text))

				for _, m := range matches {
					if m.End <= ls.start || m.Start >= ls.end {
						continue
					}
					for _, g := range m.Groups {
						if !g.Matched {
							continue
						}
						gStart := maxInt(g.Start, ls.start)
						gEnd := minInt(g.End, ls.end)
						if gStart >= gEnd {
							continue
						}
						pal := groupColor(g.Index, dark)
						gx0 := textStartX + measureX(gStart)
						gx1 := textStartX + measureX(gEnd)
						gRect := fluidui.Rect{
							X: gx0,
							Y: lineY + 3,
							W: maxFloat(gx1-gx0, 3),
							H: previewLineHeight - 6,
						}
						r.Fill(gRect, 3, pal.bg)
						// Distinct bottom accent underline so adjacent capture groups separate clearly
						underline := fluidui.Rect{
							X: gx0,
							Y: lineY + previewLineHeight - 3.5,
							W: maxFloat(gx1-gx0, 3),
							H: 1.75,
						}
						r.Fill(underline, 1, pal.border)

						relStart := gStart - ls.start
						relEnd := gEnd - ls.start
						for bi := relStart; bi < relEnd && bi < len(byteColors); bi++ {
							byteColors[bi] = pal.ink
							byteColored[bi] = true
						}
					}
				}

				// Build ordered non-overlapping TextSpan runs
				var spans []fluidui.TextSpan
				for i := 0; i < len(ls.text); {
					if !byteColored[i] {
						i++
						continue
					}
					c := byteColors[i]
					j := i + 1
					for j < len(ls.text) && byteColored[j] && byteColors[j] == c {
						j++
					}
					spans = append(spans, fluidui.TextSpan{
						Start: i,
						End:   j,
						Color: c,
					})
					i = j
				}

				lineRect := fluidui.Rect{
					X: textStartX,
					Y: lineY,
					W: maxFloat(bounds.W-previewGutterW-previewTextPadX, 100),
					H: previewLineHeight,
				}
				r.TextSpans(lineRect, ls.text, previewFontSize, 400, fg, spans)
			}
		})
	})

	p.mu.Lock()
	p.hits = newHits
	p.mu.Unlock()
}

// PaintLegend renders a compact horizontal row of color-coded chips for Match + capture groups.
func (p *HighlightPreview) PaintLegend(r *fluidui.Renderer, bounds fluidui.Rect) {
	p.mu.RLock()
	names := append([]string(nil), p.groupNames...)
	p.mu.RUnlock()

	dark := r.Theme.Dark
	x := bounds.X
	chipH := 18.0
	y := bounds.Y + (bounds.H-chipH)/2

	r.WithFontFamily(fluidui.MonospaceFont, func() {
		drawChip := func(label string, pal spanPalette) {
			tw, _ := r.Measure(label, 10.5, 600)
			cw := tw + 12
			if x+cw > bounds.X+bounds.W {
				return
			}
			rect := fluidui.Rect{X: x, Y: y, W: cw, H: chipH}
			r.Fill(rect, 4, pal.bg)
			r.Border(rect, 4, 1, pal.border)
			r.Text(rect, label, 10.5, 600, pal.ink, true)
			x += cw + 5
		}

		drawChip("Match", groupColor(0, dark))
		for i, name := range names {
			label := fmt.Sprintf("$%d", i+1)
			if name != "" {
				label = fmt.Sprintf("$%d %s", i+1, name)
			}
			drawChip(label, groupColor(i+1, dark))
		}
	})
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
