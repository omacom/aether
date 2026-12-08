use rune::{Color, Cursor, El, FileDialogOptions, FileDialogResult, SurfaceFit, Tx, col, el, row, text};

use crate::{
    actions,
    assets::*,
    color_math::color,
    motion,
    palette_meta::STYLE_FAMILIES,
    state::State,
    tokens::{self, R_CHIP, R_THUMB},
    widgets::{SegLabel, dna, ic, label, rim, segmented},
};

use super::{V, white};

pub fn pick_file(tx: &mut Tx) {
    let options = FileDialogOptions::new().filter("Images", &["jpg", "jpeg", "png", "webp", "gif", "bmp"]);
    tx.open_file(options, |s: &mut State, result: FileDialogResult, tx: &mut Tx| {
        if let Ok(Some(path)) = result {
            actions::set_wallpaper(s, tx, &path.to_string_lossy());
        }
    });
}

fn hud_button(key: &str, icon: &'static rune::Icon, help: &str, f: impl Fn(&mut State, &mut Tx) + 'static) -> El {
    el().key(key.to_owned())
        .size(28.0, 28.0)
        .center()
        .radius(14.0)
        .hover_fill(white(0.14))
        .cursor(Cursor::Pointer)
        .role("button")
        .help(help.to_owned())
        .focusable(true)
        .on_press_tx(f)
        .child(ic(icon, 15.0, Color::WHITE))
}

pub fn hud(v: &V) -> El {
    let s = v.s;
    let [_, h] = v.f.hero;
    let n = s.snap.wallpapers.len();
    let idx = s.wallpaper_index().map(|i| i + 1).unwrap_or(0);
    let thumb = match s.images.thumbs.get(&s.snap.active_wallpaper) {
        Some(px) => el().size(28.0, 28.0).radius(R_THUMB).clip_rounded(R_THUMB).pixels_fit(px, SurfaceFit::Fill),
        None => el().size(28.0, 28.0).radius(R_THUMB).fill(white(0.12)),
    };
    let thumb = row()
        .key("stage/hud/open")
        .gap(4.0)
        .items_center()
        .radius(R_THUMB)
        .hover_fill(white(0.14))
        .cursor(Cursor::Pointer)
        .role("button")
        .label("From wallpaper")
        .help("Colors from this wallpaper  W")
        .on_press_tx(|s: &mut State, tx: &mut Tx| actions::open_wallpaper(s, tx))
        .child(thumb)
        .child(text(format!("{idx}/{n}")).font(tokens::MONO_S).color(Color::WHITE).px(2.0));
    row()
        .key("stage/hud")
        .absolute(10.0, h - 46.0)
        .h(36.0)
        .px(4.0)
        .gap(4.0)
        .items_center()
        .radius(18.0)
        .fill(v.st.scrim)
        .backdrop_blur(16.0)
        .child(hud_button("stage/hud/prev", &ICON_CHEVRON_LEFT, "Previous wallpaper  [", |s: &mut State, tx: &mut Tx| {
            actions::step_wallpaper(s, tx, -1)
        }))
        .child(thumb)
        .child(hud_button("stage/hud/next", &ICON_CHEVRON_RIGHT, "Next wallpaper  ]", |s: &mut State, tx: &mut Tx| {
            actions::step_wallpaper(s, tx, 1)
        }))
}

fn grid(cells: Vec<El>, per_row: usize, gap: f32) -> El {
    let mut c = col().w_full().gap(gap);
    let mut cells = cells.into_iter().peekable();
    while cells.peek().is_some() {
        let mut r = row().w_full().gap(gap);
        let mut n = 0;
        for cell in cells.by_ref().take(per_row) {
            r = r.child(cell);
            n += 1;
        }
        for _ in n..per_row {
            r = r.child(el().grow(1.0).w(0.0));
        }
        c = c.child(r);
    }
    c
}

fn heading(v: &V, title: &str, trailing: Option<El>) -> El {
    let mut r = row()
        .w_full()
        .items_center()
        .justify_between()
        .gap(8.0)
        .child(label(title.to_uppercase(), tokens::CAPTION.tracking(0.8), v.st.ink_3));
    if let Some(t) = trailing {
        r = r.child(t);
    }
    r
}

/// A section title with an (i) that explains the section on hover.
fn heading_info(v: &V, key: &str, title: &str, info: String) -> El {
    let st = &v.st;
    row()
        .w_full()
        .gap(6.0)
        .items_center()
        .child(label(title.to_uppercase(), tokens::CAPTION.tracking(0.8), st.ink_3))
        .child(
            el().key(format!("inst/wallpaper/info/{key}"))
                .size(16.0, 16.0)
                .center()
                .radius(8.0)
                .hover_fill(st.card_hover)
                .role("img")
                .label(info.clone())
                .help(info)
                .child(ic(&ICON_INFO, 13.0, st.ink_3)),
        )
}

fn thumbs(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let per_row = 4;
    let tw = ((v.f.inst_inner() - 6.0 * (per_row as f32 - 1.0)) / per_row as f32).floor();
    let th = (tw * 0.66).floor();
    let mut cells = Vec::new();
    for path in &s.snap.wallpapers {
        let active = *path == s.snap.active_wallpaper;
        let p = path.clone();
        let name = std::path::Path::new(path).file_name().map(|n| n.to_string_lossy().into_owned()).unwrap_or_default();
        let mut t = match s.images.thumbs.get(path) {
            Some(px) => el().pixels_fit(px, SurfaceFit::Fill),
            None => el().fill(st.card),
        }
        .size(tw, th)
        .radius(R_THUMB)
        .clip_rounded(R_THUMB)
        .border(1.0, st.swatch_rim())
        .cursor(Cursor::Pointer)
        .press_scale(0.97)
        .help(name.clone())
        .label(name)
        .role("button")
        .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::set_wallpaper(s, tx, &p));
        if active {
            t = el().size(tw, th).child(t).child(
                el().key("inst/wallpaper/active")
                    .pin(Some(-3.0), Some(-3.0), Some(-3.0), Some(-3.0))
                    .radius(R_THUMB + 3.0)
                    .border(2.0, st.ring_a)
                    .outline(1.0, 0.0, st.ring_b)
                    .hover_passes_below(),
            );
        }
        cells.push(t.w(tw));
    }
    cells.push(
        el().key("inst/wallpaper/add")
            .size(tw, th)
            .radius(R_THUMB)
            .border(1.0, st.ink_3)
            .border_dash(4.0, 3.0)
            .center()
            .cursor(Cursor::Pointer)
            .hover_fill(st.card_hover)
            .role("button")
            .label("Add wallpaper")
            .help("Add a wallpaper from a file")
            .on_press_tx(|_: &mut State, tx: &mut Tx| pick_file(tx))
            .child(ic(&ICON_PLUS, 14.0, st.ink_2)),
    );
    grid(cells, per_row, 6.0).key("inst/wallpaper/thumbs")
}

fn ink_on(hex: &str) -> Color {
    if crate::color_math::ratio("#000000", hex) >= crate::color_math::ratio("#ffffff", hex) {
        Color::BLACK.alpha(0.78)
    } else {
        Color::WHITE.alpha(0.9)
    }
}

/// The wallpaper's main colors as equal swatches; clicking one sets the selected color.
fn dominants(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let list = s.images.dominants.get(&s.snap.active_wallpaper).cloned().unwrap_or_default();
    let target = crate::palette_meta::key_label(s.selected_key());
    let per_row = 3;
    let tw = ((v.f.inst_inner() - 6.0 * (per_row as f32 - 1.0)) / per_row as f32).floor();
    let cells: Vec<El> = if list.is_empty() {
        (0..per_row).map(|_| el().w(tw).h(34.0).radius(R_CHIP).fill(st.card)).collect()
    } else {
        list.into_iter()
            .map(|(hex, _)| {
                let hx = hex.clone();
                let t = el()
                    .key(format!("inst/wallpaper/color/{hex}"))
                    .w(tw)
                    .h(34.0)
                    .px(7.0)
                    .radius(R_CHIP)
                    .continuous_corners()
                    .fill(color(&hex))
                    .border(1.0, st.swatch_rim())
                    .cursor(Cursor::Pointer)
                    .press_scale(0.97)
                    .role("button")
                    .label(format!("Set {target} to {hex}"))
                    .help(format!("Set {target} to {hex}"))
                    .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::set_target_color(s, tx, &hx))
                    .child(col().h_full().justify_center().child(label(hex.clone(), tokens::MONO_S, ink_on(&hex))));
                crate::tokens::shadows(t, st.sh_swatch())
            })
            .collect()
    };
    grid(cells, per_row, 6.0).key("inst/wallpaper/colors")
}

const FAMILY_NOTES: [&str; 3] = [
    "Everyday palettes at different strengths, from muted to high contrast.",
    "Accents picked by color-wheel rules from the wallpaper's main hue.",
    "Palettes pushed toward a feeling, like forest, ocean or neon.",
];

/// Whole palettes generated from the wallpaper, one family at a time.
fn styles(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let fam_i = s.ui.style_family.min(STYLE_FAMILIES.len() - 1);
    let fam = &STYLE_FAMILIES[fam_i];
    let inner = v.f.inst_inner() - 20.0;
    let names: Vec<SegLabel> = STYLE_FAMILIES.iter().map(|f| SegLabel::Text(f.name)).collect();
    let tabs = segmented("inst/wallpaper/family", &names, fam_i, [inner, 26.0], st, |s: &mut State, i, tx: &mut Tx| {
        tx.motion(motion::SETTLE);
        s.ui.style_family = i;
    });
    let per_row = 3;
    let cw = ((inner - 6.0 * (per_row as f32 - 1.0)) / per_row as f32).floor();
    let mut cells = Vec::new();
    for (id, name) in fam.styles {
        let id: &'static str = id;
        let strip = match s.styles.styles.iter().find(|(sid, _)| sid == id) {
            Some((_, colors)) => dna::dna(dna::Dna::Static(colors), cw - 10.0, 12.0, 3.0)
                .transition(rune::Transition::opacity())
                .motion(motion::SETTLE),
            None => el().size(cw - 10.0, 12.0).radius(3.0).fill(st.well),
        };
        let card = col()
            .key(format!("inst/wallpaper/style/{id}"))
            .w(cw)
            .padding(5.0)
            .gap(4.0)
            .radius(R_CHIP)
            .continuous_corners()
            .fill(st.panel)
            .hover_fill(st.card_hover)
            .cursor(Cursor::Pointer)
            .press_scale(0.97)
            .role("button")
            .label(*name)
            .help(match s.deck_app() {
                Some(app) => format!("Give {} the {name} palette", crate::palette_meta::app_name(app)),
                None => format!("Add a {name} palette as a new variant"),
            })
            .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::apply_style(s, tx, id))
            .child(strip)
            .child(label(*name, tokens::CAPTION, st.ink).truncate());
        cells.push(crate::tokens::shadows(rim(card, st), st.sh_swatch()));
    }
    let info = match s.deck_app() {
        Some(app) => format!(
            "Builds a complete palette from this wallpaper and gives {0} the colors it uses. The theme stays as it is.",
            crate::palette_meta::app_name(app)
        ),
        None => "Builds a complete new palette from this wallpaper. Each one is added as a variant above the preview, so you can compare it and go back to Original.".to_owned(),
    };
    let section = col()
        .key("inst/wallpaper/palettes")
        .w_full()
        .padding(10.0)
        .gap(8.0)
        .radius(tokens::R_CARD)
        .continuous_corners()
        .fill(st.card)
        .child(heading_info(v, "palettes", "Make a whole palette", info))
        .child(tabs)
        .child(label(FAMILY_NOTES[fam_i.min(2)], tokens::CAPTION, st.ink_2).wrap().w_full())
        .child(grid(cells, per_row, 6.0));
    crate::tokens::shadows(rim(section, st), st.sh_swatch())
}

/// The From wallpaper tool: pick a wallpaper, take single colors from it, or make a whole palette.
pub fn panel(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let name = std::path::Path::new(&s.snap.active_wallpaper).file_name().map(|n| n.to_string_lossy().into_owned()).unwrap_or_default();
    let target = crate::palette_meta::key_label(s.selected_key());
    let pick_info = format!("The main colors in this wallpaper. Click one to set the selected color ({target}) to it.");
    col()
        .w_full()
        .gap(14.0)
        .child(
            col()
                .w_full()
                .gap(6.0)
                .child(heading(v, "Wallpaper", Some(label(name, tokens::MONO_S, st.ink_3).truncate().max_w(150.0))))
                .child(thumbs(v)),
        )
        .child(
            col()
                .w_full()
                .gap(6.0)
                .child(heading_info(v, "colors", "Pick one color", pick_info))
                .child(dominants(v))
                .child(label(
                    match s.deck_app() {
                        Some(app) => format!("Sets {}'s {target}", crate::palette_meta::app_name(app)),
                        None => format!("Sets {target}"),
                    },
                    tokens::CAPTION,
                    st.ink_3,
                )),
        )
        .child(styles(v))
}
