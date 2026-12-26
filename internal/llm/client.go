package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"preface-go/internal/core"
	"preface-go/internal/store"
)

// RunOptions configures a single chat completion call.
type RunOptions struct {
	Profile     store.ModelProfile
	APIKey      string
	Messages    []core.ChatTurn
	Stream      bool
	MaxTokens   int
	Temperature *float64
	OnDelta     func(text string)
	OnReasoning func()
	OnUsage     func(u core.UsageInfo)
}

// RunResult captures the final output and metadata of an LLM request.
type RunResult struct {
	Text         string
	Usage        *core.UsageInfo
	SawReasoning bool
	Truncated    bool
	RetriedURL   string // non-empty if OpenAI 404 triggered /v1 retry
}

// ModelInfo describes a model returned by /models.
type ModelInfo struct {
	ID          string
	DisplayName string
}

// Client calls OpenAI-compatible and Anthropic HTTP APIs using Go's net/http (respecting system/env proxies).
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

// RunChat executes a chat request with OpenAI 404 -> /v1 automatic retry.
func (c *Client) RunChat(ctx context.Context, opts RunOptions) (RunResult, error) {
	res, status, err := c.performChat(ctx, opts)
	if err != nil && status == http.StatusNotFound && opts.Profile.Format == core.FormatOpenAI {
		if retried, changed := core.SuggestV1Retry(opts.Profile.BaseURL, opts.Profile.Format); changed {
			opts2 := opts
			opts2.Profile.BaseURL = retried
			res2, _, err2 := c.performChat(ctx, opts2)
			if err2 == nil {
				res2.RetriedURL = retried
				return res2, nil
			}
			return RunResult{}, err2
		}
	}
	return res, err
}

func (c *Client) performChat(ctx context.Context, opts RunOptions) (RunResult, int, error) {
	timeout := time.Duration(opts.Profile.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	endpoint := core.ChatEndpoint(opts.Profile.BaseURL, opts.Profile.Format)
	bodyBytes, err := json.Marshal(buildRequestBody(opts))
	if err != nil {
		return RunResult{}, 0, err
	}

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return RunResult{}, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if opts.Profile.Format == core.FormatOpenAI {
		req.Header.Set("Authorization", "Bearer "+opts.APIKey)
	} else {
		req.Header.Set("x-api-key", opts.APIKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return RunResult{}, 0, context.Canceled
		}
		return RunResult{}, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return RunResult{}, resp.StatusCode, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	if !opts.Stream {
		var payload map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			return RunResult{}, resp.StatusCode, err
		}
		return parseNonStream(payload, opts.Profile.Format), resp.StatusCode, nil
	}

	res, err := parseStream(resp.Body, opts.Profile.Format, opts.OnDelta, opts.OnReasoning, opts.OnUsage)
	if err != nil && errors.Is(ctx.Err(), context.Canceled) {
		return RunResult{}, resp.StatusCode, context.Canceled
	}
	return res, resp.StatusCode, err
}

func buildRequestBody(opts RunOptions) map[string]any {
	maxTokens := opts.MaxTokens
	if maxTokens <= 0 {
		maxTokens = opts.Profile.MaxTokens
	}
	if maxTokens <= 0 {
		maxTokens = 4096
	}
	temp := opts.Profile.Temperature
	if opts.Temperature != nil {
		temp = *opts.Temperature
	}

	if opts.Profile.Format == core.FormatOpenAI {
		return map[string]any{
			"model":       opts.Profile.Model,
			"messages":    opts.Messages,
			"temperature": temp,
			"max_tokens":  maxTokens,
			"stream":      opts.Stream,
		}
	}

	var sysParts []string
	var rest []core.ChatTurn
	for _, m := range opts.Messages {
		if m.Role == "system" {
			sysParts = append(sysParts, m.Content)
		} else {
			rest = append(rest, m)
		}
	}
	body := map[string]any{
		"model":       opts.Profile.Model,
		"max_tokens":  maxTokens,
		"temperature": temp,
		"messages":    rest,
		"stream":      opts.Stream,
	}
	if len(sysParts) > 0 {
		body["system"] = strings.Join(sysParts, "\n\n")
	}
	return body
}

func parseNonStream(obj map[string]any, format core.APIFormat) RunResult {
	if format == core.FormatOpenAI {
		choices, _ := obj["choices"].([]any)
		if len(choices) == 0 {
			return RunResult{}
		}
		choice, _ := choices[0].(map[string]any)
		msg, _ := choice["message"].(map[string]any)
		text, _ := msg["content"].(string)
		rc, _ := msg["reasoning_content"].(string)
		fr, _ := choice["finish_reason"].(string)
		return RunResult{
			Text:         text,
			Usage:        core.ParseOpenAIUsage(obj),
			SawReasoning: rc != "",
			Truncated:    fr == "length",
		}
	}

	// Anthropic
	content, _ := obj["content"].([]any)
	var sb strings.Builder
	sawReasoning := false
	for _, item := range content {
		b, _ := item.(map[string]any)
		bt, _ := b["type"].(string)
		if bt == "text" {
			if txt, ok := b["text"].(string); ok {
				sb.WriteString(txt)
			}
		} else if bt == "thinking" || bt == "redacted_thinking" {
			sawReasoning = true
		}
	}
	var usage *core.UsageInfo
	if u, ok := obj["usage"].(map[string]any); ok {
		in, _ := u["input_tokens"].(float64)
		out, _ := u["output_tokens"].(float64)
		cached, _ := u["cache_read_input_tokens"].(float64)
		usage = &core.UsageInfo{Input: int(in), Output: int(out), Cached: int(cached)}
	}
	sr, _ := obj["stop_reason"].(string)
	return RunResult{
		Text:         sb.String(),
		Usage:        usage,
		SawReasoning: sawReasoning,
		Truncated:    sr == "max_tokens",
	}
}

func parseStream(r io.Reader, format core.APIFormat, onDelta func(string), onReasoning func(), onUsage func(core.UsageInfo)) (RunResult, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	var sb strings.Builder
	var usage core.UsageInfo
	sawUsage := false
	sawReasoning := false
	reasoningNotified := false
	truncated := false

	handlePayload := func(data string) {
		if format == core.FormatOpenAI {
			delta, u := core.ParseOpenAILine(data)
			if u != nil {
				usage = *u
				sawUsage = true
				if onUsage != nil {
					onUsage(usage)
				}
			}
			if delta == nil {
				return
			}
			if delta.FinishReason == "length" {
				truncated = true
			}
			if delta.Reasoning {
				sawReasoning = true
				if !reasoningNotified {
					reasoningNotified = true
					if onReasoning != nil {
						onReasoning()
					}
				}
				return
			}
			if delta.Text != "" {
				sb.WriteString(delta.Text)
				if onDelta != nil {
					onDelta(delta.Text)
				}
			}
			return
		}

		ev := core.ParseAnthropicLine(data)
		if ev == nil {
			return
		}
		if ev.Delta != nil {
			if ev.Delta.FinishReason == "length" {
				truncated = true
			}
			if ev.Delta.Reasoning {
				sawReasoning = true
				if !reasoningNotified {
					reasoningNotified = true
					if onReasoning != nil {
						onReasoning()
					}
				}
			} else if ev.Delta.Text != "" {
				sb.WriteString(ev.Delta.Text)
				if onDelta != nil {
					onDelta(ev.Delta.Text)
				}
			}
		}
		if ev.HasInput || ev.HasOutput || ev.HasCached {
			if ev.HasInput {
				usage.Input = ev.Input
			}
			if ev.HasOutput {
				usage.Output = ev.Output
			}
			if ev.HasCached {
				usage.Cached = ev.Cached
			}
			sawUsage = true
			if onUsage != nil {
				onUsage(usage)
			}
		}
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		if payload := strings.TrimSpace(line[5:]); payload != "" {
			handlePayload(payload)
		}
	}

	if err := scanner.Err(); err != nil {
		if sb.Len() > 0 && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			var u *core.UsageInfo
			if sawUsage {
				u = &usage
			}
			return RunResult{Text: sb.String(), Usage: u, SawReasoning: sawReasoning, Truncated: truncated}, nil
		}
		return RunResult{}, err
	}

	var u *core.UsageInfo
	if sawUsage {
		u = &usage
	}
	return RunResult{
		Text:         sb.String(),
		Usage:        u,
		SawReasoning: sawReasoning,
		Truncated:    truncated,
	}, nil
}

// TestConnection verifies credentials with a 512-token ping (enough for reasoning models).
func (c *Client) TestConnection(ctx context.Context, profile store.ModelProfile, apiKey string) (time.Duration, bool, error) {
	start := time.Now()
	zero := 0.0
	res, err := c.RunChat(ctx, RunOptions{
		Profile:     profile,
		APIKey:      apiKey,
		Messages:    []core.ChatTurn{{Role: "user", Content: `Reply with the single word "OK" and nothing else.`}},
		Stream:      false,
		MaxTokens:   512,
		Temperature: &zero,
	})
	if err != nil {
		return 0, false, err
	}
	if strings.TrimSpace(res.Text) == "" {
		if res.SawReasoning {
			return 0, true, errors.New("reasoning model exhausted token budget before outputting text")
		}
		return 0, false, errors.New("provider returned empty response")
	}
	return time.Since(start), res.SawReasoning, nil
}

// ListModels fetches available model IDs from the provider.
func (c *Client) ListModels(ctx context.Context, profile store.ModelProfile, apiKey string) ([]ModelInfo, error) {
	url := core.ModelsEndpoint(profile.BaseURL, profile.Format)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if profile.Format == core.FormatOpenAI {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	} else {
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var payload struct {
		Data []struct {
			ID          string `json:"id"`
			DisplayName string `json:"display_name"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	out := make([]ModelInfo, 0, len(payload.Data))
	for _, m := range payload.Data {
		if m.ID != "" {
			out = append(out, ModelInfo{ID: m.ID, DisplayName: m.DisplayName})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
