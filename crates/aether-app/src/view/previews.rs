use std::time::Duration;

use aether_core::omarchy::{BarLook, ShellColor};
use rune::{Color, Cursor, El, SurfaceFit, TextStyle, Tx, col, el, row, text};

use crate::{
    actions,
    assets::{ICON_BLUETOOTH, ICON_OMARCHY, ICON_POWER, ICON_SUN, ICON_VOLUME, ICON_WIFI},
    bus::Bus,
    color_math::{color, get},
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

/// The color an app gets for `key`: the stage app's own override, else the theme's.
pub fn app_hex(v: &V, key: &str) -> String {
    let s = v.s;
    s.ui.stage_app
        .and_then(|a| s.snap.app_overrides.get(a))
        .and_then(|o| o.get(key).cloned())
        .unwrap_or_else(|| get(&s.snap.colors, key).to_owned())
}

/// btop's CPU graph: `cpu_start` (cyan) at the floor through `cpu_mid` (blue) to `cpu_end`
/// (magenta) at the top, colored by height like btop's rows. The ramp is stacked bands of live
/// colors, each a blend of two stops by opacity, so it follows drags and peeks like every other
/// swatch; background-colored covers above each bar and in the gaps carve out the bars.
fn cpu_graph(v: &V, n: usize, h: f32) -> El {
    const BANDS: usize = 8;
    let live = |key: &'static str| v.s.bus.app_key(key).smooth(motion::COLOR);
    let mut ramp = col().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0));
    for i in (0..BANDS).rev() {
        let t = (i as f32 + 0.5) / BANDS as f32;
        let (lo, hi, mix) = if t < 0.5 { ("cyan", "blue", t / 0.5) } else { ("blue", "magenta", (t - 0.5) / 0.5) };
        ramp = ramp.child(
            el().w_full().grow(1.0).live_fill(live(lo)).child(el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).live_fill(live(hi)).opacity(mix)),
        );
    }
    let cover = |e: El| e.live_fill(live("background"));
    let mut bars = row().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0));
    for (i, pct) in cpu_bars(n).into_iter().enumerate() {
        if i > 0 {
            bars = bars.child(cover(el().w(1.0).h_full()));
        }
        bars = bars.child(cover(el().w(3.0).h((h * (1.0 - pct)).min(h - 1.0))));
    }
    let width = n as f32 * 4.0 - 1.0;
    link(el().w(width).h(h).child(ramp).child(bars.child(cover(el().grow(1.0).h_full()))), "blue")
}

/// btop as Omarchy's `btop.theme` template dresses it: magenta, green and accent box outlines, a
/// cyan to blue to magenta CPU graph colored by height, meters over a selection track, and the
/// selected process in accent on selection.
pub fn btop(v: &V, m: &Mock, [w, h]: [f32; 2]) -> El {
    let outline = |e: El, key: &'static str| e.border(1.0, Color::TRANSPARENT).live_border(v.s.bus.app_key(key).smooth(motion::COLOR));
    let title = |t: &str| run(v, t, Some(Role::Fg), m, true, false);
    let bars_n = ((w - 16.0) / 4.0).max(4.0) as usize;
    let bar_h = (h * 0.42 - m.line - 10.0).max(8.0);
    let cpu = cpu_graph(v, bars_n.min(48), bar_h);
    let cpu = outline(col().padding(4.0).gap(2.0).w_full(), "magenta").child(title("cpu")).child(cpu);
    let mut mem = outline(col().padding(4.0).gap(2.0).w_full(), "green").child(title("mem"));
    for meter in BTOP_METERS {
        let track_w = (w * 0.5).max(20.0);
        let mut seg = row().w(track_w * meter.pct).h_full();
        for r in meter.roles {
            seg = seg.child(block(v, r.palette_key().unwrap_or("green")).grow(1.0).h_full());
        }
        let track = link(row().w(track_w).h(m.line * 0.45).live_fill(v.s.bus.app_key("selection").smooth(motion::COLOR)), "selection");
        mem = mem.child(
            row()
                .h(m.line)
                .gap(m.cell)
                .items_center()
                .child(run(v, meter.label, Some(Role::Muted), m, false, false))
                .child(track.child(seg)),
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
    let mut procs = outline(col().padding(4.0).w_full().grow(1.0).min_h(0.0), "accent").child(title("proc"));
    for (pid, name, cpu, sel) in BTOP_PROCS.iter().take(proc_rows) {
        let r = row().h(m.line).w_full().gap(m.cell).items_center();
        let (r, ink) = if *sel {
            (link(r.live_fill(v.s.bus.app_key("selection").smooth(motion::COLOR)), "selection"), Role::Accent)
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

/// A shell color as it paints right now: literals as written, palette keys from the edited theme.
fn shell_static(v: &V, c: &ShellColor) -> Color {
    match c {
        ShellColor::Key(k) => color(get(&v.s.snap.colors, k)),
        ShellColor::Hex { hex, alpha } => color(hex).alpha(*alpha),
    }
}

/// Paints `c` as `e`'s fill: palette keys ride the live bus and stay clickable; literals the theme
/// wrote into its `shell.toml` stay put while the palette changes, as they do on the desktop.
fn shell_fill(v: &V, e: El, c: &ShellColor, alpha: f32) -> El {
    match c {
        ShellColor::Key(k) => {
            let key = crate::bus::canonical(k).unwrap_or("background");
            link(e.live_fill(v.s.bus.app_key(key).smooth(motion::COLOR)).opacity(alpha), key)
        }
        ShellColor::Hex { .. } => e.fill(shell_static(v, c).alpha(shell_static(v, c).a * alpha)),
    }
}

fn shell_ink(v: &V, e: El, c: &ShellColor) -> El {
    match c {
        ShellColor::Key(k) => {
            let key = crate::bus::canonical(k).unwrap_or("foreground");
            link(e.live_text_color(v.s.bus.app_key(key).smooth(motion::COLOR)), key)
        }
        ShellColor::Hex { .. } => e.color(shell_static(v, c)),
    }
}

/// A Hyprland window: the border (solid or the active gradient), `rounding` corners and the
/// `decoration.shadow` glow when the theme turns it on.
fn window(v: &V, body: El, active: bool, frame_w: f32, round: f32, shadow: Option<(f32, Color)>) -> El {
    let frame = el().padding(frame_w).radius(round).clip_rounded(round);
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
    let frame = match shadow {
        Some((blur, c)) if c.a > 0.0 && blur > 0.0 => frame.box_shadow(rune::Shadow { blur, color: c, ..Default::default() }),
        _ => frame,
    };
    let inner = (round - frame_w).max(0.0);
    frame.child(el().w_full().h_full().radius(inner).clip_rounded(inner).child(body))
}

/// Omarchy 4's Quattro bar in its stock layout: the menu mark and workspaces on the left, the
/// clock and weather in the middle, status widgets on the right. Colors come from the theme's
/// `shell.toml` `[bar]` when it ships one, else from the palette like the generated file.
fn quattro_bar(v: &V, bar: &BarLook, h: f32) -> El {
    let size = (h * 0.42).round().max(4.0);
    let m = Mock::tiny(size, h);
    let ink = |e: El| shell_ink(v, e, &bar.text);
    let label = |t: &str| ink(text(t.to_owned()).font(m.font));
    let glyph = (size * 1.15).round();
    let mut left = row().gap(m.cell * 2.2).items_center().child(ink(rune::icon(&ICON_OMARCHY, glyph)));
    let mut spaces = row().gap(m.cell * 1.6).items_center();
    for i in 1..=5 {
        spaces = spaces.child(if i == 1 {
            // The shown workspace wears its layout glyph (dwindle's square) instead of its number.
            shell_fill(v, el().size(size * 0.62, size * 0.62).radius(1.0), &bar.text, 1.0)
        } else {
            label(&i.to_string()).opacity(if i <= 3 { 1.0 } else { 0.5 })
        });
    }
    left = left.child(spaces);
    let center = row()
        .gap(m.cell * 2.0)
        .items_center()
        .child(label("Thursday 14:32"))
        .child(row().gap(m.cell * 0.6).items_center().child(ink(rune::icon(&ICON_SUN, glyph))).child(label("16°")));
    let mut status = row().gap(m.cell * 1.8).items_center();
    for icon in [&ICON_BLUETOOTH, &ICON_VOLUME, &ICON_WIFI, &ICON_POWER] {
        status = status.child(ink(rune::icon(icon, glyph)));
    }
    let fill = shell_fill(v, el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)), &bar.background, bar.background_alpha);
    el().h(h)
        .w_full()
        .child(fill)
        .child(
            row()
                .pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0))
                .px(m.cell * 2.0)
                .items_center()
                .child(row().w(0.0).grow(1.0).child(left))
                .child(center)
                .child(row().w(0.0).grow(1.0).justify_end().child(status)),
        )
}

pub fn desktop(v: &V, [w, h]: [f32; 2], hero: bool) -> El {
    let s = v.s;
    let look = &s.snap.desktop;
    // Desktop pixels to preview points: the hero shows a 26 px bar about 26 points tall.
    let px = if hero { (w / 602.0).max(0.8) } else { 0.54 };
    let k = w / 602.0;
    let bar_h = (look.bar.height * px).round();
    let outer = look.gaps_out * px;
    let inner = 2.0 * look.gaps_in * px;
    let border = if look.border_size > 0.0 { (look.border_size * px).round().max(1.0) } else { 0.0 };
    let round = look.rounding * px;
    let m = if hero { Mock::tiny(8.5 * k.max(0.85), 11.5 * k.max(0.85)) } else { Mock::tiny(4.6, 6.2) };
    let bm = if hero { Mock::tiny(10.0 * k.max(0.85), bar_h) } else { Mock::tiny(6.5, bar_h) };
    let shadow = |active: bool| {
        look.shadow.as_ref().map(|sh| {
            let c = if active { &sh.color } else { sh.color_inactive.as_ref().unwrap_or(&sh.color) };
            (sh.range * px * 2.0, shell_static(v, c))
        })
    };

    let wall = match s.images.walls.get(&s.snap.active_wallpaper) {
        Some(px) => el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).pixels_fit(px, SurfaceFit::Fill),
        None => el().pin(Some(0.0), Some(0.0), Some(0.0), Some(0.0)).live_fill(s.bus.app_key("darker_background").smooth(motion::COLOR)),
    };

    let tiled_w = w - 2.0 * outer;
    let tiled_h = h - bar_h - 2.0 * outer;
    let left_w = ((tiled_w - inner) * 0.52).floor();
    let right_w = tiled_w - inner - left_w;
    let top_h = ((tiled_h - inner) * 0.58).floor();
    let bottom_h = tiled_h - inner - top_h;

    let term = window(v, terminal(v, DESKTOP_TERMINAL_ROWS, &m, tiled_h - 2.0 * border), true, border, round, shadow(true)).size(left_w, tiled_h);
    let nvim = window(v, neovim(v, DESKTOP_CODE_ROWS, DESKTOP_CURSOR_ROW, &m, top_h - 2.0 * border), false, border, round, shadow(false)).size(right_w, top_h);
    let top = window(v, btop(v, &m, [right_w, bottom_h - 2.0 * border]), false, border, round, shadow(false)).size(right_w, bottom_h);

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
        .child(quattro_bar(v, &look.bar, bar_h))
        .child(tiles);
    if hero {
        let note = link(
            el().live_fill(s.bus.app_key("background").smooth(motion::COLOR))
                .border(2.0, Color::TRANSPARENT)
                .live_border(s.bus.app_key("accent").smooth(motion::COLOR))
                .absolute(w - outer - 10.0 * k - 210.0 * k, bar_h + outer + 10.0 * k)
                .size(210.0 * k, 36.0 * k)
                .radius(round)
                .px(10.0)
                .center_y()
                .child(run(v, "Theme applied", Some(Role::Fg), &bm, false, false)),
            "accent",
        );
        d = d.child(note);
    }
    d
}
