pub mod cli_cmd;
pub mod client;
pub mod color;
pub mod extraction;
pub mod ipc;
pub mod omarchy;
pub mod session;
pub mod state;

mod files;

pub use state::{EditorCore, EditorSnapshot, SharedEditor, Variant, VariantSource};

pub const VERSION: &str = env!("CARGO_PKG_VERSION");

#[derive(Debug, thiserror::Error)]
pub enum Error {
    #[error("{0}")]
    Message(String),
    #[error(transparent)]
    Io(#[from] std::io::Error),
    #[error(transparent)]
    Json(#[from] serde_json::Error),
    #[error(transparent)]
    Image(#[from] image::ImageError),
}

pub type Result<T> = std::result::Result<T, Error>;

fn error(message: impl Into<String>) -> Error {
    Error::Message(message.into())
}
