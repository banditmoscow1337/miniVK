package vk

import (
	"fmt"
	"runtime"
	"sync"

	"github.com/banditmoscow1337/minivk/internal/dynlib"
)

var (
	loaderMu    sync.Mutex
	vkLibHandle uintptr
)

// Init loads the system Vulkan ICD library and resolves global Vulkan entry points.
// Calling Init when already initialized is a no-op.
func Init() error {
	loaderMu.Lock()
	defer loaderMu.Unlock()
	if vkLibHandle != 0 {
		return nil
	}
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return fmt.Errorf("vk: native ABI supports amd64 and arm64 only")
	}
	var names []string
	switch runtime.GOOS {
	case "windows":
		names = []string{"vulkan-1.dll"}
	case "darwin":
		names = []string{"libvulkan.1.dylib", "libvulkan.dylib", "libMoltenVK.dylib"}
	case "linux":
		names = []string{"libvulkan.so.1", "libvulkan.so"}
	case "android":
		names = []string{"libvulkan.so"}
	default:
		return fmt.Errorf("vk: unsupported OS %s", runtime.GOOS)
	}
	handle, err := dynlib.Load(dynlib.Candidates("MINIVK_VULKAN_LIB", true, names...))
	if err != nil {
		return err
	}
	if err := dynlib.BindSymbol(&VkGetInstanceProcAddr, handle, "vkGetInstanceProcAddr"); err != nil {
		_ = dynlib.Close(handle)
		return err
	}
	if err := BindInstance(&VkCreateInstance, 0, "vkCreateInstance"); err != nil {
		_ = dynlib.Close(handle)
		return err
	}
	if err := BindInstance(&VkEnumerateInstanceExtensionProperties, 0, "vkEnumerateInstanceExtensionProperties"); err != nil {
		_ = dynlib.Close(handle)
		return err
	}
	if err := BindInstance(&VkEnumerateInstanceLayerProperties, 0, "vkEnumerateInstanceLayerProperties"); err != nil {
		_ = dynlib.Close(handle)
		return err
	}
	vkLibHandle = handle
	return nil
}

// Close unloads the Vulkan library if it was loaded by Init.
func Close() error {
	loaderMu.Lock()
	defer loaderMu.Unlock()
	if vkLibHandle == 0 {
		return nil
	}
	err := dynlib.Close(vkLibHandle)
	vkLibHandle = 0
	return err
}

// Supported reports whether the Vulkan loader is initialized and ready.
func Supported() bool {
	loaderMu.Lock()
	defer loaderMu.Unlock()
	return vkLibHandle != 0 && VkGetInstanceProcAddr != nil
}

// BindInstance resolves a Vulkan instance-level function pointer and binds it to target.
func BindInstance(target any, instance uintptr, name string) error {
	if VkGetInstanceProcAddr == nil {
		return fmt.Errorf("vk: loader not initialized (resolving %s)", name)
	}
	text := dynlib.CString(name)
	address := VkGetInstanceProcAddr(instance, &text[0])
	runtime.KeepAlive(text)
	return dynlib.Bind(target, address, name)
}

// BindDevice resolves a Vulkan device-level function pointer and binds it to target.
func BindDevice(target any, device uintptr, name string) error {
	if VkGetDeviceProcAddr == nil {
		return fmt.Errorf("vk: instance functions not loaded (resolving %s)", name)
	}
	text := dynlib.CString(name)
	address := VkGetDeviceProcAddr(device, &text[0])
	runtime.KeepAlive(text)
	return dynlib.Bind(target, address, name)
}

// MakeVersion encodes a Vulkan API version triplet.
func MakeVersion(major, minor, patch uint32) uint32 {
	return (major << 22) | (minor << 12) | patch
}

// CString returns a NUL-terminated byte slice copy of s for Vulkan C structs.
func CString(s string) []byte { return dynlib.CString(s) }

// GoString converts a NUL-terminated C string pointer returned by Vulkan into a Go string.
func GoString(ptr *byte) string { return dynlib.GoString(ptr) }

func LoadInstance(instance uintptr) error {
	var err error
	if err = BindInstance(&VkGetDeviceProcAddr, instance, "vkGetDeviceProcAddr"); err != nil {
		return err
	}
	if err = BindInstance(&VkDestroyInstance, instance, "vkDestroyInstance"); err != nil {
		return err
	}
	if err = BindInstance(&VkEnumeratePhysicalDevices, instance, "vkEnumeratePhysicalDevices"); err != nil {
		return err
	}
	if err = BindInstance(&VkGetPhysicalDeviceQueueFamilyProperties, instance, "vkGetPhysicalDeviceQueueFamilyProperties"); err != nil {
		return err
	}
	if err = BindInstance(&VkGetPhysicalDeviceSurfaceSupportKHR, instance, "vkGetPhysicalDeviceSurfaceSupportKHR"); err != nil {
		return err
	}
	if err = BindInstance(&VkGetPhysicalDeviceSurfaceCapabilitiesKHR, instance, "vkGetPhysicalDeviceSurfaceCapabilitiesKHR"); err != nil {
		return err
	}
	if err = BindInstance(&VkGetPhysicalDeviceSurfaceFormatsKHR, instance, "vkGetPhysicalDeviceSurfaceFormatsKHR"); err != nil {
		return err
	}
	if err = BindInstance(&VkGetPhysicalDeviceSurfacePresentModesKHR, instance, "vkGetPhysicalDeviceSurfacePresentModesKHR"); err != nil {
		return err
	}
	if err = BindInstance(&VkCreateDevice, instance, "vkCreateDevice"); err != nil {
		return err
	}
	if err = BindInstance(&VkGetPhysicalDeviceMemoryProperties, instance, "vkGetPhysicalDeviceMemoryProperties"); err != nil {
		return err
	}
	if err = BindInstance(&VkGetPhysicalDeviceFeatures, instance, "vkGetPhysicalDeviceFeatures"); err != nil {
		return err
	}
	if err = BindInstance(&VkGetPhysicalDeviceFormatProperties, instance, "vkGetPhysicalDeviceFormatProperties"); err != nil {
		return err
	}
	if err = BindInstance(&VkDestroySurfaceKHR, instance, "vkDestroySurfaceKHR"); err != nil {
		return err
	}
	if err = BindInstance(&VkEnumerateDeviceExtensionProperties, instance, "vkEnumerateDeviceExtensionProperties"); err != nil {
		return err
	}
	return nil
}
func LoadDevice(device uintptr) error {
	var err error
	if err = BindDevice(&VkCmdCopyImage, device, "vkCmdCopyImage"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyDevice, device, "vkDestroyDevice"); err != nil {
		return err
	}
	if err = BindDevice(&VkDeviceWaitIdle, device, "vkDeviceWaitIdle"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateBuffer, device, "vkCreateBuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyBuffer, device, "vkDestroyBuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkGetBufferMemoryRequirements, device, "vkGetBufferMemoryRequirements"); err != nil {
		return err
	}
	if err = BindDevice(&VkGetImageMemoryRequirements, device, "vkGetImageMemoryRequirements"); err != nil {
		return err
	}
	if err = BindDevice(&VkAllocateMemory, device, "vkAllocateMemory"); err != nil {
		return err
	}
	if err = BindDevice(&VkFreeMemory, device, "vkFreeMemory"); err != nil {
		return err
	}
	if err = BindDevice(&VkBindBufferMemory, device, "vkBindBufferMemory"); err != nil {
		return err
	}
	if err = BindDevice(&VkBindImageMemory, device, "vkBindImageMemory"); err != nil {
		return err
	}
	if err = BindDevice(&VkMapMemory, device, "vkMapMemory"); err != nil {
		return err
	}
	if err = BindDevice(&VkUnmapMemory, device, "vkUnmapMemory"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateSwapchainKHR, device, "vkCreateSwapchainKHR"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroySwapchainKHR, device, "vkDestroySwapchainKHR"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateSemaphore, device, "vkCreateSemaphore"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroySemaphore, device, "vkDestroySemaphore"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateFence, device, "vkCreateFence"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyFence, device, "vkDestroyFence"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateImage, device, "vkCreateImage"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyImage, device, "vkDestroyImage"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateImageView, device, "vkCreateImageView"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyImageView, device, "vkDestroyImageView"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateFramebuffer, device, "vkCreateFramebuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyFramebuffer, device, "vkDestroyFramebuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateShaderModule, device, "vkCreateShaderModule"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyShaderModule, device, "vkDestroyShaderModule"); err != nil {
		return err
	}
	if err = BindDevice(&VkAllocateCommandBuffers, device, "vkAllocateCommandBuffers"); err != nil {
		return err
	}
	if err = BindDevice(&VkFreeCommandBuffers, device, "vkFreeCommandBuffers"); err != nil {
		return err
	}
	if err = BindDevice(&VkAcquireNextImageKHR, device, "vkAcquireNextImageKHR"); err != nil {
		return err
	}
	if err = BindDevice(&VkBeginCommandBuffer, device, "vkBeginCommandBuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkEndCommandBuffer, device, "vkEndCommandBuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkQueueSubmit, device, "vkQueueSubmit"); err != nil {
		return err
	}
	if err = BindDevice(&VkQueueWaitIdle, device, "vkQueueWaitIdle"); err != nil {
		return err
	}
	if err = BindDevice(&VkQueuePresentKHR, device, "vkQueuePresentKHR"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdCopyBuffer, device, "vkCmdCopyBuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdCopyBufferToImage, device, "vkCmdCopyBufferToImage"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdPipelineBarrier, device, "vkCmdPipelineBarrier"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdBeginRenderPass, device, "vkCmdBeginRenderPass"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdEndRenderPass, device, "vkCmdEndRenderPass"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdClearAttachments, device, "vkCmdClearAttachments"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdBindPipeline, device, "vkCmdBindPipeline"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdBindDescriptorSets, device, "vkCmdBindDescriptorSets"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdBindVertexBuffers, device, "vkCmdBindVertexBuffers"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdBindIndexBuffer, device, "vkCmdBindIndexBuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdDispatch, device, "vkCmdDispatch"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdDrawIndexedIndirect, device, "vkCmdDrawIndexedIndirect"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdDrawIndexed, device, "vkCmdDrawIndexed"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdDraw, device, "vkCmdDraw"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdDrawInstanced, device, "vkCmdDraw"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdPushConstants, device, "vkCmdPushConstants"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdBlitImage, device, "vkCmdBlitImage"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateRenderPass, device, "vkCreateRenderPass"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyRenderPass, device, "vkDestroyRenderPass"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateCommandPool, device, "vkCreateCommandPool"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyCommandPool, device, "vkDestroyCommandPool"); err != nil {
		return err
	}
	if err = BindDevice(&VkGetDeviceQueue, device, "vkGetDeviceQueue"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateDescriptorSetLayout, device, "vkCreateDescriptorSetLayout"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyDescriptorSetLayout, device, "vkDestroyDescriptorSetLayout"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreatePipelineLayout, device, "vkCreatePipelineLayout"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyPipelineLayout, device, "vkDestroyPipelineLayout"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateDescriptorPool, device, "vkCreateDescriptorPool"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyDescriptorPool, device, "vkDestroyDescriptorPool"); err != nil {
		return err
	}
	if err = BindDevice(&VkAllocateDescriptorSets, device, "vkAllocateDescriptorSets"); err != nil {
		return err
	}
	if err = BindDevice(&VkFreeDescriptorSets, device, "vkFreeDescriptorSets"); err != nil {
		return err
	}
	if err = BindDevice(&VkUpdateDescriptorSets, device, "vkUpdateDescriptorSets"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateGraphicsPipelines, device, "vkCreateGraphicsPipelines"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateComputePipelines, device, "vkCreateComputePipelines"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroyPipeline, device, "vkDestroyPipeline"); err != nil {
		return err
	}
	if err = BindDevice(&VkGetSwapchainImagesKHR, device, "vkGetSwapchainImagesKHR"); err != nil {
		return err
	}
	if err = BindDevice(&VkCreateSampler, device, "vkCreateSampler"); err != nil {
		return err
	}
	if err = BindDevice(&VkDestroySampler, device, "vkDestroySampler"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdSetViewport, device, "vkCmdSetViewport"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdSetScissor, device, "vkCmdSetScissor"); err != nil {
		return err
	}
	if err = BindDevice(&VkWaitForFences, device, "vkWaitForFences"); err != nil {
		return err
	}
	if err = BindDevice(&VkResetFences, device, "vkResetFences"); err != nil {
		return err
	}
	if err = BindDevice(&VkResetCommandBuffer, device, "vkResetCommandBuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkCmdCopyImageToBuffer, device, "vkCmdCopyImageToBuffer"); err != nil {
		return err
	}
	if err = BindDevice(&VkFlushMappedMemoryRanges, device, "vkFlushMappedMemoryRanges"); err != nil {
		return err
	}
	if err = BindDevice(&VkInvalidateMappedMemoryRanges, device, "vkInvalidateMappedMemoryRanges"); err != nil {
		return err
	}
	return nil
}
