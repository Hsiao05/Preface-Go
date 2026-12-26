# 序 · Preface Go

> 📖 **[User &amp; Feature Guide](docs/GUIDE.en.md)** | **[中文指南](docs/GUIDE.zh-CN.md)** 

Pure-Go, zero-CGO, GPU-rendered Native UI rewrite of [Preface](https://github.com/Hsiao05/Preface) built with [MyGo](https://github.com/egoist/mygo) (`v1.0.0-beta.16`).

<img width="2940" height="1076" alt="preface go" src="https://github.com/user-attachments/assets/fa1e9bf9-77f0-4256-931b-bcd7ae104cdc" />

## Highlights

- **Ultra-low footprint**: ~20 MB single pure-Go binary with zero WebView / zero Chromium / zero Node.js runtime.
- **Native OS styling**: Adaptive Windows 11 Fluent UI (with Mica backdrop + deep `#141414` dark editor surface), macOS HIG styling (with UnderWindow Vibrancy & `⌘`/`⌥` shortcut display), and Linux support.
- **Complete prompt & text workflow**:
  - **Local Agent & Web Chat/Work prompt assembly**: Dynamic `<资料说明>` legend, `<资料清单>` (files, **whole folders in Local Agent mode**, and corpora), `<语料>` random-suffix injection guard, and pre-copy checks.
  - **Smart drag-and-drop & live `@` references**: Inline `@` autocomplete without needing a preceding space, live `@F1`/`@C1` pill highlighting, dual-zone drag overlays with a **GPU radial spotlight cutout** around the mouse cursor, prominent glowing drop caret, configurable drop-at-pointer vs. caret mode, and duplicate file feedback.
  - **Multi-turn streaming optimization**: OpenAI-compatible & Anthropic providers with 9 built-in text presets (`DeepSeek`, `MiniMax`, `Kimi`, `GLM`, `GPT`, `Claude`, `Gemini`, `OpenRouter`, `Custom`), fullscreen single-column clarification overlay, live `Markdown | Auto | Simple` result mode switching, custom styles, and `/command` preservation.
  - **Unified Organize & Smart Text Cleanup**: Tab-aware **Organize (`整理表达`)** and **Clean Text (`文本清洗`)** supporting webpage denoising, AI chat turn reconstruction, social-media RFC 8259 nested JSON parsing, and interactive CSV/table format conversion.
  - **Bilingual UI & Translation**: Floating `Translate to {lang}` button on both Original and Result tabs with 8 preset languages + custom language support.
  - **My Prompt Library**: Reusable prompts in Reference or Full Template mode with AI title generation.
  - **Zero-CGO voice & audio**: In-memory 16 kHz WAV mic recording (`mygo/plugins/audiocapture`), 25 MB audio file transcription, and multi-service speech capsules.
  - **Thoughtful desktop polish**: Keyboard-captured global shortcut, 70%–150% lossless UI zoom, system font picker & font size, color/black/white knocked-out tray/menu-bar icons, draft history retention settings, auto-save settings with per-field reset-to-default buttons, responsive small-window dialogs, and OS keychain secret storage.

## Documentation

- [English User &amp; Feature Guide](docs/GUIDE.en.md) — Complete feature overview, workflows, settings reference, and FAQ
- [中文指南](docs/GUIDE.zh-CN.md) — 完整功能介绍、操作流程、设置说明与常见问题

## Development & Build

Requires Go 1.27+.

```bash
# Run all unit & headless Native UI tests
go test ./...

# Run in isolated dev mode (uses preface-go-dev data directory)
PREFACE_GO_DEV=1 go run .

# Build native Windows binary (no console window)
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H=windowsgui" -o build/preface-go.exe .

# Cross-compile for macOS / Linux (CGO_ENABLED=0)
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w" -o build/preface-go-darwin-arm64 .
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -ldflags="-s -w" -o build/preface-go-linux-amd64 .

# Package installers with MyGo CLI (embeds Windows .exe icon & builds .deb / .dmg)
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build -platform windows/amd64
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build -platform linux/amd64
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 build -platform darwin/universal
```
