package openvr

import "unsafe"

// On Linux these structs are compiled with #pragma pack(4): their alignment
// is 4 and some pointers sit at offsets that are not a multiple of 8. All
// pointers are stored as two uint32 halves, which gives the Go structs the
// same alignment, field offsets and size as the C ones.

// RenderModel is the RenderModel_t struct (pack(4): offsets 0, 8, 12, 20, 24; size 28).
type RenderModel struct {
	vertexData       [2]uint32 // const RenderModel_Vertex_t * rVertexData
	vertexCount      uint32    // uint32_t unVertexCount
	indexData        [2]uint32 // const uint16_t * rIndexData
	triangleCount    uint32    // uint32_t unTriangleCount
	diffuseTextureID TextureID // TextureID_t diffuseTextureId
}

func (m *RenderModel) vertexPtr() unsafe.Pointer { return joinPtr(m.vertexData) }
func (m *RenderModel) indexPtr() unsafe.Pointer  { return joinPtr(m.indexData) }

// RenderModelTextureMap is the RenderModel_TextureMap_t struct (pack(4): offsets 0, 2, 4, 12, 16; size 20).
type RenderModelTextureMap struct {
	width     uint16                      // uint16_t unWidth
	height    uint16                      // uint16_t unHeight
	data      [2]uint32                   // const uint8_t * rubTextureMapData
	format    EVRRenderModelTextureFormat // EVRRenderModelTextureFormat format
	mipLevels uint16                      // uint16_t unMipLevels
}

func (t *RenderModelTextureMap) dataPtr() unsafe.Pointer { return joinPtr(t.data) }

// joinPtr rebuilds a pointer to runtime (non-Go) memory from its two
// little-endian halves.
func joinPtr(h [2]uint32) unsafe.Pointer {
	p := uintptr(h[0]) | uintptr(h[1])<<32
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}
