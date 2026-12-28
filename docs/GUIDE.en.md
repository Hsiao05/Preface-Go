# Preface Go — User & Feature Guide

**English** | [简体中文指南](GUIDE.zh-CN.md) | [Back to README](../README.md)

> **Turn scattered thoughts, local files, folders, and large text excerpts into clean, structured prompts for any AI Agent — built in pure Go with a GPU-rendered Native UI (~20 MB single binary, zero WebView, Windows / macOS / Linux).**

---

## Contents

1. [What Is Preface Go?](#what-is-preface-go)
2. [What It Does — and Doesn't Do](#what-it-does--and-doesnt-do)
3. [Quick Start](#quick-start)
4. [Workspace Layout & Workflow](#workspace-layout--workflow)
5. [Managing Resources: Files, Folders & Corpora](#managing-resources-files-folders--corpora)
6. [Drag-and-Drop & `@` References](#drag-and-drop---references)
7. [Prompt Assembly & One-Click Copy](#prompt-assembly--one-click-copy)
8. [Prompt Optimization & Fullscreen Clarification](#prompt-optimization--fullscreen-clarification)
9. [Organize Expression](#organize-expression)
10. [Smart Text Cleanup (Webpages, AI Chats, Social JSON & CSV)](#smart-text-cleanup-webpages-ai-chats-social-json--csv)
11. [Translation](#translation)
12. [My Prompt Library](#my-prompt-library)
13. [Voice Input & Audio Transcription](#voice-input--audio-transcription)
14. [Settings (Auto-Save & Per-Field Reset)](#settings-auto-save--per-field-reset)
15. [Keyboard Shortcuts](#keyboard-shortcuts)
16. [Local Data & Privacy](#local-data--privacy)
17. [FAQ](#faq)

---

## What Is Preface Go?

When working with AI Agents every day, the hardest part is rarely the Agent itself — it's **explaining your intent and organizing your reference materials clearly**. You have a goal in mind, several files or a project folder on disk, plus pasted notes or chat excerpts.

**Preface Go** is a pure-Go, zero-CGO Native UI rewrite of [Preface](https://github.com/Hsiao05/Preface) powered by [MyGo](https://github.com/egoist/mygo):

- **Ultra-low footprint**: ~20 MB standalone binary, no Chromium/WebView, no Node.js runtime, dramatically lower RAM usage than Electron.
- **Native OS styling**: Windows 11 Fluent UI (Mica backdrop + deep `#141414` dark editor), macOS HIG (UnderWindow Vibrancy + native `⌘`/`⌥` shortcut display), and Linux support.
- **Always ready in the background**: Toggle instantly with a global shortcut; closing the window hides it to the system tray / menu bar.

---

## What It Does — and Doesn't Do

### Core Capabilities

| Feature | What It Does | Result |
| --- | --- | --- |
| **Resource Registry** | Tracks file paths, local folders, and pasted text blocks | Stable IDs (`@F1`, `@C1`…), live pill highlighting & `@` autocomplete |
| **Prompt Assembly** | Combines resource legend, manifest, corpora, and instructions | Clipboard-ready prompt formatted for Local Agents or Web Chat |
| **Optimize Prompt** | Multi-turn streaming optimizer + fullscreen Q&A + mode/style control | Clear, faithful prompt preserving `/commands` and `@refs` |
| **Organize** | Unified spoken-draft organizer & prose polisher (tab-aware) | Clean, structured prose without inventing new requirements |
| **Clean Text** | Web/chat denoising, social-thread RFC 8259 JSON, CSV/table conversion | Faithful cleaned output streamed to the Result tab |
| **Translate** | Floating bottom-left button on both Original & Result tabs | Accurate translation keeping `/commands`, `@refs`, code & URLs intact |
| **Prompt Library** | Saves reusable instructions for Reference or Full Template use | Cross-draft personal prompt collection |
| **Voice & Audio** | In-memory 16 kHz WAV mic capture & 25 MB audio file transcription | Appends directly to Original or saves as a Corpus |

### Strict Boundaries

- **Does not read document contents by default**: For documents, code files, and folders, Preface Go records metadata and paths only, letting your Local Agent read the originals. Only two **explicitly triggered** actions read file bytes read-only:
  1. Clicking **Start Transcription** on an attached audio file (up to 25 MB, streamed directly without temp copies);
  2. Clicking **Clean Text** when a `.csv` / `.tsv` / `.txt` / `.md` / `.json` / `.log` file is attached (reads at most the first 200 KB safely on a UTF-8 boundary).
- **Nothing leaves your machine automatically**: Network calls happen only when you click Optimize, Organize, Clean Text, Translate, Voice, or Transcribe, and go directly to the provider you configured.
- **Never clicks Send for you**: Everything goes to your clipboard; you choose where to paste it.

---

## Quick Start

### 1. Install & Launch

- **Windows**: Run the standalone `preface-go.exe` (or installer).
- **macOS**:
  - From a `.dmg` disk image (built automatically via GitHub Actions on macOS), open the `.dmg` and drag **Preface Go.app** into `Applications`.
  - From the Universal `.app.zip` (Apple Silicon + Intel), unzip and move `Preface Go.app` to `Applications`. If macOS Gatekeeper blocks the first launch, run once in Terminal:
    ```bash
    xattr -dr com.apple.quarantine "/Applications/Preface Go.app"
    ```
- **Linux (Debian / Ubuntu)**: Install the `.deb` package, then launch from your application menu or terminal:
  ```bash
  sudo apt install ./preface-go_0.5.4_amd64.deb
  preface-go
  ```
- Summon or hide the window anytime with the global shortcut:
  - Windows / Linux: **`Ctrl + Alt + X`** (default)
  - macOS: **`⌘ Command + ⌥ Option + X`** (default)
- Closing the window (`×`) hides it to the system tray / menu bar. Right-click the tray icon and choose **Quit** to exit completely.

### 2. Configure a Text Model

Click the gear icon in the top-right corner and open **Settings → Text Models**:

1. Click **`+ Add Profile`** (saved configurations appear as clickable capsules to the right for quick switching or deletion).
2. Pick a **Provider Preset**: **DeepSeek, MiniMax, Kimi, GLM, GPT, Claude, Gemini, OpenRouter**, or **Custom** — this auto-fills API format (OpenAI-compatible / Anthropic), Base URL, and a recommended model name.
3. Paste your **API Key** (encrypted in your OS keychain; never written to JSON).
4. Changes **auto-save** immediately. Click **Test Connection** to verify connectivity.

> **Tip**: Prefer standard chat models (e.g. `deepseek-chat`, `gpt-4.1-mini`) over heavy reasoning models so token budgets are not consumed by internal reasoning traces.

---

## Workspace Layout & Workflow

The window is divided into four horizontal bands:

1. **Top Bar**: Left: `Add Files`, `Add Folder` (shown only in Local Agent mode), `Paste Corpus`. Right: `Target` (`Local Agent` / `Web Chat / Work`), `Pin`, `Settings`.
2. **Resource Bar**: Chips for attached files, folders, and corpora. Click **`@`** to insert a reference at the active cursor, click the ID (`F1`/`C1`) or title to edit notes/permissions/content, or drag chips directly into the editor.
3. **Editor Area**: `Original` / `Result` tabs, active Prompt Library pill, and right-aligned `Clear` (turns into a 10-second `Undo (Ns)` countdown after clearing). Floating bottom-left `Translate to {lang}` button on both tabs, plus a bottom-right circular microphone button on `Original`.
4. **Bottom Bar (2 rows)**:
   - **Row 1**: Left-aligned `Prompts` | mathematically centered `[ Markdown | Auto | Simple ]` slider | right-aligned `Style` (up-down double-chevron selector).
   - **Row 2**: Left-aligned `Organize` and `Clean Text` | right-aligned character/status readout, `Optimize`, and `Copy Now`.

Typical workflow:

```text
① Attach files / folders / corpora → ② Write intent (type @ or drag refs) → ③ Organize / Clean / Optimize → ④ Copy Now → ⑤ Paste into Agent
```

---

## Managing Resources: Files, Folders & Corpora

| Resource | ID | Stored Metadata | Copied Prompt Format | Best For |
| --- | --- | --- | --- | --- |
| **File** | `@F1`, `@F2`… | Name, path, size, mtime, permission, note | Local: absolute path; Web: attachment manifest + drag-out list | Docs, spreadsheets, PDFs, source files |
| **Folder** | `@F1`, `@F2`… | Name, directory path, permission, note | **Local Agent only** (`<文件夹 .../>`) | Entire project repositories or directories |
| **Corpus** | `@C1`, `@C2`… | Title, full text, char count | Inlined inside `<语料>` block (with random closing-tag suffix protection) | Chat logs, pasted articles, meeting notes |

- **Smart ID Reuse**: Deleting `@F1` allows reusing `F1` only when `@F1` is no longer referenced in your text — preventing accidental misdirection of stale references.
- **10-Second Undo Clear**: Clearing resets content while keeping Target, Mode, and Style. Click `Undo (Ns)` within 10 seconds to restore immediately, or recover anytime from **Settings → History**.

---

## Drag-and-Drop & `@` References

### Inline `@` Autocomplete

- Type **`@`** anywhere in Original text — **no preceding space required** (automatically ignores ASCII email prefixes like `user@`).
- The popup floats near your caret and supports `↑` / `↓`, `Enter` / `Tab`, and `Esc`.
- Valid `@F1`/`@C1` tokens render as accented pills; broken references render with a warning border.

### Dual-Zone Drag Overlays & Prominent Drop Caret

- **Dragging external files/folders into the window**:
  - Over the **editor**: a GPU radial-gradient translucent overlay opens a **clear spotlight window around your mouse pointer** so text under your cursor remains crisp, paired with a high-visibility glowing caret bar (target-line highlight + glow halo + 3 px accent bar + top pin head) and a cursor-dodging hint pill (`Drop to insert into text as @ref`).
  - Simultaneously, the **surrounding non-editor regions** (Top Bar, Resource Bar, Bottom Bar) display a translucent overlay with `Drop here: add to file list` so you always see you can drop outside the editor to add to the list only.
  - Over **non-editor regions**: highlights the drop zone with `Drop to add to file list`.
- **Configurable Drop Position**: Switch between **At Mouse Drop Point (default)** and **At Current Cursor** in **Settings → General → Drop Insert Position**.
- **Duplicate File Feedback**:
  - Dropped outside the editor: skips duplicating and displays a notice showing the existing `@ID`.
  - Dropped directly into the editor: keeps a single entry in the list, inserts the existing `@ID` right at the drop point, and displays a confirmation notice.
- Works on both **Original** and **Result (raw edit mode)** tabs.

---

## Prompt Assembly & One-Click Copy

Clicking **`Copy Now`** (`Ctrl/Cmd + Shift + C`) assembles the active tab into your clipboard:

1. **Dynamic Resource Legend**: Omitted entirely when no resources are attached; mentions `@F` (files/folders) and/or `@C` (corpora) only for attached types.
2. **Fixed Context-First Order**: `<资料说明>` → `<资料清单>` → `<语料>` blocks → Body.
3. **Target-Aware**:
   - **Local Agent**: Emits absolute local paths for files and folders.
   - **Web Chat / Work**: Marks files as attachments and opens a drag-out upload sheet so you can drag files directly into your browser chat window.
4. **Pre-Copy Checks**: Warns on broken `@refs`, unreferenced resources (option to include all or skip unreferenced), missing files on disk, length threshold, duplicate web filenames, and folders in Web mode.
5. **Adaptive Primary Emphasis**: On `Original`, **Optimize** is the blue primary button; on `Result`, **Copy Now** becomes the blue primary button while **Optimize** steps back to a neutral button.

---

## Prompt Optimization & Fullscreen Clarification

Click **`Optimize`** (`Ctrl/Cmd + Enter`) to stream an optimized prompt into the `Result` tab:

- **Two-Step When Needed**: Clear requests stream straight to `Result`. Ambiguous requests open a **fullscreen clarification overlay**:
  - Question cards expand dynamically to fit content; options are stacked **one per line** with clear radio rings.
  - Each question offers direct choices, **Let AI decide**, or **Write my own answer**.
  - Includes collapsible **Correct Intent** at the top and **Skip & Optimize / Cancel / Continue** at the bottom.
- **Live Mode Switching**: After optimization finishes, clicking **`Markdown`** or **`Simple`** in the bottom segmented bar immediately switches the result via prefix-cached follow-up while preserving your mode setting.
- **Direct Editing & Preview**: Optimized and cleaned results open directly in editable mode (with live `@ref` highlighting and auto-save); toggle rendered Markdown preview anytime from the top-right toolbar, inspect token/cache usage, and verify `/command` preservation.

---

## Organize Expression

**`Organize`** (bottom-left) merges the former Tidy and Polish tools into a single faithful cleanup action:

- Removes filler words and redundancy, fixes obvious grammar/typos, organizes scattered bullet thoughts into clean `1. 2. 3.` sequences while preserving existing structure, never invents new content, and flags contradictions.
- **Tab-Aware**:
  - On **Original**: organizes `Original` in-place.
  - On **Result** (when non-empty): organizes `Result` in-place without touching `Original`.
- Runs protected-token verification on `/commands` and `@refs` before replacing text.

---

## Smart Text Cleanup (Webpages, AI Chats, Social JSON & CSV)

**`Clean Text`** (next to `Organize`) handles messy raw pastes and structured research data:

- **Faithful Mechanical & Webpage Restoration**: Strips navigation bars, login/search/share chrome, recommendation cards, cookie banners, and footers while preserving titles, authors, dates, body text, and real bibliographies.
- **AI Chat Transcript Reconstruction**: Removes sidebar histories and transient `Searching...` lines from ChatGPT / Claude / DeepSeek / Gemini copies, cleanly separates `**用户：**` / `**AI：**` turns chronologically, and labels substantive visible reasoning blocks separately.
- **Social Media Posts & Comments (RFC 8259 JSON)**: Preserves verbatim wording, typos, expressive punctuation, emojis, and platform sticker tags (e.g. `[笑哭R]`), removes UI clutter (`展开更多回复`, etc.), resolves L1/L2 reply chains (`parent_l1_id`, `reply_to_user`, `reply_to_id`), normalizes likes, reports counts and `ambiguous_ids`, and outputs strict RFC 8259 JSON when requested.
- **Messy CSV / TSV / Tables**: Automatically detects tabular text or reads attached `.csv`/`.tsv` files (up to 200 KB) and uses the fullscreen clarification panel to ask your preferred output format (**JSON / Markdown / CSV / Plain Text**) and condensation level.
- **Tab-Aware & Non-Destructive**: Cleans `Original` + corpora/files when on `Original`, or cleans `Result` directly when on `Result`; always streams output into the **Result** tab (auto-switching to raw view for bare JSON).

---

## Translation

- Floating bottom-left **`Translate to {lang}`** button on both **Original** and **Result** tabs.
- Choose from 8 preset target languages (English, French, German, Spanish, Portuguese, Japanese, Korean, Italian) or select **Custom language** in **Settings → General**.
- Preserves `/commands`, `@refs`, code blocks, URLs, and proper nouns with confirmation if protected tokens change.

---

## My Prompt Library

Click **`Prompts`** (bottom row 1, left-aligned, or `Ctrl/Cmd + L`) to store reusable instructions independent of drafts:

- Search, create, edit (auto-saved), delete, or generate task-focused titles with **AI Title**.
- Attach to the current optimization as **Reference** (structure & tone only) or **Full Template** (keeps template sections and wording verbatim).

---

## Voice Input & Audio Transcription

- **Live Mic Recording**: Click the circular microphone button on `Original` for zero-CGO in-memory 16 kHz WAV recording (never written to disk); click again to transcribe and append.
- **Audio File Transcription**: Drop `.mp3`, `.wav`, `.m4a`, `.aac`, `.flac`, `.ogg`, `.opus`, or `.webm` files (up to 25 MB) into the Resource Bar and click the transcribe icon to edit and save as Corpus or append to Original.
- **Speech Models**: Manage multiple STT profiles as capsules in **Settings → Speech Models** with presets for **SiliconFlow (Free SenseVoiceSmall), Alibaba DashScope, Groq, OpenAI**, and **Custom**.

---

## Settings (Auto-Save & Per-Field Reset)

All settings **auto-save** and scale responsively down to the minimum window size (`640×520`) and up to `150%` UI zoom. Any modified option displays a small refresh icon on the right with tooltip **Reset to default**.

- **General**: UI Language (`zh` / `en`), Appearance (`System` / `Light` / `Dark`), Tray / Menu Bar Icon (**Auto Monochrome** matching macOS menu bar via native Template Image or Windows/Linux taskbar darkness, plus **Color / Monochrome Black / Monochrome White**; tray menu displays current shortcut next to Show / Hide Window), macOS **Hide Dock Icon When Window Hidden** toggle (off by default; clicking Dock icon reopens hidden window), keyboard-captured Global Shortcut (platform-aware display), UI Zoom (`70%–150%`), system-installed Font Family & Font Size (`11–22 px`), Translation Target (+ custom language), Drop Insert Position, Corpus Info level, Max Clarify Questions (`0–5`), Launch at Login, Always on Top, Show Token Usage.
- **Text Models**: 9 provider presets + service capsules + Temperature (default `0.3`, range `0–2`), Max Tokens (default `4096`, range `256–128000`), Timeout in seconds (default `120 s`, range `10–600 s`, each with per-field reset-to-default) + connection test.
- **Speech Models**: 5 STT presets + service capsules.
- **Prompts & Styles**: Customize built-in prompt blocks (`Output Protocol` locked), independent templates (including `Organize` and `Clean Text`), and styles; create, duplicate, rename, and delete custom styles with `---`-separated style samples.
- **History**: Automatic snapshots on clear/copy with configurable **Retention Duration** (10 min – 24 hr, or Never delete), instant pruning, restore, and clear-all.
- **About**: Version, data directory, and engine details.

---

## Keyboard Shortcuts

| Action | Windows / Linux | macOS |
| --- | --- | --- |
| Show / Hide Window (Global) | `Ctrl + Alt + X` (customizable) | `⌘ + ⌥ + X` (customizable) |
| Optimize Prompt | `Ctrl + Enter` | `⌘ + Enter` |
| Copy Now | `Ctrl + Shift + C` | `⌘ + ⇧ + C` |
| Open Settings | `Ctrl + ,` | `⌘ + ,` |
| Open Prompt Library | `Ctrl + L` | `⌘ + L` |
| Zoom In / Out / Reset | `Ctrl + =` / `Ctrl + -` / `Ctrl + 0` | `⌘ + =` / `⌘ + -` / `⌘ + 0` |
| `@` Autocomplete | `↑` `↓` / `Enter` `Tab` / `Esc` | `↑` `↓` / `Enter` `Tab` / `Esc` |

---

## Local Data & Privacy

All configuration and drafts are stored locally in an isolated directory (separate from Electron Preface):

- **Windows**: `%APPDATA%\preface-go\`
- **macOS**: `~/Library/Application Support/preface-go/`
- **Linux**: `~/.config/preface-go/`
- **Dev mode** (`PREFACE_GO_DEV=1`): isolated `preface-go-dev` directory & lock.

API keys for both Text Models and Speech Models are stored encrypted in the OS keychain (Windows Credential Manager / macOS Keychain / Linux Secret Service) and never written to JSON files.

---

## FAQ

<details>
<summary><b>1. Why is "Add Folder" hidden in Web Chat / Work mode?</b></summary>

Browser chat interfaces generally cannot upload an entire local directory directly, so folder upload is enabled exclusively in **Local Agent** mode. If you attach a folder and switch to Web mode later, Pre-Copy Check warns you before copying.

</details>

<details>
<summary><b>2. Why did optimization return empty or truncated output?</b></summary>

Reasoning models (such as `deepseek-reasoner`) can exhaust the output token budget on internal thinking traces. Switch to a standard chat model (e.g., `deepseek-chat`, `gpt-4.1-mini`, `claude-sonnet-4`).

</details>

<details>
<summary><b>3. How do I migrate settings to a new computer?</b></summary>

Copy your `preface-go` data directory to the new machine. Because API keys are encrypted per OS account keychain, simply re-enter your API keys once in Settings; all drafts, Prompt Library items, custom styles, and history snapshots transfer intact.

</details>
