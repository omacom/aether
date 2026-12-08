//! One app at a time on stage, drawn in the colors that app will get: the theme with that app's
//! overrides on top (`Bus::app`). Clicking a color edits the app's own value when its Omarchy
//! template uses that key.

use rune::{Color, El, col, el, row};

use crate::{
    color_math::{color, get, mix_hex},
    motion,
    preview_data::{APP_CODE_ROWS, APP_CURSOR_ROW, DESKTOP_TERMINAL_ROWS, Role, TermRow},
    tokens::mock_mono,
};

use super::{
    V,
    previews::{Mock, block, btop, code_row, link, neovim, run, surface, term_row},
};

fn mock(h: f32) -> Mock {
    let line = (h / 18.0).clamp(12.0, 18.0).floor();
    let size = (line * 0.72).round();
    Mock { font: mock_mono(size, line), line, pad: 12.0, cell: size * 0.6 }
}

/// The app's value for a key as hex, for colors the app derives (Chromium's lighter tab strip).
fn app_hex(v: &V, key: &str) -> String {
    let s = v.s;
    s.ui.stage_app
        .and_then(|a| s.snap.app_overrides.get(a))
        .and_then(|o| o.get(key).cloned())
        .unwrap_or_else(|| get(&s.snap.colors, key).to_owned())
}

const ANSI_ROWS: [[&str; 8]; 2] = [
    ["muted", "red", "green", "yellow", "blue", "magenta", "cyan", "foreground"],
    ["muted", "bright_red", "bright_green", "bright_yellow", "bright_blue", "bright_magenta", "bright_cyan", "bright_foreground"],
];

fn terminal(v: &V, id: &str, [w, h]: [f32; 2]) -> El {
    let m = mock(h);
    let mut body = col().padding(m.pad).w_full().grow(1.0).min_h(0.0).clip_rounded(0.0);
    let rows = DESKTOP_TERMINAL_ROWS.iter().filter(|r| !matches!(r, TermRow::Cursor { .. }));
    for r in rows {
        body = body.child(term_row(v, r, &m));
    }
    body = body.child(el().h(m.line)).child(term_row(v, &TermRow::Prompt { dirty: true, cmd: "colors" }, &m));
    let cell = ((w - 2.0 * m.pad) / 8.0 - 4.0).min(m.cell * 6.0).max(8.0);
    for keys in ANSI_ROWS {
        let mut r = row().gap(4.0).pt(4.0);
        for key in keys {
            r = r.child(block(v, key).size(cell, m.line));
        }
        body = body.child(r);
    }
    let selected = link(
        row().live_fill(v.s.bus.app_key("selection").smooth(motion::COLOR)).child(run(v, "selected text", Some(Role::SelectionFg), &m, false, false)),
        "selection",
    );
    body = body
        .child(el().h(m.line))
        .child(term_row(v, &TermRow::Prompt { dirty: true, cmd: "echo " }, &m).child(selected))
        .child(term_row(v, &TermRow::Cursor { dirty: true }, &m));
    let mut screen = col().w_full().h_full();
    if id == "kitty" {
        let tab = |label: &str, active: bool| {
            let t = row().h_full().px(m.cell * 2.0).items_center();
            if active {
                link(t.live_fill(v.s.bus.app_key("accent").smooth(motion::COLOR)).child(run(v, label, Some(Role::Bg), &m, true, false)), "accent")
            } else {
                t.child(run(v, label, Some(Role::Muted), &m, false, false))
            }
        };
        screen = screen.child(row().h(m.line + 6.0).w_full().child(tab("1 zsh", true)).child(tab("2 nvim", false)).child(tab("3 btop", false)));
    }
    surface(v, "background").w_full().h_full().child(screen.child(body))
}

fn editor_buffer(v: &V, m: &Mock, h: f32) -> El {
    let gutter = m.cell * 2.0;
    let fit = ((h - m.pad) / m.line).floor().max(0.0) as usize;
    let mut buf = col().w_full().grow(1.0).min_h(0.0).pt(m.pad * 0.6).clip_rounded(0.0);
    for (i, r) in APP_CODE_ROWS.iter().enumerate().take(fit) {
        buf = buf.child(code_row(v, i, r, m, APP_CURSOR_ROW, gutter));
    }
    buf
}

fn divider(v: &V, vertical: bool) -> El {
    let e = el().live_fill(v.s.bus.app_key("muted").smooth(motion::COLOR)).opacity(0.25);
    if vertical { e.w(1.0).h_full() } else { e.h(1.0).w_full() }
}

fn vscode(v: &V, [w, h]: [f32; 2]) -> El {
    let m = mock(h);
    let size = m.cell / 0.6;
    let ui = Mock { font: mock_mono(size, m.line + 4.0), line: m.line + 4.0, ..m };
    let bar_w = (m.line * 2.6).round();
    let mut activity = col().w(bar_w).h_full().pt(6.0).gap(6.0).items_center();
    for i in 0..5 {
        let icon = block(v, if i == 0 { "foreground" } else { "muted" }).size(m.line, m.line).radius(3.0);
        let slot = row().w_full().h(m.line + 10.0).items_center();
        activity = activity.child(if i == 0 {
            slot.child(block(v, "accent").w(2.0).h_full()).child(el().grow(1.0).center().child(icon))
        } else {
            slot.justify_center().child(icon)
        });
    }
    let side_w = (w * 0.22).round();
    let mut side = col().w(side_w).h_full().px(m.cell * 2.0).pt(8.0).child(run(v, "EXPLORER", Some(Role::Muted), &ui, true, false));
    for (name, role, selected) in [
        ("lua", Role::Fg, false),
        ("  colors.lua", Role::Fg, false),
        ("  init.lua", Role::Fg, true),
        ("  theme.lua", Role::Yellow, false),
        ("README.md", Role::Fg, false),
        ("Cargo.toml", Role::Muted, false),
    ] {
        let r = row().h(ui.line).w_full().items_center();
        side = side.child(if selected {
            link(r.live_fill(v.s.bus.app_key("selection").smooth(motion::COLOR)).child(run(v, name, Some(Role::SelectionFg), &ui, false, false)), "selection")
        } else {
            r.child(run(v, name, Some(role), &ui, false, false))
        });
    }
    let tab = |label: &str, active: bool| {
        let t = col().h_full().px(m.cell * 2.0);
        if active {
            t.child(block(v, "accent").h(2.0).w_full()).child(el().grow(1.0).center().child(run(v, label, Some(Role::Fg), &ui, false, false)))
        } else {
            t.justify_center().child(run(v, label, Some(Role::Muted), &ui, false, false))
        }
    };
    let tabs = row().h(ui.line + 6.0).w_full().child(tab("init.lua", true)).child(tab("theme.lua", false));
    let status = row()
        .h(ui.line)
        .w_full()
        .px(m.cell * 2.0)
        .gap(m.cell * 3.0)
        .items_center()
        .child(run(v, "main", Some(Role::Fg), &m, false, false))
        .child(run(v, "0 errors", Some(Role::Muted), &m, false, false))
        .child(el().grow(1.0))
        .child(run(v, "Lua", Some(Role::Fg), &m, false, false));
    let editor_h = h - ui.line - (ui.line + 6.0) - 2.0;
    let main = col().grow(1.0).w(0.0).h_full().child(tabs).child(divider(v, false)).child(editor_buffer(v, &m, editor_h));
    let panes = row().w_full().grow(1.0).min_h(0.0).child(activity).child(divider(v, true)).child(side).child(divider(v, true)).child(main);
    surface(v, "background").w_full().h_full().child(col().w_full().h_full().child(panes).child(divider(v, false)).child(status))
}

fn chromium(v: &V, [w, h]: [f32; 2]) -> El {
    let m = mock(h);
    let ui = Mock { font: rune::TextStyle::new(m.cell / 0.6, 500.0).lh(m.line), ..m };
    let frame = app_hex(v, "background");
    let fg = app_hex(v, "foreground");
    let tab_bg = color(&mix_hex(&frame, &fg, 0.10));
    let toolbar = tab_bg;
    let ink = color(&fg);
    let strip_h = (m.line * 2.2).round();
    let tab = |label: &str, active: bool| {
        let t = row().h(strip_h - 6.0).w((w * 0.2).min(220.0)).px(10.0).items_center().corners([8.0, 8.0, 0.0, 0.0]);
        let t = if active { t.fill(tab_bg) } else { t };
        t.child(rune::text(label.to_owned()).font(ui.font).color(ink.alpha(if active { 1.0 } else { 0.7 })).truncate())
    };
    let strip = link(
        row()
            .h(strip_h)
            .w_full()
            .px(8.0)
            .items_end()
            .gap(2.0)
            .live_fill(v.s.bus.app_key("background").smooth(motion::COLOR))
            .child(tab("Omarchy", true))
            .child(tab("Aether themes", false))
            .child(tab("New Tab", false)),
        "background",
    );
    let omnibox = row()
        .h(strip_h - 10.0)
        .grow(1.0)
        .w(0.0)
        .radius((strip_h - 10.0) / 2.0)
        .fill(color(&mix_hex(&frame, &fg, 0.04)))
        .px(14.0)
        .items_center()
        .child(rune::text("omarchy.org").font(ui.font).color(ink.alpha(0.85)));
    let bar = row().h(strip_h).w_full().px(10.0).gap(10.0).items_center().fill(toolbar).child(omnibox);
    let page_bg = Color::WHITE;
    let line = |wf: f32, c: Color| el().h(m.line * 0.6).w(w * wf).radius(3.0).fill(c);
    let grey = Color { r: 0.80, g: 0.80, b: 0.82, a: 1.0 };
    let page = col()
        .w_full()
        .grow(1.0)
        .min_h(0.0)
        .fill(page_bg)
        .padding(28.0)
        .gap(12.0)
        .child(line(0.35, Color { r: 0.25, g: 0.25, b: 0.28, a: 1.0 }).h(m.line))
        .child(line(0.6, grey))
        .child(line(0.55, grey))
        .child(line(0.5, grey))
        .child(el().h(m.line))
        .child(line(0.62, grey))
        .child(line(0.4, grey));
    col().w_full().h_full().clip_rounded(0.0).child(strip).child(bar).child(page)
}

pub fn view(v: &V, id: &'static str, size: [f32; 2]) -> El {
    let [w, h] = size;
    let m = mock(h);
    let body = match id {
        "btop" => btop(v, &m, size),
        "neovim" => neovim(v, APP_CODE_ROWS, APP_CURSOR_ROW, &m, h),
        "vscode" => vscode(v, size),
        "chromium" => chromium(v, size),
        _ => terminal(v, id, size),
    };
    el().key(format!("stage/app/{id}")).size(w, h).clip_rounded(0.0).child(body)
}
