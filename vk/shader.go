package vk

import (
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"unsafe"
)

// CreateShaderModule validates raw SPIR-V bytecode and creates a VkShaderModule.
func CreateShaderModule(device uintptr, spirv []byte) (uint64, error) {
	if len(spirv) < 20 || len(spirv)%4 != 0 || binary.LittleEndian.Uint32(spirv[0:4]) != 0x07230203 {
		return 0, fmt.Errorf("vk: invalid SPIR-V module")
	}
	if VkCreateShaderModule == nil {
		return 0, fmt.Errorf("vk: VkCreateShaderModule not loaded")
	}
	words := make([]uint32, len(spirv)/4)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), len(spirv)), spirv)
	createInfo := VkShaderModuleCreateInfo{
		SType:    VK_STRUCTURE_TYPE_SHADER_MODULE_CREATE_INFO,
		CodeSize: uint64(len(spirv)),
		PCode:    &words[0],
	}
	var shaderModule uint64
	res := VkCreateShaderModule(device, &createInfo, 0, &shaderModule)
	runtime.KeepAlive(words)
	if res != VK_SUCCESS {
		return 0, fmt.Errorf("vkCreateShaderModule failed with VkResult %d", res)
	}
	return shaderModule, nil
}

// LoadShaderModule reads a precompiled SPIR-V (.spv) file from disk and creates a VkShaderModule.
func LoadShaderModule(device uintptr, path string) (uint64, error) {
	code, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return CreateShaderModule(device, code)
}
