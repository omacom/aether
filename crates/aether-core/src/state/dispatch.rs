use serde::{Deserialize, de::DeserializeOwned};
use serde_json::{Value, json};

use super::{SaveThemeRequest, SharedEditor, Variant, edits::ShiftBehavior};
use crate::{
    Result,
    color::{AuditOptions, Colors, GroupShift, LockedKeys, audit_palette},
    error,
    ipc::{IpcRequest, IpcResponse},
    omarchy,
};

#[derive(Default, Deserialize)]
#[serde(default)]
struct ThemeParam {
    theme: String,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct ColorsParams {
    colors: Colors,
    mode: String,
    native_colors: Colors,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct ShiftParams {
    group: String,
    keys: Vec<String>,
    lightness: f64,
    chroma_scale: f64,
    chroma_shift: f64,
    shift_a: f64,
    shift_b: f64,
    hue_shift: f64,
    toward_hex: String,
    toward_amount: f64,
    surface_spread: f64,
    bake: bool,
    enforce_contrast: bool,
    min_fg_contrast: f64,
    min_ansi_contrast: f64,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct ResetParams {
    group: String,
    reload_from_disk: bool,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct VariantsParams {
    variants: Vec<Variant>,
    select: String,
    replace: bool,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct NameParam {
    name: String,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct LocksParam {
    locks: LockedKeys,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct PathParam {
    path: String,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct AppParams {
    app: String,
    colors: Colors,
    clear: bool,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct ExtractParams {
    path: String,
    mode: String,
    light: Option<bool>,
    name: String,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct AuditParams {
    #[serde(flatten)]
    options: AuditOptions,
    fix: bool,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct PreviewParam {
    revert: bool,
}

fn parse<T: DeserializeOwned + Default>(params: Value) -> Result<T> {
    if params.is_null() {
        Ok(T::default())
    } else {
        Ok(serde_json::from_value(params)?)
    }
}

impl SharedEditor {
    pub fn handle_ipc_request(&self, request: IpcRequest) -> IpcResponse {
        match self.dispatch(request) {
            Ok((data, changed)) => {
                if changed && let Some(listener) = &self.change_listener {
                    listener();
                }
                IpcResponse::success(data)
            }
            Err(err) => IpcResponse::failure(err.to_string()),
        }
    }

    fn dispatch(&self, IpcRequest { cmd, params }: IpcRequest) -> Result<(Value, bool)> {
        let command = cmd.trim().to_ascii_lowercase();
        let changed = !matches!(
            command.as_str(),
            "ping" | "get_state" | "status" | "list_themes" | "apply_preview" | "audit_palette"
        );
        let data = match command.as_str() {
            "ping" => json!({"pong": true}),
            "get_state" | "status" => serde_json::to_value(self.snapshot())?,
            "list_themes" => serde_json::to_value(omarchy::list_theme_summaries()?)?,
            "open_theme" => {
                let p: ThemeParam = parse(params)?;
                serde_json::to_value(self.lock().open_theme(&p.theme)?)?
            }
            "set_colors" => {
                let p: ColorsParams = parse(params)?;
                serde_json::to_value(self.lock().set_colors(p.colors, &p.mode, p.native_colors)?)?
            }
            "shift_colors" => {
                let p: ShiftParams = parse(params)?;
                let shift = GroupShift {
                    lightness: p.lightness,
                    chroma_scale: p.chroma_scale,
                    chroma_shift: p.chroma_shift,
                    shift_a: p.shift_a,
                    shift_b: p.shift_b,
                    hue_shift: p.hue_shift,
                    toward_hex: p.toward_hex,
                    toward_amount: p.toward_amount,
                    surface_spread: p.surface_spread,
                };
                let behavior = ShiftBehavior {
                    bake: p.bake,
                    enforce_contrast: p.enforce_contrast.then_some(AuditOptions {
                        min_fg_contrast: p.min_fg_contrast,
                        min_ansi_contrast: p.min_ansi_contrast,
                        ..Default::default()
                    }),
                };
                serde_json::to_value(
                    self.lock()
                        .shift_with_options(&p.group, &p.keys, shift, behavior, None)?,
                )?
            }
            "reset_shifts" => {
                let p: ResetParams = parse(params)?;
                let mut editor = self.lock();
                let snap = if p.reload_from_disk {
                    editor.reload_from_disk()?
                } else {
                    editor.reset_group_shift(&p.group)
                };
                serde_json::to_value(snap)?
            }
            "push_variants" => {
                let p: VariantsParams = parse(params)?;
                serde_json::to_value(
                    self.lock()
                        .push_variants(p.variants, &p.select, p.replace)?,
                )?
            }
            "select_variant" => {
                let p: NameParam = parse(params)?;
                serde_json::to_value(self.lock().select_variant(&p.name)?)?
            }
            "set_locked" => {
                let p: LocksParam = parse(params)?;
                serde_json::to_value(self.lock().set_locked(p.locks))?
            }
            "set_wallpaper" => {
                let p: PathParam = parse(params)?;
                serde_json::to_value(self.lock().set_active_wallpaper(&p.path))?
            }
            "set_app_overrides" => {
                let p: AppParams = parse(params)?;
                serde_json::to_value(self.lock().set_app_overrides(&p.app, p.colors, p.clear)?)?
            }
            "extract_from_wallpaper" => {
                let p: ExtractParams = parse(params)?;
                serde_json::to_value(
                    self.lock()
                        .extract_from_wallpaper(&p.path, &p.mode, p.light, &p.name)?,
                )?
            }
            "audit_palette" => {
                let p: AuditParams = parse(params)?;
                if p.fix {
                    return Ok((
                        serde_json::to_value(self.lock().fix_contrast(p.options))?,
                        true,
                    ));
                }
                serde_json::to_value(audit_palette(&self.lock().edit.colors, p.options))?
            }
            "save_theme" => {
                let p: SaveThemeRequest = parse(params)?;
                serde_json::to_value(self.lock().save_theme(p)?)?
            }
            "apply_preview" => {
                let p: PreviewParam = parse(params)?;
                if p.revert {
                    self.lock().revert_preview()?;
                    json!({"reverted": true})
                } else {
                    self.lock().apply_live_preview()?;
                    json!({"applied": true})
                }
            }
            _ => return Err(error(format!("unknown command: {cmd}"))),
        };
        Ok((data, changed))
    }
}
