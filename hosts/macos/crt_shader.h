#pragma once
#include <math.h>
#include <stdint.h>

/* Metal form of internal/crt/shader.glsl: the same profiles, compiled when the
   view starts, plus mode 0, the plain frame (nearest), for variable refresh
   presentation without CRT. Keep the profiles in step. The vertex function draws the letterboxed
   layer as one strip with the top row at v=0. */
static const char *const pf_crt_metal_source =
"#include <metal_stdlib>\n"
"using namespace metal;\n"
"struct PFVertex { float4 position [[position]]; float2 uv; };\n"
"struct PFParams { float2 source; int mode; float strength; };\n"
"vertex PFVertex pf_crt_vertex(uint id [[vertex_id]]) {\n"
"    float2 p = float2((id & 1u) ? 1.0 : -1.0, (id & 2u) ? 1.0 : -1.0);\n"
"    PFVertex o;\n"
"    o.position = float4(p, 0.0, 1.0);\n"
"    o.uv = float2((p.x + 1.0) * 0.5, (1.0 - p.y) * 0.5);\n"
"    return o;\n"
"}\n"
"static float3 pf_linear(float3 c) {\n"
"    return select(c / 12.92, pow((c + 0.055) / 1.055, float3(2.4)), c >= float3(0.04046));\n"
"}\n"
"static float3 pf_display(float3 c) {\n"
"    c = clamp(c, 0.0, 1.0);\n"
"    return select(12.92 * c, 1.055 * pow(c, float3(1.0 / 2.4)) - 0.055, c >= float3(0.0031309));\n"
"}\n"
"static float3 pf_texel(texture2d<float> t, float x, float y, float2 size) {\n"
"    uint2 p = uint2(clamp(x, 0.0, size.x - 1.0), clamp(y, 0.0, size.y - 1.0));\n"
"    return pf_linear(t.read(p).rgb);\n"
"}\n"
"static float pf_smooth(float x) {\n"
"    x = clamp(x, 0.0, 1.0);\n"
"    return x * x * (3.0 - 2.0 * x);\n"
"}\n"
"static float4 pf_horizontal(float f, int mode) {\n"
"    float4 d = float4(f + 1.0, f, f - 1.0, f - 2.0);\n"
"    if (mode == 1) {\n"
"        float4 w = exp2(-3.2 * d * d);\n"
"        return w / dot(w, float4(1.0));\n"
"    }\n"
"    if (mode == 2) {\n"
"        float4 a = abs(d);\n"
"        float4 nearTap = 1.0 + a * a * (1.5 * a - 2.5);\n"
"        float4 farTap = 2.0 + a * (-4.0 + a * (2.5 - 0.5 * a));\n"
"        return mix(nearTap, farTap, step(float4(1.0), a));\n"
"    }\n"
"    float m = pf_smooth((f - 0.24) / 0.52);\n"
"    return float4(0.0, 1.0 - m, m, 0.0);\n"
"}\n"
"static float3 pf_scanline(texture2d<float> t, float y, float base, float4 w, float2 size, int mode) {\n"
"    float3 a = pf_texel(t, base - 1.0, y, size);\n"
"    float3 b = pf_texel(t, base, y, size);\n"
"    float3 c = pf_texel(t, base + 1.0, y, size);\n"
"    float3 d = pf_texel(t, base + 2.0, y, size);\n"
"    float3 v = a * w.x + b * w.y + c * w.z + d * w.w;\n"
"    if (mode == 2) v = max(min(b, c), min(max(b, c), v));\n"
"    return v;\n"
"}\n"
"static float pf_cosine(float d) {\n"
"    return (0.5 + 0.5 * cos(6.2831853 * min(0.5, d * 0.64))) * 1.28;\n"
"}\n"
"static float pf_beam(float d, float3 line) {\n"
"    float level = min(7.0, floor(max(line.r, max(line.g, line.b)) * 7.998));\n"
"    float width = 0.28 + 0.19 * level / 7.0;\n"
"    float d2 = d * d;\n"
"    return exp(-d2 / (2.0 * width * width)) * (1.0 - d2 * d2) / (2.38 * width);\n"
"}\n"
"fragment float4 pf_crt_fragment(PFVertex in [[stage_in]], texture2d<float> t [[texture(0)]],\n"
"                                constant PFParams &p [[buffer(0)]]) {\n"
"    if (p.mode == 0) {\n"
"        uint2 q = uint2(clamp(floor(in.uv * p.source), float2(0.0), p.source - 1.0));\n"
"        return float4(t.read(q).rgb, 1.0);\n"
"    }\n"
"    float2 position = in.uv * p.source - 0.5;\n"
"    float2 base = floor(position);\n"
"    float2 f = position - base;\n"
"    float4 w = pf_horizontal(f.x, p.mode);\n"
"    float3 first = pf_scanline(t, clamp(base.y, 0.0, p.source.y - 1.0), base.x, w, p.source, p.mode);\n"
"    float3 second = pf_scanline(t, clamp(base.y + 1.0, 0.0, p.source.y - 1.0), base.x, w, p.source, p.mode);\n"
"    float a, b;\n"
"    if (p.mode == 1) {\n"
"        a = pf_cosine(f.y);\n"
"        b = pf_cosine(1.0 - f.y);\n"
"    } else if (p.mode == 2) {\n"
"        a = pf_beam(f.y, first);\n"
"        b = pf_beam(1.0 - f.y, second);\n"
"    } else {\n"
"        float energy = 1.0 + 0.11 * cos(6.2831853 * f.y);\n"
"        b = pf_smooth(f.y) * energy;\n"
"        a = energy - b;\n"
"    }\n"
"    float s = p.strength;\n"
"    float weightA = (1.0 - f.y) * (1.0 - s) + a * s;\n"
"    float weightB = f.y * (1.0 - s) + b * s;\n"
"    return float4(pf_display(first * weightA + second * weightB), 1.0);\n"
"}\n";

typedef struct { float source[2]; int32_t mode; float strength; } PFCRTParams;

/* Same as crt.ScanlineStrength in Go. */
static inline float pf_crt_strength(int source_height, double output_height) {
    if (source_height <= 0 || output_height <= 0) return 0;
    double scale = output_height / source_height;
    double x = fmin(1, fmax(0, (scale - 1.05) / 1.25));
    double footprint = M_PI / scale;
    return (float)(x * x * (3 - 2 * x) * fmax(0, sin(footprint) / footprint));
}
