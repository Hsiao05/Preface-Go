# 序 · Preface Go

Pure-Go, zero-CGO, GPU-rendered Native UI rewrite of [Preface](https://github.com/Hsiao05/Preface) built with [MyGo](https://github.com/egoist/mygo) (`v1.0.0-beta.16`).

## Highlights

- **Ultra-low footprint**: Single pure-Go binary with zero WebView / zero Chromium / zero Node.js runtime.
- **Native OS styling**: Adaptive Windows 11 Fluent UI (with Mica backdrop + deep `#141414` dark editor surface) and macOS SwiftUI/HIG styling (with UnderWindow Vibrancy) + Linux support.
- **Full Preface 0.4.0 feature parity**:
  - Local / Web target prompt assembly (`<资料说明>`, `<资料清单>`, `<语料>` random-suffix protection)
  - Live `@F1` / `@C1` pill highlighting & broken-ref warning (`ui.TextArea.TextRanges`), inline `@` autocomplete, smart ID reuse
  - Multi-turn streaming LLM optimizer (OpenAI-compatible & Anthropic, reasoning-content filtering, 404 `/v1` retry, prefix-cached clarify & mode switch, auto `@ref` remedy)
  - `/command` preservation & protected-token confirmation for Tidy, Polish Expression, and Translate
  - My Prompt Library (Reference & Full Template snapshots + AI title)
  - Zero-CGO in-memory 16kHz WAV voice recording (`mygo/plugins/audiocapture`) + 25MB audio file transcription
  - Global shortcut (with fallback chain), system tray, outbound file drag-out (`transfer.FileData`), OS credential store (`mygo.Secrets`), bilingual UI (`zh` / `en`), and 1-click import from Electron Preface data directory.

## Development & Build

Requires Go 1.27+.

```bash
# Run all unit & headless Native UI tests
go test ./...

# Run in isolated dev mode (uses preface-go-dev data directory)
PREFACE_GO_DEV=1 go run .

# Build native Windows binary (no console window)
go build -ldflags="-s -w -H=windowsgui" -o build/preface-go.exe .

# Cross-compile for macOS / Linux (CGO_ENABLED=0)
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w" -o build/preface-go-darwin-arm64 .
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -ldflags="-s -w" -o build/preface-go-linux-amd64 .
```
