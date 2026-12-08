use std::{
    fs,
    io::{BufRead, BufReader, Write},
    os::unix::{
        fs::{PermissionsExt, symlink},
        net::UnixStream,
    },
    path::{Path, PathBuf},
    process::Command,
    sync::{
        Arc,
        atomic::{AtomicBool, AtomicUsize, Ordering},
    },
    thread,
};

use aether_core::{
    EditorCore, SharedEditor, Variant,
    color::{Colors, GroupShift, LockedKeys},
    ipc::{IpcRequest, IpcResponse, IpcServer, is_running_at, send_request},
    mcp::{McpServer, PROTOCOL_VERSION},
    omarchy::{
        AppOverrides, classify_version, get_current_theme_name, hand_written_apps,
        list_override_apps, list_theme_summaries, load_app_overrides, load_editor_theme,
        save_app_overrides, save_colors_toml,
    },
    session::{DebouncedSessionSaver, SessionMeta, SessionStore, disk_sha256},
    state::SaveThemeRequest,
};
use serde_json::{Value, json};

const THEME: &str = "mode = \"dark\"\nbackground = \"#121212\"\nforeground = \"#dddddd\"\naccent = \"#7799ff\"\nred = \"#aa2233\"\n";
const KITTY_TPL: &str = "background {{ bg }}\nforeground {{ foreground }}\nselection {{ selection_background }}\nstrip {{ accent_strip }}\nrgb {{ accent_rgb }}\nmix {{ mix background foreground 50% }}\nmixrgb {{ mix_rgb background foreground .5 }}\nuntouched {{ hypr_gradient accent 45deg }}\n";

fn new_theme(dir: &Path) -> PathBuf {
    fs::create_dir_all(dir).unwrap();
    let path = dir.join("colors.toml");
    fs::write(&path, THEME).unwrap();
    path
}

fn hexes(items: &[(&str, &str)]) -> Colors {
    items
        .iter()
        .map(|(key, value)| ((*key).into(), (*value).into()))
        .collect()
}

fn in_isolated_home(test: &str) -> Option<PathBuf> {
    if let Some(home) = std::env::var_os("AETHER_TEST_HOME") {
        return Some(home.into());
    }
    let root = tempfile::tempdir().unwrap();
    let status = Command::new(std::env::current_exe().unwrap())
        .args(["--exact", test, "--nocapture"])
        .env("AETHER_TEST_HOME", root.path())
        .env("HOME", root.path())
        .env("XDG_CONFIG_HOME", root.path().join("config"))
        .env("XDG_DATA_HOME", root.path().join("data"))
        .env("XDG_STATE_HOME", root.path().join("state"))
        .env("XDG_CACHE_HOME", root.path().join("cache"))
        .env("OMARCHY_PATH", root.path().join("omarchy"))
        .env("PATH", root.path().join("bin"))
        .env_remove("AETHER_EXTRA_THEME_DIRS")
        .env_remove("AETHER_STATE_DIR")
        .env_remove("AETHER_SOCKET")
        .status()
        .unwrap();
    assert!(status.success());
    None
}

#[test]
fn surgical_save_preserves_order_spacing_comments_and_symlink() {
    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("colors.toml");
    let alias = dir.path().join("alias.toml");
    let original = "# sample\r\nfg   = '#aabbcc' \t # text\r\nbg= \"#000001\" # surface\r\n\r\nmode = \"dark\"\r\nhyprland_active_border = \"45deg rgb(231244)\" # custom\r\n";
    fs::write(&path, original).unwrap();
    symlink(&path, &alias).unwrap();
    let colors = hexes(&[
        ("foreground", "#ffffff"),
        ("background", "#121212"),
        ("accent", "#123456"),
        ("cursor", "#444444"),
    ]);
    let include = LockedKeys::from([("accent".into(), true)]);
    let backup = save_colors_toml(
        &alias,
        "light",
        &colors,
        &Colors::new(),
        Some(&include),
        true,
    )
    .unwrap()
    .unwrap();
    assert_eq!(fs::read_to_string(backup).unwrap(), original);
    assert!(fs::symlink_metadata(&alias).unwrap().is_symlink());
    assert_eq!(
        fs::read_to_string(path).unwrap(),
        "# sample\r\nfg   = '#ffffff' \t # text\r\nbg= \"#121212\" # surface\r\n\r\nmode = \"light\"\r\nhyprland_active_border = \"45deg rgb(231244)\" # custom\r\n\r\naccent = \"#123456\"\r\n"
    );
}

#[test]
fn theme_discovery_loads_symlinked_and_plain_folders() {
    let Some(home) = in_isolated_home("theme_discovery_loads_symlinked_and_plain_folders") else {
        return;
    };
    let user = home.join(".config/omarchy/themes");
    let stock = home.join("omarchy/themes");
    let repo = home.join("work/theme");
    new_theme(&repo);
    new_theme(&user.join("plain"));
    new_theme(&stock.join("stock"));
    symlink(&repo, user.join("my-theme")).unwrap();
    fs::create_dir_all(repo.join("backgrounds")).unwrap();
    fs::write(repo.join("backgrounds/01.jpg"), []).unwrap();
    fs::create_dir_all(home.join(".config/omarchy/backgrounds/my-theme")).unwrap();
    fs::write(home.join(".config/omarchy/backgrounds/my-theme/02.png"), []).unwrap();
    let status = home.join(".local/state/omarchy/current");
    fs::create_dir_all(&status).unwrap();
    fs::write(status.join("theme.name"), "my-theme\n").unwrap();
    symlink(
        home.join(".config/omarchy/backgrounds/my-theme/02.png"),
        status.join("background"),
    )
    .unwrap();
    assert_eq!(get_current_theme_name(), "my-theme");
    let list = list_theme_summaries().unwrap();
    assert_eq!(
        list.iter()
            .map(|theme| theme.slug.as_str())
            .collect::<Vec<_>>(),
        ["my-theme", "plain", "stock"]
    );
    let linked = &list[0];
    assert!(linked.is_own && linked.is_current && linked.is_writable);
    assert_eq!(linked.real_path, repo.to_str().unwrap());
    assert_eq!(linked.wallpaper_count, 2);
    assert_eq!(linked.colors["accent"], "#7799ff");
    assert!(!list[1].is_own && !list[2].is_writable);
    let loaded = load_editor_theme("My Theme").unwrap();
    assert_eq!(loaded.name, "my-theme");
    assert!(loaded.active_wallpaper.ends_with("02.png"));
    assert_eq!(loaded, load_editor_theme(repo.to_str().unwrap()).unwrap());
}

#[test]
fn overrides_render_with_fallback_and_resolver_and_keep_hand_written_files() {
    let Some(home) =
        in_isolated_home("overrides_render_with_fallback_and_resolver_and_keep_hand_written_files")
    else {
        return;
    };
    let templates = home.join(".config/omarchy/themed");
    fs::create_dir_all(&templates).unwrap();
    fs::write(templates.join("kitty.conf.tpl"), KITTY_TPL).unwrap();
    let theme = home.join("theme");
    new_theme(&theme);
    let path = theme.join("kitty.conf");
    let colors = hexes(&[
        ("background", "#000000"),
        ("foreground", "#ffffff"),
        ("selection", "#222222"),
        ("accent", "#336699"),
    ]);
    let values = AppOverrides::from([(
        "kitty".into(),
        hexes(&[("background", "#102030"), ("accent", "#336699")]),
    )]);
    let known = list_override_apps()
        .into_iter()
        .find(|app| app.id == "kitty")
        .unwrap();
    assert_eq!(
        known.keys,
        ["background", "foreground", "accent", "selection"]
    );
    save_app_overrides(&theme, "dark", &colors, &Colors::new(), &values).unwrap();
    let rendered = fs::read_to_string(&path).unwrap();
    for line in [
        "background #102030",
        "foreground #ffffff",
        "selection #222222",
        "strip 336699",
        "rgb 51,102,153",
        "mix #889098",
        "mixrgb 136,144,152",
        "untouched {{ hypr_gradient accent 45deg }}",
    ] {
        assert!(
            rendered.lines().any(|actual| actual == line),
            "{line} missing in {rendered}"
        );
    }
    assert_eq!(load_app_overrides(&theme), values);
    assert!(hand_written_apps(&theme).is_empty());
    save_app_overrides(
        &theme,
        "dark",
        &colors,
        &Colors::new(),
        &AppOverrides::new(),
    )
    .unwrap();
    assert!(!path.exists());
    assert!(!theme.join("aether-overrides.json").exists());

    let bin = home.join("bin");
    fs::create_dir_all(&bin).unwrap();
    let resolver = bin.join("omarchy-theme-color");
    fs::write(&resolver, "#!/bin/sh\n[ \"$1\" = --file ] && [ -s \"$2\" ] && [ \"$3\" = --all ] || exit 1\nprintf 'bg\\t#212121\\naccent_strip\\tfrom-resolver\\n'\n").unwrap();
    fs::set_permissions(&resolver, fs::Permissions::from_mode(0o755)).unwrap();
    save_app_overrides(&theme, "dark", &colors, &Colors::new(), &values).unwrap();
    let rendered = fs::read_to_string(&path).unwrap();
    assert!(rendered.starts_with("background #212121\n"));
    assert!(rendered.contains("strip from-resolver"));
    fs::write(&path, "# my edits to the generated file\n").unwrap();
    assert_eq!(hand_written_apps(&theme), ["kitty"]);
    assert!(save_app_overrides(&theme, "dark", &colors, &Colors::new(), &values).is_err());
    save_app_overrides(
        &theme,
        "dark",
        &colors,
        &Colors::new(),
        &AppOverrides::new(),
    )
    .unwrap();
    assert_eq!(
        fs::read_to_string(&path).unwrap(),
        "# my edits to the generated file\n"
    );

    save_app_overrides(
        &theme,
        "dark",
        &colors,
        &Colors::new(),
        &AppOverrides::new(),
    )
    .unwrap();
    fs::write(&path, "# mine\n").unwrap();
    assert_eq!(hand_written_apps(&theme), ["kitty"]);
    assert!(save_app_overrides(&theme, "dark", &colors, &Colors::new(), &values).is_err());
    assert_eq!(fs::read_to_string(&path).unwrap(), "# mine\n");
    save_app_overrides(
        &theme,
        "dark",
        &colors,
        &Colors::new(),
        &AppOverrides::new(),
    )
    .unwrap();
    assert_eq!(fs::read_to_string(&path).unwrap(), "# mine\n");
}

#[test]
fn draft_restores_edits_and_metadata_after_restart() {
    let root = tempfile::tempdir().unwrap();
    let path = new_theme(&root.path().join("source"));
    let store = SessionStore::new(root.path().join("state"));
    let mut editor = EditorCore::with_session_store(store.clone());
    editor.open_theme(path.to_str().unwrap()).unwrap();
    editor.set_color("accent", "#894241").unwrap();
    editor.set_mode("light").unwrap();
    editor
        .set_native_colors(hexes(&[("hyprland_active_border", "rgb(222222) 45deg")]))
        .unwrap();
    editor
        .set_app_overrides("kitty", hexes(&[("accent", "#000088")]), false)
        .unwrap();
    editor.pin_variant("First draft", "preview").unwrap();
    editor.toggle_locked("background");
    editor.set_active_wallpaper("/tmp/custom.png");
    editor
        .update_shift(
            "all",
            GroupShift {
                lightness: 0.06,
                ..Default::default()
            },
            Some("slider:all:l"),
        )
        .unwrap();
    editor.add_recent_color("#894241");
    editor.update_session_meta(|meta| {
        meta.preview_tab = Some("desktop".into());
        meta.active_group = Some("all".into());
        meta.selected_key = Some("accent".into());
        meta.show_all_themes = true;
    });
    let expected = editor.snapshot();
    editor.flush_session().unwrap();
    let saved_at = store.load_draft(&path).unwrap().unwrap().saved_at_unix_ms;
    drop(editor);

    let mut editor = EditorCore::with_session_store(store.clone());
    let state = editor.open_initial_theme(None).unwrap();
    assert!(state.restored_from_draft && state.dirty);
    assert_eq!(state.draft_saved_at, Some(saved_at));
    assert_eq!(state.colors, expected.colors);
    assert_eq!(state.mode, "light");
    assert_eq!(state.base_colors, expected.base_colors);
    assert_eq!(state.native_colors, expected.native_colors);
    assert_eq!(state.explicit_keys, expected.explicit_keys);
    assert_eq!(state.shifts, expected.shifts);
    assert_eq!(state.locked_keys, expected.locked_keys);
    assert_eq!(state.active_wallpaper, expected.active_wallpaper);
    assert_eq!(state.variants, expected.variants);
    assert_eq!(state.app_overrides, expected.app_overrides);
    assert!(!state.can_undo && !state.can_redo);
    assert_eq!(editor.recent_colors(), ["#894241"]);
    assert!(editor.session_meta().show_all_themes);

    let reverted = editor.revert().unwrap();
    assert!(!reverted.restored_from_draft && !reverted.dirty);
    assert!(
        reverted.shifts.is_empty()
            && reverted.locked_keys.is_empty()
            && reverted.app_overrides.is_empty()
    );
    assert_eq!(reverted.variants.len(), 1);
    assert!(!store.draft_path(&path).exists());
}

#[test]
fn changed_disk_keeps_fresh_original_and_recovers_draft_variant() {
    let root = tempfile::tempdir().unwrap();
    let path = new_theme(&root.path().join("source"));
    let store = SessionStore::new(root.path().join("state"));
    let mut editor = EditorCore::with_session_store(store.clone());
    editor.open_theme(path.to_str().unwrap()).unwrap();
    editor.set_color("accent", "#112233").unwrap();
    editor.pin_variant("Unsaved draft", "user label").unwrap();
    let live = editor.set_mode("light").unwrap();
    drop(editor);
    fs::write(&path, THEME.replace("#7799ff", "#abc123")).unwrap();
    fs::write(path.with_file_name("kitty.conf"), "# existing app file").unwrap();

    let mut editor = EditorCore::with_session_store(store);
    let state = editor.open_theme(path.to_str().unwrap()).unwrap();
    assert!(state.restored_from_draft && !state.dirty);
    assert_eq!(state.mode, "dark");
    assert_eq!(state.active_variant, "Original");
    assert_eq!(state.colors["accent"], "#abc123");
    assert_eq!(state.variants[0].colors, state.colors);
    assert_eq!(state.variants[1].name, "Unsaved draft");
    assert_eq!(state.variants[1].colors, live.colors);
    assert_eq!(state.variants[1].mode, live.mode);
    assert_eq!(state.variants[2].name, "Unsaved draft (2)");
    assert_eq!(state.hand_written_apps, ["kitty"]);
}

#[test]
fn save_refreshes_draft_hash_and_removes_draft_after_extras_are_cleared() {
    let root = tempfile::tempdir().unwrap();
    let path = new_theme(&root.path().join("source"));
    let store = SessionStore::new(root.path().join("state"));
    let mut editor = EditorCore::with_session_store(store.clone());
    editor.open_theme(path.to_str().unwrap()).unwrap();
    editor.set_color("accent", "#112233").unwrap();
    editor.flush_session().unwrap();
    assert!(store.draft_path(&path).is_file());
    let result = editor.save_theme(SaveThemeRequest::default()).unwrap();
    assert!(!result.state.dirty);
    assert!(!store.draft_path(&path).is_file());
    assert_eq!(
        load_editor_theme(path.to_str().unwrap()).unwrap().colors["accent"],
        "#112233"
    );

    editor.pin_variant("Candidate", "").unwrap();
    editor.toggle_locked("background");
    editor
        .update_shift(
            "text",
            GroupShift {
                lightness: 0.05,
                ..Default::default()
            },
            None,
        )
        .unwrap();
    editor.flush_session().unwrap();
    let old_hash = store.load_draft(&path).unwrap().unwrap().disk_sha256;
    let result = editor
        .save_theme(SaveThemeRequest {
            archive_backup: true,
            ..Default::default()
        })
        .unwrap();
    let draft = store.load_draft(&path).unwrap().unwrap();
    assert!(!result.state.dirty);
    assert!(Path::new(&result.backup_path).is_file());
    assert_eq!(draft.disk_sha256, disk_sha256(&path).unwrap());
    assert_ne!(draft.disk_sha256, old_hash);
    drop(editor);
    let mut editor = EditorCore::with_session_store(store.clone());
    let restored = editor.open_theme(path.to_str().unwrap()).unwrap();
    assert!(restored.restored_from_draft && !restored.dirty);
    assert_eq!(restored.shifts, draft.shifts);
    assert_eq!(restored.locked_keys, draft.locked_keys);
    assert_eq!(restored.variants, draft.variants);
    editor.reset_all_shifts(true).unwrap();
    assert!(!store.draft_path(&path).exists());
}

#[test]
fn atomic_session_replacement_survives_concurrent_reads_and_abandoned_temp() {
    let root = tempfile::tempdir().unwrap();
    let store = SessionStore::new(root.path());
    let preexisting = SessionMeta {
        recent_colors: vec!["#111111".into(); 2000],
        ..Default::default()
    };
    let replacement = SessionMeta {
        recent_colors: vec!["#eeeeee".into(); 2000],
        ..Default::default()
    };
    store.save_session(&preexisting).unwrap();
    fs::write(root.path().join(".tmp.9999999.0"), "{\"partial").unwrap();
    let stop = Arc::new(AtomicBool::new(false));
    let reader = {
        let store = store.clone();
        let stop = stop.clone();
        let preexisting = preexisting.clone();
        let replacement = replacement.clone();
        thread::spawn(move || {
            while !stop.load(Ordering::Relaxed) {
                let actual = store.load_session().unwrap().unwrap();
                assert!(actual == preexisting || actual == replacement);
            }
        })
    };
    for i in 0..20 {
        store
            .save_session(if i % 2 == 0 {
                &replacement
            } else {
                &preexisting
            })
            .unwrap();
    }
    let mut saver = DebouncedSessionSaver::new(store.clone());
    saver.save_session(preexisting).unwrap();
    saver.save_session(replacement.clone()).unwrap();
    saver.shutdown().unwrap();
    stop.store(true, Ordering::Relaxed);
    reader.join().unwrap();
    assert_eq!(store.load_session().unwrap().unwrap(), replacement);
    assert_eq!(
        fs::metadata(store.session_path())
            .unwrap()
            .permissions()
            .mode()
            & 0o777,
        0o600
    );
    assert_eq!(fs::read_dir(root.path()).unwrap().count(), 2);
}

#[test]
fn undo_redo_coalesces_gestures_and_limits_history() {
    let root = tempfile::tempdir().unwrap();
    let mut editor = EditorCore::with_session_store(SessionStore::new(root.path()));
    let original = editor.snapshot();
    editor
        .set_color_with_gesture("accent", "#010101", Some("hsv:accent"))
        .unwrap();
    editor
        .set_color_with_gesture("accent", "#020202", Some("hsv:accent"))
        .unwrap();
    editor.end_gesture();
    editor
        .set_color_with_gesture("accent", "#030303", Some("hsv:accent"))
        .unwrap();
    assert_eq!(editor.undo().colors["accent"], "#020202");
    let initial = editor.undo();
    assert_eq!(initial.colors, original.colors);
    assert!(!initial.can_undo && initial.can_redo);
    assert_eq!(editor.redo().colors["accent"], "#020202");
    assert_eq!(editor.redo().colors["accent"], "#030303");
    editor.undo();
    assert!(!editor.set_color("accent", "#040404").unwrap().can_redo);
    for i in 0..101 {
        editor
            .set_color("accent", &format!("#aa{0:02x}{0:02x}", i))
            .unwrap();
    }
    for _ in 0..100 {
        editor.undo();
    }
    assert_eq!(editor.snapshot().colors["accent"], "#aa0000");
    assert!(!editor.snapshot().can_undo);
}

#[test]
fn ipc_round_trip_notifies_after_mutation_and_removes_socket() {
    let root = tempfile::tempdir().unwrap();
    let path = new_theme(&root.path().join("source"));
    let socket = root.path().join("editor.sock");
    let count = Arc::new(AtomicUsize::new(0));
    let editor = SharedEditor::new(EditorCore::with_session_store(SessionStore::new(
        root.path().join("state"),
    )));
    let receiver = editor.clone();
    let observed = count.clone();
    let editor = editor.with_change_listener(move || {
        let _state = receiver.snapshot();
        observed.fetch_add(1, Ordering::Relaxed);
    });
    let mut stale = UnixStream::pair().unwrap();
    stale.0.write_all(b"x").unwrap();
    drop(stale);
    let stale = std::os::unix::net::UnixListener::bind(&socket).unwrap();
    drop(stale);
    fs::write(root.path().join("editor.sock.pid"), "not a pid").unwrap();
    let mut server = IpcServer::new(&socket, editor.clone()).unwrap();
    assert!(is_running_at(&socket));
    assert!(IpcServer::new(&socket, editor).is_err());
    assert_eq!(
        fs::metadata(&socket).unwrap().permissions().mode() & 0o777,
        0o600
    );
    let call = |name, params| send_request(&socket, IpcRequest::new(name, params)).unwrap();
    assert!(call("ping", Value::Null).ok);
    assert!(call("open_theme", json!({"theme":path})).ok);
    let changed = call("set_colors", json!({"colors":{"accent":"#123456"}}));
    assert!(changed.ok);
    assert_eq!(changed.data["colors"]["accent"], "#123456");
    assert!(call("get_state", Value::Null).ok);
    assert!(!call("set_colors", json!({"colors":{"accent":"bad"}})).ok);
    assert_eq!(count.load(Ordering::Relaxed), 2);

    let mut conn = UnixStream::connect(&socket).unwrap();
    conn.write_all(b"malformed\n{\"cmd\":\"ping\"}\n").unwrap();
    let mut lines = BufReader::new(conn).lines();
    let first: IpcResponse = serde_json::from_str(&lines.next().unwrap().unwrap()).unwrap();
    assert!(!first.ok && first.error.starts_with("invalid JSON: "));
    let second: IpcResponse = serde_json::from_str(&lines.next().unwrap().unwrap()).unwrap();
    assert!(second.ok);
    server.close().unwrap();
    assert!(!socket.exists() && !root.path().join("editor.sock.pid").exists());
}

#[test]
fn mcp_lists_exact_tools_and_runs_editor_calls_over_ipc() {
    let Some(home) = in_isolated_home("mcp_lists_exact_tools_and_runs_editor_calls_over_ipc")
    else {
        return;
    };
    let theme = new_theme(&home.join(".config/omarchy/themes/sample"));
    let socket = home.join("editor.sock");
    let mut core = EditorCore::new();
    core.open_theme("sample").unwrap();
    let _ipc = IpcServer::new(&socket, SharedEditor::new(core)).unwrap();
    let mcp = McpServer::with_socket("rust-test", &socket);
    let methods = [
        json!({"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":PROTOCOL_VERSION}}),
        json!({"jsonrpc":"2.0","method":"notifications/initialized"}),
        json!({"jsonrpc":"2.0","method":"notifications/cancelled"}),
        json!({"jsonrpc":"2.0","id":2,"method":"ping"}),
        json!({"jsonrpc":"2.0","id":3,"method":"tools/list"}),
    ];
    let input: String = methods.iter().map(|value| format!("{value}\n")).collect();
    let mut out = vec![];
    mcp.serve(input.as_bytes(), &mut out).unwrap();
    let lines: Vec<Value> = BufReader::new(out.as_slice())
        .lines()
        .map(|line| serde_json::from_str(&line.unwrap()).unwrap())
        .collect();
    assert_eq!(lines.len(), 3);
    assert_eq!(lines[0]["result"]["protocolVersion"], PROTOCOL_VERSION);
    assert_eq!(lines[0]["result"]["serverInfo"]["version"], "rust-test");
    assert_eq!(lines[1]["result"], json!({}));
    let tools = lines[2]["result"]["tools"].as_array().unwrap();
    assert_eq!(
        tools
            .iter()
            .map(|tool| tool["name"].as_str().unwrap())
            .collect::<Vec<_>>(),
        [
            "launch_editor",
            "list_themes",
            "open_theme",
            "get_state",
            "set_colors",
            "shift_colors",
            "reset_shifts",
            "push_variants",
            "select_variant",
            "set_locked",
            "set_wallpaper",
            "audit_palette",
            "list_override_apps",
            "set_app_overrides",
            "extract_from_wallpaper",
            "save_theme",
            "apply_preview",
        ]
    );
    assert_eq!(
        tools[5]["inputSchema"]["properties"]["surface_spread"]["type"],
        "number"
    );
    assert_eq!(tools[8]["inputSchema"]["required"], json!(["name"]));

    let call = |name, args| {
        let input = format!(
            "{}\n",
            json!({"jsonrpc":"2.0","id":"call","method":"tools/call","params":{"name":name,"arguments":args}})
        );
        let mut out = vec![];
        mcp.serve(input.as_bytes(), &mut out).unwrap();
        let response: Value = serde_json::from_slice(&out).unwrap();
        assert_eq!(response["id"], "call");
        let result = &response["result"];
        assert!(result["isError"].is_null(), "{result}");
        serde_json::from_str::<Value>(result["content"][0]["text"].as_str().unwrap()).unwrap()
    };
    assert_eq!(call("list_themes", json!({}))[0]["name"], "sample");
    assert_eq!(call("get_state", json!({}))["themeName"], "sample");
    let audit = call("audit_palette", json!({"min_fg_contrast":12,"theme":theme}));
    assert_eq!(audit["checks"][0]["threshold"], 12.0);
    let color = call("set_colors", json!({"colors":{"accent":"#123456"}}));
    assert_eq!(color["colors"]["accent"], "#123456");
    let shifted = call("shift_colors", json!({"group":"ui","lightness":0.08}));
    assert_eq!(shifted["shifts"]["ui"]["lightness"], 0.08);
    assert_ne!(shifted["colors"]["accent"], "#123456");
    let pinned = call(
        "push_variants",
        json!({"variants":[{"name":"V1","colors":{"accent":"#665544"}}],"select":"V1"}),
    );
    assert_eq!(pinned["activeVariant"], "V1");
    assert_eq!(pinned["colors"]["accent"], "#665544");
    let saved = call("save_theme", json!({"archive_backup":true}));
    assert_eq!(saved["state"]["dirty"], false);
    assert!(Path::new(saved["backupPath"].as_str().unwrap()).is_file());
    assert_eq!(
        load_editor_theme("sample").unwrap().colors["accent"],
        "#665544"
    );
}

#[test]
fn support_parses_release_candidates_and_development_builds() {
    use aether_core::omarchy::SupportState::*;
    for (version, expected) in [
        ("4.5.0", Supported),
        ("4.5.0-1.2", Supported),
        ("4.4.7", Old),
        ("4.5.0rc9-1", Old),
        ("4.5.1rc1", Supported),
        ("4.5.0.r7474.gabc012-1", Supported),
        ("4.6.0.r7473.gFE12", Old),
        ("4.5.0.r7474.gZ", Unreadable),
        ("v4.5.0", Unreadable),
        ("4.5.0 bad", Unreadable),
    ] {
        assert_eq!(classify_version(version), expected, "{version}");
    }
}

#[test]
fn ipc_variant_edits_are_transactional_on_validation_failure() {
    let root = tempfile::tempdir().unwrap();
    let mut editor = EditorCore::with_session_store(SessionStore::new(root.path()));
    let old = editor.pin_variant("Stored", "").unwrap();
    let error = editor.push_variants(
        vec![Variant {
            name: "Broken".into(),
            ..Default::default()
        }],
        "missing",
        true,
    );
    assert!(error.is_err());
    assert_eq!(editor.snapshot(), old);
}

#[test]
fn live_preview_applies_without_cycling_background_and_reverts() {
    let Some(home) =
        in_isolated_home("live_preview_applies_without_cycling_background_and_reverts")
    else {
        return;
    };
    let cli = home.join("bin/omarchy");
    fs::create_dir_all(cli.parent().unwrap()).unwrap();
    fs::write(
        &cli,
        r#"#!/bin/sh
case "$*" in
  version) printf '4.5.0\n'; exit 0 ;;
  'theme set broken') printf 'activation failed\n' >&2; exit 1 ;;
  'theme set '*) printf '%s\n' "$3" > "$HOME/.local/state/omarchy/current/theme.name" ;;
esac
printf '%s|%s\n' "${OMARCHY_THEME_SKIP_BACKGROUND-0}" "$*" >> "$HOME/commands"
"#,
    )
    .unwrap();
    fs::set_permissions(&cli, fs::Permissions::from_mode(0o755)).unwrap();
    let templates = home.join(".config/omarchy/themed");
    fs::create_dir_all(&templates).unwrap();
    fs::write(templates.join("kitty.conf.tpl"), KITTY_TPL).unwrap();
    let current = home.join(".local/state/omarchy/current");
    fs::create_dir_all(&current).unwrap();
    fs::write(current.join("theme.name"), "preferred\n").unwrap();
    let wallpaper = home.join("original.png");
    fs::write(&wallpaper, b"wallpaper").unwrap();
    symlink(&wallpaper, current.join("background")).unwrap();
    let custom = home.join("new.png");
    fs::write(&custom, b"new wallpaper").unwrap();
    let source = new_theme(&home.join(".config/omarchy/themes/preferred"));
    let mut editor = EditorCore::new();
    editor.open_theme("preferred").unwrap();
    editor.set_color("accent", "#dca011").unwrap();
    editor
        .set_app_overrides("kitty", hexes(&[("foreground", "#cbbaf1")]), false)
        .unwrap();
    editor.apply_live_preview().unwrap();
    let preview = home.join(".config/omarchy/themes/aether");
    assert!(preview.join(".aether-managed").is_file());
    assert_eq!(fs::read_to_string(&source).unwrap(), THEME);
    assert!(
        fs::read_to_string(preview.join("kitty.conf"))
            .unwrap()
            .contains("foreground #cbbaf1")
    );
    assert_eq!(get_current_theme_name(), "aether");
    editor.revert_preview().unwrap();
    assert_eq!(get_current_theme_name(), "preferred");
    let commands = fs::read_to_string(home.join("commands")).unwrap();
    assert_eq!(commands, "1|theme set aether\n0|theme set preferred\n");
    assert_eq!(aether_core::omarchy::check_support().output, "4.5.0");

    let err = aether_core::omarchy::activate_theme("broken", Some(&custom)).unwrap_err();
    assert!(err.to_string().contains("activation failed"));
    let commands = fs::read_to_string(home.join("commands")).unwrap();
    assert!(commands.ends_with(&format!(
        "0|theme bg set {}\n0|theme bg set {}\n",
        custom.display(),
        wallpaper.display()
    )));
}

#[test]
fn single_color_and_toggle_lock_keep_unrelated_live_shifts() {
    let root = tempfile::tempdir().unwrap();
    let mut editor = EditorCore::with_session_store(SessionStore::new(root.path()));
    let shifted = editor
        .update_shift(
            "surfaces",
            GroupShift {
                lightness: 0.1,
                ..Default::default()
            },
            None,
        )
        .unwrap();
    let locked = editor.toggle_locked("background");
    assert_eq!(locked.colors["background"], shifted.colors["background"]);
    let edited = editor.set_color("accent", "#223355").unwrap();
    assert_eq!(edited.shifts, shifted.shifts);
    assert_eq!(
        edited.colors["dark_background"],
        shifted.colors["dark_background"]
    );
    assert_eq!(editor.pin_variant("", "").unwrap().active_variant, "V1");
    assert_eq!(editor.pin_variant("v1", "").unwrap().active_variant, "V2");
}

#[test]
fn design_spec_core_additions_work_end_to_end() {
    use aether_core::{
        VariantSource,
        color::hex_to_rgb,
        extraction::{
            EXTRACTION_MODES, decode_rgba_from_memory, extract_styles_from_pixels,
            sample_pixels_from_memory,
        },
        omarchy::{editor_theme_from_toml, parse_theme_tagline},
    };

    assert_eq!(hex_to_rgb("#f0a"), [255.0, 0.0, 170.0]);

    let heavy = "# Heavy Cream\n#\n# A light theme the colour of thick heavy cream: cream surfaces layered on\n# darker cream.\nmode = \"light\"\nbackground = \"#f5e2b9\"\nforeground = \"#3b352c\"\naccent = \"#9b6d00\"\n";
    assert_eq!(
        parse_theme_tagline(heavy, "heavy-cream").as_deref(),
        Some("A light theme the colour of thick heavy cream")
    );
    let infrared =
        "# Infrared Snooze\n#\n# A dim room lit by a heat lamp. Warm red-black surfaces.\n";
    assert_eq!(
        parse_theme_tagline(infrared, "infrared-snooze").as_deref(),
        Some("A dim room lit by a heat lamp")
    );
    let bloom = "# Bloom Protocol / Cobalt Relay. Canonical semantic source; compatibility slots mirror it.\n";
    assert_eq!(
        parse_theme_tagline(bloom, "bloom-protocol").as_deref(),
        Some("Cobalt Relay")
    );
    assert_eq!(
        parse_theme_tagline(bloom, "bloom-protocol-theme").as_deref(),
        Some("Cobalt Relay")
    );

    let theme = editor_theme_from_toml("heavy-cream", heavy);
    let mut editor = EditorCore::in_memory(theme);
    assert_eq!(
        editor.snapshot().variants[0].source,
        VariantSource::Original
    );
    editor.set_color("accent", "#cc5500").unwrap();
    let pinned = editor.pin_variant("Custard", "").unwrap();
    assert_eq!(pinned.variants[1].source, VariantSource::Pin);
    assert_eq!(editor.disk_colors()["accent"], "#9b6d00");

    let reverted = editor.revert().unwrap();
    assert_eq!(reverted.colors["accent"], "#9b6d00");
    assert!(reverted.can_undo);
    let undone = editor.undo();
    assert_eq!(undone.colors["accent"], "#cc5500");

    let bytes = include_bytes!("../../aether-app/fixtures/heavy-cream/wallpaper.jpg");
    let thumb = decode_rgba_from_memory(bytes, 128, 96).unwrap();
    assert!(thumb.width <= 128 && thumb.height <= 96);
    let pixels = sample_pixels_from_memory(bytes).unwrap();
    let styles = extract_styles_from_pixels(&pixels, true).unwrap();
    assert_eq!(styles.len(), EXTRACTION_MODES.len());
    assert_eq!(styles[0].0, "normal");
}
