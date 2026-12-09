use std::{
    fs,
    io::{BufReader, Read, Write},
    os::unix::process::CommandExt,
    path::{Path, PathBuf},
    process::{Command, Stdio},
    sync::{Arc, OnceLock},
    time::{Duration, Instant},
};

use serde::{Deserialize, Serialize};
use serde_json::{Value, json};

use crate::{
    Result,
    color::{AuditOptions, audit_palette},
    error,
    ipc::{
        IpcRequest, default_socket_path, is_running_at, read_json_line, send_request,
        write_json_line,
    },
    omarchy::{list_override_apps, list_theme_summaries, load_editor_theme},
    session::default_state_dir,
};

pub const PROTOCOL_VERSION: &str = "2024-11-05";

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ToolDefinition {
    pub name: String,
    pub description: String,
    pub input_schema: Value,
}

pub fn tool_definitions() -> &'static [ToolDefinition] {
    static DEFINITIONS: OnceLock<Vec<ToolDefinition>> = OnceLock::new();
    DEFINITIONS.get_or_init(|| {
        serde_json::from_str(include_str!("mcp/tools.json")).expect("valid embedded MCP schemas")
    })
}

type Launcher = dyn Fn(&str) -> Result<()> + Send + Sync;

pub struct McpServer {
    version: String,
    socket: PathBuf,
    launcher: Option<Arc<Launcher>>,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct Request {
    id: Value,
    method: String,
    params: Value,
}

#[derive(Default, Deserialize)]
#[serde(default)]
struct ToolCall {
    name: String,
    arguments: Value,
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

impl Default for McpServer {
    fn default() -> Self {
        Self::new(crate::VERSION)
    }
}

impl McpServer {
    pub fn new(version: impl Into<String>) -> Self {
        Self::with_socket(version, default_socket_path())
    }

    pub fn with_socket(version: impl Into<String>, socket: impl Into<PathBuf>) -> Self {
        Self {
            version: version.into(),
            socket: socket.into(),
            launcher: None,
        }
    }

    pub fn with_launcher(
        mut self,
        launcher: impl Fn(&str) -> Result<()> + Send + Sync + 'static,
    ) -> Self {
        self.launcher = Some(Arc::new(launcher));
        self
    }

    pub fn serve(&self, input: impl Read, mut output: impl Write) -> Result<()> {
        let mut input = BufReader::new(input);
        while let Some(line) = read_json_line(&mut input)? {
            if line.iter().all(u8::is_ascii_whitespace) {
                continue;
            }
            let response = match serde_json::from_slice(&line) {
                Ok(request) => self.handle(request),
                Err(err) => Some(rpc_error(
                    Value::Null,
                    -32700,
                    format!("parse error: {err}"),
                )),
            };
            if let Some(response) = response {
                write_json_line(&mut output, &response)?;
            }
        }
        Ok(())
    }

    pub fn serve_stdio(&self) -> Result<()> {
        self.serve(std::io::stdin().lock(), std::io::stdout().lock())
    }

    fn handle(&self, request: Request) -> Option<Value> {
        let Request { id, method, params } = request;
        let result = match method.as_str() {
            "initialize" => json!({
                "protocolVersion": PROTOCOL_VERSION,
                "capabilities": {"tools": {}},
                "serverInfo": {"name": "aether", "version": self.version}
            }),
            "notifications/initialized" | "notifications/cancelled" => return None,
            "ping" => json!({}),
            "tools/list" => json!({"tools": tool_definitions()}),
            "tools/call" => match serde_json::from_value::<ToolCall>(params) {
                Ok(call) => self.call_tool(&call.name, call.arguments),
                Err(err) => return Some(rpc_error(id, -32602, format!("invalid params: {err}"))),
            },
            _ if id.is_null() => return None,
            _ => return Some(rpc_error(id, -32601, format!("method not found: {method}"))),
        };
        let mut response = json!({"jsonrpc": "2.0", "result": result});
        if !id.is_null() {
            response["id"] = id;
        }
        Some(response)
    }

    pub fn execute_tool(&self, name: &str, arguments: Value) -> Result<Value> {
        let arguments = if arguments.is_null() {
            json!({})
        } else {
            arguments
        };
        self.call(name, arguments)
    }

    pub fn call_tool(&self, name: &str, arguments: Value) -> Value {
        match self.execute_tool(name, arguments) {
            Ok(data) => match serde_json::to_string_pretty(&data) {
                Ok(text) => json!({"content":[{"type":"text","text":text}]}),
                Err(err) => tool_error(&err.to_string()),
            },
            Err(err) => tool_error(&err.to_string()),
        }
    }

    fn call(&self, name: &str, arguments: Value) -> Result<Value> {
        match name {
            "launch_editor" | "open_theme" => {
                let p: ThemeArgument = parse(arguments.clone())?;
                if !is_running_at(&self.socket) {
                    if let Some(launcher) = &self.launcher {
                        launcher(&p.theme)?;
                    } else {
                        launch_gui(&self.socket, &p.theme)?;
                    }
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
            _ => Err(error(format!("unknown tool: {name}"))),
        }
    }

    fn send(&self, cmd: &str, params: Value) -> Result<Value> {
        let response = send_request(&self.socket, IpcRequest::new(cmd, params)).map_err(|err| {
            error(format!(
                "{err}. Call launch_editor or open_theme to start the Aether editor window."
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

fn rpc_error(id: Value, code: i32, message: String) -> Value {
    let mut response = json!({"jsonrpc":"2.0", "error":{"code":code, "message":message}});
    if !id.is_null() {
        response["id"] = id;
    }
    response
}

fn tool_error(message: &str) -> Value {
    json!({"content":[{"type":"text","text":message}], "isError":true})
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
