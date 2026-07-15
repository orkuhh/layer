package model

import (
	"sync"

	"github.com/orkuhh/layer/internal/hidkb"
	"github.com/orkuhh/layer/internal/keymap"
)

// Page is the active Gio navigation page.
type Page int

const (
	PageLighting Page = iota
	PageKeys
	PageMacros
	PageSnapTap
	PageProfiles
	PageTFT
)

func (p Page) String() string {
	switch p {
	case PageLighting:
		return "Lighting"
	case PageKeys:
		return "Keys"
	case PageMacros:
		return "Macros"
	case PageSnapTap:
		return "Snap Tap"
	case PageProfiles:
		return "Profiles"
	case PageTFT:
		return "TFT"
	default:
		return "?"
	}
}

// State is the in-memory app/device state.
type State struct {
	mu sync.Mutex

	Connected bool
	Device    string
	Status    string
	Page      Page

	Lighting hidkb.Lighting
	Effects  []hidkb.Effect

	Profile      hidkb.ProfileIndex
	Bindings     []hidkb.KeyBinding
	FNBindings   []hidkb.KeyBinding
	FNLayer      bool
	SelectedKey  int
	Macros       []hidkb.Macro
	SnapTap      []hidkb.SnapTapPair
	SnapEnabled  bool
	Keys         []keymap.Key
}

// New returns default state.
func New() *State {
	s := &State{
		Page:    PageLighting,
		Effects: hidkb.OnioniteEffects(),
		Lighting: hidkb.Lighting{
			EffectID:   8,
			Brightness: 100,
			Rate:       100,
			Color:      [3]byte{255, 60, 40},
		},
		Keys:        keymap.All(),
		SelectedKey: -1,
		Status:      "Disconnected",
	}
	// Default identity bindings
	for _, k := range s.Keys {
		s.Bindings = append(s.Bindings, hidkb.KeyBinding{
			Code: k.Code, Group: hidkb.GroupKey, Function: k.Code, HID: hidkb.LookupHID(k.Code),
		})
	}
	return s
}

func (s *State) WithLock(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn()
}
