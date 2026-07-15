package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// colorPicker is an HSV square + hue strip picker.
type colorPicker struct {
	hue float32 // 0..1
	sat float32 // 0..1
	val float32 // 0..1

	sqDrag    gesture.Drag
	stripDrag gesture.Drag
	hueSlide  widget.Float
}

func (p *colorPicker) setRGB(r, g, b byte) {
	p.hue, p.sat, p.val = rgbToHSV(r, g, b)
	p.hueSlide.Value = p.hue
}

func (p *colorPicker) rgb() [3]byte {
	return hsvToRGB(p.hue, p.sat, p.val)
}

func (p *colorPicker) layout(gtx layout.Context, th *material.Theme) layout.Dimensions {
	sq := gtx.Dp(unit.Dp(200))
	sh := gtx.Dp(unit.Dp(22))
	sw := gtx.Dp(unit.Dp(64))

	// Keep hue slider in sync when dragging the strip/square.
	if !p.hueSlide.Dragging() {
		p.hueSlide.Value = p.hue
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return p.layoutSquare(gtx, sq)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(14)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							c := p.rgb()
							defer clip.UniformRRect(image.Rect(0, 0, sw, sq), 8).Push(gtx.Ops).Pop()
							paint.Fill(gtx.Ops, color.NRGBA{R: c[0], G: c[1], B: c[2], A: 255})
							return layout.Dimensions{Size: image.Pt(sw, sq)}
						}),
						layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							c := p.rgb()
							l := material.Body2(th, fmt.Sprintf("#%02X%02X%02X", c[0], c[1], c[2]))
							l.Color = color.NRGBA{R: 0xC9, G: 0xC3, B: 0xB8, A: 255}
							return l.Layout(gtx)
						}),
					)
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return p.layoutStrip(gtx, sq, sh)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = sq
			gtx.Constraints.Max.X = sq
			before := p.hueSlide.Value
			dims := material.Slider(th, &p.hueSlide).Layout(gtx)
			if p.hueSlide.Value != before {
				p.hue = clamp01(p.hueSlide.Value)
				if p.sat < 0.15 {
					p.sat = 0.8
					p.val = 1
				}
			}
			return dims
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := material.Caption(th, "Hue")
			l.Color = color.NRGBA{R: 0x9A, G: 0x94, B: 0x8A, A: 255}
			return l.Layout(gtx)
		}),
	)
}

func (p *colorPicker) layoutSquare(gtx layout.Context, sq int) layout.Dimensions {
	size := image.Pt(sq, sq)
	area := clip.UniformRRect(image.Rectangle{Max: size}, 8)
	defer area.Push(gtx.Ops).Pop()
	pointer.CursorPointer.Add(gtx.Ops)
	p.sqDrag.Add(gtx.Ops)

	for {
		e, ok := p.sqDrag.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !ok {
			break
		}
		if e.Kind == pointer.Press || e.Kind == pointer.Drag {
			p.sat = clamp01(e.Position.X / float32(sq))
			p.val = clamp01(1 - e.Position.Y/float32(sq))
			gtx.Execute(op.InvalidateCmd{})
		}
	}

	base := hsvToRGB(p.hue, 1, 1)
	img := image.NewNRGBA(image.Rect(0, 0, sq, sq))
	denom := float64(sq - 1)
	if denom < 1 {
		denom = 1
	}
	for y := 0; y < sq; y++ {
		v := 1 - float64(y)/denom
		for x := 0; x < sq; x++ {
			s := float64(x) / denom
			r := (1-s)*255*v + s*float64(base[0])*v
			g := (1-s)*255*v + s*float64(base[1])*v
			b := (1-s)*255*v + s*float64(base[2])*v
			i := img.PixOffset(x, y)
			img.Pix[i] = byte(r + 0.5)
			img.Pix[i+1] = byte(g + 0.5)
			img.Pix[i+2] = byte(b + 0.5)
			img.Pix[i+3] = 255
		}
	}
	paint.NewImageOp(img).Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)

	cx := int(p.sat * float32(sq))
	cy := int((1 - p.val) * float32(sq))
	drawCrosshair(gtx.Ops, cx, cy)

	return layout.Dimensions{Size: size}
}

func (p *colorPicker) layoutStrip(gtx layout.Context, w, h int) layout.Dimensions {
	size := image.Pt(w, h)
	// Expand hit target vertically so the strip is easier to grab.
	margin := gtx.Dp(unit.Dp(8))
	hit := image.Rect(0, -margin, w, h+margin)
	defer clip.Rect(hit).Push(gtx.Ops).Pop()
	pointer.CursorPointer.Add(gtx.Ops)
	p.stripDrag.Add(gtx.Ops)

	for {
		e, ok := p.stripDrag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		if e.Kind == pointer.Press || e.Kind == pointer.Drag {
			p.hue = clamp01(e.Position.X / float32(w))
			p.hueSlide.Value = p.hue
			if p.sat < 0.15 {
				p.sat = 0.8
				p.val = 1
			}
			gtx.Execute(op.InvalidateCmd{})
		}
	}

	// Draw the visible strip inset within the hit area.
	{
		stack := op.Offset(image.Pt(0, 0)).Push(gtx.Ops)
		defer stack.Pop()
		defer clip.UniformRRect(image.Rectangle{Max: size}, 5).Push(gtx.Ops).Pop()

		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		denom := float64(w - 1)
		if denom < 1 {
			denom = 1
		}
		for x := 0; x < w; x++ {
			c := hsvToRGB(float32(float64(x)/denom), 1, 1)
			for y := 0; y < h; y++ {
				i := img.PixOffset(x, y)
				img.Pix[i] = c[0]
				img.Pix[i+1] = c[1]
				img.Pix[i+2] = c[2]
				img.Pix[i+3] = 255
			}
		}
		paint.NewImageOp(img).Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)

		cx := int(p.hue * float32(w))
		paint.FillShape(gtx.Ops, color.NRGBA{A: 220}, clip.Rect{
			Min: image.Pt(cx-2, 0), Max: image.Pt(cx-1, h),
		}.Op())
		paint.FillShape(gtx.Ops, color.NRGBA{R: 255, G: 255, B: 255, A: 240}, clip.Rect{
			Min: image.Pt(cx-1, 0), Max: image.Pt(cx+2, h),
		}.Op())
	}

	return layout.Dimensions{Size: size}
}

func drawCrosshair(ops *op.Ops, x, y int) {
	r := 7
	paint.FillShape(ops, color.NRGBA{A: 200}, clip.Stroke{
		Path:  clip.Ellipse{Min: image.Pt(x-r-1, y-r-1), Max: image.Pt(x+r+1, y+r+1)}.Path(ops),
		Width: 3,
	}.Op())
	paint.FillShape(ops, color.NRGBA{R: 255, G: 255, B: 255, A: 240}, clip.Stroke{
		Path:  clip.Ellipse{Min: image.Pt(x-r, y-r), Max: image.Pt(x+r, y+r)}.Path(ops),
		Width: 2,
	}.Op())
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func rgbToHSV(r, g, b byte) (h, s, v float32) {
	rf := float64(r) / 255
	gf := float64(g) / 255
	bf := float64(b) / 255
	max := math.Max(rf, math.Max(gf, bf))
	min := math.Min(rf, math.Min(gf, bf))
	v = float32(max)
	d := max - min
	if max == 0 {
		s = 0
	} else {
		s = float32(d / max)
	}
	if d == 0 {
		h = 0
		return
	}
	switch max {
	case rf:
		h = float32(math.Mod((gf-bf)/d, 6) / 6)
		if h < 0 {
			h += 1
		}
	case gf:
		h = float32(((bf - rf) / d + 2) / 6)
	default:
		h = float32(((rf - gf) / d + 4) / 6)
	}
	return
}

func hsvToRGB(h, s, v float32) [3]byte {
	if s <= 0 {
		c := byte(v*255 + 0.5)
		return [3]byte{c, c, c}
	}
	hh := float64(h) * 6
	if hh >= 6 {
		hh = 0
	}
	i := math.Floor(hh)
	f := hh - i
	pv := float64(v) * (1 - float64(s))
	q := float64(v) * (1 - float64(s)*f)
	t := float64(v) * (1 - float64(s)*(1-f))
	var r, g, b float64
	switch int(i) {
	case 0:
		r, g, b = float64(v), t, pv
	case 1:
		r, g, b = q, float64(v), pv
	case 2:
		r, g, b = pv, float64(v), t
	case 3:
		r, g, b = pv, q, float64(v)
	case 4:
		r, g, b = t, pv, float64(v)
	default:
		r, g, b = float64(v), pv, q
	}
	return [3]byte{byte(r*255 + 0.5), byte(g*255 + 0.5), byte(b*255 + 0.5)}
}
