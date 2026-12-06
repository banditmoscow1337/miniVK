package window

import (
	"math"
	"runtime"
	"testing"
	"time"
)

func TestWindowLifecycleAndCallbacks(t *testing.T) {
	app, err := Init(AppConfig{LinuxBackend: BackendHeadless})
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer app.Close()

	// Second Init call should be idempotent.
	if _, err := Init(AppConfig{LinuxBackend: BackendHeadless}); err != nil {
		t.Fatalf("second Init call failed: %v", err)
	}

	if runtime.GOOS == "linux" && app.ActiveBackend() != "headless" {
		t.Fatalf("expected headless backend on linux, got %q", app.ActiveBackend())
	}

	t0 := app.Elapsed()
	time.Sleep(5 * time.Millisecond)
	if t1 := app.Elapsed(); t1 <= t0 {
		t.Fatalf("expected Elapsed to advance: t0=%v t1=%v", t0, t1)
	}

	mon := app.PrimaryMonitor()
	if mon == 0 {
		t.Fatalf("expected non-zero primary monitor handle")
	}
	mode := app.VideoMode(mon)
	if mode.Width <= 0 || mode.Height <= 0 || mode.RefreshRate <= 0 {
		t.Fatalf("unexpected primary video mode: %+v", mode)
	}
	if modes := app.VideoModes(mon); len(modes) == 0 {
		t.Fatalf("expected at least one video mode")
	}

	if _, err := app.NewWindow(Config{Title: "Invalid", Width: 0, Height: -10}); err == nil {
		t.Fatalf("expected error for invalid window dimensions")
	}

	win, err := app.NewWindow(Config{Title: "minivk test", Width: 800, Height: 600})
	if err != nil {
		t.Fatalf("NewWindow failed: %v", err)
	}
	defer win.Destroy()

	if win.Handle() == 0 {
		t.Fatalf("expected non-zero window handle")
	}
	if w, h := win.Size(); w != 800 || h != 600 {
		t.Fatalf("Size = %dx%d, want 800x600", w, h)
	}
	if fw, fh := win.FramebufferSize(); fw <= 0 || fh <= 0 {
		t.Fatalf("expected positive framebuffer size, got %dx%d", fw, fh)
	}

	if win.ShouldClose() {
		t.Fatalf("new window should not be marked ShouldClose")
	}
	win.SetShouldClose(true)
	if !win.ShouldClose() {
		t.Fatalf("expected ShouldClose=true")
	}
	win.SetShouldClose(false)
	if win.ShouldClose() {
		t.Fatalf("expected ShouldClose=false")
	}

	win.SetMonitor(0, 120, 140, 1024, 768, 60)
	if px, py := win.Position(); px != 120 || py != 140 {
		t.Fatalf("Position = (%d, %d), want (120, 140)", px, py)
	}
	if w, h := win.Size(); w != 1024 || h != 768 {
		t.Fatalf("updated Size = %dx%d, want 1024x768", w, h)
	}

	win.SetCursorMode(CursorDisabled)
	if win.CursorMode() != CursorDisabled {
		t.Fatalf("CursorMode = %v, want CursorDisabled", win.CursorMode())
	}
	win.SetCursorMode(CursorNormal)

	var (
		gotFBW, gotFBH     int
		gotKey             Key
		gotAction          Action
		gotMods            Mod
		gotChar            rune
		gotCurX, gotCurY   float64
		gotBtn             MouseButton
		gotBtnAct          Action
		gotScrX, gotScrY   float64
		gotDrop            []string
		gotFocus           bool
		gotFocusSeen       bool
	)

	win.OnFramebufferResize(func(_ *Window, width, height int) {
		gotFBW, gotFBH = width, height
	})
	win.OnKey(func(_ *Window, key Key, _ int, action Action, mods Mod) {
		gotKey, gotAction, gotMods = key, action, mods
	})
	win.OnChar(func(_ *Window, r rune) {
		gotChar = r
	})
	win.OnCursorMove(func(_ *Window, x, y float64) {
		gotCurX, gotCurY = x, y
	})
	win.OnMouseButton(func(_ *Window, button MouseButton, action Action, _ Mod) {
		gotBtn, gotBtnAct = button, action
	})
	win.OnScroll(func(_ *Window, dx, dy float64) {
		gotScrX, gotScrY = dx, dy
	})
	win.OnDrop(func(_ *Window, paths []string) {
		gotDrop = paths
	})
	win.OnFocus(func(_ *Window, focused bool) {
		gotFocus = focused
		gotFocusSeen = true
	})

	win.dispatchFramebufferSize(1920, 1080)
	if gotFBW != 1920 || gotFBH != 1080 {
		t.Fatalf("OnFramebufferResize got %dx%d, want 1920x1080", gotFBW, gotFBH)
	}

	win.dispatchKey(KeyA, 38, Press, ModShift)
	if gotKey != KeyA || gotAction != Press || !gotMods.Has(ModShift) {
		t.Fatalf("OnKey press got (%v, %v, %v)", gotKey, gotAction, gotMods)
	}
	// Repeat detection on duplicate Press
	win.dispatchKey(KeyA, 38, Press, ModShift)
	if gotAction != Repeat {
		t.Fatalf("expected Repeat on duplicate Press, got %v", gotAction)
	}
	win.dispatchKey(KeyA, 38, Release, 0)
	if gotAction != Release {
		t.Fatalf("expected Release, got %v", gotAction)
	}

	win.dispatchChar('Z')
	if gotChar != 'Z' {
		t.Fatalf("OnChar got %q, want 'Z'", gotChar)
	}

	win.dispatchCursorPos(321.5, 654.25)
	if math.Abs(gotCurX-321.5) > 1e-6 || math.Abs(gotCurY-654.25) > 1e-6 {
		t.Fatalf("OnCursorMove got (%f, %f)", gotCurX, gotCurY)
	}
	win.dispatchRelativeCursorDelta(10.5, -4.25)
	if math.Abs(gotCurX-332.0) > 1e-6 || math.Abs(gotCurY-650.0) > 1e-6 {
		t.Fatalf("relative cursor delta got (%f, %f)", gotCurX, gotCurY)
	}

	win.dispatchMouseButton(MouseRight, Press, ModControl)
	if gotBtn != MouseRight || gotBtnAct != Press {
		t.Fatalf("OnMouseButton got (%v, %v)", gotBtn, gotBtnAct)
	}

	win.dispatchScroll(1.5, -2.5)
	if gotScrX != 1.5 || gotScrY != -2.5 {
		t.Fatalf("OnScroll got (%f, %f)", gotScrX, gotScrY)
	}

	win.dispatchDrop([]string{"/tmp/a.txt", "/tmp/b.txt"})
	if len(gotDrop) != 2 || gotDrop[0] != "/tmp/a.txt" {
		t.Fatalf("OnDrop got %v", gotDrop)
	}

	win.dispatchFocus(false)
	if !gotFocusSeen || gotFocus {
		t.Fatalf("OnFocus(false) not dispatched")
	}
	if win.Focused() {
		t.Fatalf("expected Focused() == false")
	}

	exts := app.RequiredVulkanExtensions()
	if len(exts) < 2 || exts[0] != "VK_KHR_surface" {
		t.Fatalf("unexpected RequiredVulkanExtensions: %v", exts)
	}

	app.PollEvents()
	app.WaitEventsTimeout(2 * time.Millisecond)
}

func TestRawMouseDeltaAndFPSKeys(t *testing.T) {
	if KeyLeftShift != 340 || KeyLeftControl != 341 || KeyLeftAlt != 342 {
		t.Fatalf("unexpected modifier key codes: shift=%d ctrl=%d alt=%d", KeyLeftShift, KeyLeftControl, KeyLeftAlt)
	}
	if Key0 != 48 || Key9 != 57 || KeyC != 67 || KeyG != 71 || KeyV != 86 {
		t.Fatalf("unexpected FPS key codes")
	}
	if Mouse4 != MouseButton4 || Mouse5 != MouseButton5 {
		t.Fatalf("side mouse aliases mismatch: Mouse4=%d Mouse5=%d", Mouse4, Mouse5)
	}
	if Mouse4 != 3 || Mouse5 != 4 {
		t.Fatalf("unexpected side mouse buttons: Mouse4=%d Mouse5=%d", Mouse4, Mouse5)
	}

	win := &Window{
		width:    640,
		height:   480,
		focused:  true,
		keyState: make(map[Key]Action),
	}

	var cbDX, cbDY float64
	win.OnRawMouseDelta(func(_ *Window, dx, dy float64) {
		cbDX += dx
		cbDY += dy
	})

	win.SetCursorMode(CursorDisabled)
	win.SetRawMouseMotion(true)
	if !win.RawMouseMotion() {
		t.Fatalf("expected RawMouseMotion() == true")
	}

	win.dispatchRelativeCursorDelta(12.5, -3.25)
	win.dispatchRelativeCursorDelta(-2.5, 1.25)

	if math.Abs(cbDX-10.0) > 1e-6 || math.Abs(cbDY-(-2.0)) > 1e-6 {
		t.Fatalf("OnRawMouseDelta accumulated (%f, %f), want (10, -2)", cbDX, cbDY)
	}
	dx, dy := win.ConsumeRawMouseDelta()
	if math.Abs(dx-10.0) > 1e-6 || math.Abs(dy-(-2.0)) > 1e-6 {
		t.Fatalf("ConsumeRawMouseDelta = (%f, %f), want (10, -2)", dx, dy)
	}
	if dx2, dy2 := win.ConsumeRawMouseDelta(); dx2 != 0 || dy2 != 0 {
		t.Fatalf("expected zeroed accumulator after consume, got (%f, %f)", dx2, dy2)
	}

	// Switching cursor mode clears pending deltas.
	win.dispatchRelativeCursorDelta(5, 6)
	win.SetCursorMode(CursorNormal)
	if dx3, dy3 := win.ConsumeRawMouseDelta(); dx3 != 0 || dy3 != 0 {
		t.Fatalf("expected zeroed accumulator after SetCursorMode, got (%f, %f)", dx3, dy3)
	}
}
