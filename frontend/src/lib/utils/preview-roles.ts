import {mixColors} from './color';

export type PreviewRoles = {
    bg: string;
    fg: string;
    muted: string;
    accent: string;
    cursor: string;
    selection: string;
    selection_fg: string;
    darker_bg: string;
    dark_bg: string;
    lighter_bg: string;
    dark_fg: string;
    light_fg: string;
    bright_fg: string;
    red: string;
    orange: string;
    yellow: string;
    green: string;
    cyan: string;
    blue: string;
    magenta: string;
    brown: string;
    bright_red: string;
    bright_green: string;
    bright_yellow: string;
    bright_blue: string;
    bright_magenta: string;
    bright_cyan: string;
    punct: string;
    cursorline: string;
};

export function previewRoles(colors: Record<string, string>): PreviewRoles {
    const c = (key: string, fallback: string) => colors[key] || fallback;
    const bg = c('background', '#1e1e2e');
    const fg = c('foreground', '#cdd6f4');
    const red = c('red', '#f38ba8');
    const yellow = c('yellow', '#f9e2af');
    const green = c('green', '#a6e3a1');
    const cyan = c('cyan', '#94e2d5');
    const blue = c('blue', '#89b4fa');
    const magenta = c('magenta', '#cba6f7');
    const accent = c('accent', blue);
    return {
        bg,
        fg,
        muted: c('muted', mixColors(bg, fg, 0.45)),
        accent,
        cursor: c('cursor', fg),
        selection: c('selection', mixColors(bg, fg, 0.18)),
        selection_fg: c('selection_foreground', fg),
        darker_bg: c('darker_background', mixColors(bg, '#000000', 0.3)),
        dark_bg: c('dark_background', mixColors(bg, '#000000', 0.15)),
        lighter_bg: c('lighter_background', mixColors(bg, '#ffffff', 0.08)),
        dark_fg: c('dark_foreground', mixColors(fg, bg, 0.25)),
        light_fg: c('light_foreground', mixColors(fg, bg, 0.1)),
        bright_fg: c('bright_foreground', fg),
        red,
        orange: c('orange', red),
        yellow,
        green,
        cyan,
        blue,
        magenta,
        brown: c('brown', mixColors(red, yellow, 0.5)),
        bright_red: c('bright_red', red),
        bright_green: c('bright_green', green),
        bright_yellow: c('bright_yellow', yellow),
        bright_blue: c('bright_blue', blue),
        bright_magenta: c('bright_magenta', magenta),
        bright_cyan: c('bright_cyan', cyan),
        punct: mixColors(bg, fg, 0.5),
        cursorline: mixColors(bg, fg, 0.08),
    };
}

export function ansi16(r: PreviewRoles): string[] {
    return [
        r.dark_bg,
        r.red,
        r.green,
        r.yellow,
        r.blue,
        r.magenta,
        r.cyan,
        r.fg,
        r.muted,
        r.bright_red,
        r.bright_green,
        r.bright_yellow,
        r.bright_blue,
        r.bright_magenta,
        r.bright_cyan,
        r.bright_fg,
    ];
}

export type HyprBorder = {css: string; solid: string; gradient: boolean};

export function parseHyprBorder(value: string | undefined): HyprBorder | null {
    if (!value) return null;
    const stops: string[] = [];
    let angle = 0;
    for (const token of value.trim().split(/\s+(?![^(]*\))/)) {
        const t = token.trim();
        let m: RegExpExecArray | null;
        if ((m = /^(-?\d+(?:\.\d+)?)deg$/i.exec(t))) angle = parseFloat(m[1]);
        else if ((m = /^rgba?\(\s*([0-9a-f]{6}(?:[0-9a-f]{2})?)\s*\)$/i.exec(t)))
            stops.push(`#${m[1]}`);
        else if ((m = /^0x([0-9a-f]{2})([0-9a-f]{6})$/i.exec(t)))
            stops.push(`#${m[2]}${m[1]}`);
        else if (/^#([0-9a-f]{6}|[0-9a-f]{8})$/i.test(t)) stops.push(t);
        else if (/^rgba?\([\d.,\s%]+\)$/i.test(t)) stops.push(t);
    }
    if (!stops.length) return null;
    if (stops.length === 1) return {css: stops[0], solid: stops[0], gradient: false};
    return {
        css: `linear-gradient(${90 - angle}deg, ${stops.join(', ')})`,
        solid: stops[0],
        gradient: true,
    };
}
