package hidkb

import "fmt"

// applyLightingGsky uses the FeatureId=7 Gsky profile-buffer lighting path
// (StyleName GK843WIRELESSUS — Onionite).
func (d *Device) applyLightingGsky(l Lighting) error {
	e, ok := effectByID(l.EffectID)
	if !ok {
		return errUnknownEffect(l.EffectID)
	}
	prof, err := d.GetProfileData(0)
	if err != nil {
		return err
	}
	buf := make([]byte, FeatureReportDataSize)
	// Web Lab: for (U=1; U<W.length; U++) Buffer[U-1]=W[U]
	// GetProfileData already strips the report ID, so prof[0] is Web Lab W[1].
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
		// Web Lab: Buffer[82] = (value==7 Breathing) ? 0 : 8
		if l.EffectID == 7 {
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
	if err := d.SendRawFeature(buf); err != nil {
		return fmt.Errorf("gsky lighting: %w", err)
	}
	return nil
}

// ApplyLightingGsky is the exported Gsky-only lighting path.
func (d *Device) ApplyLightingGsky(l Lighting) error {
	return d.applyLightingGsky(l)
}
