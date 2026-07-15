package keymap

// Key is one physical key on the Onionite TKL.
type Key struct {
	Index int
	Code  string
	Label string
	Row   int
	Col   int
	X     float32 // 0-100 layout percent
	Y     float32
	W     float32
	H     float32
}

// Codes is the Web Lab keyMapping order for GK843WIRELESSUS (Onionite StyleName).
// Index in this slice is the firmware matrix / LED index.
var Codes = []string{
	"Escape", "F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12",
	"PrintScreen", "ScrollLock", "Pause",
	"Backquote", "Digit1", "Digit2", "Digit3", "Digit4", "Digit5", "Digit6", "Digit7", "Digit8", "Digit9", "Digit0", "Minus", "Equal", "Backspace",
	"Insert", "Home", "PageUp",
	"Tab", "KeyQ", "KeyW", "KeyE", "KeyR", "KeyT", "KeyY", "KeyU", "KeyI", "KeyO", "KeyP", "BracketLeft", "BracketRight", "Backslash",
	"Delete", "End", "PageDown",
	"CapsLock", "KeyA", "KeyS", "KeyD", "KeyF", "KeyG", "KeyH", "KeyJ", "KeyK", "KeyL", "Semicolon", "Quote", "Enter",
	"ShiftLeft", "KeyZ", "KeyX", "KeyC", "KeyV", "KeyB", "KeyN", "KeyM", "Comma", "Period", "Slash", "ShiftRight", "ArrowUp",
	"ControlLeft", "MetaLeft", "AltLeft", "Space", "AltRight", "Custom_Fnkey", "Menu", "ControlRight",
	"ArrowLeft", "ArrowDown", "ArrowRight",
}

// Layout percents from Web Lab ItemCss for GK843WIRELESSUS (left, top, width, height).
var layoutCSS = [][4]float32{
	{3.7, 8.5, 3.5, 8.9}, {14.1, 8.5, 3.5, 8.9}, {19.2, 8.5, 3.5, 8.9}, {24.4, 8.5, 3.5, 8.9}, {29.6, 8.5, 3.5, 8.9},
	{37.4, 8.5, 3.5, 8.9}, {42.6, 8.5, 3.5, 8.9}, {47.7, 8.5, 3.5, 8.9}, {52.9, 8.5, 3.5, 8.9},
	{60.5, 8.5, 3.5, 8.9}, {65.7, 8.5, 3.5, 8.9}, {70.8, 8.5, 3.5, 8.9}, {76.1, 8.5, 3.5, 8.9},
	{82.4, 8.5, 3.5, 8.9}, {87.4, 8.5, 3.5, 8.9}, {92.6, 8.5, 3.5, 8.9},
	{3.7, 23.3, 3.5, 8.9}, {8.9, 23.3, 3.5, 8.9}, {14.1, 23.3, 3.5, 8.9}, {19.2, 23.3, 3.5, 8.9}, {24.4, 23.3, 3.5, 8.9},
	{29.6, 23.3, 3.5, 8.9}, {34.8, 23.3, 3.5, 8.9}, {39.9, 23.3, 3.5, 8.9}, {45.1, 23.3, 3.5, 8.9}, {50.2, 23.3, 3.5, 8.9},
	{55.4, 23.3, 3.5, 8.9}, {60.7, 23.3, 3.5, 8.9}, {65.9, 23.3, 3.5, 8.9}, {70.9, 23.3, 8.9, 8.9},
	{82.4, 23.3, 3.5, 8.9}, {87.4, 23.3, 3.5, 8.9}, {92.6, 23.3, 3.5, 8.9},
	{3.7, 35.6, 6.3, 8.9}, {11.5, 35.6, 3.5, 8.9}, {16.7, 35.6, 3.5, 8.9}, {21.9, 35.6, 3.5, 8.9}, {27.0, 35.6, 3.5, 8.9},
	{32.1, 35.6, 3.5, 8.9}, {37.3, 35.6, 3.5, 8.9}, {42.2, 35.6, 3.5, 8.9}, {47.7, 35.6, 3.5, 8.9}, {52.9, 35.6, 3.5, 8.9},
	{58.0, 35.6, 3.5, 8.9}, {63.3, 35.6, 3.5, 8.9}, {68.5, 35.6, 3.5, 8.9}, {73.4, 35.6, 6.2, 8.9},
	{82.4, 35.6, 3.5, 8.9}, {87.4, 35.6, 3.5, 8.9}, {92.6, 35.6, 3.5, 8.9},
	{3.7, 47.2, 7.5, 8.9}, {12.9, 47.2, 3.5, 8.9}, {18.0, 47.2, 3.5, 8.9}, {23.1, 47.2, 3.5, 8.9}, {28.3, 47.2, 3.5, 8.9},
	{33.5, 47.2, 3.5, 8.9}, {38.6, 47.2, 3.5, 8.9}, {43.8, 47.2, 3.5, 8.9}, {49.0, 47.2, 3.5, 8.9}, {54.1, 47.2, 3.5, 8.9},
	{59.3, 47.2, 3.5, 8.9}, {64.6, 47.2, 3.5, 8.9}, {69.6, 47.2, 10.1, 8.9},
	{3.7, 59.5, 9.7, 8.9}, {15.4, 59.5, 3.5, 8.9}, {20.6, 59.5, 3.5, 8.9}, {25.7, 59.5, 3.5, 8.9}, {30.9, 59.5, 3.5, 8.9},
	{36.1, 59.5, 3.5, 8.9}, {41.2, 59.5, 3.5, 8.9}, {46.5, 59.5, 3.5, 8.9}, {51.6, 59.5, 3.5, 8.9}, {56.9, 59.5, 3.5, 8.9},
	{62.1, 59.5, 3.5, 8.9}, {67.3, 59.5, 12.8, 8.9}, {87.4, 59.5, 3.5, 8.9},
	{3.7, 71.2, 5.0, 8.9}, {10.1, 71.2, 5.0, 8.9}, {16.5, 71.2, 5.0, 8.9}, {22.8, 71.2, 31.0, 8.9},
	{55.4, 71.2, 5.0, 8.9}, {61.8, 71.2, 5.0, 8.9}, {68.3, 71.2, 5.0, 8.9}, {74.7, 71.2, 5.0, 8.9},
	{82.4, 71.2, 3.5, 8.9}, {87.4, 71.2, 3.5, 8.9}, {92.6, 71.2, 3.5, 8.9},
}

var shortLabels = map[string]string{
	"Escape": "Esc", "PrintScreen": "Prt", "ScrollLock": "Scr", "Pause": "Pse",
	"Backquote": "`", "Minus": "-", "Equal": "=", "Backspace": "Bksp",
	"Insert": "Ins", "PageUp": "PgUp", "PageDown": "PgDn", "Delete": "Del",
	"BracketLeft": "[", "BracketRight": "]", "Backslash": "\\",
	"CapsLock": "Caps", "Semicolon": ";", "Quote": "'", "Enter": "Enter",
	"ShiftLeft": "Shift", "ShiftRight": "Shift", "Comma": ",", "Period": ".", "Slash": "/",
	"ControlLeft": "Ctrl", "ControlRight": "Ctrl", "MetaLeft": "Win", "AltLeft": "Alt", "AltRight": "Alt",
	"Custom_Fnkey": "Fn", "Menu": "Menu", "Space": "Space",
	"ArrowUp": "↑", "ArrowDown": "↓", "ArrowLeft": "←", "ArrowRight": "→",
}

// All returns the full key list with layout.
func All() []Key {
	out := make([]Key, len(Codes))
	for i, code := range Codes {
		label := shortLabels[code]
		if label == "" {
			switch {
			case len(code) > 3 && code[:3] == "Key":
				label = code[3:]
			case len(code) > 5 && code[:5] == "Digit":
				label = code[5:]
			case len(code) > 1 && code[0] == 'F':
				label = code
			default:
				label = code
			}
		}
		var x, y, w, h float32
		if i < len(layoutCSS) {
			x, y, w, h = layoutCSS[i][0], layoutCSS[i][1], layoutCSS[i][2], layoutCSS[i][3]
		}
		out[i] = Key{Index: i, Code: code, Label: label, X: x, Y: y, W: w, H: h}
	}
	return out
}

// IndexOf returns the matrix index for a Web Lab key code.
func IndexOf(code string) int {
	for i, c := range Codes {
		if c == code {
			return i
		}
	}
	return -1
}
