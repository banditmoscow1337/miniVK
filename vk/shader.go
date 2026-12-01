package vk

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"
)

// CreateShaderModule validates raw SPIR-V bytecode and creates a VkShaderModule.
func CreateShaderModule(device uintptr, spirv []byte) (uint64, error) {
	if len(spirv) < 20 || len(spirv)%4 != 0 || *(*uint32)(unsafe.Pointer(&spirv[0])) != 0x07230203 {
		return 0, fmt.Errorf("vk: invalid SPIR-V module")
	}
	if VkCreateShaderModule == nil {
		return 0, fmt.Errorf("vk: VkCreateShaderModule not loaded")
	}
	createInfo := VkShaderModuleCreateInfo{
		SType:    VK_STRUCTURE_TYPE_SHADER_MODULE_CREATE_INFO,
		CodeSize: uint64(len(spirv)),
		PCode:    (*uint32)(unsafe.Pointer(&spirv[0])),
	}
	var shaderModule uint64
	res := VkCreateShaderModule(device, &createInfo, 0, &shaderModule)
	runtime.KeepAlive(spirv)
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
