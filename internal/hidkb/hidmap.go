package hidkb

// LookupHID returns the USB HID usage for a Web Lab key code / name.
func LookupHID(code string) byte {
	if v, ok := hidTable[code]; ok {
		return v
	}
	return 0
}

func LookupMouse(name string) (scroll, hid byte) {
	switch name {
	case "Left Click":
		return 1, 1
	case "Right Click":
		return 1, 2
	case "Scroll Click":
		return 1, 4
	case "Back Key":
		return 1, 8
	case "Forward Key":
		return 1, 16
	case "Scrollup":
		return 3, 1
	case "Scrolldown":
		return 3, 255
	}
	return 1, 0
}

func LookupMedia(name string) (lo, hi byte) {
	switch name {
	case "Media Player":
		return 131, 1
	case "Play/Pause":
		return 205, 0
	case "Next":
		return 181, 0
	case "Previous":
		return 182, 0
	case "Stop":
		return 183, 0
	case "Mute":
		return 226, 0
	case "Volume +":
		return 233, 0
	case "Volume -":
		return 234, 0
	}
	return 0, 0
}

func LookupSystem(name string) (lo, hi byte) {
	switch name {
	case "Calculator":
		return 146, 1
	case "E_Mail":
		return 138, 1
	case "My PC":
		return 148, 1
	case "WWW_HOME":
		return 35, 2
	case "Explorer":
		return 8, 8
	}
	return 0, 0
}

// Standard HID keyboard usages (page 0x07) keyed by Web Lab codes.
var hidTable = map[string]byte{
	"Escape": 0x29, "F1": 0x3A, "F2": 0x3B, "F3": 0x3C, "F4": 0x3D,
	"F5": 0x3E, "F6": 0x3F, "F7": 0x40, "F8": 0x41, "F9": 0x42,
	"F10": 0x43, "F11": 0x44, "F12": 0x45,
	"PrintScreen": 0x46, "ScrollLock": 0x47, "Pause": 0x48,
	"Backquote": 0x35, "Digit1": 0x1E, "Digit2": 0x1F, "Digit3": 0x20, "Digit4": 0x21,
	"Digit5": 0x22, "Digit6": 0x23, "Digit7": 0x24, "Digit8": 0x25, "Digit9": 0x26, "Digit0": 0x27,
	"Minus": 0x2D, "Equal": 0x2E, "Backspace": 0x2A,
	"Insert": 0x49, "Home": 0x4A, "PageUp": 0x4B,
	"Tab": 0x2B, "KeyQ": 0x14, "KeyW": 0x1A, "KeyE": 0x08, "KeyR": 0x15, "KeyT": 0x17,
	"KeyY": 0x1C, "KeyU": 0x18, "KeyI": 0x0C, "KeyO": 0x12, "KeyP": 0x13,
	"BracketLeft": 0x2F, "BracketRight": 0x30, "Backslash": 0x31,
	"Delete": 0x4C, "End": 0x4D, "PageDown": 0x4E,
	"CapsLock": 0x39, "KeyA": 0x04, "KeyS": 0x16, "KeyD": 0x07, "KeyF": 0x09, "KeyG": 0x0A,
	"KeyH": 0x0B, "KeyJ": 0x0D, "KeyK": 0x0E, "KeyL": 0x0F, "Semicolon": 0x33, "Quote": 0x34, "Enter": 0x28,
	"ShiftLeft": 0xE1, "KeyZ": 0x1D, "KeyX": 0x1B, "KeyC": 0x06, "KeyV": 0x19, "KeyB": 0x05,
	"KeyN": 0x11, "KeyM": 0x10, "Comma": 0x36, "Period": 0x37, "Slash": 0x38, "ShiftRight": 0xE5,
	"ArrowUp": 0x52, "ControlLeft": 0xE0, "MetaLeft": 0xE3, "AltLeft": 0xE2, "Space": 0x2C,
	"AltRight": 0xE6, "Custom_Fnkey": 0xAF, "Menu": 0x65, "ControlRight": 0xE4,
	"ArrowLeft": 0x50, "ArrowDown": 0x51, "ArrowRight": 0x4F,
}
