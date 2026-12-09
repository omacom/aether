use std::{
    fs,
    os::unix::process::CommandExt,
    path::{Path, PathBuf},
    process::{Command, Stdio},
    time::{Duration, Instant},
};

use serde::Deserialize;
use serde_json::{Value, json};

use crate::{
    Result,
    color::{AuditOptions, audit_palette},
    error,
    ipc::{IpcRequest, default_socket_path, is_running_at, send_request},
    omarchy::{list_override_apps, list_theme_summaries, load_editor_theme},
    session::default_state_dir,
};

/// Sends editor commands from the `aether` CLI to the running editor window.
pub struct EditorClient {
    socket: PathBuf,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct ThemeArgument {
    theme: String,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct AuditArgument {
    theme: String,
    fix: bool,
    #[serde(flatten)]
    options: AuditOptions,
}

impl Default for EditorClient {
    fn default() -> Self {
        Self::with_socket(default_socket_path())
    }
}

impl EditorClient {
    pub fn with_socket(socket: impl Into<PathBuf>) -> Self {
        Self {
            socket: socket.into(),
        }
    }

    /// Runs one editor command: talks to the open editor over IPC, starts the
    /// editor window when a command needs one, and answers read-only commands
    /// from disk when no window is open.
    pub fn call(&self, name: &str, arguments: Value) -> Result<Value> {
        let arguments = if arguments.is_null() {
            json!({})
        } else {
            arguments
        };
        match name {
            "launch_editor" | "open_theme" => {
                let p: ThemeArgument = parse(arguments.clone())?;
                if !is_running_at(&self.socket) {
                    launch_gui(&self.socket, &p.theme)?;
                } else if name == "open_theme" || !p.theme.is_empty() {
                    return self.send("open_theme", arguments);
                }
                self.send("get_state", Value::Null)
            }
            "list_themes" if !is_running_at(&self.socket) => {
                Ok(serde_json::to_value(list_theme_summaries()?)?)
            }
            "list_themes" | "get_state" => self.send(name, Value::Null),
            "list_override_apps" => Ok(serde_json::to_value(list_override_apps())?),
            "audit_palette" => {
                let p: AuditArgument = parse(arguments.clone())?;
                if p.fix || p.theme.is_empty() {
                    self.send(name, arguments)
                } else {
                    Ok(serde_json::to_value(audit_palette(
                        &load_editor_theme(&p.theme)?.colors,
                        p.options,
                    ))?)
                }
            }
            "set_colors"
            | "shift_colors"
            | "reset_shifts"
            | "push_variants"
            | "select_variant"
            | "set_locked"
            | "set_wallpaper"
            | "set_app_overrides"
            | "extract_from_wallpaper"
            | "save_theme"
            | "apply_preview" => self.send(name, arguments),
            _ => Err(error(format!("unknown editor command: {name}"))),
        }
    }

    fn send(&self, cmd: &str, params: Value) -> Result<Value> {
        let response = send_request(&self.socket, IpcRequest::new(cmd, params)).map_err(|err| {
            error(format!(
                "{err}. Run `aether open <theme>` to start the Aether editor window."
            ))
        })?;
        if response.ok {
            Ok(response.data)
        } else {
            Err(error(response.error))
        }
    }
}

fn parse<T: serde::de::DeserializeOwned>(arguments: Value) -> Result<T> {
    serde_json::from_value(arguments).map_err(|err| error(format!("invalid arguments: {err}")))
}

fn launch_gui(socket: &Path, theme: &str) -> Result<()> {
    if crate::files::env_path("WAYLAND_DISPLAY").is_none()
        && crate::files::env_path("DISPLAY").is_none()
    {
        return Err(error(
            "no graphical display detected (WAYLAND_DISPLAY and DISPLAY are unset)",
        ));
    }
    spawn_editor(
        &std::env::current_exe()?,
        socket,
        theme,
        &default_state_dir().join("editor.log"),
    )
}

fn spawn_editor(exe: &Path, socket: &Path, theme: &str, log_path: &Path) -> Result<()> {
    fs::create_dir_all(crate::files::parent(log_path))?;
    let log = fs::File::create(log_path)?;
    let mut command = Command::new(exe);
    if !theme.is_empty() {
        command.args(["--theme", theme]);
    }
    command
        .env("AETHER_SOCKET", socket)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(log);
    unsafe {
        command.pre_exec(|| {
            if libc::setsid() < 0 {
                return Err(std::io::Error::last_os_error());
            }
            Ok(())
        });
    }
    let mut child = command
        .spawn()
        .map_err(|err| error(format!("start aether editor: {err}")))?;
    let deadline = Instant::now() + Duration::from_secs(6);
    while Instant::now() < deadline {
        if is_running_at(socket) {
            std::thread::spawn(move || {
                let _ = child.wait();
            });
            return Ok(());
        }
        if let Some(status) = child.try_wait()? {
            return Err(error(format!(
                "Aether editor exited with {status} (log: {})",
                log_path.display()
            )));
        }
        std::thread::sleep(Duration::from_millis(100));
    }
    std::thread::spawn(move || {
        let _ = child.wait();
    });
    Err(error(format!(
        "timed out waiting for Aether editor IPC socket at {}",
        socket.display()
    )))
}

#[cfg(test)]
mod tests {
    use std::{os::unix::fs::PermissionsExt, os::unix::net::UnixListener};

    use super::*;

    #[test]
    fn launched_editor_writes_stderr_to_log_not_to_caller() {
        let dir = tempfile::tempdir().unwrap();
        let exe = dir.path().join("fake-editor");
        fs::write(
            &exe,
            "#!/bin/sh\necho editor-stderr-line >&2\nexec sleep 5\n",
        )
        .unwrap();
        fs::set_permissions(&exe, fs::Permissions::from_mode(0o755)).unwrap();
        let socket = dir.path().join("editor.sock");
        let _listener = UnixListener::bind(&socket).unwrap();
        let log = dir.path().join("state/editor.log");

        spawn_editor(&exe, &socket, "", &log).unwrap();

        let deadline = Instant::now() + Duration::from_secs(5);
        while !fs::read_to_string(&log)
            .unwrap_or_default()
            .contains("editor-stderr-line")
        {
            assert!(
                Instant::now() < deadline,
                "editor stderr never reached {}",
                log.display()
            );
            std::thread::sleep(Duration::from_millis(20));
        }
    }
}
