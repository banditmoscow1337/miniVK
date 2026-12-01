package dynlib

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCStringAndGoString(t *testing.T) {
	raw := CString("hello vulkan")
	if len(raw) != len("hello vulkan")+1 || raw[len(raw)-1] != 0 {
		t.Fatalf("unexpected CString bytes: %v", raw)
	}
	if got := GoString(&raw[0]); got != "hello vulkan" {
		t.Fatalf("GoString = %q, want %q", got, "hello vulkan")
	}
	if got := GoString(nil); got != "" {
		t.Fatalf("GoString(nil) = %q, want empty", got)
	}
}

func TestCandidatesEnvOverrideAndVulkanSDK(t *testing.T) {
	t.Setenv("MINIVK_TEST_LIB", "/custom/libvulkan.so")
	got := Candidates("MINIVK_TEST_LIB", true, "libvulkan.so.1")
	if len(got) != 1 || got[0] != "/custom/libvulkan.so" {
		t.Fatalf("expected env override, got %v", got)
	}

	t.Setenv("MINIVK_TEST_LIB", "")
	t.Setenv("VULKAN_SDK", "/opt/vulkansdk")
	got = Candidates("MINIVK_TEST_LIB", true, "libvulkan.so.1")
	wantSDK := filepath.Join("/opt/vulkansdk", "lib", "libvulkan.so.1")
	found := false
	for _, c := range got {
		if c == wantSDK {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected %q in candidates %v", wantSDK, got)
	}
	if !strings.HasSuffix(got[len(got)-1], "libvulkan.so.1") {
		t.Fatalf("unexpected tail candidate: %v", got)
	}
}
