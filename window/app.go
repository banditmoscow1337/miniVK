package window

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Backend selects a display server backend on Linux.
// On Windows and macOS this setting is ignored.
type Backend string

const (
	BackendAuto     Backend = ""
	BackendX11      Backend = "x11"
	BackendWayland  Backend = "wayland"
	BackendHeadless Backend = "headless"
)

// AppConfig configures the windowing subsystem.
type AppConfig struct {
	// LinuxBackend explicitly selects "x11", "wayland", "headless", or "" (auto).
	// When empty on Linux, MINIVK_BACKEND is consulted before auto-detection.
	LinuxBackend Backend
}

// Monitor is an opaque native monitor handle.
type Monitor uintptr

// VideoMode describes a display resolution, color depth, and refresh rate.
type VideoMode struct {
	Width       int32
	Height      int32
	RedBits     int32
	GreenBits   int32
	BlueBits    int32
	RefreshRate int32
}

// App manages the active native windowing session.
type App struct {
	startTime time.Time
}

var (
	stateMu        sync.RWMutex
	appInitialized bool
	appStartTime   = time.Now()
	activeWindows  = map[uintptr]*Window{}
	nextHandleID   = uintptr(0x1000)
)

// Init initializes the native windowing backend for the current OS.
// Calling Init multiple times while active is idempotent and returns a handle to the active session.
func Init(cfg AppConfig) (*App, error) {
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return nil, fmt.Errorf("window: native ABI supports amd64 and arm64 only")
	}
	switch runtime.GOOS {
	case "windows", "darwin", "linux":
	default:
		return nil, fmt.Errorf("window: unsupported OS %s", runtime.GOOS)
	}

	stateMu.Lock()
	if appInitialized {
		start := appStartTime
		stateMu.Unlock()
		return &App{startTime: start}, nil
	}
	now := time.Now()
	appStartTime = now
	stateMu.Unlock()

	if err := platformInit(cfg); err != nil {
		return nil, err
	}

	stateMu.Lock()
	appInitialized = true
	stateMu.Unlock()
	return &App{startTime: now}, nil
}

// Close destroys all open windows and shuts down the native display backend.
func (a *App) Close() {
	if a == nil {
		return
	}
	stateMu.Lock()
	if !appInitialized {
		stateMu.Unlock()
		return
	}
	wins := make([]*Window, 0, len(activeWindows))
	for _, w := range activeWindows {
		wins = append(wins, w)
	}
	stateMu.Unlock()

	for _, w := range wins {
		w.Destroy()
	}

	platformTerminate()

	stateMu.Lock()
	appInitialized = false
	activeWindows = map[uintptr]*Window{}
	stateMu.Unlock()
}

// ActiveBackend returns the name of the active native backend
// ("win32", "cocoa", "x11", "wayland", "headless", or "none").
func (a *App) ActiveBackend() string {
	return platformActiveBackend()
}

// Elapsed returns the duration since Init succeeded.
func (a *App) Elapsed() time.Duration {
	if a == nil {
		return 0
	}
	return time.Since(a.startTime)
}

// PollEvents processes all pending OS window and input events without blocking.
func (a *App) PollEvents() {
	if a == nil {
		return
	}
	platformPollEvents()
}

// WaitEventsTimeout waits up to d for OS events and processes them.
func (a *App) WaitEventsTimeout(d time.Duration) {
	if a == nil {
		return
	}
	if d <= 0 {
		platformPollEvents()
		return
	}
	platformWaitEventsTimeout(d.Seconds())
}

// PrimaryMonitor returns the handle of the primary display monitor.
func (a *App) PrimaryMonitor() Monitor {
	if a == nil {
		return 0
	}
	return Monitor(platformGetPrimaryMonitor())
}

// VideoMode returns the current video mode of monitor m.
func (a *App) VideoMode(m Monitor) VideoMode {
	return platformGetVideoMode(uintptr(m))
}

// VideoModes returns all supported video modes of monitor m.
func (a *App) VideoModes(m Monitor) []VideoMode {
	modes := platformGetVideoModes(uintptr(m))
	if len(modes) == 0 {
		return []VideoMode{platformGetVideoMode(uintptr(m))}
	}
	return modes
}

// RequiredVulkanExtensions returns the Vulkan instance extensions required
// to create presentation surfaces on the active display backend.
func (a *App) RequiredVulkanExtensions() []string {
	return platformRequiredVulkanExtensions()
}

// RawMouseMotionSupported reports whether the active OS backend supports
// unaccelerated raw mouse delta input when CursorDisabled is active.
func (a *App) RawMouseMotionSupported() bool {
	return platformRawMouseMotionSupported()
}

// NewWindow creates and opens a new native window configured by cfg.
func (a *App) NewWindow(cfg Config) (*Window, error) {
	if a == nil {
		return nil, fmt.Errorf("window: app is nil")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, fmt.Errorf("window: invalid dimensions %dx%d", cfg.Width, cfg.Height)
	}
	win := &Window{
		title:       cfg.Title,
		width:       cfg.Width,
		height:      cfg.Height,
		fbWidth:     cfg.Width,
		fbHeight:    cfg.Height,
		focused:     true,
		cursorMode:  CursorNormal,
		monitor:     uintptr(cfg.Monitor),
		refreshRate: 60,
		keyState:    make(map[Key]Action),
	}
	if err := platformCreateWindow(win, cfg.Width, cfg.Height, cfg.Title, uintptr(cfg.Monitor)); err != nil {
		return nil, err
	}
	registerWindow(win)
	return win, nil
}

func lookupWindow(handle uintptr) *Window {
	stateMu.RLock()
	defer stateMu.RUnlock()
	return activeWindows[handle]
}

func registerWindow(w *Window) uintptr {
	stateMu.Lock()
	defer stateMu.Unlock()
	if w.handle == 0 {
		if w.platformHandle != 0 {
			w.handle = w.platformHandle
		} else {
			nextHandleID++
			w.handle = nextHandleID
		}
	}
	activeWindows[w.handle] = w
	return w.handle
}

func unregisterWindow(handle uintptr) *Window {
	stateMu.Lock()
	defer stateMu.Unlock()
	w := activeWindows[handle]
	delete(activeWindows, handle)
	return w
}
