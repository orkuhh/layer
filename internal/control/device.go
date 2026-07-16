package control

import (
	"github.com/orkuhh/layer/internal/hidkb"
)

// Device is the HID adapter Session drives. *hidkb.Device satisfies it.
type Device interface {
	Close() error
	Info() hidkb.Info
	Path() string
	GetLighting() (hidkb.Lighting, error)
	ApplyLighting(hidkb.Lighting) error
	SetOff() error
	ChangeProfile(hidkb.ProfileIndex) error
	ApplyKeyBindings(bindings []hidkb.KeyBinding, snap []hidkb.SnapTapPair) error
	ApplyFNBindings(bindings []hidkb.KeyBinding) error
	ApplyMacros(macros []hidkb.Macro) error
	ApplyTFTFrame(slot int, rgb565 []byte) error
}

// Opener opens a control Device.
type Opener func() (Device, error)

// DefaultOpener opens the wired Onionite control interface.
func DefaultOpener() Opener {
	return func() (Device, error) {
		return hidkb.OpenControl()
	}
}
