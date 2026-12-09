.PHONY: build dev test clippy clean install install-skill

build:
	cargo build --release -p aether-app
	mkdir -p build/bin
	cp target/release/aether build/bin/aether.new
	chmod 755 build/bin/aether.new
	mv -f build/bin/aether.new build/bin/aether

dev:
	cargo run -p aether-app

test:
	cargo test --workspace
	cargo clippy --workspace --all-targets -- -D warnings

clippy:
	cargo clippy --workspace --all-targets -- -D warnings

install: build
	install -Dm755 build/bin/aether /usr/local/bin/aether
	install -Dm644 li.oever.aether.desktop /usr/local/share/applications/li.oever.aether.desktop
	install -Dm644 icon.png /usr/local/share/icons/hicolor/512x512/apps/aether.png

install-skill:
	install -Dm644 skills/aether/SKILL.md $(HOME)/.claude/skills/aether/SKILL.md

clean:
	rm -rf build/bin target
