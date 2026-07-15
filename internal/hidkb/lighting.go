package hidkb

import "fmt"

// Effect describes a lighting mode from Web Lab.
type Effect struct {
	EffectID    int
	HidEffectID byte
	Passive     bool
	DirType     string // "", "UpDown", "LeftRight"
	Name        string
	Slug        string
}

// Effects is the GSKY / GK843WIRELESSUS LEDType table (FeatureId=7).
// Onionite StyleName is GK843WIRELESSUS; LightingData EffectIDs match this table,
// NOT the CommonKeyboard/HFDKB HidEffectID map (where Solid was 1).
var Effects = []Effect{
	{0, 0, false, "", "Wave", "wave"},
	{1, 6, false, "", "Spiral Wave", "spiral-wave"},
	{2, 2, false, "", "Random", "random"},
	{3, 7, false, "", "Star", "star"},
	{4, 4, true, "", "Footprint", "footprint"},
	{5, 8, false, "", "River", "river"},
	{6, 1, false, "", "Color Cycle", "color-cycle"},
	{7, 3, false, "", "Breathing", "breathing"},
	{8, 5, false, "", "Solid", "solid"},
	{9, 9, true, "", "Ripples", "ripples"},
	{10, 10, true, "", "Trigger", "trigger"},
	{11, 11, true, "", "Color Discharge", "color-discharge"},
	{12, 12, false, "", "Sine Wave", "sine-wave"},
	{13, 13, false, "", "Rain", "rain"},
	{19, 14, false, "", "Custom", "custom"},
	{20, 0, false, "", "LED Off", "off"}, // UI helper; firmware uses effect slot 0 / bri 0
}

// OnioniteLightingEffectIDs is deviceInfo.LightingData for DPKB_ONIONITE_87_ANSI_WL.
var OnioniteLightingEffectIDs = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 19}

func effectByID(id int) (Effect, bool) {
	for _, e := range Effects {
		if e.EffectID == id {
			return e, true
		}
	}
	return Effect{}, false
}

func effectBySlug(slug string) (Effect, bool) {
	for _, e := range Effects {
		if e.Slug == slug {
			return e, true
		}
	}
	return Effect{}, false
}

// OnioniteEffects returns effects available on this keyboard.
func OnioniteEffects() []Effect {
	out := make([]Effect, 0, len(OnioniteLightingEffectIDs)+1)
	for _, id := range OnioniteLightingEffectIDs {
		if e, ok := effectByID(id); ok {
			out = append(out, e)
		}
	}
	if e, ok := effectBySlug("off"); ok {
		out = append(out, e)
	}
	return out
}

// Lighting is the ApplyLighting parameter set.
type Lighting struct {
	EffectID        int
	Brightness      int // 0-100
	Rate            int // 0-100
	Angle           int // direction index when DirType set
	MultiColor      bool
	Color           [3]byte // R,G,B
	CustomColors    [][3]byte
	KeyMappingColor []KeyColor // for custom mode
	CustomIndex     int
}

// KeyColor is a per-key RGB assignment for custom lighting.
type KeyColor struct {
	Code  string
	Color [3]byte
}

// Scale01to5 maps 0-100 percent to firmware 0-5 (ceil), min 0.
func Scale01to5(pct int) byte {
	if pct <= 0 {
		return 0
	}
	if pct > 100 {
		pct = 100
	}
	v := (pct*5 + 99) / 100
	if v > 5 {
		v = 5
	}
	if v < 1 && pct > 0 {
		v = 1
	}
	return byte(v)
}

func errUnknownEffect(id int) error {
	return fmt.Errorf("unknown lighting effect id: %d", id)
}

// FeatureReportDataSize is the HID report count for FF01/01 report ID 7.
const FeatureReportDataSize = 255

// ApplyLighting sends lighting via the GSKY FeatureId=7 profile-buffer path.
func (d *Device) ApplyLighting(l Lighting) error {
	if l.EffectID == 19 && len(l.KeyMappingColor) > 0 {
		return d.ApplyCustomLighting(l)
	}
	if l.EffectID == 20 {
		// Off: set Solid slot with zero brightness via Gsky buffer.
		return d.applyLightingGsky(Lighting{
			EffectID: 8, Brightness: 0, Rate: 100, Color: l.Color,
		})
	}
	return d.applyLightingGsky(l)
}

// GetLighting reads back lighting from the profile feature buffer when possible.
func (d *Device) GetLighting() (Lighting, error) {
	var zero Lighting
	prof, err := d.GetProfileData(0)
	if err != nil {
		return zero, err
	}
	if len(prof) < 90 {
		return zero, fmt.Errorf("profile data too short")
	}
	// After report ID strip in GetProfileData, byte0 may be mode; byte8 is HidEffectID.
	hidID := byte(0)
	if len(prof) > 8 {
		hidID = prof[8]
	}
	effID := 8
	for _, e := range Effects {
		if e.HidEffectID == hidID && e.EffectID != 20 {
			effID = e.EffectID
			break
		}
	}
	col := [3]byte{}
	if len(prof) > 74 {
		col = [3]byte{prof[58], prof[66], prof[74]}
	}
	return Lighting{
		EffectID:   effID,
		Brightness: 100,
		Rate:       100,
		Color:      col,
	}, nil
}

// ApplyCustomLighting switches to Custom mode then uploads per-key RGB planes.
func (d *Device) ApplyCustomLighting(l Lighting) error {
	mode := l
	mode.EffectID = 19
	if err := d.applyLightingGsky(mode); err != nil {
		return err
	}
	return d.ApplyCustomColors(l.CustomIndex, l.KeyMappingColor, nil)
}

// SetSolid sets a solid RGB color at the given brightness percent.
func (d *Device) SetSolid(r, g, b byte, brightness int) error {
	return d.ApplyLighting(Lighting{
		EffectID:   8,
		Brightness: brightness,
		Rate:       100,
		Color:      [3]byte{r, g, b},
	})
}

// SetOff turns lighting off.
func (d *Device) SetOff() error {
	return d.ApplyLighting(Lighting{
		EffectID:   20,
		Brightness: 0,
		Rate:       100,
	})
}
