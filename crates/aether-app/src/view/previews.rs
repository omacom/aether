use std::time::Duration;

use rune::{Color, Cursor, El, SurfaceFit, TextStyle, Tx, col, el, row, text};

use crate::{
    actions,
    assets::{ICON_BATTERY, ICON_POWER, ICON_VOLUME, ICON_WIFI},
    bus::Bus,
    color_math::color,
    motion,
    preview_data::{
        BTOP_METERS, BTOP_PROCS, CodeRow, DESKTOP_CODE_ROWS, DESKTOP_CURSOR_ROW,
        DESKTOP_TERMINAL_ROWS, GitSign, Role, Seg, TermRow, cpu_bars,
    },
    state::State,
    sync,
    tokens::mock_mono,
};

use super::V;

#[derive(Clone, Copy)]
pub struct Mock {
    pub font: TextStyle,
    pub line: f32,
    pub pad: f32,
    pub cell: f32,
}

impl Mock {
    pub fn tiny(size: f32, line: f32) -> Mock {
        Mock { font: mock_mono(size, line), line, pad: 4.0, cell: size * 0.6 }
    }
}

fn ring_a(v: &V) -> Color {
    v.st.ring_a
}

pub fn link(e: El, key: &'static str) -> El {
    e.hover_group_shared(format!("key:{key}"))
        .hover_delays(Duration::from_millis(60), Duration::ZERO)
        .on_hover_change(move |s: &mut State, on: bool, tx: &mut Tx| {
            tx.motion(motion::SNAP);
            actions::hover_key(s, if on { Some(key) } else { None });
        })
        .on_press_tx(move |s: &mut State, tx: &mut Tx| actions::press_deck_key(s, tx, key))
        .cursor(Cursor::Pointer)
}

fn role_live(bus: &Bus, role: Role) -> &rune::Live<Color> {
    match role {
        Role::Punct => &bus.punct,
        r => bus.app_key(r.palette_key().unwrap_or("foreground")),
    }
}

pub fn run(v: &V, t: &str, role: Option<Role>, m: &Mock, bold: bool, italic: bool) -> El {
    let mut font = m.font;
    if bold {
        font.weight = 700.0;
    }
    if italic {
        font = font.italic();
    }
    let role = role.unwrap_or(Role::Fg);
    let e = text(t.to_owned())
        .font(font)
        .live_text_color(role_live(&v.s.bus, role).smooth(motion::COLOR))
        .border_sides([0.0, 0.0, 1.0, 0.0], Color::TRANSPARENT)
        .group_border(ring_a(v));
    match role.palette_key() {
        Some(k) => link(e, crate::bus::canonical(k).unwrap_or("foreground")),
        None => e,
    }
}

pub fn block(v: &V, key: &'static str) -> El {
    link(
        el().live_fill(v.s.bus.app_key(key).smooth(motion::COLOR)).border(1.0, Color::TRANSPARENT).group_border(ring_a(v)),
        key,
    )
}

pub fn segs(v: &V, segs: &[Seg], m: &Mock) -> El {
    let mut r = row().h(m.line).items_center();
    for s in segs {
        r = r.child(run(v, s.text, s.role, m, s.bold, s.italic));
    }
    r
}

fn prompt(v: &V, m: &Mock, dirty: bool) -> El {
    let mut r = row()
        .h(m.line)
        .items_center()
        .child(run(v, "~/aether", Some(Role::Blue), m, true, false))
        .child(run(v, " main", Some(Role::Magenta), m, false, false));
    if dirty {
        r = r.child(run(v, "*", Some(Role::Yellow), m, false, false));
    }
    r.child(run(v, " ❯ ", Some(Role::Green), m, true, false))
}

pub fn term_row(v: &V, r: &TermRow, m: &Mock) -> El {
    match r {
        TermRow::Blank => el().h(m.line),
        TermRow::Prompt { dirty, cmd } => prompt(v, m, *dirty).child(run(v, cmd, None, m, false, false)),
        TermRow::Cursor { dirty } => prompt(v, m, *dirty).child(block(v, "cursor").size(m.cell, m.line - 2.0)),
        TermRow::Text(s) => segs(v, s, m),
    }
}

pub fn surface(v: &V, key: &'static str) -> El {
    link(el().live_fill(v.s.bus.app_key(key).smooth(motion::COLOR)), key)
}

fn term_row_h(_: &TermRow, m: &Mock) -> f32 {
    m.line
}

pub fn terminal(v: &V, rows: &[TermRow], m: &Mock, h: f32) -> El {
    let mut body = col().padding(m.pad).w_full().h_full().clip_rounded(0.0);
    let mut room = h - 2.0 * m.pad;
    for r in rows {
        room -= term_row_h(r, m);
        if room < 0.0 {
            break;
        }
        body = body.child(term_row(v, r, m));
    }
    surface(v, "background").w_full().h_full().child(body)
}

pub fn code_row(v: &V, i: usize, r: &CodeRow, m: &Mock, cursor_row: usize, gutter: f32) -> El {
    let num_key = if i == cursor_row { Role::Yellow } else { Role::Muted };
    let sign = match r.sign {
        Some(GitSign::Add) => block(v, "green").size(2.0, m.line - 2.0),
        Some(GitSign::Change) => block(v, "blue").size(2.0, m.line - 2.0),
        None => el().size(2.0, m.line - 2.0),
    };
    let mut line = row()
        .h(m.line)
        .w_full()
        .items_center()
        .gap(4.0)
        .child(sign)
        .child(row().w(gutter).justify_end().child(run(v, &format!("{}", i + 1), Some(num_key), m, false, false)))
        .child(el().w(m.cell * 0.5));
    if i == cursor_row {
        line = line.live_fill(v.s.bus.cursorline.smooth(motion::COLOR));
        let mut code = row().items_center();
        let mut placed = false;
        for s in r.segs {
            if !placed && s.text.trim().is_empty() {
                code = code.child(run(v, s.text, s.role, m, s.bold, s.italic));
                continue;
            }
            if !placed {
                code = code.child(block(v, "cursor").size(m.cell, m.line - 2.0));
                placed = true;
                let rest: String = s.text.chars().skip(1).collect();
                code = code.child(run(v, &rest, s.role, m, s.bold, s.italic));
            } else {
                code = code.child(run(v, s.text, s.role, m, s.bold, s.italic));
            }
        }
        if !placed {
            code = code.child(block(v, "cursor").size(m.cell, m.line - 2.0));
        }
        line.child(code)
    } else {
        line.child(segs(v, r.segs, m))
    }
}

pub fn neovim(v: &V, rows: &[CodeRow], cursor_row: usize, m: &Mock, h: f32) -> El {
    let gutter = m.cell * 2.0;
    let fit = ((h - m.line - 2.0 - m.pad * 0.6) / m.line).floor().max(0.0) as usize;
    let mut buf = col().w_full().grow(1.0).min_h(0.0).pt(m.pad * 0.6).clip_rounded(0.0);
    for (i, r) in rows.iter().enumerate().take(fit) {
        buf = buf.child(code_row(v, i, r, m, cursor_row, gutter));
    }
    let status = surface(v, "dark_background")
        .h(m.line + 2.0)
        .w_full()
        .items_center()
        .gap(m.cell)
        .child(
            surface(v, "accent")
                .h_full()
                .px(m.cell)
                .items_center()
                .child(run(v, "NORMAL", Some(Role::Bg), m, true, false)),
        )
        .child(run(v, "init.lua", Some(Role::Fg), m, false, false))
        .child(el().grow(1.0))
        .child(run(v, "lua", Some(Role::Muted), m, false, false).mr(m.cell));
    surface(v, "background").w_full().h_full().child(col().w_full().h_full().child(buf).child(status))
}

pub fn btop(v: &V, m: &Mock, [w, h]: [f32; 2]) -> El {
    let outline = |e: El| e.border(1.0, Color::TRANSPARENT).live_border(v.s.bus.app_key("muted").smooth(motion::COLOR));
    let title = |t: &str| run(v, t, Some(Role::Fg), m, true, false);
    let bars_n = ((w - 16.0) / 4.0).max(4.0) as usize;
    let bar_h = (h * 0.42 - m.line - 10.0).max(8.0);
    let mut bars = row().gap(1.0).h(bar_h).items_end();
    for (i, pct) in cpu_bars(bars_n.min(48)).iter().enumerate() {
        let key = if *pct > 0.75 { "red" } else if *pct > 0.5 { "yellow" } else { "green" };
        let _ = i;
        bars = bars.child(block(v, key).w(3.0).h((bar_h * pct).max(1.0)));
    }
    let cpu = outline(col().padding(4.0).gap(2.0).w_full())
        .child(title("cpu"))
        .child(bars);
    let mut mem = outline(col().padding(4.0).gap(2.0).w_full()).child(title("mem"));
    for meter in BTOP_METERS {
        let track_w = (w * 0.5).max(20.0);
        let mut seg = row().w(track_w * meter.pct).h(m.line * 0.45);
        for r in meter.roles {
            seg = seg.child(block(v, r.palette_key().unwrap_or("green")).grow(1.0).h_full());
        }
        mem = mem.child(
            row()
                .h(m.line)
                .gap(m.cell)
                .items_center()
                .child(run(v, meter.label, Some(Role::Muted), m, false, false))
                .child(seg),
        );
    }
    let inner_h = h - 6.0;
    let cpu_h = 8.0 + m.line + 2.0 + bar_h;
    let mem_h = 8.0 + m.line + BTOP_METERS.len() as f32 * (m.line + 2.0);
    let proc_room = inner_h - cpu_h - mem_h - 6.0 - 8.0 - m.line;
    let proc_rows = (proc_room / m.line).floor().max(0.0) as usize;
    let body = col().w_full().h_full().padding(3.0).gap(3.0).clip_rounded(0.0).child(cpu).child(mem);
    if proc_rows < 2 {
        return surface(v, "background").w_full().h_full().child(body);
    }
    let mut procs = outline(col().padding(4.0).w_full().grow(1.0).min_h(0.0)).child(title("proc"));
    for (pid, name, cpu, sel) in BTOP_PROCS.iter().take(proc_rows) {
        let r = row().h(m.line).w_full().gap(m.cell).items_center();
        let (r, ink) = if *sel {
            (link(r.live_fill(v.s.bus.app_key("selection").smooth(motion::COLOR)), "selection"), Role::SelectionFg)
        } else {
            (r, Role::Fg)
        };
        procs = procs.child(
            r.child(run(v, pid, Some(ink), m, false, false))
                .child(run(v, name, Some(ink), m, false, false))
                .child(el().grow(1.0))
                .child(run(v, cpu, Some(ink), m, false, false)),
        );
    }
    surface(v, "background").w_full().h_full().child(body.child(procs))
}

fn window(v: &V, body: El, active: bool, frame_w: f32) -> El {
    let frame = el().padding(frame_w).clip_rounded(0.0);
    let frame = if active {
        let (angle, stops) = sync::border_stops(v.s, &v.s.snap.colors);
        if stops.len() > 1 {
            let n = (stops.len() - 1) as f32;
            let grad: Vec<(f32, Color)> = stops.iter().enumerate().map(|(i, h)| (i as f32 / n, color(h))).collect();
            frame.linear_gradient((90.0 - angle).to_radians(), grad)
        } else {
            frame.live_fill(v.s.bus.border[0].smooth(motion::COLOR))
        }
    } else {
        frame.live_fill(v.s.bus.inactive_border.smooth(motion::COLOR))
    };
    frame.child(el().w_full().h_full().clip_rounded(0.0).child(body))
}

pub fn desktop(v: &V, [w, h]: [f32; 2], hero: bool) -> El {
    let s = v.s;
    let k = w / 602.0;
    let bar_h = if hero { 26.0 * k.max(0.8) } else { 14.0 };
    let (outer, inner) = if hero { (10.0 * k, 8.0 * k) } else { (5.0, 4.0) };
    let m = if hero { Mock::tiny(8.5 * k.max(0.85), 11.5 * k.max(0.85)) } else { Mock::tiny(4.6, 6.2) };
    let bm = if hero { Mock::tiny(10.0 * k.max(0.85), bar_h) } else { Mock::tiny(6.5, bar_h) };

    let wall = match s.images.walls.get(&s.snap.active_wallpaper) {
        Some(px) => el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).pixels_fit(px, SurfaceFit::Fill),
        None => el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).live_fill(s.bus.app_key("darker_background").smooth(motion::COLOR)),
    };

    let mut workspaces = row().gap(bm.cell * 1.2).items_center();
    for i in 1..=5 {
        let role = if i == 1 { Role::Accent } else { Role::Fg };
        workspaces = workspaces.child(run(v, &i.to_string(), Some(role), &bm, i == 1, false));
    }
    let glyph = (bm.cell * 2.0).round();
    let mut status = row().gap(bm.cell * 1.4).items_center();
    for icon in [&ICON_WIFI, &ICON_VOLUME, &ICON_BATTERY, &ICON_POWER] {
        status = status.child(link(
            rune::icon(icon, glyph).live_text_color(s.bus.app_key("foreground").smooth(motion::COLOR)),
            "foreground",
        ));
    }
    let waybar = surface(v, "background")
        .h(bar_h)
        .w_full()
        .px(bm.cell * 1.5)
        .items_center()
        .justify_between()
        .child(workspaces)
        .child(run(v, "Mon 08 Dec  14:32", Some(Role::Fg), &bm, false, false))
        .child(status);

    let tiled_w = w - 2.0 * outer;
    let tiled_h = h - bar_h - 2.0 * outer;
    let left_w = ((tiled_w - inner) * 0.52).floor();
    let right_w = tiled_w - inner - left_w;
    let top_h = ((tiled_h - inner) * 0.58).floor();
    let bottom_h = tiled_h - inner - top_h;
    let border = if hero { 2.0 } else { 1.0 };

    let term = window(v, terminal(v, DESKTOP_TERMINAL_ROWS, &m, tiled_h - 2.0 * border), true, border).size(left_w, tiled_h);
    let nvim = window(v, neovim(v, DESKTOP_CODE_ROWS, DESKTOP_CURSOR_ROW, &m, top_h - 2.0 * border), false, border).size(right_w, top_h);
    let top = window(v, btop(v, &m, [right_w, bottom_h - 2.0 * border]), false, border).size(right_w, bottom_h);

    let tiles = row()
        .absolute(outer, bar_h + outer)
        .gap(inner)
        .child(term)
        .child(col().gap(inner).child(nvim).child(top));

    let mut d = el()
        .key(if hero { "stage/desktop/body" } else { "stage/desktop/mini" })
        .size(w, h)
        .clip_rounded(0.0)
        .child(wall)
        .child(waybar)
        .child(tiles);
    if hero {
        let note = link(
            el().live_fill(s.bus.app_key("background").smooth(motion::COLOR))
                .border(2.0, Color::TRANSPARENT)
                .live_border(s.bus.app_key("accent").smooth(motion::COLOR))
                .absolute(w - 20.0 - 210.0 * k, bar_h + 20.0)
                .size(210.0 * k, 36.0 * k)
                .px(10.0)
                .center_y()
                .child(run(v, "Theme applied", Some(Role::Fg), &bm, false, false)),
            "accent",
        );
        d = d.child(note);
    }
    d
}

