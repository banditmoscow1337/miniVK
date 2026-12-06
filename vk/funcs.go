package vk

import "unsafe"

var (

	VkCreateInstance                          func(createInfo *VkInstanceCreateInfo, allocator uintptr, instance *uintptr) int32
	VkDestroyInstance                         func(instance uintptr, allocator uintptr)
	VkEnumeratePhysicalDevices                func(instance uintptr, pPhysicalDeviceCount *uint32, pPhysicalDevices *uintptr) int32
	VkGetPhysicalDeviceQueueFamilyProperties  func(physicalDevice uintptr, pQueueFamilyPropertyCount *uint32, pQueueFamilyProperties *VkQueueFamilyProperties)
	VkGetPhysicalDeviceSurfaceSupportKHR      func(physicalDevice uintptr, queueFamilyIndex uint32, surface uint64, pSupported *uint32) int32
	VkGetPhysicalDeviceSurfaceCapabilitiesKHR func(physicalDevice uintptr, surface uint64, pSurfaceCapabilities *VkSurfaceCapabilitiesKHR) int32
	VkGetPhysicalDeviceSurfaceFormatsKHR      func(physicalDevice uintptr, surface uint64, pSurfaceFormatCount *uint32, pSurfaceFormats *VkSurfaceFormatKHR) int32
	VkGetPhysicalDeviceSurfacePresentModesKHR func(physicalDevice uintptr, surface uint64, pPresentModeCount *uint32, pPresentModes *uint32) int32
	VkCreateDevice                            func(physicalDevice uintptr, pCreateInfo *VkDeviceCreateInfo, pAllocator uintptr, pDevice *uintptr) int32
	VkDestroyDevice                           func(device uintptr, pAllocator uintptr)
	VkDeviceWaitIdle                          func(device uintptr) int32
	VkGetPhysicalDeviceMemoryProperties       func(physicalDevice uintptr, pMemoryProperties *VkPhysicalDeviceMemoryProperties)
	VkGetPhysicalDeviceProperties func(physicalDevice uintptr, properties *VkPhysicalDeviceProperties)
	VkCreateQueryPool func(device uintptr, info *VkQueryPoolCreateInfo, allocator uintptr, pool *uint64) int32
	VkDestroyQueryPool func(device uintptr, pool uint64, allocator uintptr)
	VkCmdResetQueryPool func(commandBuffer uintptr, pool uint64, firstQuery, queryCount uint32)
	VkCmdWriteTimestamp func(commandBuffer uintptr, stage uint32, pool uint64, query uint32)
	VkGetQueryPoolResults func(device uintptr, pool uint64, firstQuery, queryCount uint32, dataSize uintptr, data unsafe.Pointer, stride uint64, flags uint32) int32
	VkGetPhysicalDeviceFeatures               func(physicalDevice uintptr, pFeatures *VkPhysicalDeviceFeatures)
	VkGetPhysicalDeviceFormatProperties       func(physicalDevice uintptr, format uint32, pFormatProperties *VkFormatProperties)

	VkCreateBuffer                func(device uintptr, pCreateInfo *VkBufferCreateInfo, pAllocator uintptr, pBuffer *uint64) int32
	VkDestroyBuffer               func(device uintptr, buffer uint64, pAllocator uintptr)
	VkGetBufferMemoryRequirements func(device uintptr, buffer uint64, pMemoryRequirements *VkMemoryRequirements)
	VkGetImageMemoryRequirements  func(device uintptr, image uint64, pMemoryRequirements *VkMemoryRequirements)
	VkAllocateMemory              func(device uintptr, pAllocateInfo *VkMemoryAllocateInfo, pAllocator uintptr, pMemory *uint64) int32
	VkFreeMemory                  func(device uintptr, memory uint64, pAllocator uintptr)
	VkBindBufferMemory            func(device uintptr, buffer uint64, memory uint64, memoryOffset uint64) int32
	VkBindImageMemory             func(device uintptr, image uint64, memory uint64, memoryOffset uint64) int32
	VkMapMemory                   func(device uintptr, memory uint64, offset uint64, size uint64, flags uint32, ppData *unsafe.Pointer) int32
	VkUnmapMemory                 func(device uintptr, memory uint64)
	VkCreateSwapchainKHR          func(device uintptr, pCreateInfo *VkSwapchainCreateInfoKHR, pAllocator uintptr, pSwapchain *uint64) int32
	VkDestroySwapchainKHR         func(device uintptr, swapchain uint64, pAllocator uintptr)
	VkCreateSemaphore             func(device uintptr, pCreateInfo *VkSemaphoreCreateInfo, pAllocator uintptr, pSemaphore *uint64) int32
	VkDestroySemaphore            func(device uintptr, semaphore uint64, pAllocator uintptr)
	VkCreateFence                 func(device uintptr, pCreateInfo *VkFenceCreateInfo, pAllocator uintptr, pFence *uint64) int32
	VkDestroyFence                func(device uintptr, fence uint64, pAllocator uintptr)

	VkCreateImage        func(device uintptr, pCreateInfo *VkImageCreateInfo, pAllocator uintptr, pImage *uint64) int32
	VkDestroyImage       func(device uintptr, image uint64, pAllocator uintptr)
	VkCreateImageView    func(device uintptr, pCreateInfo *VkImageViewCreateInfo, pAllocator uintptr, pView *uint64) int32
	VkDestroyImageView   func(device uintptr, imageView uint64, pAllocator uintptr)
	VkCreateFramebuffer  func(device uintptr, pCreateInfo *VkFramebufferCreateInfo, pAllocator uintptr, pFramebuffer *uint64) int32
	VkDestroyFramebuffer func(device uintptr, framebuffer uint64, pAllocator uintptr)

	VkCreateShaderModule  func(device uintptr, pCreateInfo *VkShaderModuleCreateInfo, pAllocator uintptr, pShaderModule *uint64) int32
	VkDestroyShaderModule func(device uintptr, shaderModule uint64, pAllocator uintptr)

	VkAcquireNextImageKHR    func(device uintptr, swapchain uint64, timeout uint64, semaphore uint64, fence uint64, pImageIndex *uint32) int32
	VkAllocateCommandBuffers func(device uintptr, pAllocateInfo *VkCommandBufferAllocateInfo, pCommandBuffers *uintptr) int32
	VkFreeCommandBuffers     func(device uintptr, commandPool uint64, commandBufferCount uint32, pCommandBuffers *uintptr)
	VkBeginCommandBuffer     func(commandBuffer uintptr, pBeginInfo *VkCommandBufferBeginInfo) int32
	VkEndCommandBuffer       func(commandBuffer uintptr) int32
	VkQueueSubmit            func(queue uintptr, submitCount uint32, pSubmits *VkSubmitInfo, fence uint64) int32
	VkQueueWaitIdle          func(queue uintptr) int32
	VkQueuePresentKHR        func(queue uintptr, pPresentInfo *VkPresentInfoKHR) int32
	VkCreateRenderPass       func(device uintptr, pCreateInfo *VkRenderPassCreateInfo, pAllocator uintptr, pRenderPass *uint64) int32
	VkDestroyRenderPass      func(device uintptr, renderPass uint64, pAllocator uintptr)

	VkCmdCopyBuffer                        func(commandBuffer uintptr, srcBuffer uint64, dstBuffer uint64, regionCount uint32, pRegions *VkBufferCopy)
	VkCmdCopyBufferToImage                 func(commandBuffer uintptr, srcBuffer uint64, dstImage uint64, dstImageLayout uint32, regionCount uint32, pRegions *VkBufferImageCopy)
	VkCmdCopyImageToBuffer func(commandBuffer uintptr, srcImage uint64, srcImageLayout uint32, dstBuffer uint64, regionCount uint32, pRegions *VkBufferImageCopy)
	VkCmdPipelineBarrier                   func(commandBuffer uintptr, srcStageMask uint32, dstStageMask uint32, dependencyFlags uint32, memoryBarrierCount uint32, pMemoryBarriers *VkMemoryBarrier, bufferMemoryBarrierCount uint32, pBufferMemoryBarriers *VkBufferMemoryBarrier, imageMemoryBarrierCount uint32, pImageMemoryBarriers *VkImageMemoryBarrier)
	VkCmdBeginRenderPass                   func(commandBuffer uintptr, pRenderPassBegin *VkRenderPassBeginInfo, contents uint32)
	VkCmdEndRenderPass                     func(commandBuffer uintptr)
	VkCmdClearAttachments                  func(commandBuffer uintptr, attachmentCount uint32, pAttachments *VkClearAttachment, rectCount uint32, pRects *VkClearRect)
	VkCmdBindPipeline                      func(commandBuffer uintptr, pipelineBindPoint uint32, pipeline uint64)
	VkCmdBindDescriptorSets                func(commandBuffer uintptr, pipelineBindPoint uint32, layout uint64, firstSet uint32, descriptorSetCount uint32, pDescriptorSets *uint64, dynamicOffsetCount uint32, pDynamicOffsets *uint32)
	VkCmdBindVertexBuffers                 func(commandBuffer uintptr, firstBinding uint32, bindingCount uint32, pBuffers *uint64, pOffsets *uint64)
	VkCmdBindIndexBuffer                   func(commandBuffer uintptr, buffer uint64, offset uint64, indexType uint32)
	VkCmdDispatch                          func(commandBuffer uintptr, groupCountX uint32, groupCountY uint32, groupCountZ uint32)
	VkCmdDrawIndexedIndirect               func(commandBuffer uintptr, buffer uint64, offset uint64, drawCount uint32, stride uint32)
	VkCmdDrawIndexed                       func(commandBuffer uintptr, indexCount uint32, instanceCount uint32, firstIndex uint32, vertexOffset int32, firstInstance uint32)
	VkCmdDraw                              func(commandBuffer uintptr, vertexCount uint32, instanceCount uint32, firstVertex uint32, firstInstance uint32)
	VkCmdDrawInstanced                     func(commandBuffer uintptr, vertexCount uint32, instanceCount uint32, firstVertex uint32, firstInstance uint32)
	VkCmdPushConstants                     func(commandBuffer uintptr, layout uint64, stageFlags uint32, offset uint32, size uint32, pValues unsafe.Pointer)
	VkCmdBlitImage                         func(commandBuffer uintptr, srcImage uint64, srcImageLayout uint32, dstImage uint64, dstImageLayout uint32, regionCount uint32, pRegions *VkImageBlit, filter uint32)
	VkCreateCommandPool                    func(device uintptr, pCreateInfo *VkCommandPoolCreateInfo, pAllocator uintptr, pCommandPool *uint64) int32
	VkDestroyCommandPool                   func(device uintptr, commandPool uint64, pAllocator uintptr)
	VkGetDeviceQueue                       func(device uintptr, queueFamilyIndex uint32, queueIndex uint32, pQueue *uintptr)
	VkEnumerateInstanceExtensionProperties func(pLayerName *byte, pPropertyCount *uint32, pProperties *VkExtensionProperties) int32
	VkCreateDescriptorSetLayout            func(device uintptr, pCreateInfo *VkDescriptorSetLayoutCreateInfo, pAllocator uintptr, pSetLayout *uint64) int32
	VkDestroyDescriptorSetLayout           func(device uintptr, descriptorSetLayout uint64, pAllocator uintptr)
	VkCreatePipelineLayout                 func(device uintptr, pCreateInfo *VkPipelineLayoutCreateInfo, pAllocator uintptr, pPipelineLayout *uint64) int32
	VkDestroyPipelineLayout                func(device uintptr, pipelineLayout uint64, pAllocator uintptr)
	VkCreateDescriptorPool                 func(device uintptr, pCreateInfo *VkDescriptorPoolCreateInfo, pAllocator uintptr, pDescriptorPool *uint64) int32
	VkDestroyDescriptorPool                func(device uintptr, descriptorPool uint64, pAllocator uintptr)
	VkAllocateDescriptorSets               func(device uintptr, pAllocateInfo *VkDescriptorSetAllocateInfo, pDescriptorSets *uint64) int32
	VkFreeDescriptorSets                   func(device uintptr, descriptorPool uint64, descriptorSetCount uint32, pDescriptorSets *uint64) int32
	VkUpdateDescriptorSets                 func(device uintptr, descriptorWriteCount uint32, pDescriptorWrites *VkWriteDescriptorSet, descriptorCopyCount uint32, pDescriptorCopies unsafe.Pointer)
	VkCreateGraphicsPipelines              func(device uintptr, pipelineCache uint64, createInfoCount uint32, pCreateInfos *VkGraphicsPipelineCreateInfo, pAllocator uintptr, pPipelines *uint64) int32
	VkCreateComputePipelines               func(device uintptr, pipelineCache uint64, createInfoCount uint32, pCreateInfos *VkComputePipelineCreateInfo, pAllocator uintptr, pPipelines *uint64) int32
	VkDestroyPipeline                      func(device uintptr, pipeline uint64, pAllocator uintptr)
	VkDestroySurfaceKHR                    func(instance uintptr, surface uint64, pAllocator uintptr)


	VkGetSwapchainImagesKHR              func(device uintptr, swapchain uint64, pSwapchainImageCount *uint32, pSwapchainImages *uint64) int32
	VkCreateSampler                      func(device uintptr, pCreateInfo *VkSamplerCreateInfo, pAllocator uintptr, pSampler *uint64) int32
	VkDestroySampler                     func(device uintptr, sampler uint64, pAllocator uintptr)
	VkCmdSetViewport                     func(commandBuffer uintptr, firstViewport uint32, viewportCount uint32, pViewports *VkViewport)
	VkCmdSetScissor                      func(commandBuffer uintptr, firstScissor uint32, scissorCount uint32, pScissors *VkRect2D)
	VkWaitForFences                      func(device uintptr, fenceCount uint32, pFences *uint64, waitAll uint32, timeout uint64) int32
	VkResetFences                        func(device uintptr, fenceCount uint32, pFences *uint64) int32
	VkResetCommandBuffer                 func(commandBuffer uintptr, flags uint32) int32
	VkEnumerateDeviceExtensionProperties func(physicalDevice uintptr, pLayerName *byte, pPropertyCount *uint32, pProperties *VkExtensionProperties) int32
)

var (
	VkGetInstanceProcAddr              func(uintptr, *byte) uintptr
	VkGetDeviceProcAddr                func(uintptr, *byte) uintptr
	VkFlushMappedMemoryRanges          func(uintptr, uint32, *VkMappedMemoryRange) int32
	VkInvalidateMappedMemoryRanges     func(uintptr, uint32, *VkMappedMemoryRange) int32
	VkEnumerateInstanceLayerProperties func(*uint32, *VkLayerProperties) int32
	VkCmdCopyImage                     func(uintptr, uint64, uint32, uint64, uint32, uint32, *VkImageCopy)
)
