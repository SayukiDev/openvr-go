/*
 * Helper library for TestABI. Each function mirrors the shape of an OpenVR
 * function table entry that passes or returns structs / floats by value, so
 * that the calling convention handling can be verified without a VR runtime.
 */
#include <stdint.h>
#include <stdbool.h>

#ifdef _WIN32
#define EXPORT __declspec(dllexport)
#else
#define EXPORT __attribute__((visibility("default")))
#endif

typedef struct { float v[2]; } HmdVector2_t;
typedef struct { float r, g, b, a; } HmdColor_t;
typedef struct { HmdVector2_t vTopLeft, vBottomRight; } HmdRect2_t;
typedef struct { float m[3][4]; } HmdMatrix34_t;
typedef struct { float m[4][4]; } HmdMatrix44_t;
typedef struct { const HmdVector2_t *pVertexData; uint32_t unTriangleCount; } HiddenAreaMesh_t;

/* IVROverlay::GetTransformForOverlayCoordinates: 8 byte struct by value */
EXPORT int32_t abi_vec2(uint64_t handle, int32_t origin, HmdVector2_t coords, HmdMatrix34_t *out)
{
	out->m[0][0] = coords.v[0];
	out->m[0][1] = coords.v[1];
	out->m[0][2] = (float)handle;
	out->m[0][3] = (float)origin;
	return 7;
}

/* IVRChaperone::SetSceneColor: 16 byte all-float struct by value */
EXPORT float abi_color(HmdColor_t c)
{
	return c.r + 2 * c.g + 4 * c.b + 8 * c.a;
}

/* IVROverlay::SetKeyboardPositionForOverlay: nested 16 byte struct by value */
EXPORT float abi_rect(uint64_t handle, HmdRect2_t r)
{
	return r.vTopLeft.v[0] + 2 * r.vTopLeft.v[1] + 4 * r.vBottomRight.v[0] + 8 * r.vBottomRight.v[1] + (float)handle;
}

/* IVRSystem::GetEyeToHeadTransform: 48 byte struct return */
EXPORT HmdMatrix34_t abi_ret34(int32_t eye)
{
	HmdMatrix34_t m;
	for (int i = 0; i < 12; i++)
		m.m[i / 4][i % 4] = (float)(eye * 100 + i);
	return m;
}

/* IVRSystem::GetProjectionMatrix: 64 byte struct return with float arguments */
EXPORT HmdMatrix44_t abi_ret44(int32_t eye, float nearZ, float farZ)
{
	HmdMatrix44_t m;
	for (int i = 0; i < 16; i++)
		m.m[i / 4][i % 4] = (float)(eye * 100 + i) + nearZ + farZ;
	return m;
}

/* IVRCompositor::GetCurrentFadeColor: 16 byte all-float struct return */
EXPORT HmdColor_t abi_retcolor(bool background)
{
	HmdColor_t c = { 0.25f, 0.5f, 0.75f, background ? 1.0f : 2.0f };
	return c;
}

/* IVRSystem::GetHiddenAreaMesh: 16 byte pointer + integer struct return */
static const HmdVector2_t mesh_vertices[3] = { { { 1, 2 } }, { { 3, 4 } }, { { 5, 6 } } };
EXPORT HiddenAreaMesh_t abi_retmesh(int32_t eye, int32_t type)
{
	HiddenAreaMesh_t m = { mesh_vertices, (uint32_t)(eye * 10 + type) };
	return m;
}

/* IVRCompositor::FadeToColor: more float arguments than float registers on Win64 */
EXPORT float abi_floats(float seconds, float r, float g, float b, float a, bool background)
{
	return seconds + 2 * r + 4 * g + 8 * b + 16 * a + (background ? 32 : 0);
}

/* IVRInput::TriggerHapticVibrationAction: integers and floats mixed, stack arguments */
EXPORT double abi_mixed(uint64_t action, float start, float duration, float freq, float amplitude, uint64_t device)
{
	return (double)action + start + 2 * duration + 4 * freq + 8 * amplitude + (double)device * 16;
}

/* bool arguments, return values and out parameters */
EXPORT bool abi_bool(bool in, bool *out)
{
	*out = !in;
	return in;
}

/* IVRSystem::GetPropErrorNameFromEnum: const char * return value, may be NULL */
EXPORT const char *abi_str(int32_t which)
{
	return which ? "VRInitError_None" : (const char *)0;
}

/* const char * argument */
EXPORT uint32_t abi_strlen(const char *s)
{
	uint32_t n = 0;
	while (s[n])
		n++;
	return n;
}

/* IVRIPCResourceManagerClient::NewSharedVulkanImage: 11 arguments */
EXPORT uint32_t abi_many(uint64_t a, uint32_t b, const uint32_t *c, uint32_t d, uint32_t e, uint32_t f,
	uint32_t g, uint32_t h, const uint32_t *i, uint32_t *j, uint32_t *k)
{
	*j = 10;
	*k = 11;
	return (uint32_t)a + b + *c + d + e + f + g + h + *i;
}
