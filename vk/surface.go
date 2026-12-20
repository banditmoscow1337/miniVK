package vk

import "fmt"

const (
	VK_STRUCTURE_TYPE_XLIB_SURFACE_CREATE_INFO_KHR    = 1000004000
	VK_STRUCTURE_TYPE_XCB_SURFACE_CREATE_INFO_KHR     = 1000005000
	VK_STRUCTURE_TYPE_WAYLAND_SURFACE_CREATE_INFO_KHR = 1000006000
	VK_STRUCTURE_TYPE_ANDROID_SURFACE_CREATE_INFO_KHR = 1000008000
	VK_STRUCTURE_TYPE_WIN32_SURFACE_CREATE_INFO_KHR   = 1000009000
	VK_STRUCTURE_TYPE_MACOS_SURFACE_CREATE_INFO_MVK   = 1000123000
	VK_STRUCTURE_TYPE_METAL_SURFACE_CREATE_INFO_EXT   = 1000217000
)

type VkWin32SurfaceCreateInfoKHR struct {
	SType     uint32
	PNext     uintptr
	Flags     uint32
	Hinstance uintptr
	Hwnd      uintptr
}

type VkMetalSurfaceCreateInfoEXT struct {
	SType  uint32
	PNext  uintptr
	Flags  uint32
	PLayer uintptr
}

type VkMacOSSurfaceCreateInfoMVK struct {
	SType uint32
	PNext uintptr
	Flags uint32
	PView uintptr
}

type VkXlibSurfaceCreateInfoKHR struct {
	SType  uint32
	PNext  uintptr
	Flags  uint32
	Dpy    uintptr
	Window uintptr
}

type VkXcbSurfaceCreateInfoKHR struct {
	SType      uint32
	PNext      uintptr
	Flags      uint32
	Connection uintptr
	Window     uint32
}

type VkWaylandSurfaceCreateInfoKHR struct {
	SType   uint32
	PNext   uintptr
	Flags   uint32
	Display uintptr
	Surface uintptr
}

type VkAndroidSurfaceCreateInfoKHR struct {
	SType  uint32
	PNext  uintptr
	Flags  uint32
	Window uintptr
}

var (
	VkCreateWin32SurfaceKHR   func(instance uintptr, pCreateInfo *VkWin32SurfaceCreateInfoKHR, pAllocator uintptr, pSurface *uint64) int32
	VkCreateMetalSurfaceEXT   func(instance uintptr, pCreateInfo *VkMetalSurfaceCreateInfoEXT, pAllocator uintptr, pSurface *uint64) int32
	VkCreateMacOSSurfaceMVK   func(instance uintptr, pCreateInfo *VkMacOSSurfaceCreateInfoMVK, pAllocator uintptr, pSurface *uint64) int32
	VkCreateXlibSurfaceKHR    func(instance uintptr, pCreateInfo *VkXlibSurfaceCreateInfoKHR, pAllocator uintptr, pSurface *uint64) int32
	VkCreateXcbSurfaceKHR     func(instance uintptr, pCreateInfo *VkXcbSurfaceCreateInfoKHR, pAllocator uintptr, pSurface *uint64) int32
	VkCreateWaylandSurfaceKHR func(instance uintptr, pCreateInfo *VkWaylandSurfaceCreateInfoKHR, pAllocator uintptr, pSurface *uint64) int32
	VkCreateAndroidSurfaceKHR func(instance uintptr, pCreateInfo *VkAndroidSurfaceCreateInfoKHR, pAllocator uintptr, pSurface *uint64) int32
)


// SurfaceProvider is implemented by window types that expose a native OS handle
// suitable for Vulkan WSI surface creation without coupling packages.
type SurfaceProvider interface {
	VulkanSurfaceHandle() (backend string, display, handle, extra uintptr)
}

// CreateSurface creates a VkSurfaceKHR for the given native window surface provider.
func CreateSurface(instance uintptr, provider SurfaceProvider, allocator uintptr) (uint64, error) {
	if provider == nil {
		return 0, fmt.Errorf("vk: nil surface provider")
	}
	backend, display, handle, extra := provider.VulkanSurfaceHandle()
	var surface uint64
	switch backend {
	case "win32":
		if err := BindInstance(&VkCreateWin32SurfaceKHR, instance, "vkCreateWin32SurfaceKHR"); err != nil {
			return 0, err
		}
		info := VkWin32SurfaceCreateInfoKHR{
			SType:     VK_STRUCTURE_TYPE_WIN32_SURFACE_CREATE_INFO_KHR,
			Hinstance: display,
			Hwnd:      handle,
		}
		if res := VkCreateWin32SurfaceKHR(instance, &info, allocator, &surface); res != VK_SUCCESS {
			return 0, fmt.Errorf("vkCreateWin32SurfaceKHR failed with VkResult %d", res)
		}
		return surface, nil
	case "metal":
		if extra != 0 {
			if err := BindInstance(&VkCreateMetalSurfaceEXT, instance, "vkCreateMetalSurfaceEXT"); err == nil {
				info := VkMetalSurfaceCreateInfoEXT{
					SType:  VK_STRUCTURE_TYPE_METAL_SURFACE_CREATE_INFO_EXT,
					PLayer: extra,
				}
				if res := VkCreateMetalSurfaceEXT(instance, &info, allocator, &surface); res != VK_SUCCESS {
					return 0, fmt.Errorf("vkCreateMetalSurfaceEXT failed with VkResult %d", res)
				}
				return surface, nil
			}
		}
		if err := BindInstance(&VkCreateMacOSSurfaceMVK, instance, "vkCreateMacOSSurfaceMVK"); err != nil {
			return 0, err
		}
		info := VkMacOSSurfaceCreateInfoMVK{
			SType: VK_STRUCTURE_TYPE_MACOS_SURFACE_CREATE_INFO_MVK,
			PView: handle,
		}
		if res := VkCreateMacOSSurfaceMVK(instance, &info, allocator, &surface); res != VK_SUCCESS {
			return 0, fmt.Errorf("vkCreateMacOSSurfaceMVK failed with VkResult %d", res)
		}
		return surface, nil
	case "xlib":
		if err := BindInstance(&VkCreateXlibSurfaceKHR, instance, "vkCreateXlibSurfaceKHR"); err != nil {
			return 0, err
		}
		info := VkXlibSurfaceCreateInfoKHR{
			SType:  VK_STRUCTURE_TYPE_XLIB_SURFACE_CREATE_INFO_KHR,
			Dpy:    display,
			Window: handle,
		}
		if res := VkCreateXlibSurfaceKHR(instance, &info, allocator, &surface); res != VK_SUCCESS {
			return 0, fmt.Errorf("vkCreateXlibSurfaceKHR failed with VkResult %d", res)
		}
		return surface, nil
	case "wayland":
		if err := BindInstance(&VkCreateWaylandSurfaceKHR, instance, "vkCreateWaylandSurfaceKHR"); err != nil {
			return 0, err
		}
		info := VkWaylandSurfaceCreateInfoKHR{
			SType:   VK_STRUCTURE_TYPE_WAYLAND_SURFACE_CREATE_INFO_KHR,
			Display: display,
			Surface: handle,
		}
		if res := VkCreateWaylandSurfaceKHR(instance, &info, allocator, &surface); res != VK_SUCCESS {
			return 0, fmt.Errorf("vkCreateWaylandSurfaceKHR failed with VkResult %d", res)
		}
		return surface, nil
	case "android":
		if err := BindInstance(&VkCreateAndroidSurfaceKHR, instance, "vkCreateAndroidSurfaceKHR"); err != nil {
			return 0, err
		}
		info := VkAndroidSurfaceCreateInfoKHR{
			SType:  VK_STRUCTURE_TYPE_ANDROID_SURFACE_CREATE_INFO_KHR,
			Window: handle,
		}
		if res := VkCreateAndroidSurfaceKHR(instance, &info, allocator, &surface); res != VK_SUCCESS {
			return 0, fmt.Errorf("vkCreateAndroidSurfaceKHR failed with VkResult %d", res)
		}
		return surface, nil
	default:
		return 0, fmt.Errorf("vk: unsupported or headless surface backend %q", backend)
	}
}
