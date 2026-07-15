package hidkb

import (
	"fmt"
	"time"
)

// SnapTapStatusReport is an input-report event matching Web Lab onDeviceEvent "85,250,7".
type SnapTapStatusReport struct {
	Flag byte
	Raw  []byte
}

// PollSnapTapStatus reads one input report looking for Snap Tap status (55 FA 07 …).
func (d *Device) PollSnapTapStatus(timeout time.Duration) (SnapTapStatusReport, error) {
	var zero SnapTapStatusReport
	d.mu.Lock()
	defer d.mu.Unlock()
	buf := make([]byte, 64)
	n, err := d.dev.ReadWithTimeout(buf, timeout)
	if err != nil {
		return zero, err
	}
	if n < 3 {
		return zero, fmt.Errorf("short input report")
	}
	off := 0
	if buf[0] != 0x55 && n > 3 && buf[1] == 0x55 {
		off = 1
	}
	if buf[off] != 0x55 || buf[off+1] != 0xFA || buf[off+2] != 0x07 {
		return zero, fmt.Errorf("not a snap-tap status report")
	}
	flag := byte(0)
	if off+3 < n {
		flag = buf[off+3]
	}
	return SnapTapStatusReport{Flag: flag, Raw: append([]byte{}, buf[:n]...)}, nil
}

// ApplySnapTapPairs is a convenience wrapper that rewrites the base matrix with Snap Tap pairs.
func (d *Device) ApplySnapTapPairs(bindings []KeyBinding, pairs []SnapTapPair) error {
	if len(pairs) > 20 {
		return fmt.Errorf("Snap Tap supports at most 20 pairs")
	}
	return d.ApplyKeyBindings(bindings, pairs)
}
