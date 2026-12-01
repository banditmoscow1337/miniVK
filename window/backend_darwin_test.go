//go:build darwin

package window

import "testing"

func TestDarwinKeyAndModifierTranslation(t *testing.T) {
	cases := []struct {
		macCode uint16
		want    Key
	}{
		{0x00, KeyA},
		{0x01, KeyS},
		{0x02, KeyD},
		{0x03, KeyF},
		{0x04, KeyH},
		{0x06, KeyZ},
		{0x08, KeyC},
		{0x0C, KeyQ},
		{0x0D, KeyW},
		{0x0E, KeyE},
		{0x0F, KeyR},
		{0x10, KeyY},
		{0x12, Key1},
		{0x16, Key6},
		{0x17, Key5},
		{0x1D, Key0},
		{0x1E, KeyRightBracket},
		{0x23, KeyP},
		{0x24, KeyEnter},
		{0x27, KeyApostrophe},
		{0x2D, KeyN},
		{0x30, KeyTab},
		{0x31, KeySpace},
		{0x32, KeyGraveAccent},
		{0x33, KeyBackspace},
		{0x35, KeyEscape},
		{0x39, KeyCapsLock},
		{0x3B, KeyLeftControl},
		{0x3F, KeyUnknown},
		{0x47, KeyNumLock},
		{0x60, KeyF5},
		{0x61, KeyF6},
		{0x64, KeyF8},
		{0x69, KeyPrintScreen},
		{0x6E, KeyMenu},
		{0x6F, KeyF12},
		{0x72, KeyInsert},
		{0x73, KeyHome},
		{0x74, KeyPageUp},
		{0x75, KeyDelete},
		{0x77, KeyEnd},
		{0x79, KeyPageDown},
		{0x7A, KeyF1},
		{0x7B, KeyLeft},
		{0x7C, KeyRight},
		{0x7D, KeyDown},
		{0x7E, KeyUp},
		{0xFF, KeyUnknown},
		{0x100, KeyUnknown},
	}
	for _, tc := range cases {
		if got := translateMacKey(tc.macCode); got != tc.want {
			t.Errorf("translateMacKey(0x%X) = %d, want %d", tc.macCode, got, tc.want)
		}
	}

	flags := uintptr(nsEventModifierFlagShift | nsEventModifierFlagControl | nsEventModifierFlagOption | nsEventModifierFlagCommand | nsEventModifierFlagCapsLock)
	mods := cocoaMods(flags)
	wantMods := ModShift | ModControl | ModAlt | ModSuper | ModCapsLock
	if mods != wantMods {
		t.Fatalf("cocoaMods(0x%X) = 0x%X, want 0x%X", flags, mods, wantMods)
	}
}
