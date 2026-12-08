fn ramp_stop(i: u32) -> vec3<f32> {
    let b = 4u + i * 4u;
    return vec3<f32>(rune_param(b), rune_param(b + 1u), rune_param(b + 2u));
}

@fragment
fn fs_main(in: RuneShaderIn) -> @location(0) vec4<f32> {
    let n = max(u32(rune_param(0u) + 0.5), 2u);
    let lanes = max(u32(rune_param(1u) + 0.5), 1u);
    let lane = min(u32(clamp(in.uv.y, 0.0, 0.999) * f32(lanes)), lanes - 1u);
    let t = clamp(in.uv.x, 0.0, 1.0) * f32(n - 1u);
    let i = min(u32(t), n - 2u);
    let a = linear_to_oklab(ramp_stop(lane * n + i));
    let b = linear_to_oklab(ramp_stop(lane * n + i + 1u));
    let lin = oklab_to_linear(mix(a, b, t - f32(i)));
    return rune_from_srgb(vec4<f32>(rune_linear_to_srgb(lin), 1.0));
}
