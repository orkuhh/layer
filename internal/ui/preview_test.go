package ui

import (
	"testing"
	"time"

	"github.com/orkuhh/layer/internal/control"
	"github.com/orkuhh/layer/internal/hidkb"
)

func TestWrap01HugePhase(t *testing.T) {
	done := make(chan struct{})
	go func() {
		_ = wrap01(float32(-1.75e9 * 0.35))
		_ = wrap01(float32(1.75e9))
		_ = wrap01(-0.25)
		_ = wrap01(1.25)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("wrap01 hung on large phase")
	}
	if got := wrap01(-0.25); got < 0 || got >= 1 {
		t.Fatalf("wrap01(-0.25)=%v", got)
	}
	if got := wrap01(1.25); got < 0 || got >= 1 {
		t.Fatalf("wrap01(1.25)=%v", got)
	}
}

func TestPreviewLEDAllModes(t *testing.T) {
	h := &hub{session: control.New(nil)}
	h.picker.setRGB(255, 60, 40)
	keys := h.session.Keys
	if len(keys) == 0 {
		t.Fatal("no keys")
	}
	modes := []string{"solid"}
	for _, e := range hidkb.OnioniteEffects() {
		modes = append(modes, e.Slug)
	}
	times := []float64{0, 1.25, 60, 1.75e9}
	for _, mode := range modes {
		h.session.Lighting.Mode = mode
		h.session.Lighting.Brightness = 100
		h.session.Lighting.Rate = 100
		for _, tt := range times {
			for i, key := range keys {
				led := h.previewLED(i, key, tt, 1.0)
				_ = mixRGB(rgb(0x161A22), led, 0.42)
			}
		}
	}
}

func TestPreviewLEDAfterZeroLightingRead(t *testing.T) {
	h := &hub{session: control.New(nil)}
	h.picker.setRGB(0, 0, 0)
	h.session.Lighting.Mode = "wave"
	h.session.Lighting.Brightness = 100
	h.session.Lighting.Rate = 100
	for i, key := range h.session.Keys {
		led := h.previewLED(i, key, 1.25, 0.8)
		_ = mixRGB(rgb(0x161A22), led, 0.42)
	}
}
