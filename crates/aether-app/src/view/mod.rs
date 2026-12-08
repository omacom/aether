mod app_previews;
mod deck;
mod drift;
mod inspector;
mod keymap;
mod popovers;
mod previews;
mod rail;
mod stage;
mod top_bar;
mod vitals;
mod wallpaper;

use rune::{Color, Cx, El, HelpLook, Tx, col, row, text};

use crate::{
    actions,
    bus::How,
    layout::{Frame, G, P, solve},
    motion,
    state::{State, Tool},
    sync,
    tokens::{self, R_PANEL, Studio, shadows},
    widgets::{SegLabel, label, rim, segmented},
};

pub struct V<'a> {
    pub s: &'a State,
    pub f: Frame,
    pub st: Studio,
}

pub fn view(s: &State, cx: &mut Cx<State>) -> El {
    let (w, h) = cx.window_size();
    s.win.set((w, h));
    let uz = s.ui.zoom;
    let f = solve(w / uz, h / uz);
    let k = f.zoom * uz;
    if (k - 1.0).abs() > 1e-3 {
        cx.zoom(k);
    }
    let st = s.studio();
    cx.help_look(HelpLook::system(st.dark).fill(st.ink).ink(st.window).radius(tokens::R_SEG).font(tokens::CAPTION));
    let v = V { s, f, st };
    if let Some(support) = &s.unsupported {
        return unsupported(&v, support);
    }
    let k = s.kit().clone();
    let mut layer: Vec<El> = Vec::new();

    let main = col()
        .key("main")
        .w(f.main_w)
        .h_full()
        .min_h(0.0)
        .gap(G)
        .child(rail::view(&v))
        .child(stage::view(&v, &mut layer))
        .child(deck::view(&v));
    let mut body = row().key("body").grow(1.0).min_h(0.0).px(P).pb(P).pt(G).gap(G);
    body = if f.three() {
        body.child(tools_dock(&v, &mut layer)).child(main).child(color_dock(&v))
    } else {
        body.child(main).child(tools_dock(&v, &mut layer))
    };

    let root = col()
        .key("root")
        .w_full()
        .h_full()
        .fill(st.window)
        .child(top_bar::view(&v, &k, &mut layer))
        .child(body)
        .on_layout_tx(|s: &mut State, _rect: [f32; 4], tx: &mut Tx| {
            let win = s.win.get();
            if win != s.published_win {
                s.published_win = win;
                tx.instant();
                let colors = actions::shown_colors(s);
                sync::publish(s, &colors, How::Snap);
            }
        });

    popovers::build(&v, &k, &mut layer);
    if let Some(req) = &s.popup {
        rune_kit::Menu::from_popup_menu("pop/menu", req, |s: &mut State, picked, tx: &mut Tx| {
            s.popup = None;
            tx.resolve_popup_menu(picked);
        })
        .build(&k, &mut layer);
    }
    if let Some((msg, _)) = &s.ui.toast {
        layer.push(toast(&v, msg));
    }
    rune_kit::root(root, layer)
}

/// Omarchy is missing or older than 4.5: one centred card instead of the studio.
fn unsupported(v: &V, support: &aether_core::omarchy::SupportStatus) -> El {
    use aether_core::omarchy::SupportState;
    let st = &v.st;
    let (sentence, version) = match support.state {
        SupportState::NotFound => ("Aether needs Omarchy, and the omarchy command isn't on this system.", "omarchy: not found".to_owned()),
        SupportState::Unreadable => ("Aether needs Omarchy 4.5 or later, and couldn't read this system's version.", format!("omarchy-version: {}", support.output.trim())),
        _ => ("Aether needs Omarchy 4.5 or later. Update Omarchy, then open Aether again.", format!("Omarchy {}", support.output.trim())),
    };
    let card = col()
        .key("unsupported")
        .w(420.0)
        .padding(28.0)
        .gap(10.0)
        .fill(st.card)
        .radius(R_PANEL)
        .continuous_corners()
        .role("alert")
        .child(label("Aether", tokens::DISPLAY, st.ink))
        .child(label(sentence, tokens::BODY, st.ink_2).wrap())
        .child(label(version, tokens::MONO, st.ink_3).truncate());
    col()
        .key("root")
        .w_full()
        .h_full()
        .fill(st.window)
        .center()
        .child(shadows(rim(card, st), st.sh_card()))
}

fn toast(v: &V, msg: &str) -> El {
    let st = &v.st;
    let card = row()
        .key("toast")
        .h(36.0)
        .px(14.0)
        .gap(8.0)
        .items_center()
        .fill(st.panel)
        .radius(tokens::R_CARD)
        .continuous_corners()
        .child(crate::widgets::dot(6.0, st.fail))
        .child(text(msg.to_owned()).font(tokens::BODY).color(st.ink).truncate())
        .transition(rune::Transition::scale(0.96))
        .motion(motion::SETTLE);
    let x = P + v.f.main_w / 2.0 - 180.0;
    shadows(rim(card, st), st.sh_pop()).absolute(x, v.f.h - P - 52.0).w(360.0)
}

fn dock(v: &V, key: &'static str, body: El) -> El {
    let st = &v.st;
    let panel = col()
        .key(key)
        .w(v.f.dock_w)
        .h_full()
        .min_h(0.0)
        .padding(12.0)
        .gap(10.0)
        .fill(st.panel)
        .radius(R_PANEL)
        .continuous_corners()
        .child(body);
    shadows(rim(panel, st), st.sh_card())
}

fn scrolling(key: &'static str, pane: El) -> El {
    col().key(key).grow(1.0).min_h(0.0).scroll(rune::ScrollSpec::default()).child(pane.transition(rune::Transition::opacity()))
}

/// The palette-wide tools (Shift, From wallpaper) and, in one-dock windows, Color too.
fn tools_dock(v: &V, layer: &mut Vec<El>) -> El {
    let st = &v.st;
    let f = &v.f;
    let three = f.three();
    let tool = match v.s.ui.tool {
        Tool::Color if three => Tool::Shift,
        t => t,
    };
    let tools: &[Tool] = if three { &[Tool::Shift, Tool::Wallpaper] } else { &[Tool::Shift, Tool::Wallpaper, Tool::Color] };
    let labels: Vec<SegLabel> = tools
        .iter()
        .map(|t| {
            SegLabel::Text(match t {
                Tool::Shift => "Shift",
                Tool::Wallpaper if three => "From wallpaper",
                Tool::Wallpaper => "Wallpaper",
                Tool::Color => "Color",
            })
        })
        .collect();
    let current = tools.iter().position(|t| *t == tool).unwrap_or(0);
    let picks: Vec<Tool> = tools.to_vec();
    let tabs = segmented("inst/mode", &labels, current, [f.inst_inner(), f.control_h()], st, move |s: &mut State, i, tx: &mut Tx| {
        tx.motion(motion::SETTLE);
        actions::set_tool(s, picks[i]);
    });
    let pane = match tool {
        Tool::Shift => drift::view(v).key("inst/drift"),
        Tool::Wallpaper => wallpaper::panel(v).key("inst/wallpaper"),
        Tool::Color => inspector::view(v).key("inst/color"),
    };
    let mut head = col().w_full().gap(6.0).child(tabs);
    if let Some(app) = v.s.deck_app().filter(|_| tool != Tool::Color) {
        head = head.child(
            row()
                .key("inst/app-scope")
                .w_full()
                .h(24.0)
                .px(8.0)
                .gap(6.0)
                .items_center()
                .radius(tokens::R_THUMB)
                .fill(st.card)
                .child(crate::widgets::app_logo(v.s, st, app, 14.0))
                .child(label(format!("Changes go to {} only", crate::palette_meta::app_name(app)), tokens::CAPTION, st.ink_2)),
        );
    }
    dock(
        v,
        "inst/panel",
        col()
            .grow(1.0)
            .min_h(0.0)
            .gap(if f.compact() { 8.0 } else { 10.0 })
            .child(head)
            .child(scrolling("inst/body", pane))
            .child(vitals::view(v, layer)),
    )
}

/// The selected color, always on screen in three-column windows.
fn color_dock(v: &V) -> El {
    let st = &v.st;
    dock(
        v,
        "inst/color-panel",
        col()
            .grow(1.0)
            .min_h(0.0)
            .gap(8.0)
            .child(label("SELECTED COLOR", tokens::CAPTION.tracking(0.8), st.ink_3))
            .child(scrolling("inst/color-body", inspector::view(v).key("inst/color"))),
    )
}

pub fn white(a: f32) -> Color {
    Color::WHITE.alpha(a)
}
