package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

var colors = struct {
	background color.NRGBA
	sidebar    color.NRGBA
	surface    color.NRGBA
	raised     color.NRGBA
	border     color.NRGBA
	text       color.NRGBA
	muted      color.NRGBA
	subtle     color.NRGBA
	accent     color.NRGBA
	accentSoft color.NRGBA
	success    color.NRGBA
	danger     color.NRGBA
}{
	background: rgb(0x090B10),
	sidebar:    rgb(0x0D1017),
	surface:    rgb(0x11151D),
	raised:     rgb(0x171C27),
	border:     rgb(0x252C3A),
	text:       rgb(0xF3F5F8),
	muted:      rgb(0x929BAD),
	subtle:     rgb(0x5E687B),
	accent:     rgb(0x8B7CF6),
	accentSoft: rgb(0x292449),
	success:    rgb(0x45D19A),
	danger:     rgb(0xE66A78),
}

func surface(gtx layout.Context, radius unit.Dp, background color.NRGBA, child layout.Widget) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			defer clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}, gtx.Dp(radius)).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, background)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(child),
	)
}

func card(gtx layout.Context, child layout.Widget) layout.Dimensions {
	return surface(gtx, unit.Dp(14), colors.surface, func(gtx layout.Context) layout.Dimensions {
		border := widget.Border{
			Color:        colors.border,
			CornerRadius: unit.Dp(14),
			Width:        unit.Dp(1),
		}
		return border.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(18)).Layout(gtx, child)
		})
	})
}

func primaryButton(th *material.Theme, click *widget.Clickable, label string) material.ButtonStyle {
	button := material.Button(th, click, label)
	button.Background = colors.accent
	button.Color = colors.text
	button.CornerRadius = unit.Dp(9)
	button.Inset = layout.Inset{
		Top: unit.Dp(9), Bottom: unit.Dp(9),
		Left: unit.Dp(18), Right: unit.Dp(18),
	}
	button.TextSize = unit.Sp(13)
	return button
}

func secondaryButton(th *material.Theme, click *widget.Clickable, label string) material.ButtonStyle {
	button := material.Button(th, click, label)
	button.Background = colors.raised
	button.Color = colors.muted
	button.CornerRadius = unit.Dp(9)
	button.Inset = layout.Inset{
		Top: unit.Dp(9), Bottom: unit.Dp(9),
		Left: unit.Dp(16), Right: unit.Dp(16),
	}
	button.TextSize = unit.Sp(13)
	return button
}
