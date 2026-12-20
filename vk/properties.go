package vk

import "fmt"

// Vulkan 1.0 core ABI. Keep the complete limits/sparse structs: Vulkan writes
// their entire storage when querying VkPhysicalDeviceProperties.
// https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html
// https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html
type VkPhysicalDeviceProperties struct {
	APIVersion, DriverVersion, VendorID, DeviceID, DeviceType uint32
	DeviceName [256]byte
	PipelineCacheUUID [16]byte
	Limits VkPhysicalDeviceLimits
	SparseProperties VkPhysicalDeviceSparseProperties
}
type VkPhysicalDeviceSparseProperties struct {
	ResidencyStandard2DBlockShape uint32
	ResidencyStandard2DMultisampleBlockShape uint32
	ResidencyStandard3DBlockShape uint32
	ResidencyAlignedMipSize uint32
	ResidencyNonResidentStrict uint32
}
type VkPhysicalDeviceLimits struct {
	MaxImageDimension1D uint32
	MaxImageDimension2D uint32
	MaxImageDimension3D uint32
	MaxImageDimensionCube uint32
	MaxImageArrayLayers uint32
	MaxTexelBufferElements uint32
	MaxUniformBufferRange uint32
	MaxStorageBufferRange uint32
	MaxPushConstantsSize uint32
	MaxMemoryAllocationCount uint32
	MaxSamplerAllocationCount uint32
	BufferImageGranularity uint64
	SparseAddressSpaceSize uint64
	MaxBoundDescriptorSets uint32
	MaxPerStageDescriptorSamplers uint32
	MaxPerStageDescriptorUniformBuffers uint32
	MaxPerStageDescriptorStorageBuffers uint32
	MaxPerStageDescriptorSampledImages uint32
	MaxPerStageDescriptorStorageImages uint32
	MaxPerStageDescriptorInputAttachments uint32
	MaxPerStageResources uint32
	MaxDescriptorSetSamplers uint32
	MaxDescriptorSetUniformBuffers uint32
	MaxDescriptorSetUniformBuffersDynamic uint32
	MaxDescriptorSetStorageBuffers uint32
	MaxDescriptorSetStorageBuffersDynamic uint32
	MaxDescriptorSetSampledImages uint32
	MaxDescriptorSetStorageImages uint32
	MaxDescriptorSetInputAttachments uint32
	MaxVertexInputAttributes uint32
	MaxVertexInputBindings uint32
	MaxVertexInputAttributeOffset uint32
	MaxVertexInputBindingStride uint32
	MaxVertexOutputComponents uint32
	MaxTessellationGenerationLevel uint32
	MaxTessellationPatchSize uint32
	MaxTessellationControlPerVertexInputComponents uint32
	MaxTessellationControlPerVertexOutputComponents uint32
	MaxTessellationControlPerPatchOutputComponents uint32
	MaxTessellationControlTotalOutputComponents uint32
	MaxTessellationEvaluationInputComponents uint32
	MaxTessellationEvaluationOutputComponents uint32
	MaxGeometryShaderInvocations uint32
	MaxGeometryInputComponents uint32
	MaxGeometryOutputComponents uint32
	MaxGeometryOutputVertices uint32
	MaxGeometryTotalOutputComponents uint32
	MaxFragmentInputComponents uint32
	MaxFragmentOutputAttachments uint32
	MaxFragmentDualSrcAttachments uint32
	MaxFragmentCombinedOutputResources uint32
	MaxComputeSharedMemorySize uint32
	MaxComputeWorkGroupCount [3]uint32
	MaxComputeWorkGroupInvocations uint32
	MaxComputeWorkGroupSize [3]uint32
	SubPixelPrecisionBits uint32
	SubTexelPrecisionBits uint32
	MipmapPrecisionBits uint32
	MaxDrawIndexedIndexValue uint32
	MaxDrawIndirectCount uint32
	MaxSamplerLodBias float32
	MaxSamplerAnisotropy float32
	MaxViewports uint32
	MaxViewportDimensions [2]uint32
	ViewportBoundsRange [2]float32
	ViewportSubPixelBits uint32
	MinMemoryMapAlignment uintptr
	MinTexelBufferOffsetAlignment uint64
	MinUniformBufferOffsetAlignment uint64
	MinStorageBufferOffsetAlignment uint64
	MinTexelOffset int32
	MaxTexelOffset uint32
	MinTexelGatherOffset int32
	MaxTexelGatherOffset uint32
	MinInterpolationOffset float32
	MaxInterpolationOffset float32
	SubPixelInterpolationOffsetBits uint32
	MaxFramebufferWidth uint32
	MaxFramebufferHeight uint32
	MaxFramebufferLayers uint32
	FramebufferColorSampleCounts uint32
	FramebufferDepthSampleCounts uint32
	FramebufferStencilSampleCounts uint32
	FramebufferNoAttachmentsSampleCounts uint32
	MaxColorAttachments uint32
	SampledImageColorSampleCounts uint32
	SampledImageIntegerSampleCounts uint32
	SampledImageDepthSampleCounts uint32
	SampledImageStencilSampleCounts uint32
	StorageImageSampleCounts uint32
	MaxSampleMaskWords uint32
	TimestampComputeAndGraphics uint32
	TimestampPeriod float32
	MaxClipDistances uint32
	MaxCullDistances uint32
	MaxCombinedClipAndCullDistances uint32
	DiscreteQueuePriorities uint32
	PointSizeRange [2]float32
	LineWidthRange [2]float32
	PointSizeGranularity float32
	LineWidthGranularity float32
	StrictLines uint32
	StandardSampleLocations uint32
	OptimalBufferCopyOffsetAlignment uint64
	OptimalBufferCopyRowPitchAlignment uint64
	NonCoherentAtomSize uint64
}

type VkQueryPoolCreateInfo struct {
	SType uint32
	PNext uintptr
	Flags uint32
	QueryType uint32
	QueryCount uint32
	PipelineStatistics uint32
}
const (
	VK_QUERY_TYPE_TIMESTAMP = 2
	VK_QUERY_RESULT_64_BIT = 1
	VK_QUERY_RESULT_WITH_AVAILABILITY_BIT = 4
)

// FindMemoryType returns the first memory type index matching typeBits and required property flags.
func FindMemoryType(memProps *VkPhysicalDeviceMemoryProperties, typeBits, properties uint32) (uint32, error) {
	if memProps == nil {
		return 0, fmt.Errorf("vk: nil memory properties")
	}
	for i := uint32(0); i < memProps.MemoryTypeCount && i < uint32(len(memProps.MemoryTypes)); i++ {
		if (typeBits&(1<<i)) != 0 && (memProps.MemoryTypes[i].PropertyFlags&properties) == properties {
			return i, nil
		}
	}
	return 0, fmt.Errorf("vk: no suitable memory type (bits=0x%x props=0x%x)", typeBits, properties)
}
