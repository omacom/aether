use std::fs;

use aether_core::{
    EditorCore, SharedEditor,
    cli_cmd::{is_cli_subcommand, run_cli},
    client::EditorClient,
    ipc::IpcServer,
    session::SessionStore,
};
use serde_json::Value;

#[test]
fn cli_covers_every_editor_command_over_ipc_and_headlessly() {
    let dir = tempfile::tempdir().unwrap();
    let theme_dir = dir.path().join("studio-test");
    fs::create_dir_all(&theme_dir).unwrap();
    let colors_path = theme_dir.join("colors.toml");
    fs::write(
        &colors_path,
        "# Studio Test\n#\n# Warm cream test theme.\nmode = \"light\"\nbackground = \"#f5e2b9\"\nforeground = \"#3b352c\"\naccent = \"#9b6d00\"\nred = \"#b83a2d\"\n",
    )
    .unwrap();

    let store = SessionStore::new(dir.path().join("state"));
    let mut core = EditorCore::with_session_store(store);
    core.open_theme(colors_path.to_str().unwrap()).unwrap();
    let shared = SharedEditor::new(core);
    let sock = dir.path().join("editor.sock");
    let _ipc = IpcServer::new(&sock, shared).unwrap();
    let client = EditorClient::with_socket(&sock);

    assert!(is_cli_subcommand("themes"));
    assert!(is_cli_subcommand("shift"));
    assert!(is_cli_subcommand("save"));
    assert!(!is_cli_subcommand("--theme"));

    let help = run_cli(&client, ["shift", "--help"]).unwrap();
    assert!(help.contains("--chroma-scale"));

    let status = run_cli(&client, ["status"]).unwrap();
    assert!(status.contains("studio-test") && status.contains("saved"));

    let set_json = run_cli(
        &client,
        [
            "set",
            "accent=#cc5500",
            "--native",
            "hyprland_active_border=rgba(cc5500ff)",
            "--json",
        ],
    )
    .unwrap();
    let set_val: Value = serde_json::from_str(&set_json).unwrap();
    assert_eq!(set_val["colors"]["accent"], "#cc5500");
    assert_eq!(set_val["dirty"], true);

    let shift_json = run_cli(
        &client,
        [
            "shift",
            "--group",
            "surfaces",
            "--lightness",
            "-0.04",
            "--json",
        ],
    )
    .unwrap();
    let shift_val: Value = serde_json::from_str(&shift_json).unwrap();
    assert!(shift_val["shifts"].get("surfaces").is_some());

    let locked_json = run_cli(&client, ["lock", "accent", "--json"]).unwrap();
    let locked_val: Value = serde_json::from_str(&locked_json).unwrap();
    assert_eq!(locked_val["lockedKeys"]["accent"], true);
    let unlocked_json = run_cli(&client, ["unlock", "accent", "--json"]).unwrap();
    let unlocked_val: Value = serde_json::from_str(&unlocked_json).unwrap();
    assert!(unlocked_val["lockedKeys"].get("accent").is_none());

    let pushed = run_cli(
        &client,
        [
            "variant",
            "push",
            "--name",
            "Warm",
            "accent=#aa4400",
            "--select",
            "--json",
        ],
    )
    .unwrap();
    let pushed_val: Value = serde_json::from_str(&pushed).unwrap();
    assert_eq!(pushed_val["activeVariant"], "Warm");

    let list_vars = run_cli(&client, ["variants"]).unwrap();
    assert!(list_vars.contains("* Warm"));

    let selected = run_cli(&client, ["variant", "select", "Original", "--json"]).unwrap();
    let sel_val: Value = serde_json::from_str(&selected).unwrap();
    assert_eq!(sel_val["activeVariant"], "Original");

    let saved = run_cli(&client, ["save", "--backup"]).unwrap();
    assert!(saved.contains("Saved") && saved.contains("backup:"));

    let audit_headless = run_cli(&client, ["audit", colors_path.to_str().unwrap()]).unwrap();
    assert!(audit_headless.contains("Audit"));

    let wall = dir.path().join("wall.jpg");
    fs::write(
        &wall,
        include_bytes!("../../aether-app/fixtures/heavy-cream/wallpaper.jpg"),
    )
    .unwrap();
    let extracted_headless = run_cli(
        &client,
        [
            "extract",
            wall.to_str().unwrap(),
            "--mode",
            "sunset",
            "--light",
            "--headless",
            "--json",
        ],
    )
    .unwrap();
    let ext_val: Value = serde_json::from_str(&extracted_headless).unwrap();
    assert!(ext_val.get("background").is_some() && ext_val.get("accent").is_some());

    let extracted_live = run_cli(
        &client,
        [
            "extract",
            wall.to_str().unwrap(),
            "--mode",
            "sunset",
            "--name",
            "Sunset",
            "--json",
        ],
    )
    .unwrap();
    let ext_live: Value = serde_json::from_str(&extracted_live).unwrap();
    assert_eq!(ext_live["activeVariant"], "Sunset");

    let reset = run_cli(&client, ["reset", "--reload", "--json"]).unwrap();
    let reset_val: Value = serde_json::from_str(&reset).unwrap();
    assert_eq!(reset_val["dirty"], false);
}
