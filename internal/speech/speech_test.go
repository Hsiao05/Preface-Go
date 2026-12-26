package speech

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"preface-go/internal/store"
)

func TestTranscribeMultipartAndChatAudio(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/audio/transcriptions":
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
				http.Error(w, "expected multipart", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"text": "<|zh|><|NEUTRAL|>测试语音识别"})
		case "/v1/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{
					{"message": map[string]any{"content": "你好 DashScope"}},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := &Client{HTTP: srv.Client()}

	// Multipart test
	cfg1 := store.SpeechSettings{BaseURL: srv.URL + "/v1", Model: "sensevoice", APIType: "transcriptions", Language: "zh"}
	txt1, err := c.Transcribe(context.Background(), []byte("RIFFmockwav"), cfg1, "k1", "audio/wav", "audio.wav")
	if err != nil || txt1 != "测试语音识别" {
		t.Fatalf("multipart failed: txt=%q err=%v", txt1, err)
	}

	// Chat-audio test
	cfg2 := store.SpeechSettings{BaseURL: srv.URL + "/v1", Model: "qwen3-asr-flash", APIType: "chat-audio", Language: "auto"}
	txt2, err := c.Transcribe(context.Background(), []byte("RIFFmockwav"), cfg2, "k2", "audio/wav", "audio.wav")
	if err != nil || txt2 != "你好 DashScope" {
		t.Fatalf("chat-audio failed: txt=%q err=%v", txt2, err)
	}

	// Audio file test
	tmp := filepath.Join(t.TempDir(), "clip.mp3")
	_ = os.WriteFile(tmp, []byte("fake-mp3"), 0o600)
	txt3, err := c.TranscribeFile(context.Background(), tmp, cfg1, "k1")
	if err != nil || txt3 != "测试语音识别" {
		t.Fatalf("file transcribe failed: txt=%q err=%v", txt3, err)
	}
}
