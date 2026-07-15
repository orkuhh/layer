package hidkb

import (
	"fmt"
	"sync"
	"time"

	hid "github.com/sstallion/go-hid"
)

// Device is an open Onionite control interface.
type Device struct {
	dev      *hid.Device
	mu       sync.Mutex
	delay    time.Duration
	path     string
	info     Info
	reportID byte
}

// Info describes a discovered HID interface.
type Info struct {
	Path         string
	VendorID     uint16
	ProductID    uint16
	UsagePage    uint16
	Usage        uint16
	InterfaceNbr int
	Product      string
	Manufacturer string
}

func init() {
	_ = hid.Init()
}

// List returns all matching Onionite HID interfaces.
func List() ([]Info, error) {
	var out []Info
	err := hid.Enumerate(VendorID, 0, func(info *hid.DeviceInfo) error {
		if info.ProductID != ProductID && info.ProductID != DonglePID {
			return nil
		}
		out = append(out, Info{
			Path:         info.Path,
			VendorID:     info.VendorID,
			ProductID:    info.ProductID,
			UsagePage:    info.UsagePage,
			Usage:        info.Usage,
			InterfaceNbr: info.InterfaceNbr,
			Product:      info.ProductStr,
			Manufacturer: info.MfrStr,
		})
		return nil
	})
	return out, err
}

// OpenControl opens the write interface (FF01/01) for the wired keyboard.
func OpenControl() (*Device, error) {
	infos, err := List()
	if err != nil {
		return nil, err
	}
	var path string
	var meta Info
	for _, i := range infos {
		if i.ProductID == ProductID && i.UsagePage == UsagePageSet && i.Usage == UsageSet {
			path = i.Path
			meta = i
			break
		}
	}
	if path == "" {
		for _, i := range infos {
			if i.ProductID == ProductID && i.UsagePage == UsagePageSet {
				path = i.Path
				meta = i
				break
			}
		}
	}
	if path == "" {
		return nil, fmt.Errorf("onionite control interface not found (is Web Lab connected?)")
	}
	dev, err := hid.OpenPath(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return &Device{
		dev:      dev,
		delay:    35 * time.Millisecond,
		path:     path,
		info:     meta,
		reportID: 7,
	}, nil
}

// OpenPath opens a specific HID path.
func OpenPath(path string) (*Device, error) {
	dev, err := hid.OpenPath(path)
	if err != nil {
		return nil, err
	}
	return &Device{dev: dev, delay: 35 * time.Millisecond, path: path, reportID: 7}, nil
}

// Close releases the device.
func (d *Device) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.dev == nil {
		return nil
	}
	err := d.dev.Close()
	d.dev = nil
	return err
}

// Info returns discovery metadata.
func (d *Device) Info() Info {
	return d.info
}

// Path returns the OS device path.
func (d *Device) Path() string {
	return d.path
}

func (d *Device) sleep() {
	time.Sleep(d.delay)
}

func (d *Device) sendFeature(payload []byte) error {
	// FF01/01 report ID 7 has Report Count 255. Pad/truncate to that size.
	data := make([]byte, FeatureReportDataSize)
	copy(data, payload)
	buf := make([]byte, 1+FeatureReportDataSize)
	buf[0] = d.reportID
	copy(buf[1:], data)
	_, err := d.dev.SendFeatureReport(buf)
	return err
}

// sendOutput tries an HID output report. Web Lab CommonKeyboard uses sendReport(FeatureId, AA…).
// On Windows many Onionite collections reject WriteFile; callers should fall back to feature reports.
func (d *Device) sendOutput(payload []byte) error {
	candidates := [][]byte{
		append([]byte{d.reportID}, payload...),
		append([]byte{0}, payload...),
		payload,
	}
	var last error
	for _, buf := range candidates {
		_, err := d.dev.SendOutputReport(buf)
		if err == nil {
			return nil
		}
		last = err
		_, err = d.dev.Write(buf)
		if err == nil {
			return nil
		}
		last = err
	}
	return last
}

// sendFramed sends a 64-byte AA command body via output report, falling back to feature report.
func (d *Device) sendFramed(body []byte) error {
	if err := d.sendOutput(body); err == nil {
		return nil
	}
	return d.sendFeature(body)
}

// StartSetting sends a framed 0xAA command (CommonKeyboard StartSetting2Device).
func (d *Device) StartSetting(cmd byte, length uint16, address uint16, payload []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.startSettingLocked(cmd, length, address, payload)
}

func (d *Device) startSettingLocked(cmd byte, length uint16, address uint16, payload []byte) error {
	body := make([]byte, ReportSize)
	body[0] = Magic
	body[1] = cmd
	body[2] = byte(length)
	body[3] = byte(address)
	body[4] = byte(address >> 8)
	if len(payload) > 0 {
		n := len(payload)
		if n > PayloadMax {
			n = PayloadMax
		}
		copy(body[PayloadOffset:PayloadOffset+n], payload[:n])
	}
	if err := d.sendFramed(body); err != nil {
		return fmt.Errorf("cmd %d: %w", cmd, err)
	}
	d.sleep()
	return nil
}

// FinishSetting sends Web Lab FinishSetting2Device (AA 02 …) via feature report.
func (d *Device) FinishSetting() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	body := make([]byte, ReportSize)
	body[0] = Magic
	body[1] = CmdFinish
	if err := d.sendFeature(body); err != nil {
		return err
	}
	d.sleep()
	return nil
}

// BeginWrite starts a bulk write session (command 48).
func (d *Device) BeginWrite() error {
	return d.StartSetting(CmdBeginWrite, PayloadMax, 0, nil)
}

// EndWrite ends a bulk write session (command 49).
func (d *Device) EndWrite() error {
	return d.StartSetting(CmdEndWrite, PayloadMax, 0, nil)
}

// WriteChunks sends payload in 56-byte chunks with the given command.
func (d *Device) WriteChunks(cmd byte, data []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.startSettingLocked(CmdBeginWrite, PayloadMax, 0, nil); err != nil {
		return err
	}
	for off := 0; off < len(data); {
		n := PayloadMax
		if off+n > len(data) {
			n = len(data) - off
		}
		chunk := make([]byte, PayloadMax)
		copy(chunk, data[off:off+n])
		if err := d.startSettingLocked(cmd, uint16(n), uint16(off), chunk); err != nil {
			return err
		}
		off += n
	}
	return d.startSettingLocked(CmdEndWrite, PayloadMax, 0, nil)
}

// SendRawFeature sends an arbitrary feature payload (without adding 0xAA framing).
func (d *Device) SendRawFeature(payload []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.sendFeature(payload); err != nil {
		return err
	}
	d.sleep()
	return nil
}
