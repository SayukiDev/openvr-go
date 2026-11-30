package openvr

import "unsafe"

// RenderModel (RenderModel_t) and RenderModelTextureMap
// (RenderModel_TextureMap_t) are returned by IVRRenderModels as pointers into
// memory owned by the runtime. Their C layout differs between Windows and
// Linux (#pragma pack(4)), so the fields are private and read through
// methods. The per-OS definitions live in rendermodel_*.go.

// Vertices returns the vertex data. The slice aliases runtime memory and is
// valid until the model is passed to IVRRenderModels.FreeRenderModel.
func (m *RenderModel) Vertices() []RenderModelVertex {
	p := (*RenderModelVertex)(m.vertexPtr())
	if p == nil {
		return nil
	}
	return unsafe.Slice(p, m.vertexCount)
}

// Indices returns the triangle list indices (3 per triangle). The slice
// aliases runtime memory and is valid until the model is freed.
func (m *RenderModel) Indices() []uint16 {
	p := (*uint16)(m.indexPtr())
	if p == nil {
		return nil
	}
	return unsafe.Slice(p, int(m.triangleCount)*3)
}

// TriangleCount returns the number of triangles.
func (m *RenderModel) TriangleCount() uint32 { return m.triangleCount }

// DiffuseTextureID returns the id to pass to IVRRenderModels.LoadTexture_Async,
// or a negative value if the model has no texture.
func (m *RenderModel) DiffuseTextureID() TextureID { return m.diffuseTextureID }

// Width returns the texture width in pixels.
func (t *RenderModelTextureMap) Width() uint16 { return t.width }

// Height returns the texture height in pixels.
func (t *RenderModelTextureMap) Height() uint16 { return t.height }

// Format returns the pixel format of the texture data.
func (t *RenderModelTextureMap) Format() EVRRenderModelTextureFormat { return t.format }

// MipLevels returns the number of mip levels in the texture data.
func (t *RenderModelTextureMap) MipLevels() uint16 { return t.mipLevels }

// DataPtr returns the raw pointer to the texture data.
func (t *RenderModelTextureMap) DataPtr() unsafe.Pointer { return t.dataPtr() }

// Data returns the pixels of the first mip level for the uncompressed
// VRRenderModelTextureFormatRGBA8SRGB format (width * height * 4 bytes). For
// other formats it returns nil; use DataPtr. The slice aliases runtime memory
// and is valid until the texture is passed to IVRRenderModels.FreeTexture.
func (t *RenderModelTextureMap) Data() []byte {
	if t.format != VRRenderModelTextureFormatRGBA8SRGB || t.dataPtr() == nil {
		return nil
	}
	return unsafe.Slice((*byte)(t.dataPtr()), int(t.width)*int(t.height)*4)
}
