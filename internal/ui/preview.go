package ui

import (
	"image/color"
	"math"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/orkuhh/layer/internal/control"
	"github.com/orkuhh/layer/internal/keymap"
)

// previewOrigin keeps animation phases small (relative clock).
var previewOrigin = time.Now()

func (h *hub) drawLightingPreview(gtx layout.Context) layout.Dimensions {
	mode := h.session.Lighting.Mode
	if h.session.Page == control.PageLighting && mode != "off" {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(33 * time.Millisecond)})
	}

	t := time.Since(previewOrigin).Seconds()
	speed := float64(h.session.Lighting.Rate) / 100
	if speed < 0.05 {
		speed = 0.05
	}

	return layoutKeyboard(gtx, h.theme, h.session.Keys, keyboardOpts{
		background: rgb(0x07090E),
		caseRadius: unit.Dp(14),
		inset:      unit.Dp(6),
		gap:        unit.Dp(2),
		minSize:    8,
		skipSmall:  true,
	}, func(i int, key keymap.Key) keyStyle {
		led := h.previewLED(i, key, t, speed)
		cap := mixRGB(rgb(0x161A22), led, 0.42)
		glow := color.NRGBA{R: led.R, G: led.G, B: led.B, A: 110}
		if led.A < 40 {
			glow.A = 0
			cap = rgb(0x161A22)
		}
		return keyStyle{
			Fill:      cap,
			Label:     color.NRGBA{R: 230, G: 234, B: 240, A: 70},
			LabelSize: unit.Sp(7),
			Radius:    unit.Dp(4),
			Glow:      glow,
		}
	})
}

func (h *hub) previewLED(index int, key keymap.Key, t, speed float64) color.NRGBA {
	mode := h.session.Lighting.Mode
	bri := float64(h.session.Lighting.Brightness) / 100
	if mode == "off" || bri <= 0 {
		return color.NRGBA{A: 0}
	}

	px := float64(key.X) / 100
	py := float64(key.Y) / 100
	base := h.picker.rgb()
	hue, sat, val := h.picker.hue, float64(h.picker.sat), float64(h.picker.val)
	if sat < 0.5 {
		sat = 0.85
	}
	if val < 0.55 {
		val = 0.9
	}

	intensity := 1.0
	switch mode {
	case "solid":
	case "breathing":
		intensity = 0.18 + 0.82*(0.5+0.5*math.Sin(t*speed*math.Pi*2))
	case "wave", "sine-wave", "river":
		phase := px*2.2 - t*speed*1.6
		hue = wrap01(hue + float32(frac(phase)*0.35))
		intensity = 0.45 + 0.55*(0.5+0.5*math.Sin(phase*math.Pi*2))
		base = hsvToRGB(hue, float32(sat), float32(val))
	case "spiral-wave":
		cx, cy := px-0.45, py-0.5
		ang := math.Atan2(cy, cx)/(2*math.Pi) + 0.5
		rad := math.Hypot(cx, cy)
		hue = wrap01(hue + float32(frac(ang+rad*1.4-t*speed)))
		intensity = 0.4 + 0.6*(0.5+0.5*math.Sin((rad*4-t*speed*3)*math.Pi))
		base = hsvToRGB(hue, float32(sat), float32(val))
	case "color-cycle":
		hue = wrap01(float32(frac(t * speed * 0.35)))
		base = hsvToRGB(hue, float32(sat), float32(val))
	case "random", "star", "rain":
		cell := math.Floor(t * speed * 3)
		n := hash01(index*97 + int(cell)*13)
		hue = wrap01(float32(n))
		intensity = 0.25 + 0.75*hash01(index*31+int(cell)*7)
		base = hsvToRGB(hue, float32(sat), float32(val))
	case "footprint", "ripples", "trigger", "color-discharge":
		cx, cy := 0.42, 0.55
		dist := math.Hypot(px-cx, py-cy)
		ring := frac(dist*3.2 - t*speed*1.8)
		pulse := math.Exp(-math.Pow((ring-0.35)*5, 2))
		intensity = 0.12 + 0.88*pulse
		if mode == "footprint" || mode == "trigger" {
			base = hsvToRGB(wrap01(hue+float32(dist)*0.2), float32(sat), float32(val))
		}
	case "custom":
		found := false
		for _, kc := range h.session.Lighting.KeyMappingColor {
			if kc.Code == key.Code {
				base = kc.Color
				found = true
				break
			}
		}
		if !found {
			intensity = 0.15
		}
	default:
		hue = wrap01(hue + float32(px)*0.7)
		base = hsvToRGB(hue, float32(sat), float32(val))
	}

	if intensity < 0 {
		intensity = 0
	}
	if intensity > 1 {
		intensity = 1
	}
	intensity *= bri
	return color.NRGBA{
		R: uint8(float64(base[0]) * intensity),
		G: uint8(float64(base[1]) * intensity),
		B: uint8(float64(base[2]) * intensity),
		A: 255,
	}
}

func wrap01(v float32) float32 {
	return float32(frac(float64(v)))
}

func frac(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	f := math.Mod(v, 1)
	if f < 0 {
		f += 1
	}
	return f
}

func hash01(n int) float64 {
	x := uint32(n) * 1103515245
	x = (x ^ (x >> 16)) * 2246822519
	return float64(x%1000) / 999
}

func mixRGB(a, b color.NRGBA, t float64) color.NRGBA {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return color.NRGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: 255,
	}
}
