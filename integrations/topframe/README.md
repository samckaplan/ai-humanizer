# Top Frame plugin

Adds a **Humanizer** item to the Top Frame menu bar: a short state line (the
✍️ glyph plus the model size, for example `✍️ 12B`) and an **Open Humanizer**
button that brings the app forward.

Top Frame only opens URLs from a dropdown, so the app registers the
`humanizer://` scheme (`CFBundleURLTypes` in `packaging/macos/Info.plist`) and
Electron handles `open-url` by showing and focusing the existing window.

## Install

Build with Top Frame's guide in mind: the DMG that ships this change registers
the scheme; older 0.6.0 installs need the app rebuilt (or patched) as described
below.

```console
$ topframe plugin install integrations/topframe
$ topframe plugin enable humanizer
$ topframe plugin run humanizer
```

`plugin run` should print something like:

```
✍️ 12B
---
Open Humanizer | href=humanizer://open
Open in browser | href=http://127.0.0.1:47615
```

## Notes

- The script only reads the local loopback status (`/app/status`); it never
  starts a rewrite, and clicking **Open Humanizer** only reveals the window.
- `permissions.network` is on because the status line comes from the local
  server on `127.0.0.1`.
- Without the URL scheme, the Open row is greyed out. That is the only reason
  the app needed a source change; it is harmless by the Top Frame contract.

## Verifying the scheme

```console
$ open "humanizer://open"
```

The Humanizer window should come forward. If macOS says no application can open
the link, the bundle predates this integration and needs a rebuild.