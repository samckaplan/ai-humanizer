# Feather desktop app

The Go launcher serves the editor and streams rewrites from local-only Ollama.
The Apple Silicon release wraps this launcher in a sandboxed Electron window.

## Build the Apple Silicon DMG

From this directory on macOS, install the Xcode command-line tools, Go, and Node.js.
Install `dmgbuild==1.6.7` in a Python environment and add its executable to
`PATH` or set `HUMANIZER_DMGBUILD` to its path.

```sh
npm ci --prefix desktop
node desktop/node_modules/electron/install.js
bash packaging/macos/build_app.sh 0.6.0
```

The installer is written to `dist/Humanizer-0.6.0-macos-arm64.dmg`. Local builds
use an ad-hoc signature. Apple's [first-launch guide](https://support.apple.com/en-us/102445)
explains the macOS confirmation step for unnotarized apps.

## Tests

```sh
go test -race ./...
go vet ./...
go mod verify
node --test devtools/*.test.mjs devtools/webtest.mjs
bash devtools/e2e.sh
(cd .. && python3 -m unittest discover -s tests -q)
```

The above use synthetic inputs and local mock services. With a packaged Mac
app, run its native smoke test against a synthetic Ollama server.

```sh
HUMANIZER_NATIVE_EXECUTABLE="$PWD/dist/mac/Humanizer.app/Contents/MacOS/Humanizer" \
  node devtools/native-ui.mjs
```

To launch the editor against a locally managed Ollama instance, follow the
[setup instructions](../README.md). The native app stores its local editor
profile under `~/Library/Application Support/Humanizer Desktop`.
