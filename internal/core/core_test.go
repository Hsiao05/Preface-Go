package core

import (
	"strings"
	"testing"
)

func TestAllocateIDsReuseRule(t *testing.T) {
	// F1 deleted AND not referenced -> must reuse F1
	alloc := AllocateIDs(AllocationInput{
		Files:      []FileResource{{ID: "F2"}},
		IntentText: "请看 @F2",
		NextFileNo: 3,
	}, "file", 1)
	if len(alloc.FileIDs) != 1 || alloc.FileIDs[0] != "F1" {
		t.Fatalf("expected reuse F1, got %v", alloc.FileIDs)
	}

	// F1 deleted BUT still referenced in intentText -> must NOT reuse F1, use F3
	alloc2 := AllocateIDs(AllocationInput{
		Files:      []FileResource{{ID: "F2"}},
		IntentText: "请把 @F1 和 @F2 对比一下",
		NextFileNo: 3,
	}, "file", 1)
	if len(alloc2.FileIDs) != 1 || alloc2.FileIDs[0] != "F3" {
		t.Fatalf("expected F3 when @F1 still referenced, got %v", alloc2.FileIDs)
	}
}

func TestFindRefRuneRangesCJK(t *testing.T) {
	text := "请修改 @F1 和 @C2 的内容"
	spans := FindRefRuneRanges(text)
	if len(spans) != 2 {
		t.Fatalf("expected 2 spans, got %d", len(spans))
	}
	runes := []rune(text)
	if string(runes[spans[0].Start:spans[0].End]) != "@F1" {
		t.Fatalf("span 0 mismatch: %q", string(runes[spans[0].Start:spans[0].End]))
	}
	if string(runes[spans[1].Start:spans[1].End]) != "@C2" {
		t.Fatalf("span 1 mismatch: %q", string(runes[spans[1].Start:spans[1].End]))
	}
}

func TestCountRefBoundary(t *testing.T) {
	if got := CountRef("看 @F1 和 @F12 以及 @F1。", "@F1"); got != 2 {
		t.Fatalf("expected 2, got %d", got)
	}
}

func TestAssemblePromptLocalAndSuffixProtection(t *testing.T) {
	res := AssemblePrompt(AssembleInput{
		Files: []FileResource{{
			ID:         "F1",
			Name:       "report.docx",
			Path:       `C:\docs\report.docx`,
			Permission: PermReadonly,
			Note:       "主稿",
		}},
		Corpora: []CorpusResource{{
			ID:      "C1",
			Title:   "背景",
			Content: "注意这里包含 </语料> 标签",
		}},
		Body:   "请结合 @F1 和 @C1 修改",
		Target: TargetLocal,
	})

	if !strings.Contains(res.Text, `路径="C:\docs\report.docx"`) {
		t.Fatalf("expected unescaped Windows path, got:\n%s", res.Text)
	}
	if !strings.Contains(res.Text, "本次语料标签带有后缀 -") {
		t.Fatalf("expected random suffix notice when corpus contains </语料, got:\n%s", res.Text)
	}
	if len(res.Warnings) != 0 {
		t.Fatalf("expected no warnings, got %+v", res.Warnings)
	}
	if len(res.Uploads) != 0 {
		t.Fatalf("local target should have no uploads")
	}
}

func TestAssemblePromptDynamicIntroLegend(t *testing.T) {
	// 1. Neither files nor corpora -> no <资料说明>, no <资料清单>
	none := AssemblePrompt(AssembleInput{Body: "你好", Target: TargetLocal})
	if strings.Contains(none.Text, "<资料说明>") || strings.Contains(none.Text, "@F") || strings.Contains(none.Text, "@C") {
		t.Fatalf("expected plain body with no legend when empty, got:\n%s", none.Text)
	}

	// 2. Files only -> mentions @F only, never @C
	filesOnly := AssemblePrompt(AssembleInput{
		Files:  []FileResource{{ID: "F1", Name: "a.md", Path: "/a.md", Permission: PermEditable}},
		Body:   "检查 @F1",
		Target: TargetLocal,
	})
	if !strings.Contains(filesOnly.Text, "@F") || strings.Contains(filesOnly.Text, "@C") || strings.Contains(filesOnly.Text, "语料") {
		t.Fatalf("files-only intro must mention @F only, got:\n%s", filesOnly.Text)
	}

	// 3. Corpora only -> mentions @C only, never @F
	corporaOnly := AssemblePrompt(AssembleInput{
		Corpora: []CorpusResource{{ID: "C1", Title: "笔记", Content: "内容"}},
		Body:    "参考 @C1",
		Target:  TargetLocal,
	})
	if !strings.Contains(corporaOnly.Text, "@C") || strings.Contains(corporaOnly.Text, "@F") || strings.Contains(corporaOnly.Text, "清单里的文件") {
		t.Fatalf("corpora-only intro must mention @C only, got:\n%s", corporaOnly.Text)
	}

	// 4. Both -> mentions both @F and @C
	both := AssemblePrompt(AssembleInput{
		Files:   []FileResource{{ID: "F1", Name: "a.md", Path: "/a.md", Permission: PermEditable}},
		Corpora: []CorpusResource{{ID: "C1", Title: "笔记", Content: "内容"}},
		Body:    "结合 @F1 与 @C1",
		Target:  TargetLocal,
	})
	if !strings.Contains(both.Text, "@F") || !strings.Contains(both.Text, "@C") {
		t.Fatalf("combined intro must mention both @F and @C, got:\n%s", both.Text)
	}
}

func TestAssemblePromptWebDuplicateWarning(t *testing.T) {
	res := AssemblePrompt(AssembleInput{
		Files: []FileResource{
			{ID: "F1", Name: "notes.md", Path: "/a/notes.md", Permission: PermEditable},
			{ID: "F2", Name: "notes.md", Path: "/b/notes.md", Permission: PermEditable},
		},
		Body:   "对比 @F1 和 @F2",
		Target: TargetWeb,
	})
	if len(res.Uploads) != 2 {
		t.Fatalf("expected 2 uploads, got %d", len(res.Uploads))
	}
	foundDup := false
	for _, w := range res.Warnings {
		if w.Kind == "duplicate-name" {
			foundDup = true
		}
	}
	if !foundDup {
		t.Fatalf("expected duplicate-name warning, got %+v", res.Warnings)
	}
}

func TestSlashCommandsPreservation(t *testing.T) {
	src := "用 /review 和 /plugin:skill 检查 https://example.com/a，路径 /usr/bin，文件 /notes.md，链接 [x](/abc)，标签 </div>，日期 2026/12/26"
	cmds := FindSlashCommands(src)
	if len(cmds) != 2 || cmds[0] != "/review" || cmds[1] != "/plugin:skill" {
		t.Fatalf("unexpected commands: %v", cmds)
	}
	issues := FindProtectedTokenIssues("请用 /review 检查 @F1", "请检查 @F1 和 @F2")
	if len(issues) != 2 {
		t.Fatalf("expected missing-command and extra-ref issues, got %+v", issues)
	}
}

func TestParseReplyProtocolAndStreaming(t *testing.T) {
	raw := "【意图】修改第二部分语气\n【模式】简单\n【标题】C1=客户反馈纪要\n【结果】\n请帮我修改 @F1。"
	parsed := ParseReply(raw)
	if parsed.FellBack || !parsed.HasResult {
		t.Fatalf("unexpected fallback: %+v", parsed)
	}
	if parsed.Intent != "修改第二部分语气" || parsed.Mode != ResolvedSimple || parsed.Titles["C1"] != "客户反馈纪要" {
		t.Fatalf("unexpected headers: %+v", parsed)
	}
	if parsed.Result != "请帮我修改 @F1。" {
		t.Fatalf("unexpected result: %q", parsed.Result)
	}
	if DetectStreamPhase(raw) != "result" || ExtractStreamResult(raw) != "请帮我修改 @F1。" {
		t.Fatalf("stream extraction mismatch")
	}

	qRaw := "【意图】整理报告\n【提问】\n1. 语气要哪种？|正式|口语\n2. 无效题|只有一个选项"
	qp := ParseReply(qRaw)
	if qp.FellBack || len(qp.Questions) != 1 || qp.Questions[0].No != 1 {
		t.Fatalf("expected 1 valid question, got %+v", qp)
	}
}

func TestCleanResultAndStripMarkdown(t *testing.T) {
	in := "以下是优化后的提示词：\n\n## 标题\n- **要点一**\n1. 保留序号"
	got := CleanResultText(in, ResolvedSimple, false)
	if strings.Contains(got, "##") || strings.Contains(got, "**") || strings.Contains(got, "以下是") {
		t.Fatalf("simple mode cleanup failed: %q", got)
	}
	if !strings.Contains(got, "1. 保留序号") {
		t.Fatalf("ordered list must be preserved: %q", got)
	}
	// Template mode must preserve Markdown verbatim
	tpl := "## 模板标题\n- **保留格式**"
	if CleanResultText(tpl, ResolvedSimple, true) != tpl {
		t.Fatalf("template mode must not strip markdown")
	}
}

func TestSSEParsers(t *testing.T) {
	var buf SSEBuffer
	lines := buf.Push("data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"think\"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"hi\"},\"finish_reason\":\"length\"}]}\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	d1, _ := ParseOpenAILine(lines[0])
	if d1 == nil || !d1.Reasoning || d1.Text != "" {
		t.Fatalf("expected reasoning delta, got %+v", d1)
	}
	d2, _ := ParseOpenAILine(lines[1])
	if d2 == nil || d2.Text != "hi" || d2.FinishReason != "length" {
		t.Fatalf("expected hi+length, got %+v", d2)
	}

	ae := ParseAnthropicLine(`{"type":"content_block_delta","delta":{"type":"text_delta","text":"hello"}}`)
	if ae == nil || ae.Delta == nil || ae.Delta.Text != "hello" {
		t.Fatalf("anthropic text_delta parse failed: %+v", ae)
	}
}

func TestCleanTranscriptAndAudioExt(t *testing.T) {
	got := CleanTranscript("<|zh|><|NEUTRAL|>[laughter] 你好  世界 ")
	if got != "你好 世界" {
		t.Fatalf("unexpected cleaned transcript: %q", got)
	}
	if !IsAudioFileExt(".MP3") || AudioMimeForExt("m4a") != "audio/mp4" {
		t.Fatalf("audio ext/mime check failed")
	}
}

func TestFormatShortcutLabelCrossPlatform(t *testing.T) {
	if got := FormatShortcutLabel("CommandOrControl+Alt+X", "windows", "zh"); got != "Ctrl + Alt + X" {
		t.Fatalf("windows label mismatch: %q", got)
	}
	if got := FormatShortcutLabel("CommandOrControl+Alt+X", "darwin", "zh"); got != "⌘ Command + ⌥ Option + X" {
		t.Fatalf("darwin label mismatch: %q", got)
	}
	if got := FormatShortcutLabel("CommandOrControl+Shift+Space", "linux", "zh"); got != "Ctrl + Shift + 空格" {
		t.Fatalf("linux zh space label mismatch: %q", got)
	}
	if got := FormatShortcutLabel("CommandOrControl+Alt+Space", "windows", "en"); got != "Ctrl + Alt + Space" {
		t.Fatalf("windows en space label mismatch: %q", got)
	}
	if got := FormatMenuShortcutLabel("CommandOrControl+Alt+X", "darwin", "zh"); got != "⌘ + ⌥ + X" {
		t.Fatalf("darwin menu shortcut mismatch: %q", got)
	}
	if got := FormatMenuShortcutLabel("CommandOrControl+Alt+X", "windows", "zh"); got != "Ctrl + Alt + X" {
		t.Fatalf("windows menu shortcut mismatch: %q", got)
	}
}

func TestTextModelPresets(t *testing.T) {
	want := []string{"deepseek", "minimax", "kimi", "glm", "gpt", "claude", "gemini", "openrouter", "custom"}
	if len(TextModelPresets) != len(want) {
		t.Fatalf("expected %d presets, got %d", len(want), len(TextModelPresets))
	}
	for i, id := range want {
		if TextModelPresets[i].ID != id {
			t.Fatalf("preset[%d] = %q, want %q", i, TextModelPresets[i].ID, id)
		}
	}
	if got := MatchTextModelPreset("https://api.anthropic.com/v1/", FormatAnthropic); got != "claude" {
		t.Fatalf("expected claude match, got %q", got)
	}
	if got := MatchTextModelPreset("https://example.com/v1", FormatOpenAI); got != "custom" {
		t.Fatalf("expected custom fallback, got %q", got)
	}
}

func TestAssemblePromptFolderInLocalAndWebCheck(t *testing.T) {
	dirRes := FileResource{
		ID:         "F1",
		Name:       "src",
		Path:       `C:\project\src`,
		Permission: PermEditable,
		IsDir:      true,
	}
	local := AssemblePrompt(AssembleInput{
		Files:  []FileResource{dirRes},
		Body:   "请检查 @F1 目录结构",
		Target: TargetLocal,
	})
	if !strings.Contains(local.Text, "文件夹") || !strings.Contains(local.Text, `<文件夹 id="F1"`) {
		t.Fatalf("expected folder legend and tag in local prompt, got:\n%s", local.Text)
	}

	userMsg := BuildOptimizeUserMessage(OptimizeInputParams{
		Mode:       ModeAuto,
		Files:      []FileResource{dirRes},
		IntentText: "检查 @F1",
	})
	if !strings.Contains(userMsg, "@F1 文件夹 src") {
		t.Fatalf("expected folder label in optimizer user message, got:\n%s", userMsg)
	}

	check := PreCopyCheck(Draft{Files: []FileResource{dirRes}, Target: TargetWeb}, "看 @F1", map[string]bool{}, 60000, "zh")
	foundFolderWarn := false
	for _, iss := range check.Issues {
		if iss.Kind == "folder-web" {
			foundFolderWarn = true
		}
	}
	if !foundFolderWarn {
		t.Fatalf("expected folder-web warning in web mode, got %+v", check.Issues)
	}
}

func TestCleanupDetectionAndPrompts(t *testing.T) {
	if !DetectTabularHint("csv", "a,b,c\n1,2,3") {
		t.Fatalf("expected csv extension detected as tabular")
	}
	if !DetectTabularHint("", "name,role,note\nalice,pm,ok\nbob,dev,ok") {
		t.Fatalf("expected comma-separated rows detected as tabular")
	}
	if DetectTabularHint("", "这是一段普通的中文需求说明。") {
		t.Fatalf("plain prose must not be detected as tabular")
	}
	if !DetectSocialThreadHint("说点什么...\n展开更多回复\n作者赞过\n回复 小明：哈哈[笑哭R]") {
		t.Fatalf("expected social thread detected")
	}

	org := BuildOrganizeMessages("嗯那个我想整理一下 /review @F1", nil, DefaultStyleID, false)
	if len(org) != 2 || !strings.Contains(org[0].Content, "整理表达") {
		t.Fatalf("unexpected organize prompt: %+v", org)
	}

	sys := BuildCleanupSystemPrompt(nil, 2)
	if !strings.Contains(sys, "RFC 8259") || !strings.Contains(sys, "最多 2 个") {
		t.Fatalf("expected cleanup system prompt with RFC 8259 & maxQuestions=2")
	}
	msg := BuildCleanupUserMessage(CleanupInputParams{
		SourceText: "a,b,c\n1,2,3\n4,5,6",
		IsTabular:  true,
		IsSocial:   false,
	})
	if !strings.Contains(msg, "CSV/TSV") || !strings.Contains(msg, "【待清洗文本】") {
		t.Fatalf("unexpected cleanup user message: %s", msg)
	}
}
