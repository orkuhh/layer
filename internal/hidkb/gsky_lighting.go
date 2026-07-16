package hidkb

import (
	"fmt"

	"github.com/orkuhh/layer/internal/keymap"
)

// applyLightingGsky patches the FeatureId=7 GSKY profile buffer and writes it back
// (StyleName GK843WIRELESSUS — Onionite).
func (d *Device) applyLightingGsky(l Lighting) error {
	e, ok := effectBySlug(l.Mode)
	if !ok {
		return errUnknownMode(l.Mode)
	}
	prof, err := d.GetProfileData(0)
	if err != nil {
		return err
	}
	buf := patchGskyLighting(prof, e, l)
	if err := d.sendRawFeature(buf); err != nil {
		return fmt.Errorf("gsky lighting: %w", err)
	}
	return nil
}

func patchGskyLighting(prof []byte, e Effect, l Lighting) []byte {
	buf := make([]byte, FeatureReportDataSize)
	copy(buf, prof)
	// Drop getProfleData command echo (130, profile) so it is not left in the lighting buffer.
	if len(buf) > 2 && buf[1] == 130 {
		buf[1] = 0
		buf[2] = 0
	}

	S := int(e.HidEffectID)
	buf[0] = 2
	buf[8] = e.HidEffectID
	bri := byte((4*l.Brightness + 99) / 100)
	if bri > 4 {
		bri = 4
	}
	rate := byte(5 - (4*l.Rate)/100)
	if 9+S < len(buf) {
		buf[9+S] = bri
	}
	if 23+S < len(buf) {
		buf[23+S] = rate
	}
	if 37+S < len(buf) {
		if l.MultiColor {
			buf[37+S] = 8
		} else {
			buf[37+S] = 0
		}
	}
	dir := byte(0)
	dirs := []byte{0, 3, 1, 2}
	if l.Angle >= 0 && l.Angle < len(dirs) {
		dir = dirs[l.Angle]
	}
	dirByte := 51
	if e.Slug == "spiral-wave" {
		dirByte = 83
		if l.Angle == 0 {
			dir = 1
		} else {
			dir = 0
		}
	}
	if dirByte < len(buf) {
		buf[dirByte] = dir
	}
	if 82 < len(buf) {
		if e.Slug == "breathing" {
			buf[82] = 0
		} else {
			buf[82] = 8
		}
	}
	if 52 < len(buf) {
		if e.Slug == "custom" {
			buf[52] = byte(l.CustomIndex + 1)
		} else {
			buf[52] = 0
		}
	}
	colors := l.CustomColors
	if len(colors) == 0 {
		colors = [][3]byte{l.Color}
	}
	for i, c := range colors {
		if i >= 8 {
			break
		}
		if 58+i < len(buf) {
			buf[58+i] = c[0]
		}
		if 66+i < len(buf) {
			buf[66+i] = c[1]
		}
		if 74+i < len(buf) {
			buf[74+i] = c[2]
		}
	}
	return buf
}

func (d *Device) applyCustomLighting(l Lighting) error {
	mode := l
	mode.Mode = "custom"
	if err := d.applyLightingGsky(mode); err != nil {
		return err
	}
	return d.applyCustomColors(l.CustomIndex, l.KeyMappingColor)
}

func (d *Device) applyCustomColors(slot int, colors []KeyColor) error {
	if slot < 0 || slot > 4 {
		return fmt.Errorf("custom slot must be 0..4")
	}
	planes := make([]byte, 512)
	for _, kc := range colors {
		idx := keymap.IndexOf(kc.Code)
		if idx < 0 || idx >= 96 {
			continue
		}
		planes[idx] = kc.Color[0]
		planes[96+idx] = kc.Color[1]
		planes[192+idx] = kc.Color[2]
	}
	profile := byte(1)
	for part := 0; part < 2; part++ {
		buf := make([]byte, 256)
		buf[0] = 10
		buf[1] = profile
		buf[2] = byte(slot + 1)
		buf[3] = byte(part + 1)
		off := part * 96 * 2
		for i := 0; i < 192; i++ {
			if off+i < len(planes) {
				buf[7+i] = planes[off+i]
			}
		}
		if err := d.sendRawFeature(buf); err != nil {
			return err
		}
	}
	return nil
}
