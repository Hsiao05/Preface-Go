package core

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// APIFormat specifies the wire protocol of an LLM provider.
type APIFormat string

const (
	FormatOpenAI    APIFormat = "openai"
	FormatAnthropic APIFormat = "anthropic"
)

var (
	trailingSlashRe   = regexp.MustCompile(`/+$`)
	vVersionSuffixRe  = regexp.MustCompile(`/v\d+$`)
	senseVoiceTagRe   = regexp.MustCompile(`<\|[^|]*\|>`)
	bracketTagRe      = regexp.MustCompile(`(?i)\[(?:laughter|applause|music|noise|speech|silence|NEUTRAL|HAPPY|SAD|ANGRY|EMO_UNKNOWN)\]`)
	multiSpaceRe      = regexp.MustCompile(`[ \t]+`)
	multiNewlineRe    = regexp.MustCompile(`\n{3,}`)
)

// NormalizeBaseURL trims slashes and redundant endpoint suffixes.
func NormalizeBaseURL(raw string, format APIFormat) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ""
	}
	u = trailingSlashRe.ReplaceAllString(u, "")
	if format == FormatOpenAI {
		u = strings.TrimSuffix(u, "/chat/completions")
		u = strings.TrimSuffix(u, "/completions")
		return trailingSlashRe.ReplaceAllString(u, "")
	}
	u = strings.TrimSuffix(u, "/v1/messages")
	u = strings.TrimSuffix(u, "/messages")
	return trailingSlashRe.ReplaceAllString(u, "")
}

// ChatEndpoint returns the chat completion endpoint URL.
func ChatEndpoint(baseURL string, format APIFormat) string {
	base := NormalizeBaseURL(baseURL, format)
	if format == FormatOpenAI {
		return base + "/chat/completions"
	}
	if strings.HasSuffix(base, "/v1") {
		return base + "/messages"
	}
	return base + "/v1/messages"
}

// ModelsEndpoint returns the model listing endpoint URL.
func ModelsEndpoint(baseURL string, format APIFormat) string {
	base := NormalizeBaseURL(baseURL, format)
	if format == FormatOpenAI {
		return base + "/models"
	}
	if strings.HasSuffix(base, "/v1") {
		return base + "/models"
	}
	return base + "/v1/models"
}

// SuggestV1Retry appends /v1 on OpenAI 404 when no version suffix is present.
func SuggestV1Retry(baseURL string, format APIFormat) (string, bool) {
	base := NormalizeBaseURL(baseURL, format)
	if format != FormatOpenAI || vVersionSuffixRe.MatchString(base) {
		return base, false
	}
	return base + "/v1", true
}

// HostOf extracts host for privacy notices.
func HostOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return rawURL
	}
	return u.Host
}

// StreamDelta represents one streamed chunk (ignoring reasoning content).
type StreamDelta struct {
	Text         string
	Reasoning    bool
	FinishReason string
}

// UsageInfo holds raw token counters from provider responses.
type UsageInfo struct {
	Input  int
	Output int
	Cached int
}

// ParseOpenAILine parses one OpenAI-compatible SSE data line.
func ParseOpenAILine(data string) (*StreamDelta, *UsageInfo) {
	if data == "" || data == "[DONE]" {
		return nil, nil
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(data), &obj); err != nil {
		return nil, nil
	}
	usage := ParseOpenAIUsage(obj)

	choices, ok := obj["choices"].([]any)
	if !ok || len(choices) == 0 {
		return nil, usage
	}
	choice, ok := choices[0].(map[string]any)
	if !ok {
		return nil, usage
	}
	finishReason, _ := choice["finish_reason"].(string)
	delta, ok := choice["delta"].(map[string]any)
	if !ok {
		if finishReason != "" {
			return &StreamDelta{FinishReason: finishReason}, usage
		}
		return nil, usage
	}

	if rc, _ := delta["reasoning_content"].(string); rc != "" {
		return &StreamDelta{Reasoning: true, FinishReason: finishReason}, usage
	}
	if content, _ := delta["content"].(string); content != "" {
		return &StreamDelta{Text: content, FinishReason: finishReason}, usage
	}
	if finishReason != "" {
		return &StreamDelta{FinishReason: finishReason}, usage
	}
	return nil, usage
}

// ParseOpenAIUsage extracts prompt/completion/cached token counts.
func ParseOpenAIUsage(obj map[string]any) *UsageInfo {
	u, ok := obj["usage"].(map[string]any)
	if !ok {
		return nil
	}
	in := intFromAny(u["prompt_tokens"])
	out := intFromAny(u["completion_tokens"])
	cached := 0
	if details, ok := u["prompt_tokens_details"].(map[string]any); ok {
		cached = intFromAny(details["cached_tokens"])
	}
	if in == 0 && out == 0 {
		return nil
	}
	return &UsageInfo{Input: in, Output: out, Cached: cached}
}

// AnthropicEvent holds parsed delta and/or partial usage from one Anthropic SSE line.
type AnthropicEvent struct {
	Delta     *StreamDelta
	HasInput  bool
	Input     int
	HasOutput bool
	Output    int
	HasCached bool
	Cached    int
}

// ParseAnthropicLine parses one Anthropic SSE data JSON payload.
func ParseAnthropicLine(data string) *AnthropicEvent {
	if data == "" {
		return nil
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(data), &obj); err != nil {
		return nil
	}
	typ, _ := obj["type"].(string)
	switch typ {
	case "message_start":
		msg, ok := obj["message"].(map[string]any)
		if !ok {
			return nil
		}
		u, ok := msg["usage"].(map[string]any)
		if !ok {
			return nil
		}
		ev := &AnthropicEvent{}
		if _, ok := u["input_tokens"]; ok {
			ev.HasInput = true
			ev.Input = intFromAny(u["input_tokens"])
		}
		if _, ok := u["cache_read_input_tokens"]; ok {
			ev.HasCached = true
			ev.Cached = intFromAny(u["cache_read_input_tokens"])
		}
		return ev
	case "message_delta":
		ev := &AnthropicEvent{}
		hasAny := false
		if u, ok := obj["usage"].(map[string]any); ok {
			if _, ok := u["output_tokens"]; ok {
				ev.HasOutput = true
				ev.Output = intFromAny(u["output_tokens"])
				hasAny = true
			}
		}
		if d, ok := obj["delta"].(map[string]any); ok {
			if sr, _ := d["stop_reason"].(string); sr != "" {
				fr := sr
				if sr == "max_tokens" {
					fr = "length"
				}
				ev.Delta = &StreamDelta{FinishReason: fr}
				hasAny = true
			}
		}
		if !hasAny {
			return nil
		}
		return ev
	case "content_block_start":
		if blk, ok := obj["content_block"].(map[string]any); ok {
			if bt, _ := blk["type"].(string); bt == "thinking" || bt == "redacted_thinking" {
				return &AnthropicEvent{Delta: &StreamDelta{Reasoning: true}}
			}
		}
	case "content_block_delta":
		if d, ok := obj["delta"].(map[string]any); ok {
			dt, _ := d["type"].(string)
			if dt == "thinking_delta" {
				return &AnthropicEvent{Delta: &StreamDelta{Reasoning: true}}
			}
			if dt == "text_delta" {
				if txt, _ := d["text"].(string); txt != "" {
					return &AnthropicEvent{Delta: &StreamDelta{Text: txt}}
				}
			}
		}
	}
	return nil
}

// SSEBuffer splits arbitrary stream chunks into SSE "data:" payloads.
type SSEBuffer struct {
	buf string
}

func (s *SSEBuffer) Push(chunk string) []string {
	s.buf += chunk
	lines := strings.Split(s.buf, "\n")
	s.buf = lines[len(lines)-1]
	lines = lines[:len(lines)-1]
	var out []string
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if !strings.HasPrefix(t, "data:") {
			continue
		}
		if payload := strings.TrimSpace(t[5:]); payload != "" {
			out = append(out, payload)
		}
	}
	return out
}

func (s *SSEBuffer) Flush() []string {
	rest := strings.TrimSpace(s.buf)
	s.buf = ""
	if !strings.HasPrefix(rest, "data:") {
		return nil
	}
	if payload := strings.TrimSpace(rest[5:]); payload != "" {
		return []string{payload}
	}
	return nil
}

func intFromAny(v any) int {
	if f, ok := v.(float64); ok {
		return int(f)
	}
	return 0
}

// TextModelPreset defines a built-in LLM provider preset.
type TextModelPreset struct {
	ID      string
	Name    string
	Format  APIFormat
	BaseURL string
	Model   string
}

var TextModelPresets = []TextModelPreset{
	{ID: "deepseek", Name: "DeepSeek", Format: FormatOpenAI, BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-chat"},
	{ID: "minimax", Name: "MiniMax", Format: FormatOpenAI, BaseURL: "https://api.minimax.chat/v1", Model: "MiniMax-M2.5"},
	{ID: "kimi", Name: "Kimi", Format: FormatOpenAI, BaseURL: "https://api.moonshot.cn/v1", Model: "kimi-k2-0711-preview"},
	{ID: "glm", Name: "GLM", Format: FormatOpenAI, BaseURL: "https://open.bigmodel.cn/api/paas/v4", Model: "glm-4.5"},
	{ID: "gpt", Name: "GPT", Format: FormatOpenAI, BaseURL: "https://api.openai.com/v1", Model: "gpt-4.1-mini"},
	{ID: "claude", Name: "Claude", Format: FormatAnthropic, BaseURL: "https://api.anthropic.com/v1", Model: "claude-sonnet-4-20250514"},
	{ID: "gemini", Name: "Gemini", Format: FormatOpenAI, BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai", Model: "gemini-2.5-flash"},
	{ID: "openrouter", Name: "OpenRouter", Format: FormatOpenAI, BaseURL: "https://openrouter.ai/api/v1", Model: "openai/gpt-4.1-mini"},
	{ID: "custom", Name: "自定义", Format: FormatOpenAI, BaseURL: "", Model: ""},
}

// MatchTextModelPreset returns the preset ID matching baseURL and format, or "custom".
func MatchTextModelPreset(baseURL string, format APIFormat) string {
	norm := strings.ToLower(NormalizeBaseURL(baseURL, format))
	if norm == "" {
		return "custom"
	}
	for _, p := range TextModelPresets {
		if p.ID == "custom" {
			continue
		}
		if p.Format == format && strings.ToLower(NormalizeBaseURL(p.BaseURL, p.Format)) == norm {
			return p.ID
		}
	}
	return "custom"
}

// FormatShortcutLabel formats a canonical accelerator (e.g. "CommandOrControl+Alt+X")
// into a platform-aware human-readable label (Option/Command on macOS, Alt/Ctrl on Windows/Linux).
func FormatShortcutLabel(accelerator, goos, lang string) string {
	acc := strings.TrimSpace(accelerator)
	if acc == "" {
		return ""
	}
	isMac := goos == "darwin"
	isWin := goos == "windows"
	parts := strings.Split(acc, "+")
	out := make([]string, 0, len(parts))
	for _, raw := range parts {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		switch strings.ToLower(p) {
		case "commandorcontrol", "cmdorctrl":
			if isMac {
				out = append(out, "⌘ Command")
			} else {
				out = append(out, "Ctrl")
			}
		case "command", "cmd":
			if isMac {
				out = append(out, "⌘ Command")
			} else {
				out = append(out, "Ctrl")
			}
		case "control", "ctrl":
			if isMac {
				out = append(out, "⌃ Control")
			} else {
				out = append(out, "Ctrl")
			}
		case "alt", "option":
			if isMac {
				out = append(out, "⌥ Option")
			} else {
				out = append(out, "Alt")
			}
		case "shift":
			if isMac {
				out = append(out, "⇧ Shift")
			} else {
				out = append(out, "Shift")
			}
		case "super", "meta":
			if isMac {
				out = append(out, "⌘ Command")
			} else if isWin {
				out = append(out, "Win")
			} else {
				out = append(out, "Super")
			}
		case "space":
			if lang == "en" {
				out = append(out, "Space")
			} else {
				out = append(out, "空格")
			}
		case "return", "enter":
			if lang == "en" {
				out = append(out, "Enter")
			} else {
				out = append(out, "回车")
			}
		case "escape", "esc":
			out = append(out, "Esc")
		case "plus":
			out = append(out, "+")
		default:
			if len(p) == 1 {
				out = append(out, strings.ToUpper(p))
			} else {
				out = append(out, p)
			}
		}
	}
	return strings.Join(out, " + ")
}

// FormatMenuShortcutLabel formats an accelerator concisely for tray/menu-bar items
// (e.g. "⌘ + ⌥ + X" on macOS, "Ctrl + Alt + X" on Windows/Linux).
func FormatMenuShortcutLabel(accelerator, goos, lang string) string {
	acc := strings.TrimSpace(accelerator)
	if acc == "" {
		return ""
	}
	if goos != "darwin" {
		return FormatShortcutLabel(acc, goos, lang)
	}
	parts := strings.Split(acc, "+")
	out := make([]string, 0, len(parts))
	for _, raw := range parts {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		switch strings.ToLower(p) {
		case "commandorcontrol", "cmdorctrl", "command", "cmd", "super", "meta":
			out = append(out, "⌘")
		case "control", "ctrl":
			out = append(out, "⌃")
		case "alt", "option":
			out = append(out, "⌥")
		case "shift":
			out = append(out, "⇧")
		case "space":
			if lang == "en" {
				out = append(out, "Space")
			} else {
				out = append(out, "空格")
			}
		case "return", "enter":
			out = append(out, "↩")
		case "escape", "esc":
			out = append(out, "Esc")
		case "plus":
			out = append(out, "+")
		default:
			if len(p) == 1 {
				out = append(out, strings.ToUpper(p))
			} else {
				out = append(out, p)
			}
		}
	}
	return strings.Join(out, " + ")
}

// SpeechPreset defines a built-in STT provider preset.
type SpeechPreset struct {
	ID      string
	NameZh  string
	NameEn  string
	BaseURL string
	Model   string
	APIType string // "transcriptions" | "chat-audio"
}

var SpeechPresets = []SpeechPreset{
	{
		ID:      "siliconflow",
		NameZh:  "硅基流动（免费）",
		NameEn:  "SiliconFlow (Free)",
		BaseURL: "https://api.siliconflow.cn/v1",
		Model:   "FunAudioLLM/SenseVoiceSmall",
		APIType: "transcriptions",
	},
	{
		ID:      "dashscope",
		NameZh:  "阿里云百炼",
		NameEn:  "Alibaba DashScope",
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		Model:   "qwen3-asr-flash",
		APIType: "chat-audio",
	},
	{
		ID:      "groq",
		NameZh:  "Groq",
		NameEn:  "Groq",
		BaseURL: "https://api.groq.com/openai/v1",
		Model:   "whisper-large-v3-turbo",
		APIType: "transcriptions",
	},
	{
		ID:      "openai",
		NameZh:  "OpenAI",
		NameEn:  "OpenAI",
		BaseURL: "https://api.openai.com/v1",
		Model:   "gpt-4o-mini-transcribe",
		APIType: "transcriptions",
	},
	{
		ID:      "custom",
		NameZh:  "自定义",
		NameEn:  "Custom",
		BaseURL: "",
		Model:   "",
		APIType: "transcriptions",
	},
}

var audioMimeMap = map[string]string{
	"mp3":  "audio/mpeg",
	"mpga": "audio/mpeg",
	"wav":  "audio/wav",
	"m4a":  "audio/mp4",
	"mp4":  "audio/mp4",
	"aac":  "audio/aac",
	"flac": "audio/flac",
	"ogg":  "audio/ogg",
	"opus": "audio/opus",
	"webm": "audio/webm",
}

// IsAudioFileExt reports whether an extension is directly transcribable.
func IsAudioFileExt(ext string) bool {
	norm := strings.ToLower(strings.TrimPrefix(ext, "."))
	_, ok := audioMimeMap[norm]
	return ok
}

// AudioMimeForExt returns the MIME type for an audio extension.
func AudioMimeForExt(ext string) string {
	norm := strings.ToLower(strings.TrimPrefix(ext, "."))
	if m, ok := audioMimeMap[norm]; ok {
		return m
	}
	return "audio/mpeg"
}

// CleanTranscript strips SenseVoice / ASR emotion/language tags and normalizes whitespace.
func CleanTranscript(raw string) string {
	s := senseVoiceTagRe.ReplaceAllString(raw, "")
	s = bracketTagRe.ReplaceAllString(s, "")
	s = multiSpaceRe.ReplaceAllString(s, " ")
	s = multiNewlineRe.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// EstimateTokens provides a lightweight token estimate (CJK ~1.5 chars/token, ASCII ~4 chars/token).
func EstimateTokens(text string) int {
	if text == "" {
		return 0
	}
	cjk, other := 0, 0
	for _, r := range text {
		if r >= 0x4E00 && r <= 0x9FFF {
			cjk++
		} else {
			other++
		}
	}
	est := int(float64(cjk)*0.7 + float64(other)*0.25 + 0.5)
	if est < 1 {
		return 1
	}
	return est
}

// FormatSize formats byte sizes human-readably.
func FormatSize(bytes int64) string {
	switch {
	case bytes < 1024:
		return fmt.Sprintf("%d B", bytes)
	case bytes < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
	case bytes < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(bytes)/(1024*1024))
	default:
		return fmt.Sprintf("%.2f GB", float64(bytes)/(1024*1024*1024))
	}
}

// CountRunes returns user-visible character count.
func CountRunes(s string) int {
	return utf8.RuneCountInString(s)
}
