package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"preface-go/internal/core"
	"preface-go/internal/store"
)

func TestOpenAIStreamingAndReasoningAndV1Retry(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path == "/chat/completions" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"reasoning_content":"secret thinking"}}]}`)
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"【结果】\n请优化 "}}]}`)
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"@F1"},"finish_reason":"stop"}],"usage":{"prompt_tokens":100,"completion_tokens":20,"prompt_tokens_details":{"cached_tokens":50}}}`)
		fmt.Fprintln(w, `data: [DONE]`)
	}))
	defer srv.Close()

	c := &Client{HTTP: srv.Client()}
	prof := store.DefaultProfile("p1", "test")
	prof.BaseURL = srv.URL // intentionally omit /v1 to test 404 retry
	prof.Model = "deepseek-chat"

	var deltas strings.Builder
	sawR := false
	res, err := c.RunChat(context.Background(), RunOptions{
		Profile:     prof,
		APIKey:      "sk-test",
		Messages:    []core.ChatTurn{{Role: "user", Content: "hi"}},
		Stream:      true,
		OnDelta:     func(s string) { deltas.WriteString(s) },
		OnReasoning: func() { sawR = true },
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || res.RetriedURL != srv.URL+"/v1" {
		t.Fatalf("expected 404 retry with /v1, calls=%d retried=%q", calls, res.RetriedURL)
	}
	if !sawR || !res.SawReasoning {
		t.Fatalf("expected reasoning detection")
	}
	if res.Text != "【结果】\n请优化 @F1" || deltas.String() != res.Text {
		t.Fatalf("unexpected text=%q deltas=%q", res.Text, deltas.String())
	}
	if res.Usage == nil || res.Usage.Input != 100 || res.Usage.Cached != 50 {
		t.Fatalf("unexpected usage: %+v", res.Usage)
	}
}

func TestAnthropicStreamingAndCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "ant-key" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintln(w, `data: {"type":"message_start","message":{"usage":{"input_tokens":42,"cache_read_input_tokens":10}}}`)
		fmt.Fprintln(w, `data: {"type":"content_block_delta","delta":{"type":"thinking_delta","thinking":"hmm"}}`)
		fmt.Fprintln(w, `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"Hello"}}`)
		fmt.Fprintln(w, `data: {"type":"message_delta","delta":{"stop_reason":"max_tokens"},"usage":{"output_tokens":7}}`)
	}))
	defer srv.Close()

	c := &Client{HTTP: srv.Client()}
	prof := store.DefaultProfile("p2", "claude")
	prof.Format = core.FormatAnthropic
	prof.BaseURL = srv.URL
	prof.Model = "claude-sonnet"

	res, err := c.RunChat(context.Background(), RunOptions{
		Profile:  prof,
		APIKey:   "ant-key",
		Messages: []core.ChatTurn{{Role: "system", Content: "sys"}, {Role: "user", Content: "hi"}},
		Stream:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "Hello" || !res.Truncated || !res.SawReasoning {
		t.Fatalf("unexpected anthropic result: %+v", res)
	}
	if res.Usage == nil || res.Usage.Input != 42 || res.Usage.Output != 7 || res.Usage.Cached != 10 {
		t.Fatalf("unexpected usage: %+v", res.Usage)
	}
}
