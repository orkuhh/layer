package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/orkuhh/layer/internal/keymap"
)

// keyStyle describes how one key is painted on the shared keyboard canvas.
type keyStyle struct {
	Fill      color.NRGBA
	Label     color.NRGBA
	LabelSize unit.Sp
	Radius    unit.Dp
	Glow      color.NRGBA // A==0 skips glow
	Click     *widget.Clickable
}

type keyboardOpts struct {
	background color.NRGBA
	caseRadius unit.Dp
	inset      unit.Dp
	gap        unit.Dp
	minSize    int
	skipSmall  bool
}

func layoutKeyboard(
	gtx layout.Context,
	th *material.Theme,
	keys []keymap.Key,
	opts keyboardOpts,
	styleFor func(i int, k keymap.Key) keyStyle,
) layout.Dimensions {
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{}
	}

	caseRect := image.Rectangle{Max: size}
	if opts.inset > 0 {
		caseRect = caseRect.Inset(gtx.Dp(opts.inset))
	}
	radius := gtx.Dp(opts.caseRadius)
	if radius <= 0 {
		radius = 8
	}
	defer clip.UniformRRect(caseRect, radius).Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, opts.background)

	gap := gtx.Dp(opts.gap)
	if gap <= 0 {
		gap = 2
	}
	minSize := opts.minSize
	if minSize <= 0 {
		minSize = 8
	}

	for i, key := range keys {
		x := int(float32(size.X) * key.X / 100)
		y := int(float32(size.Y) * key.Y / 100)
		w := int(float32(size.X) * key.W / 100)
		h := int(float32(size.Y) * key.H / 100)
		if w < minSize || h < minSize {
			if opts.skipSmall {
				continue
			}
			if w < minSize {
				w = minSize
			}
			if h < minSize {
				h = minSize
			}
		}

		rect := image.Rect(x, y, x+w, y+h).Inset(gap)
		if rect.Empty() {
			continue
		}
		style := styleFor(i, key)

		if style.Glow.A > 0 {
			outer := rect.Inset(-gtx.Dp(unit.Dp(4)))
			paint.FillShape(gtx.Ops, color.NRGBA{
				R: style.Glow.R, G: style.Glow.G, B: style.Glow.B, A: style.Glow.A / 3,
			}, clip.UniformRRect(outer, gtx.Dp(unit.Dp(7))).Op(gtx.Ops))
			inner := rect.Inset(-gtx.Dp(unit.Dp(2)))
			paint.FillShape(gtx.Ops, style.Glow, clip.UniformRRect(inner, gtx.Dp(unit.Dp(5))).Op(gtx.Ops))
		}

		stack := op.Offset(rect.Min).Push(gtx.Ops)
		keySize := rect.Size()
		keyCtx := gtx
		keyCtx.Constraints = layout.Exact(keySize)
		r := gtx.Dp(style.Radius)
		if r <= 0 {
			r = 3
		}
		func() {
			defer clip.UniformRRect(image.Rectangle{Max: keySize}, r).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, style.Fill)
			labelSize := style.LabelSize
			if labelSize == 0 {
				labelSize = unit.Sp(10)
			}
			draw := func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					l := material.Label(th, labelSize, key.Label)
					l.Color = style.Label
					l.Alignment = text.Middle
					return l.Layout(gtx)
				})
			}
			if style.Click != nil {
				_ = style.Click.Layout(keyCtx, draw)
			} else {
				draw(keyCtx)
			}
		}()
		stack.Pop()
	}

	return layout.Dimensions{Size: size}
}
