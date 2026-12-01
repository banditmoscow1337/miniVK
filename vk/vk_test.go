package vk

import (
	"encoding/binary"
	"testing"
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
