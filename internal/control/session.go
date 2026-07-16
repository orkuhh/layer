package control

import (
	"fmt"
	"image/color"

	"github.com/orkuhh/layer/internal/hidkb"
	"github.com/orkuhh/layer/internal/keymap"
)

// Session owns connection lifecycle and draft keyboard state.
type Session struct {
	open Opener
	dev  Device

	Connected  bool
	DeviceName string
	Status     string
	Page       Page

	Lighting hidkb.Lighting
	Effects  []hidkb.Effect

	Profile     hidkb.ProfileIndex
	Bindings    []hidkb.KeyBinding
	FNBindings  []hidkb.KeyBinding
	FNLayer     bool
	SelectedKey int
	Macros      []hidkb.Macro
	SnapTap     []hidkb.SnapTapPair
	SnapEnabled bool
	Keys        []keymap.Key
}

// New returns a disconnected session with default draft state.
func New(open Opener) *Session {
	if open == nil {
		open = DefaultOpener()
	}
	s := &Session{
		open:    open,
		Page:    PageLighting,
		Effects: hidkb.OnioniteEffects(),
		Lighting: hidkb.Lighting{
			Mode:       "solid",
			Brightness: 100,
			Rate:       100,
			Color:      [3]byte{255, 60, 40},
		},
		Keys:        keymap.All(),
		SelectedKey: -1,
		Status:      "Disconnected",
	}
	for _, k := range s.Keys {
		s.Bindings = append(s.Bindings, hidkb.KeyBinding{
			Code: k.Code, Group: hidkb.GroupKey, Function: k.Code, HID: hidkb.LookupHID(k.Code),
		})
	}
	return s
}

// Connect opens the device. Draft lighting is unchanged until Apply.
func (s *Session) Connect() error {
	if s.dev != nil {
		return nil
	}
	dev, err := s.open()
	if err != nil {
		s.Status = err.Error()
		return err
	}
	s.dev = dev
	s.Connected = true
	info := dev.Info()
	s.DeviceName = fmt.Sprintf("%s (%04X:%04X)", info.Product, hidkb.VendorID, hidkb.ProductID)
	if info.Product == "" || s.DeviceName == " ()" {
		s.DeviceName = "Onionite WL USB"
	}
	s.Status = "Connected — close Web Lab if writes fail"
	return nil
}

// Disconnect closes the device.
func (s *Session) Disconnect() {
	if s.dev == nil {
		return
	}
	_ = s.dev.Close()
	s.dev = nil
	s.Connected = false
	s.DeviceName = ""
	s.Status = "Disconnected"
}

func (s *Session) requireDev() error {
	if s.dev == nil {
		return fmt.Errorf("not connected")
	}
	return nil
}

// ApplyLighting writes the draft lighting to the device.
func (s *Session) ApplyLighting() error {
	if err := s.requireDev(); err != nil {
		s.Status = err.Error()
		return err
	}
	if err := s.dev.ApplyLighting(s.Lighting); err != nil {
		s.Status = err.Error()
		return err
	}
	s.Status = "Lighting applied"
	return nil
}

// SetOff turns LEDs off on the device.
func (s *Session) SetOff() error {
	if err := s.requireDev(); err != nil {
		s.Status = err.Error()
		return err
	}
	if err := s.dev.SetOff(); err != nil {
		s.Status = err.Error()
		return err
	}
	s.Status = "LEDs off"
	return nil
}

// ChangeProfile switches the active hardware profile.
func (s *Session) ChangeProfile(idx hidkb.ProfileIndex) error {
	if err := s.requireDev(); err != nil {
		s.Status = err.Error()
		return err
	}
	if err := s.dev.ChangeProfile(idx); err != nil {
		s.Status = err.Error()
		return err
	}
	s.Profile = idx
	s.Status = fmt.Sprintf("Profile %d", idx+1)
	return nil
}

// WriteSelectedBinding writes the selected key's assignment.
func (s *Session) WriteSelectedBinding(function string) error {
	if err := s.requireDev(); err != nil {
		s.Status = err.Error()
		return err
	}
	if s.SelectedKey < 0 || s.SelectedKey >= len(s.Keys) {
		s.Status = "select a key"
		return fmt.Errorf("select a key")
	}
	code := s.Keys[s.SelectedKey].Code
	b := hidkb.KeyBinding{Code: code, Group: hidkb.GroupKey, Function: function, HID: hidkb.LookupHID(function)}
	if s.FNLayer {
		found := false
		for i := range s.FNBindings {
			if s.FNBindings[i].Code == code {
				s.FNBindings[i] = b
				found = true
				break
			}
		}
		if !found {
			s.FNBindings = append(s.FNBindings, b)
		}
		if err := s.dev.ApplyFNBindings(s.FNBindings); err != nil {
			s.Status = err.Error()
			return err
		}
	} else {
		for i := range s.Bindings {
			if s.Bindings[i].Code == code {
				s.Bindings[i] = b
				break
			}
		}
		if err := s.dev.ApplyKeyBindings(s.Bindings, s.SnapTap); err != nil {
			s.Status = err.Error()
			return err
		}
	}
	s.Status = "Key binding written"
	return nil
}

// AddMacro appends a sample macro and uploads when connected.
func (s *Session) AddMacro(name string) error {
	if name == "" {
		name = fmt.Sprintf("Macro %d", len(s.Macros)+1)
	}
	m := hidkb.Macro{
		Name:  name,
		Value: len(s.Macros),
		Content: []hidkb.MacroEvent{
			{Name: "KeyA", HID: hidkb.LookupHID("KeyA"), Up: false},
			{Name: "KeyA", HID: hidkb.LookupHID("KeyA"), Up: true, DelayTime: 30},
		},
	}
	s.Macros = append(s.Macros, m)
	if s.dev != nil {
		if err := s.dev.ApplyMacros(s.Macros); err != nil {
			s.Status = err.Error()
			return err
		}
	}
	s.Status = "Macro added"
	return nil
}

// AddSnapTapPair appends a Snap Tap pair and writes the matrix when connected.
func (s *Session) AddSnapTapPair(key1, key2 string) error {
	if key1 == "" || key2 == "" {
		s.Status = "enter two key codes (e.g. KeyA KeyD)"
		return fmt.Errorf("enter two key codes")
	}
	s.SnapTap = append(s.SnapTap, hidkb.SnapTapPair{Key1: key1, Key2: key2, Type: 0})
	s.SnapEnabled = true
	if s.dev != nil {
		if err := s.dev.ApplyKeyBindings(s.Bindings, s.SnapTap); err != nil {
			s.Status = err.Error()
			return err
		}
	}
	s.Status = "Snap Tap pair saved"
	return nil
}

// UploadSolidTFT uploads a solid TFT frame using the draft lighting color.
func (s *Session) UploadSolidTFT() error {
	if err := s.requireDev(); err != nil {
		s.Status = err.Error()
		return err
	}
	c := s.Lighting.Color
	frame := hidkb.SolidTFT(color.RGBA{R: c[0], G: c[1], B: c[2], A: 255})
	if err := s.dev.ApplyTFTFrame(0, frame); err != nil {
		s.Status = "TFT: " + err.Error()
		return err
	}
	s.Status = "TFT frame uploaded (slot 0)"
	return nil
}

// SetLightingBySlug sets draft lighting from a mode slug and RGB.
func (s *Session) SetLightingBySlug(slug string, color [3]byte, brightness, rate int) {
	if slug == "" {
		slug = "solid"
	}
	s.Lighting = hidkb.Lighting{
		Mode:       slug,
		Brightness: brightness,
		Rate:       rate,
		Color:      color,
	}
}
