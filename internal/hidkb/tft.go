package hidkb

import (
	"fmt"
	"image"
	"image/color"
)

const (
	TFTWidth  = 240
	TFTHeight = 135
	cmdTFT    = 36 // speculative — Web Lab exposes TFTFlag/TFTInfo but no public ApplyTFT opcode for CommonKeyboard
)

// TFTSlot is a frame slot on the Onionite display.
type TFTSlot struct {
	Index int
	Name  string
}

// TFTSlots lists startup/user frame capacity from Web Lab TFTInfo.
var TFTSlots = struct {
	StartupMax int
	UserMax    int
}{StartupMax: 65, UserMax: 141}

// EncodeTFTRGB565 converts an image to RGB565 little-endian bytes sized to the TFT.
func EncodeTFTRGB565(img image.Image) []byte {
	dst := image.NewRGBA(image.Rect(0, 0, TFTWidth, TFTHeight))
	drawScaled(dst, img)
	out := make([]byte, TFTWidth*TFTHeight*2)
	i := 0
	for y := 0; y < TFTHeight; y++ {
		for x := 0; x < TFTWidth; x++ {
			r, g, b, _ := dst.At(x, y).RGBA()
			r5 := uint16((r >> 8) >> 3)
			g6 := uint16((g >> 8) >> 2)
			b5 := uint16((b >> 8) >> 3)
			pix := (r5 << 11) | (g6 << 5) | b5
			out[i] = byte(pix)
			out[i+1] = byte(pix >> 8)
			i += 2
		}
	}
	return out
}

func drawScaled(dst *image.RGBA, src image.Image) {
	sb := src.Bounds()
	db := dst.Bounds()
	for y := db.Min.Y; y < db.Max.Y; y++ {
		for x := db.Min.X; x < db.Max.X; x++ {
			sx := sb.Min.X + (x-db.Min.X)*sb.Dx()/db.Dx()
			sy := sb.Min.Y + (y-db.Min.Y)*sb.Dy()/db.Dy()
			dst.Set(x, y, src.At(sx, sy))
		}
	}
}

// ApplyTFTFrame uploads RGB565 frame bytes using a chunked write session.
// Protocol is best-effort: Web Lab marks TFTFlag for Onionite (240×135) but the
// CommonKeyboard JS dump does not expose a dedicated upload command. Command 36
// is used as a probe; HID may accept packets even if firmware ignores them.
func (d *Device) ApplyTFTFrame(slot int, rgb565 []byte) error {
	if len(rgb565) == 0 {
		return fmt.Errorf("empty TFT frame")
	}
	if slot < 0 {
		return fmt.Errorf("invalid TFT slot")
	}
	header := make([]byte, PayloadMax)
	header[0] = byte(slot)
	if err := d.BeginWrite(); err != nil {
		return err
	}
	if err := d.StartSetting(cmdTFT, uint16(len(header)), 0, header); err != nil {
		_ = d.EndWrite()
		return fmt.Errorf("TFT header: %w", err)
	}
	for off := 0; off < len(rgb565); {
		n := PayloadMax
		if off+n > len(rgb565) {
			n = len(rgb565) - off
		}
		chunk := make([]byte, PayloadMax)
		copy(chunk, rgb565[off:off+n])
		if err := d.StartSetting(cmdTFT, uint16(n), uint16(off+PayloadMax), chunk); err != nil {
			_ = d.EndWrite()
			return fmt.Errorf("TFT chunk @%d: %w", off, err)
		}
		off += n
	}
	return d.EndWrite()
}

// SolidTFT returns a solid-color RGB565 frame.
func SolidTFT(c color.RGBA) []byte {
	img := image.NewRGBA(image.Rect(0, 0, TFTWidth, TFTHeight))
	for y := 0; y < TFTHeight; y++ {
		for x := 0; x < TFTWidth; x++ {
			img.Set(x, y, c)
		}
	}
	return EncodeTFTRGB565(img)
}
