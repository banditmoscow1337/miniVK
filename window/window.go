package window

// Config specifies initial parameters for creating a Window.
type Config struct {
	Title   string
	Width   int
	Height  int
	Monitor Monitor
}

// Window represents a native OS window and its input callbacks.
type Window struct {
	handle      uintptr
	title       string
	width       int
	height      int
	fbWidth     int
	fbHeight    int
	xpos        int
	ypos        int
	shouldClose bool
	focused     bool
	cursorMode     CursorMode
	rawMouseMotion bool
	cursorX        float64
	cursorY        float64
	rawDeltaX      float64
	rawDeltaY      float64
	lastRawX       float64
	lastRawY       float64
	hasLastRaw     bool
	monitor     uintptr
	refreshRate int
	keyState    map[Key]Action

	// Platform-specific native handles
	platformHandle  uintptr
	platformDisplay uintptr
	platformSurface uintptr
	platformLayer   uintptr
	platformExtra   uintptr

	// Direct Go callbacks
	fbSizeCB      func(w *Window, width, height int)
	keyCB         func(w *Window, key Key, scancode int, action Action, mods Mod)
	charCB        func(w *Window, r rune)
	cursorPosCB     func(w *Window, x, y float64)
	rawMouseDeltaCB func(w *Window, dx, dy float64)
	mouseButtonCB   func(w *Window, button MouseButton, action Action, mods Mod)
	scrollCB      func(w *Window, dx, dy float64)
	dropCB        func(w *Window, paths []string)
	focusCB       func(w *Window, focused bool)
}

// Destroy closes the native window and releases its resources.
func (w *Window) Destroy() {
	if w == nil || w.handle == 0 {
		return
	}
	unregisterWindow(w.handle)
	platformDestroyWindow(w)
	w.handle = 0
	w.platformHandle = 0
}

// Handle returns the opaque window handle.
func (w *Window) Handle() uintptr {
	if w == nil {
		return 0
	}
	return w.handle
}

// ShouldClose reports whether the window close flag has been set.
func (w *Window) ShouldClose() bool {
	if w == nil {
		return true
	}
	return w.shouldClose
}

// SetShouldClose sets or clears the window close flag.
func (w *Window) SetShouldClose(v bool) {
	if w != nil {
		w.shouldClose = v
	}
}

// Size returns the window client area size in screen coordinates.
func (w *Window) Size() (int, int) {
	if w == nil {
		return 0, 0
	}
	return platformGetWindowSize(w)
}

// FramebufferSize returns the window framebuffer size in physical pixels.
func (w *Window) FramebufferSize() (int, int) {
	if w == nil {
		return 0, 0
	}
	return platformGetFramebufferSize(w)
}

// Position returns the top-left position of the window in screen coordinates.
func (w *Window) Position() (int, int) {
	if w == nil {
		return 0, 0
	}
	return platformGetWindowPos(w)
}

// Focused reports whether the window currently has keyboard input focus.
func (w *Window) Focused() bool {
	if w == nil {
		return false
	}
	return platformWindowFocused(w)
}

// CursorPos returns the current cursor position in window coordinates.
func (w *Window) CursorPos() (float64, float64) {
	if w == nil {
		return 0, 0
	}
	return platformGetCursorPos(w)
}

// CursorMode returns the active cursor mode.
func (w *Window) CursorMode() CursorMode {
	if w == nil {
		return CursorNormal
	}
	return w.cursorMode
}

// SetCursorMode changes cursor visibility and pointer lock behavior.
func (w *Window) SetCursorMode(mode CursorMode) {
	if w == nil {
		return
	}
	w.cursorMode = mode
	w.rawDeltaX = 0
	w.rawDeltaY = 0
	platformSetCursorMode(w, mode)
}

// RawMouseMotionSupported reports whether the active OS backend supports
// unaccelerated raw mouse delta input when CursorDisabled is active.
func (w *Window) RawMouseMotionSupported() bool {
	return platformRawMouseMotionSupported()
}

// RawMouseMotion reports whether raw (unaccelerated) mouse motion is enabled for this window.
func (w *Window) RawMouseMotion() bool {
	if w == nil {
		return false
	}
	return w.rawMouseMotion
}

// SetRawMouseMotion enables or disables raw (unaccelerated) mouse deltas when
// CursorMode is CursorDisabled. When enabled on a supported platform, OS pointer
// acceleration is bypassed.
func (w *Window) SetRawMouseMotion(enabled bool) {
	if w == nil {
		return
	}
	w.rawMouseMotion = enabled
	w.rawDeltaX = 0
	w.rawDeltaY = 0
	platformSetRawMouseMotion(w, enabled)
}

// ConsumeRawMouseDelta returns the accumulated relative mouse delta since the
// previous call and resets the accumulator to zero.
func (w *Window) ConsumeRawMouseDelta() (dx, dy float64) {
	if w == nil {
		return 0, 0
	}
	dx, dy = w.rawDeltaX, w.rawDeltaY
	w.rawDeltaX = 0
	w.rawDeltaY = 0
	return dx, dy
}

// SetMonitor moves or resizes the window, switching between windowed (m == 0)
// and fullscreen (m != 0) modes.
func (w *Window) SetMonitor(m Monitor, x, y, width, height, refreshRate int) {
	if w == nil {
		return
	}
	w.monitor = uintptr(m)
	w.xpos = x
	w.ypos = y
	w.width = width
	w.height = height
	w.refreshRate = refreshRate
	platformSetWindowMonitor(w, uintptr(m), x, y, width, height, refreshRate)
}

// RequiredVulkanExtensions returns the Vulkan instance extensions required for this window.
func (w *Window) RequiredVulkanExtensions() []string {
	return platformRequiredVulkanExtensions()
}

// VulkanSurfaceHandle returns the native display/window handles for Vulkan WSI surface creation.
// This satisfies vk.SurfaceProvider without importing package vk.
func (w *Window) VulkanSurfaceHandle() (backend string, display, handle, extra uintptr) {
	if w == nil {
		return "", 0, 0, 0
	}
	return platformVulkanSurfaceHandle(w)
}

func (w *Window) OnFramebufferResize(cb func(w *Window, width, height int)) {
	if w != nil {
		w.fbSizeCB = cb
	}
}

func (w *Window) OnKey(cb func(w *Window, key Key, scancode int, action Action, mods Mod)) {
	if w != nil {
		w.keyCB = cb
	}
}

func (w *Window) OnChar(cb func(w *Window, r rune)) {
	if w != nil {
		w.charCB = cb
	}
}

func (w *Window) OnCursorMove(cb func(w *Window, x, y float64)) {
	if w != nil {
		w.cursorPosCB = cb
	}
}

// OnRawMouseDelta registers a callback invoked with relative mouse movement deltas
// while CursorDisabled is active (unaccelerated when RawMouseMotion is enabled).
func (w *Window) OnRawMouseDelta(cb func(w *Window, dx, dy float64)) {
	if w != nil {
		w.rawMouseDeltaCB = cb
	}
}

func (w *Window) OnMouseButton(cb func(w *Window, button MouseButton, action Action, mods Mod)) {
	if w != nil {
		w.mouseButtonCB = cb
	}
}

func (w *Window) OnScroll(cb func(w *Window, dx, dy float64)) {
	if w != nil {
		w.scrollCB = cb
	}
}

func (w *Window) OnDrop(cb func(w *Window, paths []string)) {
	if w != nil {
		w.dropCB = cb
	}
}

func (w *Window) OnFocus(cb func(w *Window, focused bool)) {
	if w != nil {
		w.focusCB = cb
	}
}

// Internal event dispatchers invoked by OS backends.

func (w *Window) dispatchFramebufferSize(width, height int) {
	if w == nil {
		return
	}
	w.fbWidth = width
	w.fbHeight = height
	if w.fbSizeCB != nil {
		w.fbSizeCB(w, width, height)
	}
}

func (w *Window) dispatchWindowSize(width, height int) {
	if w == nil {
		return
	}
	w.width = width
	w.height = height
}

func (w *Window) dispatchKey(key Key, scancode int, action Action, mods Mod) {
	if w == nil {
		return
	}
	if w.keyState != nil && key > 0 {
		if action == Press && w.keyState[key] == Press {
			action = Repeat
		}
		if action == Release {
			w.keyState[key] = Release
		} else {
			w.keyState[key] = Press
		}
	}
	if w.keyCB != nil {
		w.keyCB(w, key, scancode, action, mods)
	}
}

func (w *Window) dispatchChar(r rune) {
	if w == nil || r < 32 || (r >= 0x7f && r <= 0x9f) {
		return
	}
	if w.charCB != nil {
		w.charCB(w, r)
	}
}

func (w *Window) dispatchCursorPos(x, y float64) {
	if w == nil {
		return
	}
	w.cursorX = x
	w.cursorY = y
	if w.cursorPosCB != nil {
		w.cursorPosCB(w, x, y)
	}
}

func (w *Window) dispatchRelativeCursorDelta(dx, dy float64) {
	if w == nil {
		return
	}
	w.rawDeltaX += dx
	w.rawDeltaY += dy
	w.cursorX += dx
	w.cursorY += dy
	if w.rawMouseDeltaCB != nil {
		w.rawMouseDeltaCB(w, dx, dy)
	}
	if w.cursorPosCB != nil {
		w.cursorPosCB(w, w.cursorX, w.cursorY)
	}
}

func (w *Window) dispatchMouseButton(button MouseButton, action Action, mods Mod) {
	if w == nil {
		return
	}
	if w.mouseButtonCB != nil {
		w.mouseButtonCB(w, button, action, mods)
	}
}

func (w *Window) dispatchScroll(dx, dy float64) {
	if w == nil {
		return
	}
	if w.scrollCB != nil {
		w.scrollCB(w, dx, dy)
	}
}

func (w *Window) dispatchDrop(paths []string) {
	if w == nil || len(paths) == 0 {
		return
	}
	if w.dropCB != nil {
		w.dropCB(w, paths)
	}
}

func (w *Window) dispatchFocus(focused bool) {
	if w == nil {
		return
	}
	w.focused = focused
	if w.focusCB != nil {
		w.focusCB(w, focused)
	}
}
