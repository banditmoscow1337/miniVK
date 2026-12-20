package vk

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

type stubSurfaceProvider struct {
	backend string
}

func (s stubSurfaceProvider) VulkanSurfaceHandle() (string, uintptr, uintptr, uintptr) {
	return s.backend, 0, 0, 0
}

func TestMakeVersion(t *testing.T) {
	got := MakeVersion(1, 3, 250)
	want := uint32((1 << 22) | (3 << 12) | 250)
	if got != want {
		t.Fatalf("MakeVersion(1,3,250) = 0x%x, want 0x%x", got, want)
	}
}

func TestCreateShaderModuleValidation(t *testing.T) {
	if _, err := CreateShaderModule(0, []byte("short")); err == nil {
		t.Fatalf("expected error for short SPIR-V input")
	}
	bad := make([]byte, 20)
	binary.LittleEndian.PutUint32(bad[0:4], 0xDEADBEEF)
	if _, err := CreateShaderModule(0, bad); err == nil {
		t.Fatalf("expected error for invalid SPIR-V magic")
	}
	unaligned := make([]byte, 21)
	binary.LittleEndian.PutUint32(unaligned[0:4], 0x07230203)
	if _, err := CreateShaderModule(0, unaligned); err == nil {
		t.Fatalf("expected error for non-4-byte-aligned SPIR-V")
	}
}

func TestCreateSurfaceErrors(t *testing.T) {
	if _, err := CreateSurface(0, nil, 0); err == nil {
		t.Fatalf("expected error for nil surface provider")
	}
	if _, err := CreateSurface(0, stubSurfaceProvider{backend: ""}, 0); err == nil {
		t.Fatalf("expected error for headless/empty surface backend")
	}
}

func TestClearAttachmentStructsABI(t *testing.T) {
	if got := unsafe.Sizeof(VkClearAttachment{}); got != 24 {
		t.Fatalf("sizeof(VkClearAttachment) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(VkClearAttachment{}.ClearValue); got != 8 {
		t.Fatalf("offsetof(VkClearAttachment.ClearValue) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(VkClearRect{}); got != 24 {
		t.Fatalf("sizeof(VkClearRect) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(VkClearRect{}.BaseArrayLayer); got != 16 {
		t.Fatalf("offsetof(VkClearRect.BaseArrayLayer) = %d, want 16", got)
	}

	cv := NewClearDepthStencilValue(1.0, 0x5A)
	ds := *(*VkClearDepthStencilValue)(unsafe.Pointer(&cv))
	if ds.Depth != 1.0 || ds.Stencil != 0x5A {
		t.Fatalf("NewClearDepthStencilValue round-trip = %+v, want {Depth:1 Stencil:0x5A}", ds)
	}
}

func TestFindMemoryType(t *testing.T) {
	if _, err := FindMemoryType(nil, 1, VK_MEMORY_PROPERTY_DEVICE_LOCAL_BIT); err == nil {
		t.Fatalf("expected error for nil memory properties")
	}
	props := VkPhysicalDeviceMemoryProperties{
		MemoryTypeCount: 3,
	}
	props.MemoryTypes[0].PropertyFlags = VK_MEMORY_PROPERTY_DEVICE_LOCAL_BIT
	props.MemoryTypes[1].PropertyFlags = VK_MEMORY_PROPERTY_HOST_VISIBLE_BIT
	props.MemoryTypes[2].PropertyFlags = VK_MEMORY_PROPERTY_HOST_VISIBLE_BIT | VK_MEMORY_PROPERTY_HOST_COHERENT_BIT

	idx, err := FindMemoryType(&props, 0b111, VK_MEMORY_PROPERTY_HOST_VISIBLE_BIT|VK_MEMORY_PROPERTY_HOST_COHERENT_BIT)
	if err != nil || idx != 2 {
		t.Fatalf("FindMemoryType() = (%d, %v), want (2, nil)", idx, err)
	}
	if _, err := FindMemoryType(&props, 0b010, VK_MEMORY_PROPERTY_HOST_VISIBLE_BIT|VK_MEMORY_PROPERTY_HOST_COHERENT_BIT); err == nil {
		t.Fatalf("expected error when no matching bit is set")
	}
}

func TestAndroidSurfaceStructABI(t *testing.T) {
	if got := unsafe.Offsetof(VkAndroidSurfaceCreateInfoKHR{}.Window); got != 24 {
		t.Fatalf("offsetof(VkAndroidSurfaceCreateInfoKHR.Window) = %d, want 24", got)
	}
}
