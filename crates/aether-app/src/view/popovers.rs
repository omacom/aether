use aether_core::omarchy::ThemeSummary;
use rune::{Cursor, El, FileDialogOptions, FileDialogResult, SurfaceFit, Tx, col, el, row, text};
use rune_kit::{Kit, Placement, Popover, TextInput};

use crate::{
    actions,
    assets::*,
    color_math::{color, get},
    motion,
    palette_meta::{app_name, key_label},
    state::{Overlay, Persist, State},
    tokens::{self, R_THUMB},
    widgets::{Button, SegLabel, app_logo, dna, dot, hairline, ic, label, segmented},
};

use super::{V, keymap, vitals};

pub fn build(v: &V, k: &Kit, layer: &mut Vec<El>) {
    switcher(v, k, layer);
    draft(v, k, layer);
    vitals::popover(v, k, layer);
    keymap::build(v, k, layer);
}

fn close_overlay(s: &mut State, tx: &mut Tx) {
    tx.motion(motion::SNAP);
    s.ui.open = None;
}

fn surface(key: &str, anchor: &str, placement: Placement, w: f32, body: El) -> Popover {
    Popover::new(key.to_owned())
        .anchor_key(anchor.to_owned())
        .placement(placement)
        .gutter(8.0)
        .padding(0.0)
        .width(w)
        .open(true)
        .on_close_tx(close_overlay)
        .child(body)
}

/// Subsequence match, case-insensitive, so "hc" finds Heavy Cream.
pub fn fuzzy(name: &str, query: &str) -> bool {
    let mut it = name.chars().flat_map(char::to_lowercase);
    query.chars().flat_map(char::to_lowercase).filter(|c| !c.is_whitespace()).all(|q| it.any(|c| c == q))
}

pub fn visible_themes(s: &State) -> Vec<&ThemeSummary> {
    let q = s.ui.query.text.trim().to_owned();
    let mut list: Vec<&ThemeSummary> =
        s.themes.iter().filter(|t| (s.ui.show_all || t.is_own) && fuzzy(&t.name, &q)).collect();
    list.sort_by_key(|t| (!t.is_own, t.name.to_lowercase()));
    list
}

fn theme_row(v: &V, t: &ThemeSummary, i: usize) -> El {
    let s = v.s;
    let st = &v.st;
    let own = t.is_own;
    let h = if own { 60.0 } else { 44.0 };
    let (tw, th) = if own { (80.0, 48.0) } else { (56.0, 32.0) };
    let thumb = match t.thumb.as_ref().and_then(|p| s.images.thumbs.get(p)) {
        Some(px) => el()
            .size(tw, th)
            .radius(R_THUMB)
            .clip_rounded(R_THUMB)
            .pixels_fit(px, SurfaceFit::Fill)
            .child(dna::dna(dna::Dna::Static(&t.colors), tw, 6.0, 0.0).absolute(0.0, th - 6.0)),
        None => dna::dna(dna::Dna::Static(&t.colors), tw, th, R_THUMB),
    };
    let thumb = thumb.border(1.0, st.swatch_rim());
    let mut names = col().grow(1.0).w(0.0).gap(1.0).justify_center().child(label(t.name.clone(), tokens::TITLE, st.ink).truncate());
    if own && let Some(tag) = &t.tagline {
        names = names.child(label(tag.clone(), tokens::CAPTION, st.ink_3).truncate());
    }
    let open = t.path == s.snap.colors_path;
    let highlighted = s.ui.switcher_cursor == i;
    let mut trail = row().gap(8.0).items_center().child(ic(if t.mode == "light" { &ICON_SUN } else { &ICON_MOON }, 12.0, st.ink_3));
    if s.drafts.contains(&t.path) || (open && s.draft_count() > 0) {
        trail = trail.child(dot(6.0, color(get(&t.colors, "accent"))).help("Unsaved draft"));
    }
    if !t.is_writable {
        trail = trail.child(ic(&ICON_LOCK, 12.0, st.ink_3).help("Read-only"));
    }
    trail = trail.child(if open { ic(&ICON_CHECK, 14.0, st.ink) } else { el().size(14.0, 14.0) });
    let path = t.path.clone();
    let mut r = row()
        .key(format!("pop/themes/row/{}", t.slug))
        .h(h)
        .w_full()
        .pl(10.0)
        .pr(12.0)
        .gap(12.0)
        .items_center()
        .radius(10.0)
        .continuous_corners()
        .hover_fill(st.card_hover)
        .cursor(Cursor::Pointer)
        .role("option")
        .label(t.name.clone())
        .on_hover_change(move |s: &mut State, on: bool, _: &mut Tx| {
            if on {
                s.ui.switcher_cursor = i;
            }
        })
        .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::open_theme(s, tx, &path))
        .child(thumb)
        .child(names)
        .child(trail);
    if highlighted {
        r = r.fill(st.card);
    }
    if t.is_current {
        r = r.child(el().size(3.0, h - 20.0).radius(1.5).fill(st.ink).absolute(2.0, 10.0));
    }
    r
}

fn switcher(v: &V, k: &Kit, layer: &mut Vec<El>) {
    let s = v.s;
    if s.ui.open != Some(Overlay::Themes) {
        return;
    }
    let st = &v.st;
    let w = 440.0;
    let max_h = (v.f.h - 80.0).min(560.0);
    let search = TextInput::new(&s.ui.query)
        .placeholder("Search themes")
        .height(32.0)
        .width(Some(w - 24.0 - 120.0 - 8.0))
        .label("Search themes")
        .on_edit(|s: &mut State| &mut s.ui.query)
        .on_change(|s: &mut State, _: &mut Tx| s.ui.switcher_cursor = 0)
        .on_submit(|s: &mut State, tx: &mut Tx| {
            let path = visible_themes(s).get(s.ui.switcher_cursor).map(|t| t.path.clone());
            if let Some(p) = path {
                actions::open_theme(s, tx, &p);
            }
        })
        .build(k)
        .key("pop/themes/search");
    let scope = segmented(
        "pop/themes/scope",
        &[SegLabel::Text("Mine"), SegLabel::Text("All")],
        usize::from(s.ui.show_all),
        [120.0, 32.0],
        st,
        |s: &mut State, i, tx: &mut Tx| {
            tx.motion(motion::SETTLE);
            s.ui.show_all = i == 1;
            s.ui.switcher_cursor = 0;
            let all = s.ui.show_all;
            s.editor.lock().update_session_meta(|m| m.show_all_themes = all);
        },
    );
    let themes = visible_themes(s);
    let mut list = col().key("pop/themes/list").w_full().px(6.0).py(6.0).gap(2.0);
    if themes.is_empty() {
        list = list.child(row().h(44.0).px(12.0).items_center().child(label("No themes match", tokens::BODY, st.ink_3)));
    }
    for (i, t) in themes.iter().enumerate() {
        list = list.child(theme_row(v, t, i));
    }
    let footer = row()
        .h(40.0)
        .px(12.0)
        .gap(8.0)
        .items_center()
        .child(text(s.snap.colors_path.clone()).font(tokens::MONO_S).color(st.ink_3).truncate_head().grow(1.0).w(0.0))
        .child(Button::new("pop/themes/folder").label("Open folder…").icon(&ICON_FOLDER).h(28.0).secondary(st, |_: &mut State, tx: &mut Tx| {
            tx.open_folder(FileDialogOptions::new(), |s: &mut State, r: FileDialogResult, tx: &mut Tx| {
                if let Ok(Some(path)) = r {
                    actions::open_theme(s, tx, &path.to_string_lossy());
                }
            })
        }));
    let body = col()
        .w(w)
        .max_h(max_h)
        .child(row().h(52.0).px(12.0).gap(8.0).items_center().child(search).child(scope))
        .child(hairline(st))
        .child(col().w_full().shrink().min_h(0.0).scroll(rune::ScrollSpec::default()).child(list))
        .child(hairline(st))
        .child(footer);
    surface("pop/themes", "bar/theme", Placement::BottomStart, w, body).build_overlay(k, layer);
}

fn diff_row(v: &V, key: &'static str) -> El {
    let s = v.s;
    let st = &v.st;
    let was = s.disk.colors.get(key).cloned().unwrap_or_default();
    let chip = |e: El| e.size(18.0, 18.0).radius(4.0).border(1.0, st.swatch_rim());
    row()
        .key(format!("pop/draft/{key}"))
        .h(28.0)
        .px(8.0)
        .gap(8.0)
        .items_center()
        .radius(R_THUMB)
        .hover_fill(st.card_hover)
        .cursor(Cursor::Pointer)
        .on_press_tx(move |s: &mut State, tx: &mut Tx| {
            s.ui.open = None;
            actions::select_key(s, tx, key);
        })
        .child(label(key_label(key), tokens::BODY, st.ink).grow(1.0).w(0.0).truncate())
        .child(chip(el()).fill(color(&was)))
        .child(ic(&ICON_CHEVRON_RIGHT, 10.0, st.ink_3))
        .child(chip(el()).live_fill(s.bus.key(key).smooth(motion::COLOR)))
        .child(label(get(&s.snap.colors, key).to_owned(), tokens::MONO, st.ink_2).w(64.0))
}

fn draft_body(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let count = s.draft_count();
    let header = row()
        .h(44.0)
        .px(12.0)
        .items_center()
        .justify_between()
        .child(label(format!("{count} changed"), tokens::TITLE, st.ink))
        .child(
            Button::new("pop/draft/revert")
                .label("Revert to disk")
                .icon(&ICON_RESTORE)
                .h(28.0)
                .trailing(label("Ctrl+Shift+R", tokens::MONO_S, st.ink_3))
                .secondary(st, |s: &mut State, tx: &mut Tx| actions::revert_to_disk(s, tx)),
        );
    let mut c = col().w_full();
    let shifted: Vec<&str> = crate::state::Group::ALL
        .iter()
        .filter(|g| s.snap.shifts.get(g.id()).is_some_and(|sh| !sh.is_zero()))
        .map(|g| g.label())
        .collect();
    if !shifted.is_empty() {
        let mut chips = row().px(12.0).pb(8.0).gap(6.0).items_center().child(label("Shifted", tokens::CAPTION, st.ink_3));
        for g in shifted {
            chips = chips.child(
                crate::widgets::rim(row().h(22.0).px(8.0).items_center().radius(tokens::R_CHIP).fill(st.card), st)
                    .child(label(g, tokens::CAPTION, st.ink_2)),
            );
        }
        c = c.child(chips);
    }
    let mut list = col().w_full().px(4.0).py(6.0).gap(1.0);
    for key in s.changed_keys() {
        list = list.child(diff_row(v, key));
    }
    if s.snap.mode != s.disk.mode {
        list = list.child(
            row()
                .h(28.0)
                .px(8.0)
                .gap(8.0)
                .items_center()
                .child(label("Mode", tokens::BODY, st.ink).grow(1.0))
                .child(ic(if s.disk.mode == "light" { &ICON_SUN } else { &ICON_MOON }, 14.0, st.ink_3))
                .child(ic(&ICON_CHEVRON_RIGHT, 10.0, st.ink_3))
                .child(ic(if s.snap.mode == "light" { &ICON_SUN } else { &ICON_MOON }, 14.0, st.ink)),
        );
    }
    if s.snap.active_wallpaper != s.disk.active_wallpaper {
        let thumb = |p: &str| match s.images.thumbs.get(p) {
            Some(px) => el().size(28.0, 18.0).radius(3.0).clip_rounded(3.0).pixels_fit(px, SurfaceFit::Fill),
            None => el().size(28.0, 18.0).radius(3.0).fill(st.card),
        };
        list = list.child(
            row()
                .h(28.0)
                .px(8.0)
                .gap(8.0)
                .items_center()
                .child(label("Wallpaper", tokens::BODY, st.ink).grow(1.0))
                .child(thumb(&s.disk.active_wallpaper))
                .child(ic(&ICON_CHEVRON_RIGHT, 10.0, st.ink_3))
                .child(thumb(&s.snap.active_wallpaper)),
        );
    }
    for app in s.changed_apps() {
        let n = s.snap.app_overrides.get(&app).map(|o| o.len()).unwrap_or(0);
        let logo = app_logo(s, st, &app, 16.0);
        list = list.child(
            row()
                .h(28.0)
                .px(8.0)
                .gap(8.0)
                .items_center()
                .child(logo)
                .child(label(app_name(&app), tokens::BODY, st.ink).grow(1.0))
                .child(label(format!("{n} overrides"), tokens::MONO, st.ink_2)),
        );
    }
    c = c.child(col().w_full().shrink().min_h(0.0).scroll(rune::ScrollSpec::default()).child(list));
    col().w(340.0).max_h(440.0).child(header).child(hairline(st)).child(c.pt(6.0).shrink().min_h(0.0))
}

fn status_body(v: &V) -> El {
    let s = v.s;
    let st = &v.st;
    let wrap = |e: El| col().w(300.0).padding(14.0).gap(10.0).child(e);
    if s.read_only() {
        return wrap(
            col()
                .gap(6.0)
                .child(row().gap(6.0).items_center().child(ic(&ICON_LOCK, 14.0, st.ink_2)).child(label("Read-only theme", tokens::TITLE, st.ink)))
                .child(label("Stock themes can't be edited. Save a copy from the CLI, or open one of your own.", tokens::BODY, st.ink_2).wrap())
                .child(label(s.snap.colors_path.clone(), tokens::MONO_S, st.ink_3).truncate_head()),
        );
    }
    match &s.ui.persist {
        Persist::Failed(err) => wrap(
            col()
                .gap(8.0)
                .child(row().gap(6.0).items_center().child(dot(6.0, st.fail)).child(label("Save failed", tokens::TITLE, st.ink)))
                .child(label(err.clone(), tokens::MONO_S, st.ink_2).wrap())
                .child(Button::new("pop/status/retry").label("Retry").h(28.0).secondary(st, |s: &mut State, tx: &mut Tx| {
                    s.ui.open = None;
                    actions::save(s, tx, false);
                })),
        ),
        _ => wrap(
            col()
                .gap(8.0)
                .child(row().gap(6.0).items_center().child(dot(6.0, st.warn)).child(label("Disk changed", tokens::TITLE, st.ink)))
                .child(label("colors.toml changed outside Aether since this draft began.", tokens::BODY, st.ink_2).wrap())
                .child(
                    row()
                        .gap(8.0)
                        .child(Button::new("pop/status/keep").label("Keep draft").h(28.0).grow().secondary(st, |s: &mut State, tx: &mut Tx| {
                            s.ui.persist = Persist::Idle;
                            close_overlay(s, tx);
                        }))
                        .child(Button::new("pop/status/load").label("Load disk").h(28.0).grow().secondary(st, |s: &mut State, tx: &mut Tx| {
                            s.ui.persist = Persist::Idle;
                            actions::revert_to_disk(s, tx);
                        })),
                ),
        ),
    }
}

fn draft(v: &V, k: &Kit, layer: &mut Vec<El>) {
    let s = v.s;
    if s.ui.open != Some(Overlay::Draft) {
        return;
    }
    let status = s.read_only() || matches!(s.ui.persist, Persist::Failed(_) | Persist::DiskChanged);
    let (body, w) = if status { (status_body(v), 300.0) } else { (draft_body(v), 340.0) };
    surface("pop/draft", "bar/state", Placement::BottomStart, w, body).build_overlay(k, layer);
}
