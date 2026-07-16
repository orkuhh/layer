package ui

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime/debug"

	"gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/orkuhh/layer/internal/control"
	"github.com/orkuhh/layer/internal/hidkb"
	"github.com/orkuhh/layer/internal/keymap"
)

type hub struct {
	theme   *material.Theme
	session *control.Session

	nav        []widget.Clickable
	connectBtn widget.Clickable
	applyBtn   widget.Clickable
	offBtn     widget.Clickable
	modes      []widget.Clickable
	bri        widget.Float
	rate       widget.Float
	picker     colorPicker

	profileBtns [3]widget.Clickable
	layerBase   widget.Clickable
	layerFN     widget.Clickable
	keyClicks   []widget.Clickable
	assignEd    widget.Editor
	assignBtn   widget.Clickable

	macroName widget.Editor
	macroAdd  widget.Clickable
	snapKey1  widget.Editor
	snapKey2  widget.Editor
	snapAdd   widget.Clickable
	tftBtn    widget.Clickable
}

// Run starts the Gio window.
func Run() error {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				msg := fmt.Sprintf("PANIC: %v\n%s\n", r, debug.Stack())
				path := "layer-panic.log"
				if exe, err := os.Executable(); err == nil {
					path = filepath.Join(filepath.Dir(exe), "layer-panic.log")
				}
				_ = os.WriteFile(path, []byte(msg), 0o644)
				fmt.Fprint(os.Stderr, msg)
				os.Exit(2)
			}
		}()
		w := new(app.Window)
		w.Option(app.Title("Layer"), app.Size(unit.Dp(1180), unit.Dp(780)))
		if err := loop(w); err != nil {
			panic(err)
		}
	}()
	app.Main()
	return nil
}

func loop(w *app.Window) error {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	h := &hub{
		theme:   th,
		session: control.New(control.DefaultOpener()),
	}
	h.bri.Value = 1
	h.rate.Value = 1
	h.picker.setRGB(255, 60, 40)
	h.nav = make([]widget.Clickable, 6)
	h.modes = make([]widget.Clickable, len(h.session.Effects))
	h.keyClicks = make([]widget.Clickable, len(h.session.Keys))
	h.assignEd.SingleLine = true
	h.macroName.SingleLine = true
	h.snapKey1.SingleLine = true
	h.snapKey2.SingleLine = true

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			h.session.Disconnect()
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			h.frame(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (h *hub) frame(gtx layout.Context) {
	h.handleClicks(gtx)

	paint.Fill(gtx.Ops, colors.background)
	layout.Flex{}.Layout(gtx,
		layout.Rigid(h.sideNav),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(h.statusBar),
				layout.Flexed(1, h.page),
			)
		}),
	)
}

func (h *hub) handleClicks(gtx layout.Context) {
	for i := range h.nav {
		if h.nav[i].Clicked(gtx) {
			h.session.Page = control.Page(i)
		}
	}
	if h.connectBtn.Clicked(gtx) {
		h.toggleConnect()
	}
	if h.applyBtn.Clicked(gtx) {
		_ = h.session.ApplyLighting()
	}
	if h.offBtn.Clicked(gtx) {
		_ = h.session.SetOff()
	}
	for i := range h.modes {
		if h.modes[i].Clicked(gtx) {
			h.session.Lighting.Mode = h.session.Effects[i].Slug
		}
	}
	for i := range h.profileBtns {
		if h.profileBtns[i].Clicked(gtx) {
			_ = h.session.ChangeProfile(hidkb.ProfileIndex(i))
		}
	}
	if h.layerBase.Clicked(gtx) {
		h.session.FNLayer = false
	}
	if h.layerFN.Clicked(gtx) {
		h.session.FNLayer = true
	}
	for i := range h.keyClicks {
		if h.keyClicks[i].Clicked(gtx) {
			h.session.SelectedKey = i
			h.assignEd.SetText(h.session.Keys[i].Code)
		}
	}
	if h.assignBtn.Clicked(gtx) {
		_ = h.session.WriteSelectedBinding(h.assignEd.Text())
	}
	if h.macroAdd.Clicked(gtx) {
		_ = h.session.AddMacro(h.macroName.Text())
	}
	if h.snapAdd.Clicked(gtx) {
		_ = h.session.AddSnapTapPair(h.snapKey1.Text(), h.snapKey2.Text())
	}
	if h.tftBtn.Clicked(gtx) {
		_ = h.session.UploadSolidTFT()
	}

	h.session.Lighting.Brightness = int(h.bri.Value * 100)
	h.session.Lighting.Rate = int(h.rate.Value * 100)
	h.session.Lighting.Color = h.picker.rgb()
}

func (h *hub) toggleConnect() {
	if h.session.Connected {
		h.session.Disconnect()
		return
	}
	_ = h.session.Connect()
}

func (h *hub) sideNav(gtx layout.Context) layout.Dimensions {
	width := gtx.Dp(unit.Dp(212))
	gtx.Constraints.Min.X = width
	gtx.Constraints.Max.X = width

	return layout.Stack{Alignment: layout.NW}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			paint.FillShape(gtx.Ops, colors.sidebar, clip.Rect{Max: gtx.Constraints.Max}.Op())
			paint.FillShape(gtx.Ops, colors.border, clip.Rect{
				Min: image.Pt(gtx.Constraints.Max.X-1, 0),
				Max: gtx.Constraints.Max,
			}.Op())
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{
						Top: unit.Dp(28), Bottom: unit.Dp(28),
						Left: unit.Dp(22), Right: unit.Dp(22),
					}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								title := material.Label(h.theme, unit.Sp(22), "Layer")
								title.Color = colors.text
								return title.Layout(gtx)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								subtitle := material.Caption(h.theme, "Keyboard control")
								subtitle.Color = colors.subtle
								return subtitle.Layout(gtx)
							}),
						)
					})
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					children := make([]layout.FlexChild, 0, 6)
					for i := 0; i < 6; i++ {
						i := i
						children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return h.navItem(gtx, i, control.Page(i).String())
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
				}),
			)
		}),
	)
}

func (h *hub) navItem(gtx layout.Context, i int, label string) layout.Dimensions {
	return layout.Inset{
		Left: unit.Dp(14), Right: unit.Dp(14), Bottom: unit.Dp(2),
	}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		active := h.session.Page == control.Page(i)
		foreground := colors.muted
		background := color.NRGBA{}
		if active {
			foreground = colors.text
			background = colors.accentSoft
		}
		return h.nav[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Stack{}.Layout(gtx,
				layout.Expanded(func(gtx layout.Context) layout.Dimensions {
					if active {
						defer clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}, gtx.Dp(unit.Dp(10))).Push(gtx.Ops).Pop()
						paint.Fill(gtx.Ops, background)
					}
					return layout.Dimensions{Size: gtx.Constraints.Min}
				}),
				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{
						Top: unit.Dp(12), Bottom: unit.Dp(12),
						Left: unit.Dp(14), Right: unit.Dp(14),
					}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								barW := gtx.Dp(unit.Dp(3))
								barH := gtx.Dp(unit.Dp(14))
								barColor := color.NRGBA{}
								if active {
									barColor = colors.accent
								}
								paint.FillShape(gtx.Ops, barColor, clip.UniformRRect(
									image.Rect(0, 0, barW, barH), gtx.Dp(unit.Dp(2)),
								).Op(gtx.Ops))
								return layout.Dimensions{Size: image.Pt(barW, barH)}
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								item := material.Body1(h.theme, label)
								item.Color = foreground
								item.TextSize = unit.Sp(14)
								return item.Layout(gtx)
							}),
						)
					})
				}),
			)
		})
	})
}

func (h *hub) statusBar(gtx layout.Context) layout.Dimensions {
	return layout.Inset{
		Left: unit.Dp(26), Right: unit.Dp(26),
		Top: unit.Dp(15), Bottom: unit.Dp(12),
	}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						title := material.H6(h.theme, h.session.Page.String())
						title.Color = colors.text
						title.TextSize = unit.Sp(20)
						return title.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						status := material.Caption(h.theme, h.session.Status)
						status.Color = colors.muted
						return status.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				dot := colors.subtle
				label := "Not connected"
				if h.session.Connected {
					dot = colors.success
					label = "Onionite WL"
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := gtx.Dp(unit.Dp(7))
						paint.FillShape(gtx.Ops, dot, clip.Ellipse(image.Rect(0, 0, size, size)).Op(gtx.Ops))
						return layout.Dimensions{Size: image.Pt(size, size)}
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						text := material.Body2(h.theme, label)
						text.Color = colors.muted
						return text.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(14)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				label := "Connect"
				if h.session.Connected {
					label = "Disconnect"
					return secondaryButton(h.theme, &h.connectBtn, label).Layout(gtx)
				}
				return primaryButton(h.theme, &h.connectBtn, label).Layout(gtx)
			}),
		)
	})
}

func (h *hub) page(gtx layout.Context) layout.Dimensions {
	return layout.Inset{
		Left: unit.Dp(26), Right: unit.Dp(26),
		Top: unit.Dp(8), Bottom: unit.Dp(24),
	}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		switch h.session.Page {
		case control.PageLighting:
			return h.pageLighting(gtx)
		case control.PageKeys:
			return h.pageKeys(gtx)
		case control.PageMacros:
			return h.pageMacros(gtx)
		case control.PageSnapTap:
			return h.pageSnap(gtx)
		case control.PageProfiles:
			return h.pageProfiles(gtx)
		case control.PageTFT:
			return h.pageTFT(gtx)
		default:
			return layout.Dimensions{}
		}
	})
}

func (h *hub) pageLighting(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Flexed(0.48, func(gtx layout.Context) layout.Dimensions {
			return card(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										title := material.Body1(h.theme, "Live preview")
										title.Color = colors.text
										return title.Layout(gtx)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										subtitle := material.Caption(h.theme, "Your lighting before it reaches the keyboard")
										subtitle.Color = colors.muted
										return subtitle.Layout(gtx)
									}),
								)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								label := material.Caption(h.theme, h.selectedEffectName())
								label.Color = colors.accent
								return surface(gtx, unit.Dp(8), colors.accentSoft, func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{
										Top: unit.Dp(6), Bottom: unit.Dp(6),
										Left: unit.Dp(10), Right: unit.Dp(10),
									}.Layout(gtx, label.Layout)
								})
							}),
						)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
					layout.Flexed(1, h.drawLightingPreview),
				)
			})
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
		layout.Flexed(0.52, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return card(gtx, h.lightingControls)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(16)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(unit.Dp(300))
					gtx.Constraints.Max.X = gtx.Dp(unit.Dp(300))
					return card(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								title := material.Body1(h.theme, "Color")
								title.Color = colors.text
								return title.Layout(gtx)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return h.picker.layout(gtx, h.theme)
							}),
						)
					})
				}),
			)
		}),
	)
}

func (h *hub) lightingControls(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			title := material.Body1(h.theme, "Effect")
			title.Color = colors.text
			return title.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(h.effectGrid),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return h.sliderRow(gtx, "Brightness", h.session.Lighting.Brightness, &h.bri)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return h.sliderRow(gtx, "Speed", h.session.Lighting.Rate, &h.rate)
		}),
		layout.Flexed(1, layout.Spacer{}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return primaryButton(h.theme, &h.applyBtn, "Apply to keyboard").Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(9)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return secondaryButton(h.theme, &h.offBtn, "Turn off").Layout(gtx)
				}),
			)
		}),
	)
}

func (h *hub) effectGrid(gtx layout.Context) layout.Dimensions {
	rows := make([]layout.FlexChild, 0, 3)
	for start := 0; start < len(h.session.Effects); start += 5 {
		start := start
		end := min(start+5, len(h.session.Effects))
		rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			items := make([]layout.FlexChild, 0, 5)
			for i := start; i < end; i++ {
				i := i
				items = append(items, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{
						Right: unit.Dp(5), Bottom: unit.Dp(5),
					}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return h.effectChip(gtx, i)
					})
				}))
			}
			for len(items) < 5 {
				items = append(items, layout.Flexed(1, layout.Spacer{}.Layout))
			}
			return layout.Flex{}.Layout(gtx, items...)
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (h *hub) effectChip(gtx layout.Context, i int) layout.Dimensions {
	effect := h.session.Effects[i]
	active := effect.Slug == h.session.Lighting.Mode
	background := colors.raised
	foreground := colors.muted
	if active {
		background = colors.accentSoft
		foreground = colors.text
	}
	return surface(gtx, unit.Dp(7), background, func(gtx layout.Context) layout.Dimensions {
		return h.modes[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			label := material.Caption(h.theme, effect.Name)
			label.Color = foreground
			label.Alignment = text.Middle
			return layout.Inset{
				Top: unit.Dp(6), Bottom: unit.Dp(6),
				Left: unit.Dp(4), Right: unit.Dp(4),
			}.Layout(gtx, label.Layout)
		})
	})
}

func (h *hub) sliderRow(gtx layout.Context, label string, value int, slider *widget.Float) layout.Dimensions {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(unit.Dp(82))
			text := material.Caption(h.theme, label)
			text.Color = colors.muted
			return text.Layout(gtx)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			style := material.Slider(h.theme, slider)
			style.Color = colors.accent
			return style.Layout(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(unit.Dp(40))
			valueLabel := material.Caption(h.theme, fmt.Sprintf("%d%%", value))
			valueLabel.Color = colors.text
			valueLabel.Alignment = text.End
			return valueLabel.Layout(gtx)
		}),
	)
}

func (h *hub) selectedEffectName() string {
	for _, effect := range h.session.Effects {
		if effect.Slug == h.session.Lighting.Mode {
			return effect.Name
		}
	}
	return "Solid"
}

func (h *hub) pageKeys(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := material.Button(h.theme, &h.layerBase, "Base")
					if !h.session.FNLayer {
						b.Background = colors.accent
					} else {
						b.Background = colors.raised
					}
					return b.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := material.Button(h.theme, &h.layerFN, "FN")
					if h.session.FNLayer {
						b.Background = colors.accent
					} else {
						b.Background = colors.raised
					}
					return b.Layout(gtx)
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return card(gtx, h.drawKeyboard)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			sel := "none"
			if h.session.SelectedKey >= 0 {
				sel = h.session.Keys[h.session.SelectedKey].Code
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(h.label("Selected: "+sel+" →")),
				layout.Rigid(h.editor(&h.assignEd)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return primaryButton(h.theme, &h.assignBtn, "Save binding").Layout(gtx)
				}),
			)
		}),
	)
}

func (h *hub) drawKeyboard(gtx layout.Context) layout.Dimensions {
	return layoutKeyboard(gtx, h.theme, h.session.Keys, keyboardOpts{
		background: colors.surface,
		caseRadius: unit.Dp(8),
		gap:        unit.Dp(2),
		minSize:    8,
	}, func(i int, _ keymap.Key) keyStyle {
		fill := colors.raised
		if i == h.session.SelectedKey {
			fill = colors.accent
		}
		return keyStyle{
			Fill:      fill,
			Label:     colors.text,
			LabelSize: unit.Sp(10),
			Radius:    unit.Dp(3),
			Click:     &h.keyClicks[i],
		}
	})
}

func (h *hub) pageMacros(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(h.label(fmt.Sprintf("%d macros (slots 0-9). New macros send a sample KeyA tap.", len(h.session.Macros)))),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(h.editor(&h.macroName)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return primaryButton(h.theme, &h.macroAdd, "Add macro").Layout(gtx)
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			var rows []layout.FlexChild
			for _, m := range h.session.Macros {
				m := m
				rows = append(rows, layout.Rigid(h.label(fmt.Sprintf("#%d %s (%d events)", m.Value, m.Name, len(m.Content)))))
			}
			if len(rows) == 0 {
				rows = append(rows, layout.Rigid(h.label("No macros yet")))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
		}),
	)
}

func (h *hub) pageSnap(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(h.label("Pair two keys (Web Lab codes). Written into the key matrix.")),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(h.label("Key1")),
				layout.Rigid(h.editor(&h.snapKey1)),
				layout.Rigid(h.label("Key2")),
				layout.Rigid(h.editor(&h.snapKey2)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return primaryButton(h.theme, &h.snapAdd, "Add pair").Layout(gtx)
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			var rows []layout.FlexChild
			for i, p := range h.session.SnapTap {
				p := p
				rows = append(rows, layout.Rigid(h.label(fmt.Sprintf("%d. %s + %s", i+1, p.Key1, p.Key2))))
			}
			if len(rows) == 0 {
				rows = append(rows, layout.Rigid(h.label("No pairs")))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
		}),
	)
}

func (h *hub) pageProfiles(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(h.label(fmt.Sprintf("Active: Profile %d", h.session.Profile+1))),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(h.profileButton(0)),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(h.profileButton(1)),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(h.profileButton(2)),
			)
		}),
	)
}

func (h *hub) profileButton(i int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		b := material.Button(h.theme, &h.profileBtns[i], fmt.Sprintf("Profile %d", i+1))
		if int(h.session.Profile) == i {
			b.Background = colors.accent
		} else {
			b.Background = colors.raised
		}
		return b.Layout(gtx)
	}
}

func (h *hub) pageTFT(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(h.label(fmt.Sprintf("Display %dx%d — uploads a solid color frame using current lighting RGB.", hidkb.TFTWidth, hidkb.TFTHeight))),
		layout.Rigid(h.label("Protocol is best-effort (Web Lab TFTFlag; cmd 36 probe).")),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return primaryButton(h.theme, &h.tftBtn, "Upload frame").Layout(gtx)
		}),
	)
}

func (h *hub) label(s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := material.Body1(h.theme, s)
		l.Color = colors.muted
		return layout.Inset{Right: unit.Dp(8), Bottom: unit.Dp(4)}.Layout(gtx, l.Layout)
	}
}

func (h *hub) editor(e *widget.Editor) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Dp(72)
		border := widget.Border{Color: colors.border, CornerRadius: unit.Dp(8), Width: unit.Dp(1)}
		return border.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(6)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				ed := material.Editor(h.theme, e, "")
				ed.Color = colors.text
				return ed.Layout(gtx)
			})
		})
	}
}

func rgb(c uint32) color.NRGBA {
	return color.NRGBA{
		R: uint8(c >> 16),
		G: uint8(c >> 8),
		B: uint8(c),
		A: 0xFF,
	}
}
