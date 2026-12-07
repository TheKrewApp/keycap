// Package keys says which physical key a Hyprland bind is on. Hyprland matches
// a keysym bind against the first layout of the keyboard (us here, and in most
// setups), so a keysym name is looked up in the US layout; a code:NN bind names
// the key itself. Keys are Linux evdev codes (KEY_* in input-event-codes.h).
package keys

import "strings"

// byName maps a keysym name, lower case, to the key that types it on a US
// keyboard: unshifted and shifted symbols alike (SUPER+SHIFT+exclam is the 1 key).
var byName = map[string]int{}

// Label is the short name a key is drawn with when the layout gives none.
var Label = map[int]string{}

func add(code int, label string, names ...string) {
	if label != "" {
		Label[code] = label
	}
	for _, n := range names {
		byName[strings.ToLower(n)] = code
	}
}

func init() {
	add(1, "Esc", "Escape")
	digits := "1234567890"
	shifted := []string{"exclam", "at", "numbersign", "dollar", "percent", "asciicircum", "ampersand", "asterisk", "parenleft", "parenright"}
	for i, d := range digits {
		add(2+i, string(d), string(d), shifted[i])
	}
	add(12, "-", "minus", "underscore")
	add(13, "=", "equal", "plus")
	add(14, "⌫", "BackSpace")
	add(15, "Tab", "Tab", "ISO_Left_Tab")
	for i, c := range "QWERTYUIOP" {
		add(16+i, string(c), string(c))
	}
	add(26, "[", "bracketleft", "braceleft")
	add(27, "]", "bracketright", "braceright")
	add(28, "Enter", "Return")
	add(29, "Ctrl", "Control_L")
	for i, c := range "ASDFGHJKL" {
		add(30+i, string(c), string(c))
	}
	add(39, ";", "semicolon", "colon")
	add(40, "'", "apostrophe", "quotedbl")
	add(41, "`", "grave", "asciitilde")
	add(42, "Shift", "Shift_L")
	add(43, "\\", "backslash", "bar")
	for i, c := range "ZXCVBNM" {
		add(44+i, string(c), string(c))
	}
	add(51, ",", "comma", "less")
	add(52, ".", "period", "greater")
	add(53, "/", "slash", "question")
	add(54, "Shift", "Shift_R")
	add(55, "*", "KP_Multiply")
	add(56, "Alt", "Alt_L")
	add(57, "Space", "space")
	add(58, "Caps", "Caps_Lock")
	for i := 0; i < 10; i++ {
		f := "F" + itoa(i+1)
		add(59+i, f, f)
	}
	add(69, "Num", "Num_Lock")
	add(70, "ScrLk", "Scroll_Lock")
	kp := map[int][2]string{71: {"7", "KP_7"}, 72: {"8", "KP_8"}, 73: {"9", "KP_9"}, 74: {"-", "KP_Subtract"},
		75: {"4", "KP_4"}, 76: {"5", "KP_5"}, 77: {"6", "KP_6"}, 78: {"+", "KP_Add"},
		79: {"1", "KP_1"}, 80: {"2", "KP_2"}, 81: {"3", "KP_3"}, 82: {"0", "KP_0"}, 83: {".", "KP_Decimal"}}
	for code, l := range kp {
		add(code, l[0], l[1])
	}
	add(86, "<>") // the ISO key beside left Shift: no keysym name of its own (on us it types < >)
	add(87, "F11", "F11")
	add(88, "F12", "F12")
	add(96, "Enter", "KP_Enter")
	add(97, "Ctrl", "Control_R")
	add(98, "/", "KP_Divide")
	add(99, "PrtSc", "Print", "Sys_Req")
	add(100, "Alt", "Alt_R", "ISO_Level3_Shift")
	add(102, "Home", "Home")
	add(103, "↑", "Up")
	add(104, "PgUp", "Prior", "Page_Up")
	add(105, "←", "Left")
	add(106, "→", "Right")
	add(107, "End", "End")
	add(108, "↓", "Down")
	add(109, "PgDn", "Next", "Page_Down")
	add(110, "Ins", "Insert")
	add(111, "Del", "Delete")
	add(113, "Mute", "XF86AudioMute")
	add(114, "Vol−", "XF86AudioLowerVolume")
	add(115, "Vol+", "XF86AudioRaiseVolume")
	add(116, "Power", "XF86PowerOff")
	add(117, "=", "KP_Equal")
	add(119, "Pause", "Pause", "Break")
	add(125, "Super", "Super_L")
	add(126, "Super", "Super_R")
	add(127, "Menu", "Menu")
	add(140, "Calc", "XF86Calculator")
	add(163, "Next", "XF86AudioNext")
	add(164, "Play", "XF86AudioPlay")
	add(165, "Prev", "XF86AudioPrev")
	add(166, "Stop", "XF86AudioStop")
	for i := 0; i < 12; i++ {
		f := "F" + itoa(i+13)
		add(183+i, f, f)
	}
	add(201, "Pause", "XF86AudioPause")
	add(224, "Bri−", "XF86MonBrightnessDown")
	add(225, "Bri+", "XF86MonBrightnessUp")
	add(228, "Kbd", "XF86KbdLightOnOff")
	add(229, "Kbd−", "XF86KbdBrightnessDown")
	add(230, "Kbd+", "XF86KbdBrightnessUp")
	add(248, "Mic", "XF86AudioMicMute")
	add(530, "Pad", "XF86TouchpadToggle")
	add(531, "Pad on", "XF86TouchpadOn")
	add(532, "Pad off", "XF86TouchpadOff")
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

// Code is the key a bind is on: its XKB keycode when it has one (code:NN), else
// its keysym looked up in the US layout, case ignored as Hyprland ignores it.
// ok is false for a key not known here: it is then listed apart, not lost.
func Code(keysym string, xkbKeycode int) (code int, ok bool) {
	if xkbKeycode > 8 {
		return xkbKeycode - 8, true
	}
	code, ok = byName[strings.ToLower(keysym)]
	return code, ok
}

// Mouse says whether a bind's key is a mouse button or the wheel, which no key
// on a keyboard is.
func Mouse(keysym string) bool {
	k := strings.ToLower(keysym)
	return strings.HasPrefix(k, "mouse:") || strings.HasPrefix(k, "mouse_")
}
