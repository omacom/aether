fn hsv_to_srgb(h: f32, s: f32, v: f32) -> vec3<f32> {
    let k = (vec3<f32>(5.0, 3.0, 1.0) + vec3<f32>(h * 6.0)) % vec3<f32>(6.0);
    return vec3<f32>(v) - v * s * clamp(min(k, vec3<f32>(4.0) - k), vec3<f32>(0.0), vec3<f32>(1.0));
}

fn hsl_to_srgb(h: f32, s: f32, l: f32) -> vec3<f32> {
    let k = (vec3<f32>(0.0, 8.0, 4.0) + vec3<f32>(h * 12.0)) % vec3<f32>(12.0);
    let a = s * min(l, 1.0 - l);
    return vec3<f32>(l) - a * clamp(min(k - vec3<f32>(3.0), vec3<f32>(9.0) - k), vec3<f32>(-1.0), vec3<f32>(1.0));
}

@fragment
fn fs_main(in: RuneShaderIn) -> @location(0) vec4<f32> {
    let mode = u32(rune_param(0u) + 0.5);
    let hue = radians(rune_param(1u));
    let flags = u32(rune_param(7u) + 0.5);
    let partner = vec3<f32>(rune_param(8u), rune_param(9u), rune_param(10u));
    let well = vec3<f32>(rune_param(12u), rune_param(13u), rune_param(14u));
    let inset = rune_param(16u);
    let plot = (in.uv * u_rune.size - vec2<f32>(inset)) / max(u_rune.size - vec2<f32>(2.0 * inset), vec2<f32>(1.0));
    let x = clamp(plot.x, 0.0, 1.0);
    let y = 1.0 - clamp(plot.y, 0.0, 1.0);

    var lab = vec3<f32>(0.0);
    if (mode == 1u) {
        let r = rune_param(5u);
        lab = vec3<f32>(rune_param(6u), (x * 2.0 - 1.0) * r, (y * 2.0 - 1.0) * r);
    } else {
        let chroma = x * rune_param(2u);
        lab = vec3<f32>(mix(rune_param(3u), rune_param(4u), y), chroma * cos(hue), chroma * sin(hue));
    }
    let raw = oklab_to_linear(lab);
    var excess = gamut_excess(raw);
    var lin = raw;
    if (mode == 3u) {
        lin = rune_srgb_to_linear(hsv_to_srgb(rune_param(1u) / 360.0, x, y));
        excess = -1.0;
    }
    if (mode == 4u) {
        lin = rune_srgb_to_linear(hsl_to_srgb(x, rune_param(1u), y));
        excess = -1.0;
    }
    let outside = excess > 0.0;
    if (outside) {
        let h0 = atan2(lab.z, lab.y);
        let c1 = fit_chroma(lab.x, length(lab.yz), h0);
        lin = oklab_to_linear(vec3<f32>(lab.x, c1 * cos(h0), c1 * sin(h0)));
    }
    lin = clamp(lin, vec3<f32>(0.0), vec3<f32>(1.0));
    let lum = rel_lum(lin);
    let cr = contrast_of(lum, rel_lum(partner));

    let w_ex = max(fwidth(excess), 1e-6);
    let w_cr = max(fwidth(cr), 1e-6);

    if (outside) {
        lin = mix(lin, well, select(0.62, 0.85, rel_lum(well) > 0.25));
    }
    var srgb = rune_linear_to_srgb(lin);
    let ink = select(vec3<f32>(1.0), vec3<f32>(0.0), lum > 0.36);

    var edge = 0.0;
    if ((flags & 1u) != 0u) {
        let in_plot = f32(all(plot >= vec2<f32>(0.0)) && all(plot <= vec2<f32>(1.0)));
        edge = (1.0 - smoothstep(0.0, 1.25, abs(excess) / w_ex)) * 0.70 * smoothstep(0.03, 0.05, lab.x) * in_plot;
    }
    if ((flags & 2u) != 0u) {
        let inside = 1.0 - f32(outside);
        let dash = step(0.5, fract(in.uv.x * u_rune.size.x / 7.0));
        let a45 = (1.0 - smoothstep(0.0, 1.1, abs(cr - 4.5) / w_cr)) * 0.62;
        let a30 = (1.0 - smoothstep(0.0, 1.1, abs(cr - 3.0) / w_cr)) * 0.50 * dash;
        edge = max(edge, max(a45, a30) * inside);
    }
    srgb = mix(srgb, ink, edge);
    return rune_from_srgb(vec4<f32>(srgb, 1.0));
}
