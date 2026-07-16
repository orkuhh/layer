package hidkb

import (
	"testing"
)

func testDevice(t *testing.T) (*Device, *fakeTransport) {
	t.Helper()
	fake := newFakeTransport()
	d := newDevice(fake, Info{}, "")
	d.delay = 0
	return d, fake
}

func framedBodies(outputs [][]byte) [][]byte {
	var bodies [][]byte
	for _, o := range outputs {
		if len(o) >= 1+ReportSize && o[0] == 7 {
			bodies = append(bodies, o[1:1+ReportSize])
		}
	}
	return bodies
}

func TestWriteSessionKeyBindings(t *testing.T) {
	d, fake := testDevice(t)
	err := d.ApplyKeyBindings([]KeyBinding{
		{Code: "KeyA", Group: GroupKey, Function: "KeyA", HID: 0x04},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	bodies := framedBodies(fake.outputPayloads())
	if len(bodies) < 3 {
		t.Fatalf("expected begin + chunks + end, got %d frames", len(bodies))
	}
	if bodies[0][0] != Magic || bodies[0][1] != CmdBeginWrite {
		t.Fatalf("begin frame: %v", bodies[0][:5])
	}
	last := bodies[len(bodies)-1]
	if last[0] != Magic || last[1] != CmdEndWrite {
		t.Fatalf("end frame: %v", last[:5])
	}
	var keyChunks int
	for _, b := range bodies[1 : len(bodies)-1] {
		if b[1] != CmdWriteKeys {
			t.Fatalf("unexpected cmd %d in key session", b[1])
		}
		addr := uint16(b[3]) | uint16(b[4])<<8
		if addr%PayloadMax != 0 {
			t.Fatalf("unaligned address %d", addr)
		}
		keyChunks++
	}
	want := (512 + PayloadMax - 1) / PayloadMax
	if keyChunks != want {
		t.Fatalf("key chunks %d want %d", keyChunks, want)
	}
}

func TestWriteSessionTFTHeaderAndOffset(t *testing.T) {
	d, fake := testDevice(t)
	frame := make([]byte, PayloadMax+10)
	frame[0] = 0xAB
	if err := d.ApplyTFTFrame(2, frame); err != nil {
		t.Fatal(err)
	}
	bodies := framedBodies(fake.outputPayloads())
	if len(bodies) < 4 {
		t.Fatalf("expected begin, header, data, end; got %d", len(bodies))
	}
	if bodies[0][1] != CmdBeginWrite {
		t.Fatalf("missing begin: %v", bodies[0][:5])
	}
	header := bodies[1]
	if header[1] != cmdTFT {
		t.Fatalf("header cmd %d", header[1])
	}
	addr0 := uint16(header[3]) | uint16(header[4])<<8
	if addr0 != 0 {
		t.Fatalf("header address %d want 0", addr0)
	}
	if header[PayloadOffset] != 2 {
		t.Fatalf("slot byte %d want 2", header[PayloadOffset])
	}
	data := bodies[2]
	if data[1] != cmdTFT {
		t.Fatalf("data cmd %d", data[1])
	}
	addr := uint16(data[3]) | uint16(data[4])<<8
	if addr != PayloadMax {
		t.Fatalf("data address %d want %d", addr, PayloadMax)
	}
	if data[PayloadOffset] != 0xAB {
		t.Fatalf("data payload[0]=%02x", data[PayloadOffset])
	}
	if bodies[len(bodies)-1][1] != CmdEndWrite {
		t.Fatalf("missing end")
	}
}
