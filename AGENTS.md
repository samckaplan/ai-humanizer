# AI Humanizer

- Release builds use fixed publisher-provided Humanizer presets on loopback
  Ollama with cloud features disabled. The historical compatibility harness is
  enabled at compile time for mock tests.
- Use synthetic responses or the provided fake services for QA. Ask before
  running or downloading real models on a user's computer.
- Keep model weights, credentials, private drafts, logs, and installers out of
  source commits. Preserve attribution in LICENSE, NOTICE, and font licenses.
- Run the Go race suite, Go vet, Node tests, and mock service E2E before changing
  inference or packaging. When packaging a Mac build, verify the mounted DMG
  signature and run native smoke tests against a mocked Ollama server.
