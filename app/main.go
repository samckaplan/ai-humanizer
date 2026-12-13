// Humanizer serves its native editor and local Ollama integration.
package main

import (
	"embed"
	"io/fs"
	"os"

	"github.com/sgaofen/humanizer/app/internal/launcher"
)

//go:embed web
var webFS embed.FS

//go:embed config/default.json
var defaultConfig []byte

// 构建时用 -ldflags "-X main.version=..." 覆盖。
var version = "dev"

// Only the historical upstream compatibility harness builds with this override.
var legacyQA = ""

func main() {
	web, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	os.Exit(launcher.Main(launcher.Options{
		Web:           web,
		DefaultConfig: defaultConfig,
		Version:       version,
		OllamaOnly:    legacyQA != "1",
		Args:          os.Args[1:],
	}))
}
