// Package keys says which physical key a Hyprland bind is on. Hyprland matches
// a keysym bind against the first layout of the keyboard (us here, and in most
// setups), so a keysym name is looked up in the US layout; a code:NN bind names
// the key itself. Keys are Linux evdev codes (KEY_* in input-event-codes.h).
package keys

import (
	"slices"
	"strings"
)

// byName maps a keysym name, lower case, to the keys that type it on a US
// keyboard (pc+us+inet(evdev), as Hyprland's first layout), the usual one first.
// Shifted symbols go to their key too (SUPER+SHIFT+exclam is drawn on the 1 key).
var byName = map[string][]int{}

// labelOwner is, for each label, the key a combination names by it: the lowest
// of the keys that share it (the row's 1, not the keypad's; the left Ctrl).
var labelOwner = map[string]int{}

// Label is the short name a key is drawn with when the layout gives none.
var Label = map[int]string{}

func add(code int, label string, names ...string) {
	if label != "" {
		Label[code] = label
	}
	for _, n := range names {
		n = strings.ToLower(n)
		if !slices.Contains(byName[n], code) {
			byName[n] = append(byName[n], code)
		}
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
	add(51, ",", "comma")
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
	// The keypad: without NumLock (Hyprland matches with no modifier) its keys
	// type KP_Home and so on; the digits need NumLock. Both are its names.
	kp := []struct {
		code        int
		label, n, o string
	}{{71, "7", "KP_7", "KP_Home"}, {72, "8", "KP_8", "KP_Up"}, {73, "9", "KP_9", "KP_Prior"},
		{74, "-", "KP_Subtract", ""}, {75, "4", "KP_4", "KP_Left"}, {76, "5", "KP_5", "KP_Begin"},
		{77, "6", "KP_6", "KP_Right"}, {78, "+", "KP_Add", ""}, {79, "1", "KP_1", "KP_End"},
		{80, "2", "KP_2", "KP_Down"}, {81, "3", "KP_3", "KP_Next"}, {82, "0", "KP_0", "KP_Insert"},
		{83, ".", "KP_Decimal", "KP_Delete"}}
	for _, k := range kp {
		add(k.code, k.label, k.n)
		if k.o != "" {
			add(k.code, "", k.o, strings.Replace(k.o, "Prior", "Page_Up", 1), strings.Replace(k.o, "Next", "Page_Down", 1))
		}
	}
	add(86, "<>", "less", "greater") // the ISO key beside left Shift: < on us (pc's <LSGT>)
	add(52, "", "greater")           // also shifted period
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
	// F13–F24: inet(evdev) has most of them type something else, which is what a
	// bind names; only F19 and F24 type their own names.
	for i := 0; i < 12; i++ {
		add(183+i, "F"+itoa(i+13))
	}
	add(189, "", "F19")
	add(194, "", "F24")
	add(201, "Media ⏸", "XF86AudioPause")
	add(224, "Bri−", "XF86MonBrightnessDown")
	add(225, "Bri+", "XF86MonBrightnessUp")
	add(228, "Kbd", "XF86KbdLightOnOff")
	add(229, "Kbd−", "XF86KbdBrightnessDown")
	add(230, "Kbd+", "XF86KbdBrightnessUp")
	add(248, "Mic", "XF86AudioMicMute")
	add(530, "Pad", "XF86TouchpadToggle")
	add(531, "Pad on", "XF86TouchpadOn")
	add(532, "Pad off", "XF86TouchpadOff")
	// Other keys that type them (laptops send F20–F23 for these through hwdb).
	add(183, "", "XF86Tools")
	for i := 0; i < 5; i++ {
		add(184+i, "", "XF86Launch"+itoa(5+i))
	}
	add(190, "", "XF86AudioMicMute")
	add(191, "", "XF86TouchpadToggle")
	add(192, "", "XF86TouchpadOn")
	add(193, "", "XF86TouchpadOff")
	add(200, "Play", "XF86AudioPlay")
	add(207, "Play", "XF86AudioPlay")
	// More of what laptops and media keyboards have.
	add(217, "Search", "XF86Search")
	add(227, "Display", "XF86Display")
	add(238, "WLAN", "XF86WLAN")
	add(247, "RFKill", "XF86RFKill")
	add(237, "BT", "XF86Bluetooth")
	add(155, "Mail", "XF86Mail")
	add(172, "Web", "XF86HomePage")
	add(144, "Files", "XF86Explorer")
	add(171, "Tools", "XF86Tools")
	add(148, "Launch1", "XF86Launch1")
	add(120, "LaunchA", "XF86LaunchA")
	add(142, "Sleep", "XF86Sleep")
	add(156, "Fav", "XF86Favorites")
	add(226, "Media", "XF86AudioMedia")
	add(161, "Eject", "XF86Eject")
	add(158, "Back", "XF86Back")
	add(159, "Fwd", "XF86Forward")
	add(167, "Rec", "XF86AudioRecord")
	add(157, "PC", "XF86MyComputer")
	add(150, "WWW", "XF86WWW")
	add(374, "Keyboard", "XF86Keyboard")
	for code, l := range Label {
		if o, ok := labelOwner[l]; !ok || code < o {
			labelOwner[l] = code
		}
	}
}

// Names says whether a combination may name the key by its label ("SUPER + ←",
// "SUPER + 1"): not when another key has the label first ("SUPER + KP_1").
func Names(code int) bool {
	l, ok := Label[code]
	return ok && labelOwner[l] == code
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

// Codes are the keys a bind may be on, the usual one first: its XKB keycode
// when it has one (code:NN), else the keys that type its keysym on the US
// layout, case ignored as Hyprland ignores it. None for a key not known here:
// it is then listed apart, not lost.
func Codes(keysym string, xkbKeycode int) []int {
	if xkbKeycode > 8 {
		return []int{xkbKeycode - 8}
	}
	return byName[strings.ToLower(keysym)]
}

// Code is the usual key of Codes.
func Code(keysym string, xkbKeycode int) (int, bool) {
	if cs := Codes(keysym, xkbKeycode); len(cs) > 0 {
		return cs[0], true
	}
	return 0, false
}

// Mouse says whether a bind's key is a mouse button or the wheel, which no key
// on a keyboard is.
func Mouse(keysym string) bool {
	k := strings.ToLower(keysym)
	return strings.HasPrefix(k, "mouse:") || strings.HasPrefix(k, "mouse_")
}
