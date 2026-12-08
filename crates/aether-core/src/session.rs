use std::{
    collections::BTreeMap,
    fs,
    path::{Path, PathBuf},
    sync::mpsc::{self, Receiver, RecvTimeoutError, Sender},
    thread::{self, JoinHandle},
    time::{Duration, Instant, SystemTime, UNIX_EPOCH},
};

use serde::{Deserialize, Serialize, de::DeserializeOwned};
use sha2::{Digest, Sha256};

use crate::{
    Error, Result,
    color::{Colors, GroupShifts, LockedKeys},
    error,
    files::{atomic_write, env_path, home, parent, remove_if_present},
    omarchy::AppOverrides,
    state::Variant,
};

pub const SESSION_VERSION: u32 = 1;
const DEBOUNCE: Duration = Duration::from_millis(150);

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct SessionMeta {
    pub version: u32,
    pub last_theme_path: Option<String>,
    pub last_theme_name: Option<String>,
    pub preview_tab: Option<String>,
    pub active_group: Option<String>,
    pub selected_key: Option<String>,
    pub recent_colors: Vec<String>,
    pub show_all_themes: bool,
    pub compare: Option<String>,
    pub picker: Option<String>,
    pub plane: Option<String>,
    pub instrument: Option<String>,
    pub zoom: Option<f32>,
}

impl Default for SessionMeta {
    fn default() -> Self {
        Self {
            version: SESSION_VERSION,
            last_theme_path: None,
            last_theme_name: None,
            preview_tab: None,
            active_group: None,
            selected_key: None,
            recent_colors: vec![],
            show_all_themes: false,
            compare: None,
            picker: None,
            plane: None,
            instrument: None,
            zoom: None,
        }
    }
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ThemeDraft {
    pub version: u32,
    pub theme_name: String,
    pub theme_dir: String,
    pub colors_path: String,
    pub saved_at_unix_ms: u64,
    pub disk_sha256: String,
    pub mode: String,
    pub base_colors: Colors,
    pub colors: Colors,
    pub explicit_keys: Vec<String>,
    pub native_colors: Colors,
    pub shifts: GroupShifts,
    pub locked_keys: LockedKeys,
    pub active_wallpaper: String,
    pub variants: Vec<Variant>,
    pub active_variant: String,
    pub app_overrides: AppOverrides,
    #[serde(default)]
    pub compare: String,
    #[serde(default)]
    pub picker: String,
    #[serde(default)]
    pub plane: String,
    #[serde(default)]
    pub instrument: String,
}

impl ThemeDraft {
    pub fn has_extra_edits(&self) -> bool {
        self.shifts.values().any(|shift| !shift.is_zero())
            || self.locked_keys.values().any(|locked| *locked)
            || self
                .variants
                .iter()
                .any(|variant| variant.name != "Original")
    }
}

pub fn default_state_dir() -> PathBuf {
    env_path("AETHER_STATE_DIR").unwrap_or_else(|| {
        env_path("XDG_STATE_HOME")
            .filter(|path| path.is_absolute())
            .unwrap_or_else(|| home().join(".local/state"))
            .join("aether")
    })
}

pub fn disk_sha256(path: impl AsRef<Path>) -> Result<String> {
    Ok(format!("{:x}", Sha256::digest(fs::read(path)?)))
}

fn canonical_colors_path(path: &Path) -> PathBuf {
    fs::canonicalize(path).unwrap_or_else(|_| {
        let dir = fs::canonicalize(parent(path)).unwrap_or_else(|_| {
            std::path::absolute(parent(path)).unwrap_or_else(|_| parent(path).into())
        });
        path.file_name()
            .map_or_else(|| dir.clone(), |file| dir.join(file))
    })
}

pub(crate) fn unix_ms() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_millis() as u64
}

#[derive(Debug, Clone)]
pub struct SessionStore {
    root: PathBuf,
}

impl Default for SessionStore {
    fn default() -> Self {
        Self::new(default_state_dir())
    }
}

impl SessionStore {
    pub fn new(root: impl Into<PathBuf>) -> Self {
        Self { root: root.into() }
    }
    pub fn state_dir(&self) -> &Path {
        &self.root
    }
    pub fn session_path(&self) -> PathBuf {
        self.root.join("session.json")
    }
    pub fn draft_path(&self, colors_path: impl AsRef<Path>) -> PathBuf {
        let path = canonical_colors_path(colors_path.as_ref());
        let digest = Sha256::digest(path.as_os_str().as_encoded_bytes());
        self.root.join("drafts").join(format!("{digest:x}.json"))
    }

    pub fn load_session(&self) -> Result<Option<SessionMeta>> {
        let meta = read_json::<SessionMeta>(&self.session_path())?;
        Ok(meta.filter(|meta| meta.version == SESSION_VERSION))
    }
    pub fn save_session(&self, meta: &SessionMeta) -> Result<()> {
        write_json(&self.session_path(), meta)
    }
    pub fn clear_session(&self) -> Result<()> {
        Ok(remove_if_present(&self.session_path())?)
    }

    pub fn load_draft(&self, colors_path: impl AsRef<Path>) -> Result<Option<ThemeDraft>> {
        let draft = read_json::<ThemeDraft>(&self.draft_path(colors_path))?;
        Ok(draft.filter(|draft| draft.version == SESSION_VERSION))
    }
    pub fn has_draft(&self, colors_path: impl AsRef<Path>) -> bool {
        self.draft_path(colors_path).is_file()
    }
    pub fn save_draft(&self, draft: &ThemeDraft) -> Result<()> {
        write_json(&self.draft_path(&draft.colors_path), draft)
    }
    pub fn clear_draft(&self, colors_path: impl AsRef<Path>) -> Result<()> {
        Ok(remove_if_present(&self.draft_path(colors_path))?)
    }
}

fn read_json<T: DeserializeOwned>(path: &Path) -> Result<Option<T>> {
    match fs::read(path) {
        Ok(bytes) => Ok(Some(serde_json::from_slice(&bytes)?)),
        Err(err) if err.kind() == std::io::ErrorKind::NotFound => Ok(None),
        Err(err) => Err(err.into()),
    }
}

fn write_json(path: &Path, data: &impl Serialize) -> Result<()> {
    let mut bytes = serde_json::to_vec(data)?;
    bytes.push(b'\n');
    Ok(atomic_write(path, &bytes, 0o600)?)
}

enum DraftEdit {
    Save(Box<ThemeDraft>),
    Clear,
}
enum Message {
    Meta(Box<SessionMeta>),
    Draft(PathBuf, DraftEdit),
    Flush(Sender<Result<()>>),
    Shutdown(Sender<Result<()>>),
}

pub struct DebouncedSessionSaver {
    sender: Sender<Message>,
    worker: Option<JoinHandle<()>>,
}

impl DebouncedSessionSaver {
    pub fn new(store: SessionStore) -> Self {
        let (sender, receiver) = mpsc::channel();
        let worker = thread::Builder::new()
            .name("aether-session".into())
            .spawn(move || run_saver(store, receiver))
            .expect("spawn session saver");
        Self {
            sender,
            worker: Some(worker),
        }
    }

    fn send(&self, message: Message) -> Result<()> {
        self.sender
            .send(message)
            .map_err(|_| error("session saver stopped"))
    }

    pub fn save_session(&self, meta: SessionMeta) -> Result<()> {
        self.send(Message::Meta(Box::new(meta)))
    }
    pub fn save_draft(&self, draft: ThemeDraft) -> Result<()> {
        self.send(Message::Draft(
            PathBuf::from(&draft.colors_path),
            DraftEdit::Save(Box::new(draft)),
        ))
    }
    pub fn clear_draft(&self, colors_path: impl Into<PathBuf>) -> Result<()> {
        self.send(Message::Draft(colors_path.into(), DraftEdit::Clear))
    }

    pub fn flush(&self) -> Result<()> {
        let (sender, receiver) = mpsc::channel();
        self.send(Message::Flush(sender))?;
        receiver
            .recv()
            .map_err(|_| error("session saver stopped"))?
    }

    pub fn shutdown(&mut self) -> Result<()> {
        let Some(worker) = self.worker.take() else {
            return Ok(());
        };
        let (sender, receiver) = mpsc::channel();
        let result = self.send(Message::Shutdown(sender)).and_then(|()| {
            receiver
                .recv()
                .map_err(|_| error("session saver stopped"))?
        });
        worker.join().map_err(|_| error("session saver panicked"))?;
        result
    }
}

impl Drop for DebouncedSessionSaver {
    fn drop(&mut self) {
        let _ = self.shutdown();
    }
}

#[derive(Default)]
struct Pending {
    meta: Option<SessionMeta>,
    drafts: BTreeMap<PathBuf, DraftEdit>,
}

impl Pending {
    fn write(&mut self, store: &SessionStore) -> Result<()> {
        let mut first_error: Option<Error> = None;
        if let Some(meta) = &self.meta {
            match store.save_session(meta) {
                Ok(()) => self.meta = None,
                Err(err) => first_error = Some(err),
            }
        }
        self.drafts.retain(|path, edit| {
            let result = match edit {
                DraftEdit::Save(draft) => store.save_draft(draft),
                DraftEdit::Clear => store.clear_draft(path),
            };
            if let Err(err) = result {
                first_error.get_or_insert(err);
                true
            } else {
                false
            }
        });
        first_error.map_or(Ok(()), Err)
    }
}

fn run_saver(store: SessionStore, receiver: Receiver<Message>) {
    let mut pending = Pending::default();
    let mut deadline: Option<Instant> = None;
    loop {
        let message = match deadline {
            Some(at) => receiver.recv_timeout(at.saturating_duration_since(Instant::now())),
            None => receiver.recv().map_err(|_| RecvTimeoutError::Disconnected),
        };
        match message {
            Ok(Message::Meta(meta)) => {
                pending.meta = Some(*meta);
                deadline = Some(Instant::now() + DEBOUNCE);
            }
            Ok(Message::Draft(path, edit)) => {
                pending.drafts.insert(path, edit);
                deadline = Some(Instant::now() + DEBOUNCE);
            }
            Ok(Message::Flush(reply)) => {
                let _ = reply.send(pending.write(&store));
                deadline = None;
            }
            Ok(Message::Shutdown(reply)) => {
                let _ = reply.send(pending.write(&store));
                return;
            }
            Err(RecvTimeoutError::Timeout) => {
                let _ = pending.write(&store);
                deadline = None;
            }
            Err(RecvTimeoutError::Disconnected) => {
                let _ = pending.write(&store);
                return;
            }
        }
    }
}
