package hidkb

import "fmt"

// ProfileIndex is 0..2 for Onionite's three hardware profiles.
type ProfileIndex int

// ChangeProfile selects a hardware profile (1-based in firmware: profile+1).
func (d *Device) ChangeProfile(idx ProfileIndex) error {
	if idx < 0 || idx > 2 {
		return fmt.Errorf("profile index must be 0..2")
	}
	buf := make([]byte, FeatureReportDataSize)
	buf[0] = 1
	buf[1] = byte(idx + 1)
	return d.SendRawFeature(buf)
}

// ReadCommand issues command 16 (init/read) as a smoke test.
func (d *Device) ReadCommand() error {
	return d.StartSetting(CmdRead, PayloadMax, 0, nil)
}

// RequestLightingRead issues command 18 before a feature get (when supported).
func (d *Device) RequestLightingRead() error {
	return d.StartSetting(CmdReadLight, 1, 0, nil)
}

// GetProfileData requests profile bytes (Web Lab getProfleData: Buffer[1]=130, Buffer[2]=profile+1).
func (d *Device) GetProfileData(idx ProfileIndex) ([]byte, error) {
	buf := make([]byte, FeatureReportDataSize)
	buf[1] = 130
	buf[2] = byte(idx + 1)
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.sendFeature(buf); err != nil {
		return nil, err
	}
	d.sleep()
	out := make([]byte, 1+FeatureReportDataSize)
	out[0] = d.reportID
	n, err := d.dev.GetFeatureReport(out)
	if err != nil {
		return nil, err
	}
	if n < 1 {
		return nil, fmt.Errorf("empty profile report")
	}
	// Strip report ID; return data bytes (Web Lab W[1..]).
	return out[1:n], nil
}
