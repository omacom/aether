use rune::{Color, Cursor, El, ElementShader, Tx, col, el, row, text};

use crate::{
    actions,
    color_math::{col as palette, get, spill_color},
    motion,
    shaders::SWEEP_SPEC,
    state::{Peek, State},
    sync,
    tokens::{self, R_HERO, R_PANEL, R_THUMB, shadows},
    assets::ICON_LAYERS,
    palette_meta::{APP_ORDER, app_name},
    widgets::{app_logo, ic, pill_badge, rim},
};

use super::{V, app_previews, previews, wallpaper};
use crate::widgets::ElExt;

fn hero(v: &V) -> El {
    let st = &v.st;
    let s = v.s;
    let [w, h] = v.f.hero;
    let frame = el()
        .key("stage/desktop")
        .size(w, h)
        .radius(R_HERO)
        .clip_rounded(R_HERO)
        .border(1.0, st.rim_bottom)
        .live_border(s.bus.sweep.smooth(motion::SNAP).rest(motion::SETTLE))
        .role("img")
        .label(match s.ui.stage_app {
            Some(app) => format!("{} preview", app_name(app)),
            None => "Desktop preview".into(),
        })
        .child(match s.ui.stage_app {
            Some(app) => app_previews::view(v, app, [w, h]),
            None => previews::desktop(v, [w, h], true),
        });
    let mut wrap = el().key("stage/hero").size(w, h).child(shadows(frame, st.sh_hero()));
    if s.ui.stage_app.is_none() {
        wrap = wrap
            .on_drop_files(|s: &mut State, paths: &[std::path::PathBuf], tx: &mut Tx| {
                if let Some(p) = paths.iter().find(|p| aether_core::extraction::is_image_file(p)) {
                    actions::set_wallpaper(s, tx, &p.to_string_lossy());
                }
            })
            .child(wallpaper::hud(v));
    }
    if let Peek::Showing { .. } = s.ui.peek {
        wrap = wrap.child(
            el().key("stage/peek-b")
                .absolute(10.0, 10.0)
                .size(22.0, 22.0)
                .radius(R_THUMB)
                .fill(st.scrim)
                .center()
                .child(text("B").font(tokens::MONO_S).color(Color::WHITE))
                .transition(rune::Transition::scale(0.6))
                .motion(motion::POP),
        );
    }
    if let Some(t0) = s.ui.sweep_t0 {
        let (_, stops) = sync::border_stops(s, &s.snap.colors);
        let head = crate::color_math::color(stops.first().map(String::as_str).unwrap_or(get(&s.snap.colors, "accent")));
        let tail = crate::color_math::color(stops.last().map(String::as_str).unwrap_or(get(&s.snap.colors, "accent")));
        let shader = ElementShader::new(&*SWEEP_SPEC)
            .clock(true)
            .uniform_f32(t0)
            .uniform_f32(0.6)
            .uniform_f32(0.0)
            .uniform_f32(0.0)
            .uniform_color(head)
            .uniform_color(tail);
        wrap = wrap.child(
            el().key("stage/sweep").absolute(-2.0, -2.0).size(w + 4.0, h + 4.0).fill(Color::TRANSPARENT).when(crate::shaders::enabled(), |e| e.shader(shader)).hover_passes_below(),
        );
    }
    wrap
}

/// Overall, then every app Omarchy themes: picking one puts that app's preview on stage.
fn tabs(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let f = &v.f;
    let h = f.tabs_h - 4.0;
    // Names when they fit: icon, gap, padding and roughly 7 points a letter per tab.
    let est: f32 = std::iter::once("Overall")
        .chain(APP_ORDER.iter().map(|(_, n)| *n))
        .map(|n| 20.0 + 20.0 + n.len() as f32 * 7.0 + 2.0)
        .sum::<f32>()
        + 20.0 * s.snap.app_overrides.values().filter(|o| !o.is_empty()).count() as f32;
    let names = est <= f.main_w - 2.0 * f.pad;
    let tab = |key: String, icon: El, name: &str, on: bool, count: usize, hand: bool, help: String, pick: Option<&'static str>| {
        let mut t = row()
            .key(key)
            .h(h)
            .px(if names { 10.0 } else { 8.0 })
            .gap(6.0)
            .items_center()
            .radius(R_THUMB)
            .continuous_corners()
            .cursor(Cursor::Pointer)
            .role("tab")
            .label(name.to_owned())
            .help(help)
            .focusable(true)
            .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::set_stage_app(s, tx, pick))
            .child(icon);
        if names || on || pick.is_none() {
            t = t.child(text(name.to_owned()).font(tokens::BODY).color(if on { st.ink } else { st.ink_2 }));
        }
        if count > 0 {
            t = t.child(pill_badge(count, st));
        }
        t = if on { rim(t.fill(st.card), st) } else { t.hover_fill(st.card_hover) };
        if hand { t.opacity(0.55) } else { t }
    };
    let mut r = row().gap(2.0).items_center().child(tab(
        "stage/tab/overall".into(),
        ic(&ICON_LAYERS, 14.0, st.ink_2),
        "Overall",
        s.ui.stage_app.is_none(),
        0,
        false,
        "The whole desktop".into(),
        None,
    ));
    for (id, name) in APP_ORDER {
        let count = s.snap.app_overrides.get(*id).map(|o| o.len()).unwrap_or(0);
        let hand = s.snap.hand_written_apps.iter().any(|a| a == id);
        let file = s.override_keys.get(*id).map(|(f, _)| f.clone()).unwrap_or_default();
        let help = if hand {
            format!("{name}: this theme ships its own {file}")
        } else if count > 0 {
            format!("{name}: {count} color{} of its own", if count == 1 { "" } else { "s" })
        } else {
            format!("{name}: uses the theme colors")
        };
        r = r.child(tab(format!("stage/tab/{id}"), app_logo(s, st, id, 14.0), name, s.ui.stage_app == Some(*id), count, hand, help, Some(*id)));
    }
    row().key("stage/tabs").h(f.tabs_h).items_center().child(r)
}

pub fn view(v: &V, _layer: &mut Vec<El>) -> El {
    let st = &v.st;
    let f = &v.f;
    let s = v.s;
    let inner = col().w_full().h_full().gap(f.gap).items_center().justify_center().child(hero(v)).child(tabs(v));
    let well_l = if st.dark { 0.14 } else { 0.865 };
    let dominants = s.images.dominants.get(&s.snap.active_wallpaper).map(Vec::as_slice).unwrap_or(&[]);
    let spill = crate::color_math::color(&spill_color(dominants, get(&s.snap.colors, "accent"), well_l));
    let mut well = el()
        .key("stage/well")
        .w(f.main_w)
        .h(f.stage_h)
        .fill(st.well)
        .radius(R_PANEL)
        .continuous_corners()
        .padding(f.pad);
    well = well.radial_gradient(
        [0.36, 0.5],
        [0.62 * f.main_w, 0.9 * f.stage_h],
        [(0.0, spill), (1.0, spill.alpha(0.0))],
    );
    well = shadows(well, st.sh_well()).child(inner);
    if s.ui.live {
        well = well.child(
            el().key("stage/tally")
                .absolute(f.main_w / 2.0 - 14.0, 0.0)
                .size(28.0, 3.0)
                .corners([0.0, 0.0, 1.5, 1.5])
                .live_fill(s.bus.key("accent").smooth(motion::COLOR))
                .live_opacity(&s.bus.tally),
        );
    }
    let _ = palette;
    well
}
