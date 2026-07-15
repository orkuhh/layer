package keymap

import "testing"

func TestCodesLength(t *testing.T) {
	if len(Codes) != 87 {
		t.Fatalf("want 87 keys, got %d", len(Codes))
	}
	if len(All()) != 87 {
		t.Fatalf("All() len %d", len(All()))
	}
}

func TestIndexOf(t *testing.T) {
	if IndexOf("KeyA") < 0 {
		t.Fatal("KeyA missing")
	}
	if IndexOf("Nope") != -1 {
		t.Fatal("expected -1")
	}
}
