package hidkb

import "testing"

func TestSolidHidEffectID(t *testing.T) {
	e, ok := effectByID(8)
	if !ok || e.HidEffectID != 5 {
		t.Fatalf("solid hid id: %+v ok=%v", e, ok)
	}
}

func TestScale01to5(t *testing.T) {
	cases := map[int]byte{0: 0, 1: 1, 20: 1, 100: 5, 50: 3}
	for in, want := range cases {
		if got := Scale01to5(in); got != want {
			t.Fatalf("Scale01to5(%d)=%d want %d", in, got, want)
		}
	}
}

func TestKeyAssignAndSnapTap(t *testing.T) {
	data := KeyAssignToData([]KeyBinding{
		{Code: "KeyA", Group: GroupKey, Function: "KeyA", HID: 0x04},
		{Code: "KeyD", Group: GroupKey, Function: "KeyD", HID: 0x07},
	}, false)
	if len(data) != 512 {
		t.Fatalf("len %d", len(data))
	}
	CoverSnapTap(data, []SnapTapPair{{Key1: "KeyA", Key2: "KeyD", Type: 0}})
	found := false
	for i := 0; i < len(data); i += 4 {
		if data[i] == GroupSnapTap {
			found = true
			if data[i+1] != 3 {
				t.Fatalf("snap type byte %d", data[i+1])
			}
		}
	}
	if !found {
		t.Fatal("expected Snap Tap bytes in matrix")
	}
}

func TestMacroToData(t *testing.T) {
	b := MacroToData(Macro{
		Content: []MacroEvent{
			{Name: "KeyA", HID: 0x04, Up: false},
			{Name: "KeyA", HID: 0x04, Up: true, DelayTime: 30},
		},
	})
	if len(b) < 8 {
		t.Fatalf("short macro: %v", b)
	}
	if b[0] != 3 {
		t.Fatalf("header len byte %d", b[0])
	}
}

func TestOnioniteEffectsIncludeCustomAndOff(t *testing.T) {
	effs := OnioniteEffects()
	var hasOff, hasSolid, hasWave bool
	for _, e := range effs {
		switch e.Slug {
		case "off":
			hasOff = true
		case "solid":
			hasSolid = e.HidEffectID == 5
		case "wave":
			hasWave = true
		}
	}
	if !hasOff || !hasWave || !hasSolid {
		t.Fatalf("effects missing off/wave/solid: %+v", effs)
	}
}
