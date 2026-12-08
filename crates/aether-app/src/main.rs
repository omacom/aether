mod actions;
mod assets;
mod boot;
mod bus;
mod cli;
mod color_math;
mod images;
mod keys;
mod layout;
mod motion;
mod palette_meta;
mod preview_data;
mod scenes;
mod shaders;
mod state;
mod sync;
mod tokens;
mod view;
mod watch;
mod widgets;

#[cfg(test)]
mod ui_tests;

use aether_core::{ipc::IpcServer, mcp::McpServer};
use rune::{App, AppSpec, PopupMenuRequest, Tx};

use crate::{cli::Command, state::State};

fn main() {
    match cli::parse_args(std::env::args().skip(1)) {
        Command::Help => println!("{}", cli::usage()),
        Command::Version => println!("aether {}", aether_core::VERSION),
        Command::Mcp => {
            if let Err(err) = McpServer::default().serve_stdio() {
                eprintln!("aether mcp: {err}");
                std::process::exit(1);
            }
        }
        Command::Cli(args) => match aether_core::cli_cmd::run_cli(&McpServer::default(), args) {
            Ok(out) => {
                if !out.is_empty() {
                    println!("{}", out.trim_end());
                }
            }
            Err(err) => {
                eprintln!("aether: {err}");
                std::process::exit(1);
            }
        },
        Command::Gui { theme, headless: _, scene_mode, rune_args } => gui(theme, scene_mode, rune_args),
    }
}

fn spec() -> AppSpec<State> {
    AppSpec {
        min_size: Some((960.0, 660.0)),
        scenes: scenes::SCENES,
        poll: Some(actions::poll),
        ..AppSpec::new("Aether", (1280.0, 820.0), scenes::empty_state, view::view)
    }
}

/// The app with every hook wired; `gui` and the UI tests share it.
fn build_app() -> App<State> {
    App::new(spec())
        .on_key_capture(keys::on_key)
        .on_key_up_capture(keys::on_key_up)
        .on_popup_menu(|s: &mut State, req: PopupMenuRequest, _tx: &mut Tx| s.popup = Some(req))
        .on_quit(|s: &mut State, _tx: &mut Tx| {
            if !s.scene {
                let _ = s.editor.lock().shutdown_session();
            }
        })
        .prewarm_effects(true)
}

fn gui(theme: Option<String>, scene_mode: bool, rune_args: Vec<String>) {
    let app = build_app().args(rune_args);
    let handle = app.handle();

    if scene_mode {
        app.init(move || {
            let mut s = boot::scene_state();
            s.handle = Some(handle);
            s
        })
        .run();
        return;
    }

    let support = aether_core::omarchy::check_support();
    let state = boot::live_state(theme.as_deref(), support, handle.clone());
    let listener = {
        let handle = handle.clone();
        move || handle.update(|s: &mut State, tx: &mut Tx| actions::mcp_changed(s, tx))
    };
    if state.unsupported.is_none() {
        watch::spawn(state.editor.clone(), handle.clone());
        watch::spawn_chrome(handle.clone());
    }
    let server = state.editor.clone().with_change_listener(listener);
    let ipc = match IpcServer::new(aether_core::ipc::default_socket_path(), server) {
        Ok(server) => Some(server),
        Err(err) => {
            eprintln!("aether: IPC socket unavailable: {err}");
            None
        }
    };
    app.init(move || state).run();
    if let Some(mut ipc) = ipc {
        let _ = ipc.close();
    }
}
