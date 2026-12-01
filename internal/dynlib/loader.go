package dynlib

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Candidates builds an ordered list of candidate shared library paths.
// If envVar is set in the environment, it takes sole precedence.
func Candidates(envVar string, includeVulkanSDK bool, names ...string) []string {
	if envVar != "" {
		if override := os.Getenv(envVar); override != "" {
			return []string{override}
		}
	}
	var out []string
	if executable, err := os.Executable(); err == nil {
		dir := filepath.Dir(executable)
		for _, name := range names {
			out = append(out, filepath.Join(dir, "lib", name), filepath.Join(dir, name))
		}
	}
	if includeVulkanSDK {
		if sdk := os.Getenv("VULKAN_SDK"); sdk != "" {
			for _, name := range names {
				out = append(out,
					filepath.Join(sdk, "lib", name),
					filepath.Join(sdk, "Lib", name),
					filepath.Join(sdk, "Bin", name),
				)
			}
		}
	}
	out = append(out, names...)
	if runtime.GOOS == "darwin" {
		for _, name := range names {
			out = append(out, filepath.Join("/opt/homebrew/lib", name), filepath.Join("/usr/local/lib", name))
		}
	}
	return out
}

// Load tries opening each candidate library in order and returns the first handle that succeeds.
func Load(candidates []string) (uintptr, error) {
	var problems []string
	for _, name := range candidates {
		handle, err := Open(name)
		if err == nil {
			return handle, nil
		}
		problems = append(problems, name+": "+err.Error())
	}
	return 0, fmt.Errorf("native library not found: %s", strings.Join(problems, "; "))
}

// Bind registers a native function pointer at address into the Go function variable pointed to by target.
func Bind(target any, address uintptr, name string) (err error) {
	if address == 0 {
		return fmt.Errorf("native function %s is unavailable", name)
	}
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("bind %s: %v", name, p)
		}
	}()
	purego.RegisterFunc(target, address)
	return nil
}

// BindSymbol looks up symbol name in library handle and binds it into target.
func BindSymbol(target any, handle uintptr, name string) error {
	address, err := Lookup(handle, name)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", name, err)
	}
	return Bind(target, address, name)
}

// CString returns a NUL-terminated byte slice copy of s.
func CString(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

// GoString converts a NUL-terminated C string pointer into a Go string.
func GoString(ptr *byte) string {
	if ptr == nil {
		return ""
	}
	var b []byte
	for p := ptr; *p != 0; p = (*byte)(unsafe.Add(unsafe.Pointer(p), 1)) {
		b = append(b, *p)
	}
	return string(b)
}
