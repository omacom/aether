@fragment
fn fs_main(in: RuneShaderIn) -> @location(0) vec4<f32> {
    let t0 = rune_param(0u);
    let duration = max(rune_param(1u), 0.001);
    let head = vec3<f32>(rune_param(4u), rune_param(5u), rune_param(6u));
    let tail = vec3<f32>(rune_param(8u), rune_param(9u), rune_param(10u));
    let p = clamp((u_rune.time - t0) / duration, 0.0, 1.0);
    let eased = 1.0 - pow(1.0 - p, 3.0);
    let size = u_rune.size;
    let px = in.uv * size;
    let d = min(min(px.x, px.y), min(size.x - px.x, size.y - px.y));
    let ring = 1.0 - smoothstep(2.0, 3.0, d);
    let rel = px - 0.5 * size;
    let ang = atan2(rel.y, rel.x);
    let head_ang = radians(-90.0 + 360.0 * eased);
    let tau = 6.2831853;
    let behind = ((head_ang - ang) % tau + tau) % tau;
    let span = radians(70.0);
    let k = 1.0 - clamp(behind / span, 0.0, 1.0);
    let alpha = ring * k * k * (1.0 - smoothstep(0.85, 1.0, p));
    let lin = mix(tail, head, k);
    return rune_from_srgb(vec4<f32>(rune_linear_to_srgb(lin), alpha));
}
