fn oklab_to_linear(lab: vec3<f32>) -> vec3<f32> {
    let l_ = lab.x + 0.3963377774 * lab.y + 0.2158037573 * lab.z;
    let m_ = lab.x - 0.1055613458 * lab.y - 0.0638541728 * lab.z;
    let s_ = lab.x - 0.0894841775 * lab.y - 1.2914855480 * lab.z;
    let l = l_ * l_ * l_;
    let m = m_ * m_ * m_;
    let s = s_ * s_ * s_;
    return vec3<f32>(
         4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
        -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
        -0.0041960863 * l - 0.7034186147 * m + 1.7076147010 * s);
}

fn linear_to_oklab(c: vec3<f32>) -> vec3<f32> {
    let l = pow(max(0.4122214708 * c.x + 0.5363325363 * c.y + 0.0514459929 * c.z, 0.0), 1.0 / 3.0);
    let m = pow(max(0.2119034982 * c.x + 0.6806995451 * c.y + 0.1073969566 * c.z, 0.0), 1.0 / 3.0);
    let s = pow(max(0.0883024619 * c.x + 0.2817188376 * c.y + 0.6299787005 * c.z, 0.0), 1.0 / 3.0);
    return vec3<f32>(
        0.2104542553 * l + 0.7936177850 * m - 0.0040720468 * s,
        1.9779984951 * l - 2.4285922050 * m + 0.4505937099 * s,
        0.0259040371 * l + 0.7827717662 * m - 0.8086757660 * s);
}

fn gamut_excess(lin: vec3<f32>) -> f32 {
    return max(max(lin.x, max(lin.y, lin.z)) - 1.0, -min(lin.x, min(lin.y, lin.z)));
}

fn fit_chroma(lightness: f32, chroma: f32, h: f32) -> f32 {
    var lo = 0.0;
    var hi = chroma;
    for (var i = 0; i < 10; i++) {
        let mid = 0.5 * (lo + hi);
        if (gamut_excess(oklab_to_linear(vec3<f32>(lightness, mid * cos(h), mid * sin(h)))) > 0.0005) {
            hi = mid;
        } else {
            lo = mid;
        }
    }
    return lo;
}

fn rel_lum(lin: vec3<f32>) -> f32 {
    return dot(clamp(lin, vec3<f32>(0.0), vec3<f32>(1.0)), vec3<f32>(0.2126, 0.7152, 0.0722));
}

fn contrast_of(a: f32, b: f32) -> f32 {
    return (max(a, b) + 0.05) / (min(a, b) + 0.05);
}
