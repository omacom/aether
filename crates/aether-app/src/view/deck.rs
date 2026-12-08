use aether_core::color::TEXT_KEYS;
use rune::{Cursor, El, Tx, col, el, row, text};

use crate::{
    actions,
    assets::*,
    motion,
    palette_meta::{ANSI_PAIRS, app_name, key_label, text_short_label},
    state::{Group, State, Target, Tool},
    tokens::{self, R_MAT, R_SWATCH, R_THUMB, R_WELL, shadows},
    widgets::{
        app_logo, ic, rim, switch,
        swatch::{SwatchCx, frame, paint},
    },
};

use super::V;

/// Whether the Shift tool is on screen, so its scope is worth marking on the deck.
fn shift_shown(v: &V) -> bool {
    match v.s.ui.tool {
        Tool::Shift => true,
        Tool::Color => v.f.three(),
        Tool::Wallpaper => false,
    }
}

fn heading(v: &V, title: &'static str, group: Group) -> El {
    let s = v.s;
    let scoped = shift_shown(v) && s.ui.group == group;
    let shifted = !s.shift(group).is_zero();
    let st = &v.st;
    let mut chip = row()
        .key(format!("deck/heading/{}", group.id()))
        .h(18.0)
        .px(6.0)
        .ml(-6.0)
        .gap(5.0)
        .items_center()
        .radius(R_THUMB)
        .cursor(Cursor::Pointer)
        .role("button")
        .label(format!("Shift {title}"))
        .help(format!("Shift the {} colors", title.to_lowercase()))
        .focusable(true)
        .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::scope_from_heading(s, tx, group));
    if scoped {
        chip = chip.fill(st.ink).child(text(title.to_uppercase()).font(tokens::CAPTION.tracking(0.8)).color(st.panel));
    } else {
        chip = chip
            .hover_fill(st.scrim.alpha(0.08))
            .child(text(title.to_uppercase()).font(tokens::CAPTION.tracking(0.8)).color(st.ink_3));
    }
    if shifted {
        chip = chip.child(el().size(5.0, 5.0).radius(2.5).live_fill(s.bus.key("accent").smooth(motion::COLOR)));
    }
    row().child(chip)
}

/// A thin frame in the studio ink around the group Shift is moving.
fn bracket(v: &V) -> El {
    el().key("deck/bracket")
        .pin(Some(-6.0), Some(-4.0), Some(-6.0), Some(-6.0))
        .radius(R_SWATCH)
        .border(1.0, v.st.ink)
        .opacity(0.5)
        .hover_passes_below()
        .matched("deck/bracket")
        .matched_in_place()
        .matched_motion(motion::SETTLE)
}

fn section(v: &V, group: Group, title: &'static str, w: f32, h: f32, body: El) -> El {
    let mut c = col()
        .key(format!("deck/{}", group.id()))
        .w(w)
        .h(h)
        .gap(6.0)
        .child(heading(v, title, group))
        .child(body.w(w).h(0.0).grow(1.0));
    if shift_shown(v) && v.s.ui.group == group {
        c = c.child(bracket(v));
    }
    c
}

/// One palette color as a labeled tile: its fill, its name and its hex, legible on any color.
fn tile(cx: &SwatchCx, key: &'static str, name: &'static str, w: f32, h: f32) -> El {
    let ink = || cx.ink(key).smooth(motion::COLOR);
    if w < 52.0 {
        return frame(cx, key, paint(cx, key).w(w).h(h), R_WELL);
    }
    let narrow = w < 80.0;
    let mut words = col()
        .w_full()
        .h_full()
        .justify_end()
        .gap(0.0)
        .px(if w < 64.0 { 5.0 } else if narrow { 6.0 } else { 8.0 })
        .py(if h < 40.0 { 5.0 } else { 7.0 })
        .hover_passes_below()
        .child(text(name).font(if narrow { tokens::CAPTION } else { tokens::LABEL }).live_text_color(ink()).truncate());
    if h >= 40.0 && w >= 54.0 {
        words = words.child(text("#000000").font(tokens::MONO_S).live_text_color(ink()).live_text(cx.hex(key)).opacity(0.78));
    }
    frame(cx, key, paint(cx, key).w(w).h(h).child(words), R_WELL)
}

fn tile_row(cx: &SwatchCx, keys: &[(&'static str, &'static str)], w: f32, h: f32, gap: f32) -> El {
    let n = keys.len() as f32;
    let tw = ((w - gap * (n - 1.0)) / n).floor();
    let mut r = row().w(w).h(h).gap(gap);
    for (key, name) in keys {
        r = r.child(tile(cx, key, name, tw, h));
    }
    r
}

const SURFACES: [(&str, &str); 4] =
    [("darker_background", "Darker"), ("dark_background", "Dark"), ("background", "Background"), ("lighter_background", "Lighter")];
const UI: [(&str, &str); 4] = [("accent", "Accent"), ("selection", "Selection"), ("selection_foreground", "Sel. text"), ("cursor", "Cursor")];

/// A text color as its own tile, with its contrast against the background in the corner.
fn text_tile(cx: &SwatchCx, i: usize, key: &'static str, w: f32, h: f32) -> El {
    let s = cx.s;
    let st = cx.st;
    let mut t = tile(cx, key, text_short_label(key), w, h);
    if w >= 52.0 {
        t = t.child(
            row()
                .h(16.0)
                .px(4.0)
                .gap(4.0)
                .items_center()
                .radius(R_THUMB)
                .fill(st.card)
                .pin(None, Some(4.0), Some(4.0), None)
                .help(format!("{} on Background", key_label(key)))
                .child(text("00.0").font(tokens::MONO_S).color(st.ink).live_text(&s.bus.spec_ratio[i]))
                .child(el().size(6.0, 6.0).radius(3.0).live_fill(&s.bus.spec_dot[i])),
        );
    }
    t
}

fn text_zone(cx: &SwatchCx, w: f32, h: f32) -> El {
    let gap = 6.0;
    let two_rows = h >= 100.0 && w / 5.0 < 80.0;
    let per_row = if two_rows { 3 } else { 5 };
    let rows = if two_rows { 2.0 } else { 1.0 };
    let tw = ((w - gap * (per_row as f32 - 1.0)) / per_row as f32).floor();
    let th = ((h - gap * (rows - 1.0)) / rows).floor();
    let mut c = col().key("deck/text/tiles").w(w).h(h).gap(gap);
    let mut cells = TEXT_KEYS.iter().enumerate().map(|(i, k)| text_tile(cx, i, k, tw, th)).peekable();
    while cells.peek().is_some() {
        let mut r = row().w(w).h(th).gap(gap);
        for cell in cells.by_ref().take(per_row) {
            r = r.child(cell);
        }
        c = c.child(r);
    }
    c
}

fn ansi_zone(cx: &SwatchCx, w: f32, h: f32) -> El {
    let gap = 4.0;
    let cw = ((w - 7.0 * gap) / 8.0).floor();
    let ch = ((h - gap) / 2.0).floor();
    let mut r = row().key("deck/ansi/grid").w(w).h(h).gap(gap);
    for (key, bright) in ANSI_PAIRS {
        let key = crate::bus::canonical(key).unwrap_or("red");
        // Omarchy's colors.toml has no bright orange or bright brown, so those run the full height
        // instead of leaving a hole under them.
        let column = match bright {
            Some(b) => {
                let b = crate::bus::canonical(b).unwrap_or("bright_red");
                col().w(cw).h(h).gap(gap).child(tile(cx, key, key_label(key), cw, ch)).child(tile(cx, b, "Bright", cw, ch))
            }
            None => col().w(cw).h(h).child(tile(cx, key, key_label(key), cw, h)),
        };
        r = r.child(column);
    }
    r
}

fn readout(v: &V) -> El {
    let s = v.s;
    let key = s.ui.hover_key.unwrap_or(s.selected_key());
    let ink = v.st.ink;
    let label = match &s.ui.target {
        Target::Override { app, key: k } if s.ui.hover_key.is_none() => format!("{} · {}", app_name(app), key_label(k)),
        _ => key_label(key).to_owned(),
    };
    let copied = matches!(s.ui.copied, Some((k, _)) if k == key);
    let hex = if copied {
        ic(&ICON_CHECK, 14.0, v.st.pass)
    } else {
        text("#000000").font(tokens::MONO).color(ink).live_text(&s.bus.readout_hex)
    };
    row()
        .key("deck/readout")
        .gap(10.0)
        .items_center()
        .child(text(label).font(tokens::LABEL).color(ink))
        .child(hex)
        .child(text("00.0:1").font(tokens::MONO).color(v.st.ink_3).live_text(&s.bus.readout_ratio))
}

pub fn view(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let f = &v.f;
    let pad = 14.0;
    let inner = f.main_w - 2.0 * pad;
    let content_h = f.deck_h - 2.0 * pad - 46.0;
    let cx = SwatchCx { s, st };
    let head = 24.0;
    let full = |h: f32| h - head;
    let tiles = |keys: &[(&'static str, &'static str)], w: f32, h: f32| tile_row(&cx, keys, w, h, 6.0);
    let surfaces = |w: f32, h: f32| section(v, Group::Surfaces, "Surfaces", w, h, tiles(&SURFACES, w, full(h)));
    let ui = |w: f32, h: f32| section(v, Group::Ui, "UI", w, h, tiles(&UI, w, full(h)));
    let text = |w: f32, h: f32| section(v, Group::Text, "Text", w, h, text_zone(&cx, w, full(h)));
    let ansi = |w: f32, h: f32| section(v, Group::Ansi, "ANSI", w, h, ansi_zone(&cx, w, full(h)));
    let mut content = col().key("deck/zones").w(inner).h(content_h);
    if content_h >= 380.0 {
        // Tall: one full-width band per group.
        let gap = 14.0;
        let unit = ((content_h - 3.0 * gap) / 5.4).floor();
        let (sh, uh, th) = (unit + 8.0, unit + 8.0, (unit * 1.3).floor());
        let ah = content_h - 3.0 * gap - sh - uh - th;
        content = content.gap(gap).child(surfaces(inner, sh)).child(ui(inner, uh)).child(text(inner, th)).child(ansi(inner, ah));
    } else if inner < 760.0 && content_h >= 230.0 {
        // Narrow: surfaces and UI share a row, text and ANSI get the full width.
        let gap = 10.0;
        let avail = content_h - 2.0 * gap;
        let top = (avail * 0.3).floor();
        let mid = (avail * 0.28).floor();
        let half = ((inner - 16.0) / 2.0).floor();
        content = content
            .gap(gap)
            .child(row().w(inner).h(top).gap(16.0).child(surfaces(half, top)).child(ui(inner - 16.0 - half, top)))
            .child(text(inner, mid))
            .child(ansi(inner, avail - top - mid));
    } else {
        let gap = if f.compact() { 10.0 } else { 16.0 };
        let top_h = ((content_h - gap) * 0.4).floor().clamp(head + 30.0, head + 72.0);
        let bottom_h = content_h - gap - top_h;
        let half = ((inner - gap) / 2.0).floor();
        let text_w = (inner * if f.compact() { 0.32 } else { 0.38 }).floor();
        content = content
            .gap(gap)
            .child(row().w(inner).h(top_h).gap(gap).child(surfaces(half, top_h)).child(ui(inner - gap - half, top_h)))
            .child(row().w(inner).h(bottom_h).gap(gap).child(text(text_w, bottom_h)).child(ansi(inner - gap - text_w, bottom_h)));
    }
    if shift_shown(v) && s.ui.group == Group::All {
        content = content.child(bracket(v));
    }
    let scope = match s.ui.stage_app.filter(|a| !s.snap.hand_written_apps.iter().any(|h| h == a)) {
        Some(app) => row()
            .key("deck/app-only")
            .gap(8.0)
            .items_center()
            .help(format!(
                "On: these colors, Shift and From wallpaper change {0} only. Off: they change the theme.",
                app_name(app)
            ))
            .child(switch("deck/app-only/switch", s.ui.app_only, st, |s: &mut State, tx: &mut Tx| actions::toggle_app_only(s, tx)).label(format!("Only {}", app_name(app))))
            .child(app_logo(s, st, app, 16.0))
            .child(rune::text(format!("Only {}", app_name(app))).font(tokens::LABEL).color(if s.ui.app_only { st.ink } else { st.ink_2 })),
        None => row(),
    };
    let foot = row().key("deck/foot").w(inner).h(36.0).mt(10.0).items_center().justify_between().child(scope).child(readout(v));
    let mat = el()
        .key("deck/mat")
        .w(f.main_w)
        .h(f.deck_h)
        .padding(pad)
        .radius(R_MAT)
        .continuous_corners()
        .fill(st.panel)
        .child(col().child(content).child(foot));
    shadows(rim(mat, st), st.sh_card())
}
