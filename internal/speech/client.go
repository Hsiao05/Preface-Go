package speech

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"

	"preface-go/internal/core"
	"preface-go/internal/store"
)

// Client calls OpenAI-style /audio/transcriptions or chat-audio /chat/completions endpoints.
type Client struct {
	HTTP *http.Client
}

func NewClient() *Client {
	return &Client{
		HTTP: &http.Client{
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
			},
		},
	}
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// Transcribe sends raw audio bytes to the configured STT endpoint and returns cleaned text.
func (c *Client) Transcribe(ctx context.Context, audioBytes []byte, cfg store.SpeechSettings, apiKey, mimeType, filename string) (string, error) {
	if len(audioBytes) == 0 {
		return "", errors.New("empty audio")
	}
	if mimeType == "" {
		mimeType = "audio/wav"
	}
	if filename == "" {
		filename = "audio.wav"
	}
	if cfg.APIType == "chat-audio" {
		return c.transcribeChatAudio(ctx, audioBytes, cfg, apiKey, mimeType)
	}
	return c.transcribeMultipart(ctx, audioBytes, cfg, apiKey, mimeType, filename)
}

// TranscribeFile reads a single audio file (up to 25 MB) and sends it directly without transcoding.
func (c *Client) TranscribeFile(ctx context.Context, path string, cfg store.SpeechSettings, apiKey string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.Size() > core.MaxAudioFileBytes {
		return "", fmt.Errorf("audio file exceeds 25 MB limit (%s)", core.FormatSize(info.Size()))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(path)
	mimeType := core.AudioMimeForExt(ext)
	return c.Transcribe(ctx, data, cfg, apiKey, mimeType, filepath.Base(path))
}

func (c *Client) transcribeMultipart(ctx context.Context, audioBytes []byte, cfg store.SpeechSettings, apiKey, mimeType, filename string) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, strings.ReplaceAll(filename, `"`, `_`)))
	h.Set("Content-Type", mimeType)
	part, err := w.CreatePart(h)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(audioBytes); err != nil {
		return "", err
	}
	_ = w.WriteField("model", cfg.Model)
	if cfg.Language != "" && cfg.Language != "auto" {
		_ = w.WriteField("language", cfg.Language)
	}
	if err := w.Close(); err != nil {
		return "", err
	}

	endpoint := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/") + "/audio/transcriptions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	return core.CleanTranscript(parsed.Text), nil
}

func (c *Client) transcribeChatAudio(ctx context.Context, audioBytes []byte, cfg store.SpeechSettings, apiKey, mimeType string) (string, error) {
	dataURI := fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(audioBytes))
	payload := map[string]any{
		"model":  cfg.Model,
		"stream": false,
		"messages": []map[string]any{
			{
				"role": "user",
				"content": []map[string]any{
					{
						"type": "input_audio",
						"input_audio": map[string]any{
							"data": dataURI,
						},
					},
				},
			},
		},
	}
	if cfg.Language != "" && cfg.Language != "auto" {
		payload["asr_options"] = map[string]any{"language": cfg.Language}
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content any `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", nil
	}
	switch v := parsed.Choices[0].Message.Content.(type) {
	case string:
		return core.CleanTranscript(v), nil
	case []any:
		var sb strings.Builder
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				if m["type"] == "text" {
					if s, ok := m["text"].(string); ok {
						sb.WriteString(s)
					}
				}
			}
		}
		return core.CleanTranscript(sb.String()), nil
	default:
		return "", nil
	}
}
