package control

import (
	"testing"

	"github.com/orkuhh/layer/internal/hidkb"
)

type stubDevice struct {
	closed   bool
	lighting hidkb.Lighting
	applied  []hidkb.Lighting
	offCalls int
}

func (s *stubDevice) Close() error { s.closed = true; return nil }
func (s *stubDevice) Info() hidkb.Info {
	return hidkb.Info{Product: "stub"}
}
func (s *stubDevice) Path() string { return "stub" }
func (s *stubDevice) GetLighting() (hidkb.Lighting, error) {
	return s.lighting, nil
}
func (s *stubDevice) ApplyLighting(l hidkb.Lighting) error {
	s.applied = append(s.applied, l)
	return nil
}
func (s *stubDevice) SetOff() error                          { s.offCalls++; return nil }
func (s *stubDevice) ChangeProfile(hidkb.ProfileIndex) error { return nil }
func (s *stubDevice) ApplyKeyBindings([]hidkb.KeyBinding, []hidkb.SnapTapPair) error {
	return nil
}
func (s *stubDevice) ApplyFNBindings([]hidkb.KeyBinding) error { return nil }
func (s *stubDevice) ApplyMacros([]hidkb.Macro) error          { return nil }
func (s *stubDevice) ApplyTFTFrame(int, []byte) error          { return nil }

func TestSessionConnectApplyLighting(t *testing.T) {
	stub := &stubDevice{
		lighting: hidkb.Lighting{Mode: "solid", Brightness: 80, Rate: 50, Color: [3]byte{1, 2, 3}},
	}
	s := New(func() (Device, error) { return stub, nil })
	if err := s.Connect(); err != nil {
		t.Fatal(err)
	}
	// Connect opens only — draft lighting stays at defaults until Apply.
	if !s.Connected || s.Lighting.Brightness != 100 {
		t.Fatalf("connect state: connected=%v bri=%d", s.Connected, s.Lighting.Brightness)
	}
	s.Lighting.Color = [3]byte{9, 8, 7}
	if err := s.ApplyLighting(); err != nil {
		t.Fatal(err)
	}
	if len(stub.applied) != 1 || stub.applied[0].Color != [3]byte{9, 8, 7} {
		t.Fatalf("applied: %+v", stub.applied)
	}
	s.Disconnect()
	if !stub.closed || s.Connected {
		t.Fatal("disconnect failed")
	}
}
