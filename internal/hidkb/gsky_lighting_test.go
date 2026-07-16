package hidkb

import "testing"

func cannedProfile() []byte {
	prof := make([]byte, FeatureReportDataSize)
	prof[1] = 130
	prof[2] = 1
	prof[8] = 0
	return prof
}

func featureData(payloads [][]byte) [][]byte {
	var out [][]byte
	for _, p := range payloads {
		if len(p) > 1 && p[0] == 7 {
			out = append(out, p[1:])
		}
	}
	return out
}

func TestApplyLightingSolidPatchesBuffer(t *testing.T) {
	d, fake := testDevice(t)
	fake.gets = [][]byte{cannedProfile()}
	err := d.ApplyLighting(Lighting{
		Mode: "solid", Brightness: 100, Rate: 100,
		Color: [3]byte{255, 32, 16},
	})
	if err != nil {
		t.Fatal(err)
	}
	features := featureData(fake.featurePayloads())
	if len(features) < 2 {
		t.Fatalf("want profile request + lighting write, got %d", len(features))
	}
	lit := features[len(features)-1]
	if lit[0] != 2 {
		t.Fatalf("mode byte %d", lit[0])
	}
	if lit[1] != 0 || lit[2] != 0 {
		t.Fatalf("profile echo not cleared: %d %d", lit[1], lit[2])
	}
	if lit[8] != 5 {
		t.Fatalf("HidEffectID %d want 5 (solid)", lit[8])
	}
	if lit[9+5] != 4 {
		t.Fatalf("brightness slot %d want 4", lit[14])
	}
	if lit[58] != 255 || lit[66] != 32 || lit[74] != 16 {
		t.Fatalf("color RGB = %d,%d,%d", lit[58], lit[66], lit[74])
	}
}

func TestApplyLightingOffUsesSolidZeroBrightness(t *testing.T) {
	d, fake := testDevice(t)
	fake.gets = [][]byte{cannedProfile()}
	if err := d.SetOff(); err != nil {
		t.Fatal(err)
	}
	features := featureData(fake.featurePayloads())
	lit := features[len(features)-1]
	if lit[8] != 5 {
		t.Fatalf("off should write solid hid id, got %d", lit[8])
	}
	if lit[9+5] != 0 {
		t.Fatalf("off brightness %d want 0", lit[14])
	}
}

func TestApplyLightingCustomUploadsPlanes(t *testing.T) {
	d, fake := testDevice(t)
	fake.gets = [][]byte{cannedProfile()}
	err := d.ApplyLighting(Lighting{
		Mode:        "custom",
		Brightness:  100,
		Rate:        100,
		CustomIndex: 0,
		KeyMappingColor: []KeyColor{
			{Code: "KeyA", Color: [3]byte{10, 20, 30}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	features := featureData(fake.featurePayloads())
	// profile request + mode write + 2 plane parts
	if len(features) < 4 {
		t.Fatalf("want ≥4 feature reports, got %d", len(features))
	}
	mode := features[len(features)-3]
	if mode[8] != 14 {
		t.Fatalf("custom HidEffectID %d want 14", mode[8])
	}
	part1 := features[len(features)-2]
	part2 := features[len(features)-1]
	if part1[0] != 10 || part2[0] != 10 {
		t.Fatalf("plane markers %d %d", part1[0], part2[0])
	}
	if part1[2] != 1 || part1[3] != 1 {
		t.Fatalf("part1 slot/part = %d/%d", part1[2], part1[3])
	}
	if part2[3] != 2 {
		t.Fatalf("part2 part byte %d", part2[3])
	}
	// KeyA index in keymap — verify red plane got a non-zero write somewhere in part1
	found := false
	for i := 7; i < 7+192; i++ {
		if part1[i] != 0 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected KeyA color in custom plane part1")
	}
}
