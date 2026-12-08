use std::sync::LazyLock;

use rune::ShaderSpec;

pub const OKLAB: &str = include_str!("shaders/oklab.wgsl");
pub const FIELD2D: &str = include_str!("shaders/field2d.wgsl");
pub const RAMP: &str = include_str!("shaders/ramp.wgsl");
pub const SWEEP: &str = include_str!("shaders/sweep.wgsl");

/// `AETHER_NO_SHADERS=1` drops every element shader so a frame holds only the commit-time
/// fallback fills, which is exactly what the degraded `CpuPainter` paints. Lets
/// `--snap .. --cpu-boot DIR` verify the CPU path headlessly.
pub fn enabled() -> bool {
    static ON: LazyLock<bool> = LazyLock::new(|| std::env::var_os("AETHER_NO_SHADERS").is_none_or(|v| v.is_empty() || v == "0"));
    *ON
}

pub static FIELD_SPEC: LazyLock<ShaderSpec> = LazyLock::new(|| ShaderSpec::new(format!("{OKLAB}\n{FIELD2D}")));
pub static RAMP_SPEC: LazyLock<ShaderSpec> = LazyLock::new(|| ShaderSpec::new(format!("{OKLAB}\n{RAMP}")));
pub static SWEEP_SPEC: LazyLock<ShaderSpec> = LazyLock::new(|| ShaderSpec::new(SWEEP));

#[cfg(test)]
mod tests {
    use super::*;

    fn validate(body: &str) {
        let source = format!("{}\n{body}", rune::ELEMENT_SHADER_PRELUDE_WGSL);
        let module = naga::front::wgsl::parse_str(&source).unwrap_or_else(|e| panic!("{}", e.emit_to_string(&source)));
        naga::valid::Validator::new(naga::valid::ValidationFlags::all(), naga::valid::Capabilities::default())
            .validate(&module)
            .unwrap_or_else(|e| panic!("{e:?}"));
    }

    #[test]
    fn field_shader_passes_naga() {
        validate(&format!("{OKLAB}\n{FIELD2D}"));
    }

    #[test]
    fn ramp_shader_passes_naga() {
        validate(&format!("{OKLAB}\n{RAMP}"));
    }

    #[test]
    fn sweep_shader_passes_naga() {
        validate(SWEEP);
    }
}
