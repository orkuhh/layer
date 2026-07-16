package hidkb

import (
	"fmt"
	"time"

	hid "github.com/sstallion/go-hid"
)

type hidTransport struct {
	dev *hid.Device
}

func newHIDTransport(dev *hid.Device) *hidTransport {
	return &hidTransport{dev: dev}
}

func (t *hidTransport) SendFeature(payload []byte) error {
	_, err := t.dev.SendFeatureReport(payload)
	return err
}

func (t *hidTransport) GetFeature(reportID byte, size int) ([]byte, error) {
	out := make([]byte, 1+size)
	out[0] = reportID
	n, err := t.dev.GetFeatureReport(out)
	if err != nil {
		return nil, err
	}
	if n < 1 {
		return nil, fmt.Errorf("empty feature report")
	}
	return out[1:n], nil
}

func (t *hidTransport) SendOutput(payload []byte) error {
	if _, err := t.dev.SendOutputReport(payload); err == nil {
		return nil
	}
	_, err := t.dev.Write(payload)
	return err
}

func (t *hidTransport) Read(timeout time.Duration) ([]byte, error) {
	buf := make([]byte, 64)
	n, err := t.dev.ReadWithTimeout(buf, timeout)
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

func (t *hidTransport) Close() error {
	if t.dev == nil {
		return nil
	}
	err := t.dev.Close()
	t.dev = nil
	return err
}
