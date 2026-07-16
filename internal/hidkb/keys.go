package hidkb

import (
	"fmt"

	"github.com/orkuhh/layer/internal/keymap"
)

// BindingGroup matches Web Lab KeyAssignToData group values.
const (
	GroupDefault = 0
	GroupKey     = 1
	GroupMouse   = 2
	GroupMacro   = 3
	GroupDisable = 9
	GroupMedia   = 5
	GroupSystem  = 6
	GroupSnapTap = 11 // written into matrix bytes, not a KeyAssign group
)

// KeyBinding is one key assignment.
type KeyBinding struct {
	Code     string // physical key code (keymap.Codes entry)
	Group    int
	Function string // target key code or special name
	Param    int
	Param2   int
	HID      byte // resolved HID usage for group 1
}

// SnapTapPair is one Snap Tap pair.
type SnapTapPair struct {
	Key1 string
	Key2 string
	Type int // 0 firstkey, 1 Key1, 2 Key2, 3 neutral
}

// MacroEvent is one macro step.
type MacroEvent struct {
	KeyCode   int
	Name      string
	DelayTime int // ms before this event (except first)
	Up        bool
	IsMouse   bool
	HID       byte
}

// Macro is a named macro slot.
type Macro struct {
	Name    string
	Value   int // slot id 0-9
	Content []MacroEvent
}

// KeyAssignToData builds the 512-byte normal/FN matrix (4 bytes per key).
func KeyAssignToData(bindings []KeyBinding, fnLayer bool) []byte {
	buf := make([]byte, 512)
	macroSlot := 0
	for _, b := range bindings {
		idx := keymap.IndexOf(b.Code)
		if idx < 0 {
			continue
		}
		off := 4 * idx
		switch b.Group {
		case GroupKey:
			hid := b.HID
			if b.Function == "FN1" || b.Function == "Custom_Fnkey" {
				hid = 175
			}
			if hid == 0 {
				hid = LookupHID(b.Function)
			}
			buf[off+0] = 2
			buf[off+1] = 0
			buf[off+2] = hid
			buf[off+3] = 0
		case GroupMouse:
			scroll, hid := LookupMouse(b.Function)
			buf[off+0] = 1
			buf[off+1] = scroll
			buf[off+2] = hid
			buf[off+3] = 0
		case GroupMacro:
			if macroSlot < 10 {
				buf[off+0] = 6
				buf[off+1] = byte(macroSlot)
				macroSlot++
				switch b.Param {
				case 1:
					buf[off+2] = 1
					buf[off+3] = byte(b.Param2)
				case 2:
					buf[off+2] = 2
				case 3:
					buf[off+2] = 3
				}
			}
		case GroupMedia:
			lo, hi := LookupMedia(b.Function)
			buf[off+0] = 3
			buf[off+1] = lo
			buf[off+2] = hi
			buf[off+3] = 0
		case GroupSystem:
			lo, hi := LookupSystem(b.Function)
			if b.Function == "Explorer" {
				buf[off+0] = 2
			} else {
				buf[off+0] = 3
			}
			buf[off+1] = lo
			buf[off+2] = hi
			buf[off+3] = 0
		case GroupDisable:
			buf[off+0] = 5
			buf[off+1] = 3
		}
		_ = fnLayer
	}
	return buf
}

// CoverSnapTap embeds Snap Tap pairs into an existing matrix buffer.
func CoverSnapTap(buf []byte, pairs []SnapTapPair) {
	hidType := map[int]byte{0: 3, 1: 1, 2: 2, 3: 4}
	for _, p := range pairs {
		i1 := keymap.IndexOf(p.Key1)
		i2 := keymap.IndexOf(p.Key2)
		if i1 < 0 || i2 < 0 {
			continue
		}
		h1 := LookupHID(p.Key1)
		h2 := LookupHID(p.Key2)
		t := hidType[p.Type]
		for _, idx := range []int{i1, i2} {
			off := 4 * idx
			buf[off+0] = GroupSnapTap
			buf[off+1] = t
			buf[off+2] = h1
			buf[off+3] = h2
		}
	}
}

// ApplyKeyBindings writes normal layer bindings (and optional Snap Tap).
func (d *Device) ApplyKeyBindings(bindings []KeyBinding, snap []SnapTapPair) error {
	data := KeyAssignToData(bindings, false)
	if len(snap) > 0 {
		CoverSnapTap(data, snap)
	}
	return d.writeSession(CmdWriteKeys, data)
}

// ApplyFNBindings writes the FN layer.
func (d *Device) ApplyFNBindings(bindings []KeyBinding) error {
	data := KeyAssignToData(bindings, true)
	if len(data) == 0 {
		return fmt.Errorf("empty FN bindings")
	}
	return d.writeSession(CmdWriteFN, data)
}

// MacroToData encodes a macro the way Web Lab MacroToData does.
func MacroToData(m Macro) []byte {
	events := m.Content
	out := make([]byte, 0, 64)
	n := len(events)
	if n == 0 {
		return out
	}
	out = append(out, byte(2*n-1), 0, 0, 0)
	for i, ev := range events {
		if i > 0 {
			delay := ev.DelayTime
			out = append(out, byte(delay), byte(delay>>8), 0)
			var flags byte
			flags |= 1 << 4
			flags |= 1 << 6
			out = append(out, flags)
		}
		var w byte
		if !ev.Up {
			w |= 1 << 7
		}
		w |= 1 << 4
		if !ev.IsMouse {
			w |= 1 << 5
		}
		hid := ev.HID
		if hid == 0 {
			hid = LookupHID(ev.Name)
		}
		out = append(out, 0, 0, hid, w)
	}
	return out
}

// ApplyMacros uploads up to 10 macros (command 37 session).
func (d *Device) ApplyMacros(macros []Macro) error {
	if len(macros) == 0 {
		return nil
	}
	header := make([]byte, 400)
	bodies := make([][]byte, 0, len(macros))
	u := 400
	for i, m := range macros {
		if i >= 10 {
			break
		}
		body := MacroToData(m)
		bodies = append(bodies, body)
		if i > 0 {
			u += len(bodies[i-1])
		}
		header[4*i+0] = byte(u)
		header[4*i+1] = byte(u >> 8)
	}
	payload := append([]byte{}, header...)
	for _, b := range bodies {
		payload = append(payload, b...)
	}
	return d.writeSession(CmdWriteMacro, payload)
}
