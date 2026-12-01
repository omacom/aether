# Register the `aether://` Protocol

Use `aether://` links to open a theme, color palette, or wallpaper in Aether directly from a browser.

## Automatic Registration

When Aether starts on Omarchy 4.5 or later, it checks `xdg-mime query default x-scheme-handler/aether` and registers `li.oever.aether.url-handler.desktop` automatically if no handler is set. `make install` and `aether upgrade` also register it.

## Verify Registration

```bash
xdg-mime query default x-scheme-handler/aether
```

Expected output:

```text
li.oever.aether.url-handler.desktop
```

## Manual Registration

If the command prints nothing, register the handler from a source checkout:

```bash
mkdir -p ~/.local/share/applications
install -m 644 li.oever.aether.url-handler.desktop ~/.local/share/applications/
update-desktop-database ~/.local/share/applications
xdg-mime default li.oever.aether.url-handler.desktop x-scheme-handler/aether
```

## Packaging

Arch and Omarchy packages install the desktop file at `/usr/share/applications/li.oever.aether.url-handler.desktop`. The entry declares `MimeType=x-scheme-handler/aether;` and executes `aether --handle-url %u`.

## Troubleshooting

If links do not open after installation, rerun `update-desktop-database` and `xdg-mime default` above, then restart your browser to clear cached protocol associations. See [Web Handler](web-handler.md) for link parameters and validation rules.
