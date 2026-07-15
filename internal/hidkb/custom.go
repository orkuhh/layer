package hidkb

import (
	"fmt"

	"github.com/orkuhh/layer/internal/keymap"
)

// ApplyCustomColors writes one custom lighting slot (FeatureId=7 createFeatureReport layout).
// Colors are packed as R[0..95], G[96..191], B[192..287] by LED matrix index.
func (d *Device) ApplyCustomColors(slot int, colors []KeyColor, _ []byte) error {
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
	profile := byte(1) // active profile 1-based; ChangeProfile tracks separately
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
		if err := d.SendRawFeature(buf); err != nil {
			return err
		}
	}
	return nil
}
