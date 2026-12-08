use std::{
    collections::BTreeMap,
    fs,
    io::{self, BufRead, BufReader, Read, Write},
    os::{
        fd::AsRawFd,
        unix::{
            fs::{DirBuilderExt, FileTypeExt, MetadataExt, OpenOptionsExt, PermissionsExt},
            net::{UnixListener, UnixStream},
        },
    },
    path::{Path, PathBuf},
    sync::{
        Arc, Mutex,
        atomic::{AtomicBool, Ordering},
    },
    thread::{self, JoinHandle},
    time::Duration,
};

use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::{
    Result, error,
    files::{env_path, parent},
    omarchy::themes::config_dir,
    state::SharedEditor,
};

pub(crate) const MAX_MESSAGE_BYTES: usize = 4 * 1024 * 1024;

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
pub struct IpcRequest {
    pub cmd: String,
    #[serde(default, skip_serializing_if = "Value::is_null")]
    pub params: Value,
}

impl IpcRequest {
    pub fn new(cmd: impl Into<String>, params: Value) -> Self {
        Self {
            cmd: cmd.into(),
            params,
        }
    }
}

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
pub struct IpcResponse {
    pub ok: bool,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub error: String,
    #[serde(default, skip_serializing_if = "Value::is_null")]
    pub data: Value,
}

impl IpcResponse {
    pub fn success(data: impl Serialize) -> Self {
        match serde_json::to_value(data) {
            Ok(data) => Self {
                ok: true,
                data,
                ..Self::default()
            },
            Err(err) => Self::failure(err.to_string()),
        }
    }

    pub fn failure(message: impl Into<String>) -> Self {
        Self {
            error: message.into(),
            ..Self::default()
        }
    }
}

pub trait IpcDispatcher: Send + Sync + 'static {
    fn handle_ipc_request(&self, request: IpcRequest) -> IpcResponse;
}

impl IpcDispatcher for SharedEditor {
    fn handle_ipc_request(&self, request: IpcRequest) -> IpcResponse {
        SharedEditor::handle_ipc_request(self, request)
    }
}

impl<F: Fn(IpcRequest) -> IpcResponse + Send + Sync + 'static> IpcDispatcher for F {
    fn handle_ipc_request(&self, request: IpcRequest) -> IpcResponse {
        self(request)
    }
}

pub fn default_socket_path() -> PathBuf {
    env_path("AETHER_SOCKET").unwrap_or_else(|| config_dir().join("editor.sock"))
}

pub fn is_running() -> bool {
    is_running_at(default_socket_path())
}
pub fn is_running_at(path: impl AsRef<Path>) -> bool {
    UnixStream::connect(path).is_ok()
}

pub fn send_request(path: impl AsRef<Path>, request: IpcRequest) -> Result<IpcResponse> {
    let path = path.as_ref();
    let mut conn = UnixStream::connect(path).map_err(|err| {
        if matches!(
            err.kind(),
            io::ErrorKind::NotFound | io::ErrorKind::ConnectionRefused
        ) {
            error(format!(
                "aether is not running (no socket at {})",
                path.display()
            ))
        } else {
            error(format!("connect: {err}"))
        }
    })?;
    conn.set_read_timeout(Some(Duration::from_secs(20)))?;
    conn.set_write_timeout(Some(Duration::from_secs(20)))?;
    write_json_line(&mut conn, &request)?;
    let line = read_json_line(&mut BufReader::new(conn))?
        .ok_or_else(|| error("no response from server"))?;
    serde_json::from_slice(&line).map_err(|err| error(format!("unmarshal response: {err}")))
}

pub(crate) fn read_json_line(reader: &mut impl BufRead) -> io::Result<Option<Vec<u8>>> {
    let mut line = Vec::new();
    let size = reader
        .take((MAX_MESSAGE_BYTES + 1) as u64)
        .read_until(b'\n', &mut line)?;
    if size > MAX_MESSAGE_BYTES {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "JSON message exceeds 4 MiB",
        ));
    }
    Ok((size > 0).then_some(line))
}

pub(crate) fn write_json_line(writer: &mut impl Write, value: &impl Serialize) -> Result<()> {
    let mut line = serde_json::to_vec(value)?;
    line.push(b'\n');
    writer.write_all(&line)?;
    writer.flush()?;
    Ok(())
}

fn pid_path(socket: &Path) -> PathBuf {
    let mut path = socket.as_os_str().to_owned();
    path.push(".pid");
    path.into()
}

fn acquire_pid(socket: &Path) -> Result<fs::File> {
    let pid_path = pid_path(socket);
    loop {
        let mut pid_file = fs::OpenOptions::new()
            .read(true)
            .write(true)
            .create(true)
            .truncate(false)
            .mode(0o600)
            .custom_flags(libc::O_NOFOLLOW)
            .open(&pid_path)?;
        if unsafe { libc::flock(pid_file.as_raw_fd(), libc::LOCK_EX | libc::LOCK_NB) } != 0 {
            let err = io::Error::last_os_error();
            if err.kind() != io::ErrorKind::WouldBlock {
                return Err(err.into());
            }
            return Err(error(format!(
                "ipc: aether is already running (socket {})",
                socket.display()
            )));
        }
        let meta = pid_file.metadata()?;
        if !fs::symlink_metadata(&pid_path)
            .is_ok_and(|current| current.ino() == meta.ino() && current.dev() == meta.dev())
        {
            continue;
        }
        let mut buf = String::new();
        (&pid_file).take(32).read_to_string(&mut buf).ok();
        if let Ok(pid) = buf.trim().parse::<libc::pid_t>()
            && pid > 0
            && (unsafe { libc::kill(pid, 0) } == 0
                || io::Error::last_os_error().raw_os_error() == Some(libc::EPERM))
        {
            return Err(error(format!("ipc: aether is already running (pid {pid})")));
        }
        if is_running_at(socket) {
            return Err(error(format!(
                "ipc: aether is already running (socket {})",
                socket.display()
            )));
        }
        match fs::symlink_metadata(socket) {
            Ok(meta) if meta.file_type().is_socket() => fs::remove_file(socket)?,
            Ok(_) => {
                return Err(error(format!(
                    "ipc: {} is not a Unix socket",
                    socket.display()
                )));
            }
            Err(err) if err.kind() == io::ErrorKind::NotFound => (),
            Err(err) => return Err(err.into()),
        }
        pid_file.set_len(0)?;
        pid_file.set_permissions(fs::Permissions::from_mode(0o600))?;
        write!(pid_file, "{}", std::process::id())?;
        return Ok(pid_file);
    }
}

type Connections = Arc<Mutex<BTreeMap<u64, UnixStream>>>;

pub struct IpcServer {
    path: PathBuf,
    stop: Arc<AtomicBool>,
    connections: Connections,
    worker: Option<JoinHandle<()>>,
    _pid_guard: fs::File,
}

impl IpcServer {
    pub fn new(path: impl Into<PathBuf>, dispatcher: impl IpcDispatcher) -> Result<Self> {
        let path = path.into();
        fs::DirBuilder::new()
            .mode(0o700)
            .recursive(true)
            .create(parent(&path))?;
        let pid_guard = acquire_pid(&path)?;
        let listener = match UnixListener::bind(&path) {
            Ok(listener) => listener,
            Err(err) => {
                let _ = fs::remove_file(pid_path(&path));
                return Err(error(format!("ipc: listen: {err}")));
            }
        };
        let stop = Arc::new(AtomicBool::new(false));
        let connections = Connections::default();
        let worker = (|| {
            fs::set_permissions(&path, fs::Permissions::from_mode(0o600))?;
            listener.set_nonblocking(true)?;
            let connections = connections.clone();
            let stop = stop.clone();
            thread::Builder::new()
                .name("aether-ipc".into())
                .spawn(move || {
                    accept_loop(listener, stop, connections, Arc::new(dispatcher));
                })
        })();
        let worker = match worker {
            Ok(worker) => worker,
            Err(err) => {
                let _ = fs::remove_file(&path);
                let _ = fs::remove_file(pid_path(&path));
                return Err(err.into());
            }
        };
        Ok(Self {
            path,
            stop,
            connections,
            worker: Some(worker),
            _pid_guard: pid_guard,
        })
    }

    pub fn socket_path(&self) -> &Path {
        &self.path
    }

    pub fn close(&mut self) -> Result<()> {
        let Some(worker) = self.worker.take() else {
            return Ok(());
        };
        self.stop.store(true, Ordering::Release);
        for conn in self.connections.lock().unwrap().values() {
            let _ = conn.shutdown(std::net::Shutdown::Both);
        }
        worker.thread().unpark();
        let joined = worker.join();
        for path in [self.path.clone(), pid_path(&self.path)] {
            match fs::remove_file(path) {
                Err(err) if err.kind() != io::ErrorKind::NotFound => return Err(err.into()),
                _ => (),
            }
        }
        joined.map_err(|_| error("ipc server panicked"))
    }
}

impl Drop for IpcServer {
    fn drop(&mut self) {
        let _ = self.close();
    }
}

fn accept_loop(
    listener: UnixListener,
    stop: Arc<AtomicBool>,
    connections: Connections,
    dispatcher: Arc<impl IpcDispatcher>,
) {
    let mut id = 0;
    let mut workers: Vec<JoinHandle<()>> = Vec::new();
    while !stop.load(Ordering::Acquire) {
        match listener.accept() {
            Ok((conn, _)) => {
                let Ok(handle) = conn.try_clone() else {
                    continue;
                };
                let mut stack = connections.lock().unwrap();
                if stop.load(Ordering::Acquire) {
                    break;
                }
                id += 1;
                stack.insert(id, handle);
                drop(stack);
                let connections = connections.clone();
                let dispatcher = dispatcher.clone();
                workers.push(thread::spawn(move || {
                    let _ = handle_connection(conn, dispatcher.as_ref());
                    connections.lock().unwrap().remove(&id);
                }));
                workers.retain(|worker| !worker.is_finished());
            }
            Err(_) => thread::park_timeout(Duration::from_millis(10)),
        }
    }
    for worker in workers {
        let _ = worker.join();
    }
}

fn handle_connection(mut conn: UnixStream, dispatcher: &impl IpcDispatcher) -> Result<()> {
    conn.set_read_timeout(Some(Duration::from_secs(30)))?;
    conn.set_write_timeout(Some(Duration::from_secs(30)))?;
    let mut reader = BufReader::new(conn.try_clone()?);
    while let Some(line) = read_json_line(&mut reader)? {
        if line.iter().all(u8::is_ascii_whitespace) {
            continue;
        }
        let response = match serde_json::from_slice(&line) {
            Ok(request) => dispatcher.handle_ipc_request(request),
            Err(err) => IpcResponse::failure(format!("invalid JSON: {err}")),
        };
        write_json_line(&mut conn, &response)?;
    }
    Ok(())
}
