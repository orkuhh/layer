package hidkb

import "time"

// transport moves HID report bytes. Framing, timing, and report-ID policy
// live on Device; adapters only exchange buffers with the OS (or a fake).
type transport interface {
	SendFeature(payload []byte) error
	GetFeature(reportID byte, size int) ([]byte, error)
	SendOutput(payload []byte) error
	Read(timeout time.Duration) ([]byte, error)
	Close() error
}
