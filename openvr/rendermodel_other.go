//go:build !linux

package openvr

import "unsafe"

// RenderModel is the RenderModel_t struct (natural alignment).
type RenderModel struct {
	vertexData       *RenderModelVertex // const RenderModel_Vertex_t * rVertexData
	vertexCount      uint32             // uint32_t unVertexCount
	indexData        *uint16            // const uint16_t * rIndexData
	triangleCount    uint32             // uint32_t unTriangleCount
	diffuseTextureID TextureID          // TextureID_t diffuseTextureId
}

func (m *RenderModel) vertexPtr() unsafe.Pointer { return unsafe.Pointer(m.vertexData) }
func (m *RenderModel) indexPtr() unsafe.Pointer  { return unsafe.Pointer(m.indexData) }

// RenderModelTextureMap is the RenderModel_TextureMap_t struct (natural alignment).
type RenderModelTextureMap struct {
	width     uint16                      // uint16_t unWidth
	height    uint16                      // uint16_t unHeight
	data      *byte                       // const uint8_t * rubTextureMapData
	format    EVRRenderModelTextureFormat // EVRRenderModelTextureFormat format
	mipLevels uint16                      // uint16_t unMipLevels
}

func (t *RenderModelTextureMap) dataPtr() unsafe.Pointer { return unsafe.Pointer(t.data) }
