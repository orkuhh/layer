package ui

import (
	"fmt"
	"image"
	"image/color"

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

	"github.com/orkuhh/layer/internal/hidkb"
	"github.com/orkuhh/layer/internal/model"
)

type hub struct {
	theme *material.Theme
	state *model.State
	dev   *hidkb.Device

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
		w := new(app.Window)
		w.Option(app.Title("Layer"), app.Size(unit.Dp(1100), unit.Dp(720)))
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
		theme: th,
		state: model.New(),
	}
	h.bri.Value = 1
	h.rate.Value = 1
	h.picker.setRGB(255, 60, 40)
	h.nav = make([]widget.Clickable, 6)
	h.modes = make([]widget.Clickable, len(h.state.Effects))
	h.keyClicks = make([]widget.Clickable, len(h.state.Keys))
	h.assignEd.SingleLine = true
	h.macroName.SingleLine = true
	h.snapKey1.SingleLine = true
	h.snapKey2.SingleLine = true

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			if h.dev != nil {
				_ = h.dev.Close()
			}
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

	paint.Fill(gtx.Ops, rgb(0x12141A))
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
			h.state.Page = model.Page(i)
		}
	}
	if h.connectBtn.Clicked(gtx) {
		h.toggleConnect()
	}
	if h.applyBtn.Clicked(gtx) {
		h.applyLighting()
	}
	if h.offBtn.Clicked(gtx) {
		h.setOff()
	}
	for i := range h.modes {
		if h.modes[i].Clicked(gtx) {
			h.state.Lighting.EffectID = h.state.Effects[i].EffectID
		}
	}
	for i := range h.profileBtns {
		if h.profileBtns[i].Clicked(gtx) {
			h.switchProfile(hidkb.ProfileIndex(i))
		}
	}
	if h.layerBase.Clicked(gtx) {
		h.state.FNLayer = false
	}
	if h.layerFN.Clicked(gtx) {
		h.state.FNLayer = true
	}
	for i := range h.keyClicks {
		if h.keyClicks[i].Clicked(gtx) {
			h.state.SelectedKey = i
			h.assignEd.SetText(h.state.Keys[i].Code)
		}
	}
	if h.assignBtn.Clicked(gtx) {
		h.applySelectedKey()
	}
	if h.macroAdd.Clicked(gtx) {
		h.addMacro()
	}
	if h.snapAdd.Clicked(gtx) {
		h.addSnap()
	}
	if h.tftBtn.Clicked(gtx) {
		h.uploadTFT()
	}

	h.state.Lighting.Brightness = int(h.bri.Value * 100)
	h.state.Lighting.Rate = int(h.rate.Value * 100)
	h.state.Lighting.Color = h.picker.rgb()
}

func (h *hub) toggleConnect() {
	if h.dev != nil {
		_ = h.dev.Close()
		h.dev = nil
		h.state.Connected = false
		h.state.Device = ""
		h.state.Status = "Disconnected"
		return
	}
	dev, err := hidkb.OpenControl()
	if err != nil {
		h.state.Status = err.Error()
		return
	}
	h.dev = dev
	h.state.Connected = true
	h.state.Device = fmt.Sprintf("%s (%04X:%04X)", dev.Info().Product, hidkb.VendorID, hidkb.ProductID)
	if h.state.Device == " ()" || dev.Info().Product == "" {
		h.state.Device = "Onionite WL USB"
	}
	h.state.Status = "Connected — close Web Lab if writes fail"
	if lit, err := dev.GetLighting(); err == nil {
		h.state.Lighting = lit
		h.bri.Value = float32(lit.Brightness) / 100
		h.rate.Value = float32(lit.Rate) / 100
		h.picker.setRGB(lit.Color[0], lit.Color[1], lit.Color[2])
		h.state.Status = "Connected — lighting read OK"
	}
}

func (h *hub) requireDev() error {
	if h.dev == nil {
		return fmt.Errorf("not connected")
	}
	return nil
}

func (h *hub) applyLighting() {
	if err := h.requireDev(); err != nil {
		h.state.Status = err.Error()
		return
	}
	if err := h.dev.ApplyLighting(h.state.Lighting); err != nil {
		h.state.Status = err.Error()
		return
	}
	h.state.Status = "Lighting applied"
}

func (h *hub) setOff() {
	if err := h.requireDev(); err != nil {
		h.state.Status = err.Error()
		return
	}
	if err := h.dev.SetOff(); err != nil {
		h.state.Status = err.Error()
		return
	}
	h.state.Status = "LEDs off"
}

func (h *hub) switchProfile(idx hidkb.ProfileIndex) {
	if err := h.requireDev(); err != nil {
		h.state.Status = err.Error()
		return
	}
	if err := h.dev.ChangeProfile(idx); err != nil {
		h.state.Status = err.Error()
		return
	}
	h.state.Profile = idx
	h.state.Status = fmt.Sprintf("Profile %d", idx+1)
}

func (h *hub) applySelectedKey() {
	if err := h.requireDev(); err != nil {
		h.state.Status = err.Error()
		return
	}
	if h.state.SelectedKey < 0 {
		h.state.Status = "select a key"
		return
	}
	code := h.state.Keys[h.state.SelectedKey].Code
	fn := h.assignEd.Text()
	b := hidkb.KeyBinding{Code: code, Group: hidkb.GroupKey, Function: fn, HID: hidkb.LookupHID(fn)}
	list := &h.state.Bindings
	if h.state.FNLayer {
		list = &h.state.FNBindings
		// ensure slot
		found := false
		for i := range *list {
			if (*list)[i].Code == code {
				(*list)[i] = b
				found = true
				break
			}
		}
		if !found {
			*list = append(*list, b)
		}
		if err := h.dev.ApplyFNBindings(*list); err != nil {
			h.state.Status = err.Error()
			return
		}
	} else {
		for i := range *list {
			if (*list)[i].Code == code {
				(*list)[i] = b
				break
			}
		}
		if err := h.dev.ApplyKeyBindings(*list, h.state.SnapTap); err != nil {
			h.state.Status = err.Error()
			return
		}
	}
	h.state.Status = "Key binding written"
}

func (h *hub) addMacro() {
	name := h.macroName.Text()
	if name == "" {
		name = fmt.Sprintf("Macro %d", len(h.state.Macros)+1)
	}
	m := hidkb.Macro{
		Name:  name,
		Value: len(h.state.Macros),
		Content: []hidkb.MacroEvent{
			{Name: "KeyA", HID: hidkb.LookupHID("KeyA"), Up: false},
			{Name: "KeyA", HID: hidkb.LookupHID("KeyA"), Up: true, DelayTime: 30},
		},
	}
	h.state.Macros = append(h.state.Macros, m)
	if h.dev != nil {
		if err := h.dev.ApplyMacros(h.state.Macros); err != nil {
			h.state.Status = err.Error()
			return
		}
	}
	h.state.Status = "Macro added"
}

func (h *hub) addSnap() {
	k1, k2 := h.snapKey1.Text(), h.snapKey2.Text()
	if k1 == "" || k2 == "" {
		h.state.Status = "enter two key codes (e.g. KeyA KeyD)"
		return
	}
	h.state.SnapTap = append(h.state.SnapTap, hidkb.SnapTapPair{Key1: k1, Key2: k2, Type: 0})
	h.state.SnapEnabled = true
	if h.dev != nil {
		if err := h.dev.ApplyKeyBindings(h.state.Bindings, h.state.SnapTap); err != nil {
			h.state.Status = err.Error()
			return
		}
	}
	h.state.Status = "Snap Tap pair saved"
}

func (h *hub) uploadTFT() {
	if err := h.requireDev(); err != nil {
		h.state.Status = err.Error()
		return
	}
	c := h.state.Lighting.Color
	frame := hidkb.SolidTFT(color.RGBA{R: c[0], G: c[1], B: c[2], A: 255})
	if err := h.dev.ApplyTFTFrame(0, frame); err != nil {
		h.state.Status = "TFT: " + err.Error()
		return
	}
	h.state.Status = "TFT frame uploaded (slot 0)"
}

func (h *hub) sideNav(gtx layout.Context) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			paint.FillShape(gtx.Ops, rgb(0x1A1D26), clip.Rect{Max: gtx.Constraints.Min}.Op())
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(160)
			gtx.Constraints.Max.X = gtx.Dp(160)
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						t := material.H6(h.theme, "Layer")
						t.Color = rgb(0xF2EDE6)
						return t.Layout(gtx)
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					children := make([]layout.FlexChild, 0, 6)
					for i := 0; i < 6; i++ {
						i := i
						children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return h.navItem(gtx, i, model.Page(i).String())
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
				}),
			)
		}),
	)
}

func (h *hub) navItem(gtx layout.Context, i int, label string) layout.Dimensions {
	btn := material.Button(h.theme, &h.nav[i], label)
	btn.Background = rgb(0x1A1D26)
	btn.Color = rgb(0xB8B2A8)
	if h.state.Page == model.Page(i) {
		btn.Background = rgb(0x2A3140)
		btn.Color = rgb(0xF2EDE6)
	}
	btn.Inset = layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(12), Right: unit.Dp(12)}
	return btn.Layout(gtx)
}

func (h *hub) statusBar(gtx layout.Context) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			defer clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Dp(48))}.Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, rgb(0x161920))
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, gtx.Dp(48))}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(16), Right: unit.Dp(16), Top: unit.Dp(8), Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						msg := h.state.Status
						if h.state.Connected {
							msg = h.state.Device + " — " + h.state.Status
						}
						l := material.Body1(h.theme, msg)
						l.Color = rgb(0xC9C3B8)
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						label := "Connect"
						if h.state.Connected {
							label = "Disconnect"
						}
						b := material.Button(h.theme, &h.connectBtn, label)
						b.Background = rgb(0xC45C26)
						b.Color = rgb(0xFFF8F2)
						return b.Layout(gtx)
					}),
				)
			})
		}),
	)
}

func (h *hub) page(gtx layout.Context) layout.Dimensions {
	return layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		switch h.state.Page {
		case model.PageLighting:
			return h.pageLighting(gtx)
		case model.PageKeys:
			return h.pageKeys(gtx)
		case model.PageMacros:
			return h.pageMacros(gtx)
		case model.PageSnapTap:
			return h.pageSnap(gtx)
		case model.PageProfiles:
			return h.pageProfiles(gtx)
		case model.PageTFT:
			return h.pageTFT(gtx)
		default:
			return layout.Dimensions{}
		}
	})
}

func (h *hub) pageLighting(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			t := material.H5(h.theme, "Lighting")
			t.Color = rgb(0xF2EDE6)
			return t.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return h.wrapModes(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return h.picker.layout(gtx, h.theme)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(h.label(fmt.Sprintf("Brightness %d%%", h.state.Lighting.Brightness))),
				layout.Rigid(material.Slider(h.theme, &h.bri).Layout),
				layout.Rigid(h.label(fmt.Sprintf("Speed %d%%", h.state.Lighting.Rate))),
				layout.Rigid(material.Slider(h.theme, &h.rate).Layout),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Spacing: layout.SpaceStart}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := material.Button(h.theme, &h.applyBtn, "Apply")
					b.Background = rgb(0xC45C26)
					return b.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := material.Button(h.theme, &h.offBtn, "Off")
					b.Background = rgb(0x2A3140)
					return b.Layout(gtx)
				}),
			)
		}),
	)
}

func (h *hub) wrapModes(gtx layout.Context) layout.Dimensions {
	var children []layout.FlexChild
	for i, e := range h.state.Effects {
		i, e := i, e
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: unit.Dp(6), Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				b := material.Button(h.theme, &h.modes[i], e.Name)
				b.Background = rgb(0x2A3140)
				b.Color = rgb(0xE8E2D8)
				b.TextSize = unit.Sp(12)
				if h.state.Lighting.EffectID == e.EffectID {
					b.Background = rgb(0xC45C26)
				}
				return b.Layout(gtx)
			})
		}))
	}
	// simple wrapping via nested flex rows of ~4
	rows := []layout.FlexChild{}
	for i := 0; i < len(children); i += 4 {
		end := i + 4
		if end > len(children) {
			end = len(children)
		}
		chunk := children[i:end]
		rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx, chunk...)
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (h *hub) pageKeys(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			t := material.H5(h.theme, "Keys")
			t.Color = rgb(0xF2EDE6)
			return t.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := material.Button(h.theme, &h.layerBase, "Base")
					if !h.state.FNLayer {
						b.Background = rgb(0xC45C26)
					} else {
						b.Background = rgb(0x2A3140)
					}
					return b.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := material.Button(h.theme, &h.layerFN, "FN")
					if h.state.FNLayer {
						b.Background = rgb(0xC45C26)
					} else {
						b.Background = rgb(0x2A3140)
					}
					return b.Layout(gtx)
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Flexed(1, h.drawKeyboard),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			sel := "none"
			if h.state.SelectedKey >= 0 {
				sel = h.state.Keys[h.state.SelectedKey].Code
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(h.label("Selected: "+sel+" →")),
				layout.Rigid(h.editor(&h.assignEd)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := material.Button(h.theme, &h.assignBtn, "Write")
					b.Background = rgb(0xC45C26)
					return b.Layout(gtx)
				}),
			)
		}),
	)
}

func (h *hub) drawKeyboard(gtx layout.Context) layout.Dimensions {
	max := gtx.Constraints.Max
	if max.X == 0 || max.Y == 0 {
		return layout.Dimensions{}
	}
	defer clip.UniformRRect(image.Rectangle{Max: max}, 8).Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, rgb(0x1A1D26))

	for i, k := range h.state.Keys {
		x := int(float32(max.X) * k.X / 100)
		y := int(float32(max.Y) * k.Y / 100)
		w := int(float32(max.X) * k.W / 100)
		hgt := int(float32(max.Y) * k.H / 100)
		if w < 8 {
			w = 8
		}
		if hgt < 8 {
			hgt = 8
		}
		r := image.Rect(x, y, x+w, y+hgt).Inset(2)
		col := rgb(0x2A3140)
		if i == h.state.SelectedKey {
			col = rgb(0xC45C26)
		}
		stack := op.Offset(image.Pt(r.Min.X, r.Min.Y)).Push(gtx.Ops)
		sz := image.Pt(r.Dx(), r.Dy())
		cgtx := gtx
		cgtx.Constraints = layout.Exact(sz)
		func() {
			defer clip.UniformRRect(image.Rectangle{Max: sz}, 3).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, col)
			_ = h.keyClicks[i].Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					l := material.Label(h.theme, unit.Sp(10), k.Label)
					l.Color = rgb(0xE8E2D8)
					l.Alignment = text.Middle
					return l.Layout(gtx)
				})
			})
		}()
		stack.Pop()
	}
	return layout.Dimensions{Size: max}
}

func (h *hub) pageMacros(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			t := material.H5(h.theme, "Macros")
			t.Color = rgb(0xF2EDE6)
			return t.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(h.label(fmt.Sprintf("%d macros (slots 0-9). New macros send a sample KeyA tap.", len(h.state.Macros)))),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(h.editor(&h.macroName)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := material.Button(h.theme, &h.macroAdd, "Add + Upload")
					b.Background = rgb(0xC45C26)
					return b.Layout(gtx)
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			var rows []layout.FlexChild
			for _, m := range h.state.Macros {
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
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			t := material.H5(h.theme, "Snap Tap")
			t.Color = rgb(0xF2EDE6)
			return t.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(h.label("Pair two keys (Web Lab codes). Written into the key matrix.")),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(h.label("Key1")),
				layout.Rigid(h.editor(&h.snapKey1)),
				layout.Rigid(h.label("Key2")),
				layout.Rigid(h.editor(&h.snapKey2)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					b := material.Button(h.theme, &h.snapAdd, "Add pair")
					b.Background = rgb(0xC45C26)
					return b.Layout(gtx)
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			var rows []layout.FlexChild
			for i, p := range h.state.SnapTap {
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
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			t := material.H5(h.theme, "Profiles")
			t.Color = rgb(0xF2EDE6)
			return t.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(h.label(fmt.Sprintf("Active: Profile %d", h.state.Profile+1))),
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
		if int(h.state.Profile) == i {
			b.Background = rgb(0xC45C26)
		} else {
			b.Background = rgb(0x2A3140)
		}
		return b.Layout(gtx)
	}
}

func (h *hub) pageTFT(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			t := material.H5(h.theme, "TFT")
			t.Color = rgb(0xF2EDE6)
			return t.Layout(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
		layout.Rigid(h.label(fmt.Sprintf("Display %dx%d — uploads a solid color frame using current lighting RGB.", hidkb.TFTWidth, hidkb.TFTHeight))),
		layout.Rigid(h.label("Protocol is best-effort (Web Lab TFTFlag; cmd 36 probe).")),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			b := material.Button(h.theme, &h.tftBtn, "Upload solid frame")
			b.Background = rgb(0xC45C26)
			return b.Layout(gtx)
		}),
	)
}

func (h *hub) label(s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := material.Body1(h.theme, s)
		l.Color = rgb(0xC9C3B8)
		return layout.Inset{Right: unit.Dp(8), Bottom: unit.Dp(4)}.Layout(gtx, l.Layout)
	}
}

func (h *hub) editor(e *widget.Editor) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Dp(72)
		border := widget.Border{Color: rgb(0x3A4150), CornerRadius: unit.Dp(4), Width: unit.Dp(1)}
		return border.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(6)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				ed := material.Editor(h.theme, e, "")
				ed.Color = rgb(0xF2EDE6)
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
