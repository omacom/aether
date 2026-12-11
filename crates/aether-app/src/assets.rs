use rune::Icon;

pub static APP_ALACRITTY: Icon =
    Icon::svg("app-alacritty", include_str!("../../../assets/apps/alacritty.svg"));
pub static APP_CHROMIUM: Icon =
    Icon::svg("app-chromium", include_str!("../../../assets/apps/chromium.svg"));
pub static APP_FOOT: Icon =
    Icon::svg("app-foot", include_str!("../../../assets/apps/foot.svg"));
pub static APP_GHOSTTY: Icon =
    Icon::svg("app-ghostty", include_str!("../../../assets/apps/ghostty.svg"));
pub static APP_NEOVIM: Icon =
    Icon::svg("app-neovim", include_str!("../../../assets/apps/neovim.svg"));
pub static APP_VSCODE: Icon =
    Icon::svg("app-vscode", include_str!("../../../assets/apps/vscode.svg"));
pub static APP_KITTY: Icon = Icon {
    name: "app-kitty",
    view: 24.0,
    body: r#"<path fill="currentColor" d="M5.064 1.943c-.288.001-.51.06-.623.193-.474.527.345 2.716 1.32 3.93q-.075.297-.11.605c-1.21-.952-2.846-1.38-4.253-.895 1.602.207 2.986.71 4.243 1.557q.02.258.076.508C4.017 6.708 1.682 6.372 0 7.438c1.753-.274 3.392-.043 4.953.555-.27.012-.519.081-.736.197-1.412-.247-2.828-.012-3.451.908a8 8 0 0 1 2.88-.382q-.047.07-.085.146h-.08c-.713 0-1.319.526-1.319 1.186 0 .923.95 1.427 1.82 1.11.528.765 1.662.818 2.084 0 .633-.027 1.66-.134 1.82-1.11a1 1 0 0 0 .01-.184h3.297c-.13-.264.053-.422.845-.422.79.027.95.158.846.422h3.23a.6.6 0 0 0 .002.184c.158.976 1.186 1.083 1.819 1.11.422.818 1.556.765 2.084 0 .87.317 1.82-.187 1.82-1.11 0-.66-.95-1.186-1.318-1.186h-.08q-.038-.076-.083-.146a8 8 0 0 1 2.877.382c-.623-.92-2.04-1.155-3.45-.908a1.7 1.7 0 0 0-.738-.197c1.56-.598 3.2-.829 4.953-.555-1.653-1.048-3.94-.74-5.63.346q.05-.249.07-.504c1.235-.815 2.595-1.3 4.162-1.504-1.38-.477-2.98-.074-4.182.84a5 5 0 0 0-.106-.55c.923-1.214 1.715-3.43 1.24-3.93-.474-.501-2.638.106-3.956.923a7.9 7.9 0 0 0-3.587-.843c-1.345 0-2.585.316-3.614.843-.989-.613-2.467-1.123-3.334-1.117m4.47 3.78A1.7 1.7 0 0 1 11.22 7.41a1.7 1.7 0 0 1-1.688 1.687 1.7 1.7 0 0 1-1.69-1.687 1.7 1.7 0 0 1 1.69-1.688m4.957 0a1.7 1.7 0 0 1 1.688 1.688c0 .923-.738 1.687-1.688 1.687a1.7 1.7 0 0 1-1.687-1.687 1.7 1.7 0 0 1 1.687-1.688M9.53 6.776c-.195 0-.35.37-.35.844 0 .475.155.844.35.844s.35-.37.35-.844c0-.475-.156-.844-.35-.844m4.902 0c-.195 0-.35.37-.35.844 0 .475.155.844.35.844s.35-.37.35-.844c0-.475-.156-.844-.35-.844m-6.109 3.589c-.167.525-.57.883-.973 1.055-.388.166-.75.18-1.063.2a2 2 0 0 1-.4.367v9.342a.73.73 0 0 0 .73.729h10.767a.73.73 0 0 0 .73-.729v-9.342q-.22-.15-.398-.367c-.314-.018-.676-.034-1.065-.2a1.73 1.73 0 0 1-.972-1.055Zm-.249 2.273a.44.44 0 0 1 .276.117l2.736 2.734a.44.44 0 0 1 0 .62L8.35 18.844c-.413.413-1.033-.207-.62-.62l2.428-2.425-2.428-2.426a.438.438 0 0 1 .344-.736m4.31 5.459h3.869c.556.027.556.848 0 .875h-3.87c-.556-.027-.556-.848 0-.875"/>"#,
};

pub fn app_logo(app_id: &str) -> &'static Icon {
    match app_id {
        "alacritty" => &APP_ALACRITTY,
        "chromium" => &APP_CHROMIUM,
        "foot" => &APP_FOOT,
        "ghostty" => &APP_GHOSTTY,
        "kitty" => &APP_KITTY,
        "neovim" => &APP_NEOVIM,
        "vscode" => &APP_VSCODE,
        "btop" => &ICON_GAUGE,
        _ => &ICON_TERMINAL,
    }
}

pub fn app_svg_bytes(app_id: &str) -> Option<&'static [u8]> {
    match app_id {
        "alacritty" => Some(include_bytes!("../../../assets/apps/alacritty.svg")),
        "chromium" => Some(include_bytes!("../../../assets/apps/chromium.svg")),
        "foot" => Some(include_bytes!("../../../assets/apps/foot.svg")),
        "ghostty" => Some(include_bytes!("../../../assets/apps/ghostty.svg")),
        "neovim" => Some(include_bytes!("../../../assets/apps/neovim.svg")),
        "vscode" => Some(include_bytes!("../../../assets/apps/vscode.svg")),
        _ => None,
    }
}

macro_rules! stroke_icon {
    ($ident:ident, $name:literal, $paths:literal) => {
        pub static $ident: Icon = Icon {
            name: $name,
            view: 24.0,
            body: concat!(
                r#"<g fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">"#,
                $paths,
                "</g>"
            ),
        };
    };
}

stroke_icon!(ICON_RESET, "reset", r#"<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/>"#);
stroke_icon!(ICON_PIN, "pin", r#"<path d="M12 17v5"/><path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"/>"#);
stroke_icon!(ICON_BAKE, "bake", r#"<path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.38-.5-2-1-3-1.07-2.14-.22-4.05 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.15.43-2.29 1-3a2.5 2.5 0 0 0 2.5 2.5z"/>"#);
stroke_icon!(ICON_CONTRAST, "contrast", r#"<circle cx="12" cy="12" r="10"/><path d="M12 18a6 6 0 0 0 0-12v12z"/>"#);
stroke_icon!(ICON_SUN, "sun", r#"<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>"#);
stroke_icon!(ICON_MOON, "moon", r#"<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>"#);
stroke_icon!(ICON_LAYERS, "layers", r#"<path d="M12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83Z"/><path d="m22 17.65-9.17 4.16a2 2 0 0 1-1.66 0L2 17.65"/><path d="m22 12.65-9.17 4.16a2 2 0 0 1-1.66 0L2 12.65"/>"#);
stroke_icon!(ICON_SURFACES, "surfaces", r#"<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M3 9h18"/><path d="M9 21V9"/>"#);
stroke_icon!(ICON_TEXT, "text", r#"<path d="M4 7V4h16v3"/><path d="M9 20h6"/><path d="M12 4v16"/>"#);
stroke_icon!(ICON_POINTER, "pointer", r#"<path d="M12.59 12.59 19 19"/><path d="M3.69 3.04a.5.5 0 0 0-.65.65l6.5 16a.5.5 0 0 0 .95-.06l1.57-6.08a2 2 0 0 1 1.45-1.48l6.12-1.58a.5.5 0 0 0 .06-.95z"/>"#);
stroke_icon!(ICON_TERMINAL, "terminal", r#"<path d="m4 17 6-6-6-6"/><path d="M12 19h8"/>"#);
stroke_icon!(ICON_GAUGE, "gauge", r#"<path d="m12 14 4-4"/><path d="M3.34 19a10 10 0 1 1 17.32 0"/>"#);
stroke_icon!(ICON_IMAGE, "image", r#"<rect width="18" height="18" x="3" y="3" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.09-3.09a2 2 0 0 0-2.82 0L6 21"/>"#);
stroke_icon!(ICON_LOCK, "lock", r#"<rect width="14" height="10" x="5" y="11" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/>"#);
stroke_icon!(ICON_UNLOCK, "unlock", r#"<rect width="14" height="10" x="5" y="11" rx="2"/><path d="M8 11V7a4 4 0 0 1 7.6-1.7"/>"#);
stroke_icon!(ICON_UNDO, "undo", r#"<path d="M9 14 4 9l5-5"/><path d="M4 9h11a5 5 0 0 1 0 10h-3"/>"#);
stroke_icon!(ICON_REDO, "redo", r#"<path d="m15 14 5-5-5-5"/><path d="M20 9H9a5 5 0 0 0 0 10h3"/>"#);
stroke_icon!(ICON_CHECK, "check", r#"<path d="M20 6 9 17l-5-5"/>"#);
stroke_icon!(ICON_SPARKLES, "sparkles", r#"<path d="M12 3 9.5 9.5 3 12l6.5 2.5L12 21l2.5-6.5L21 12l-6.5-2.5Z"/>"#);
stroke_icon!(ICON_CHEVRON_DOWN, "chevron-down", r#"<path d="m6 9 6 6 6-6"/>"#);
stroke_icon!(ICON_CHEVRON_LEFT, "chevron-left", r#"<path d="m15 18-6-6 6-6"/>"#);
stroke_icon!(ICON_CHEVRON_RIGHT, "chevron-right", r#"<path d="m9 18 6-6-6-6"/>"#);
stroke_icon!(ICON_PLUS, "plus", r#"<path d="M12 5v14"/><path d="M5 12h14"/>"#);
stroke_icon!(ICON_INFO, "info", r#"<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>"#);
stroke_icon!(ICON_COPY, "copy", r#"<rect width="12" height="12" x="9" y="9" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>"#);
stroke_icon!(ICON_CLOSE, "close", r#"<path d="M18 6 6 18"/><path d="m6 6 12 12"/>"#);
stroke_icon!(ICON_FOLDER, "folder", r#"<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>"#);
stroke_icon!(ICON_FILE, "file", r#"<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>"#);
stroke_icon!(ICON_HOME, "home", r#"<path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"/><path d="M3 10a2 2 0 0 1 .709-1.528l7-5.999a2 2 0 0 1 2.582 0l7 5.999A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>"#);
stroke_icon!(ICON_DROPLET, "droplet", r#"<path d="M12 2.69l5.66 5.66a8 8 0 1 1-11.31 0z"/>"#);
stroke_icon!(ICON_PAIR, "pair", r#"<circle cx="9.5" cy="12" r="5.5"/><circle cx="14.5" cy="12" r="5.5"/>"#);
stroke_icon!(ICON_RESTORE, "restore", r#"<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/>"#);
stroke_icon!(ICON_WIFI, "wifi", r#"<path d="M12 20h.01"/><path d="M2 8.82a15 15 0 0 1 20 0"/><path d="M5 12.86a10 10 0 0 1 14 0"/><path d="M8.5 16.43a5 5 0 0 1 7 0"/>"#);
stroke_icon!(ICON_VOLUME, "volume", r#"<path d="M11 4.7a.7.7 0 0 0-1.2-.5L6.4 7.6A1.4 1.4 0 0 1 5.4 8H3a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2.4a1.4 1.4 0 0 1 1 .4l3.4 3.4a.7.7 0 0 0 1.2-.5z"/><path d="M16 9a5 5 0 0 1 0 6"/><path d="M19.4 18.4a9 9 0 0 0 0-12.8"/>"#);
stroke_icon!(ICON_BLUETOOTH, "bluetooth", r#"<path d="m7 7 10 10-5 5V2l5 5L7 17"/>"#);
stroke_icon!(ICON_POWER, "power", r#"<path d="M12 2v10"/><path d="M18.4 6.6a9 9 0 1 1-12.77.04"/>"#);

/// The "O" of the Omarchy wordmark (`/usr/share/omarchy/logo.svg`), centred in a square: the
/// Quattro bar's menu button.
pub static ICON_OMARCHY: Icon = Icon {
    name: "omarchy",
    view: 270.0,
    body: r#"<path transform="translate(67.5 0)" fill="currentColor" fill-rule="evenodd" d="m105 30.002h15v14.997h15v180.001h-15v15h-15v15.002h-75v-15.002h-15v-15h-15v-180.001h15v-14.997h15v-15.002h75zm-60 194.998h45v-179.998h-45z"/>"#,
};
