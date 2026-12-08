use std::{
    env,
    io::Read,
    os::unix::fs::PermissionsExt,
    path::Path,
    process::{Command, Stdio},
    sync::{OnceLock, mpsc},
    time::Duration,
};

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub enum SupportState {
    Supported,
    Old,
    NotFound,
    Unreadable,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct SupportStatus {
    pub state: SupportState,
    pub output: String,
    pub lines: Vec<String>,
}

impl SupportStatus {
    pub fn supported(&self) -> bool {
        self.state == SupportState::Supported
    }
}

pub(crate) fn command_exists(command: &str) -> bool {
    let executable = |path: &Path| {
        path.metadata()
            .is_ok_and(|meta| meta.is_file() && meta.permissions().mode() & 0o111 != 0)
    };
    if command.contains('/') {
        return executable(Path::new(command));
    }
    env::var_os("PATH")
        .is_some_and(|path| env::split_paths(&path).any(|dir| executable(&dir.join(command))))
}

pub fn is_installed() -> bool {
    cfg!(target_os = "linux") && command_exists("omarchy")
}

pub fn classify_version(output: &str) -> SupportState {
    use SupportState::*;
    fn decimal(text: &str) -> Option<u64> {
        (!text.is_empty() && text.bytes().all(|c| c.is_ascii_digit()))
            .then(|| text.parse().ok())
            .flatten()
    }
    let (release, suffix) = output
        .trim()
        .split_once('-')
        .map_or((output.trim(), None), |(release, suffix)| {
            (release, Some(suffix))
        });
    if suffix.is_some_and(|suffix| {
        let (a, b) = suffix
            .split_once('.')
            .map_or((suffix, None), |(a, b)| (a, Some(b)));
        decimal(a).is_none() || b.is_some_and(|b| decimal(b).is_none())
    }) {
        return Unreadable;
    }
    let mut parts = release.split('.');
    let (Some(major), Some(minor), Some(patch)) = (
        parts.next().and_then(decimal),
        parts.next().and_then(decimal),
        parts.next(),
    ) else {
        return Unreadable;
    };
    let (patch, rc) = patch
        .split_once("rc")
        .map_or((patch, None), |(patch, rc)| (patch, Some(rc)));
    let Some(patch) = decimal(patch) else {
        return Unreadable;
    };
    match (parts.next(), parts.next(), parts.next()) {
        (None, None, None) => {
            if rc.is_some_and(|rc| decimal(rc).is_none()) {
                return Unreadable;
            }
            let triple = [major, minor, patch];
            if triple > [4, 5, 0] || (triple == [4, 5, 0] && rc.is_none()) {
                Supported
            } else {
                Old
            }
        }
        (Some(revision), Some(commit), None) if rc.is_none() => {
            let revision = revision.strip_prefix('r').and_then(decimal);
            let commit = commit
                .strip_prefix('g')
                .filter(|hash| !hash.is_empty() && hash.bytes().all(|c| c.is_ascii_hexdigit()));
            match (revision, commit) {
                (Some(count), Some(_)) if count >= 7474 => Supported,
                (Some(_), Some(_)) => Old,
                _ => Unreadable,
            }
        }
        _ => Unreadable,
    }
}

pub fn support_message(state: SupportState, output: &str) -> Vec<String> {
    let update = "To update Omarchy, run omarchy-update in a terminal. Then start Aether again.";
    let (detail, action) = match state {
        SupportState::Supported => return vec![],
        SupportState::Old => (
            format!("This system has Omarchy {}.", output.trim()),
            update,
        ),
        SupportState::NotFound => (
            "Aether cannot find Omarchy on this system.".into(),
            "Install Omarchy 4.5 or later. Then start Aether again.",
        ),
        SupportState::Unreadable => ("Aether cannot read the Omarchy version.".into(), update),
    };
    vec![
        "Aether needs Omarchy 4.5 or later".into(),
        detail,
        action.into(),
    ]
}

fn version_output() -> Option<String> {
    let mut child = Command::new("omarchy")
        .arg("version")
        .stdin(Stdio::null())
        .stdout(Stdio::piped())
        .stderr(Stdio::null())
        .spawn()
        .ok()?;
    let stdout = child.stdout.take()?;
    let (sender, receiver) = mpsc::channel();
    std::thread::spawn(move || {
        let mut bytes = Vec::new();
        let output = stdout
            .take(4097)
            .read_to_end(&mut bytes)
            .ok()
            .filter(|&len| len <= 4096)
            .and_then(|_| String::from_utf8(bytes).ok());
        let _ = sender.send(output);
    });
    let deadline = std::time::Instant::now() + Duration::from_secs(5);
    let output = receiver.recv_timeout(Duration::from_secs(5)).ok().flatten();
    if output.is_some() {
        while let Ok(status) = child.try_wait() {
            if let Some(status) = status {
                return if status.success() { output } else { None };
            }
            if std::time::Instant::now() >= deadline {
                break;
            }
            std::thread::sleep(Duration::from_millis(10));
        }
    }
    let _ = child.kill();
    let _ = child.wait();
    None
}

pub fn check_support() -> SupportStatus {
    static STATUS: OnceLock<SupportStatus> = OnceLock::new();
    STATUS
        .get_or_init(|| {
            let (state, output) = if !command_exists("omarchy") {
                (SupportState::NotFound, String::new())
            } else {
                let output = version_output().unwrap_or_default().trim().to_owned();
                let state = classify_version(&output);
                (
                    state,
                    if state == SupportState::Unreadable {
                        String::new()
                    } else {
                        output
                    },
                )
            };
            SupportStatus {
                state,
                lines: support_message(state, &output),
                output,
            }
        })
        .clone()
}
