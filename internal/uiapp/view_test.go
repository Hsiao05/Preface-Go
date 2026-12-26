package uiapp

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"preface-go/internal/core"
	"preface-go/internal/llm"
	"preface-go/internal/store"
)

type fakeHost struct {
	clipboard string
	pinned    bool
	dark      bool
}

func (f *fakeHost) PickFiles() ([]string, error)      { return nil, nil }
func (f *fakeHost) WriteClipboard(s string) error     { f.clipboard = s; return nil }
func (f *fakeHost) RevealInFolder(path string) error  { return nil }
func (f *fakeHost) SetAlwaysOnTop(on bool)            { f.pinned = on }
func (f *fakeHost) SetOpenAtLogin(on bool) error      { return nil }
func (f *fakeHost) RegisterShortcut(acc string) error { return nil }
func (f *fakeHost) SystemDark() bool                  { return f.dark }
func (f *fakeHost) RefreshTrayLanguage(lang string)   {}

func TestNativeUIWorkspaceEndToEnd(t *testing.T) {
	dir := t.TempDir()
	st := store.New(dir, store.NewMemorySecretStore())
	host := &fakeHost{dark: true}
	app := NewAppState(st, host)

	tt := ui.NewTester(app.RootView, 900, 720)

	// 1. Add a real temp file & verify @F1 chip renders
	sampleFile := filepath.Join(dir, "spec.md")
	_ = os.WriteFile(sampleFile, []byte("# spec"), 0o600)
	app.AddFiles([]string{sampleFile})
	tt.Frame()
	if !tt.HasText("@F1") || !tt.HasText("spec.md") {
		t.Fatalf("expected @F1 chip in resource bar, texts=%v", tt.Texts())
	}

	// 2. Open Corpus dialog, fill content, save -> verify @C1 chip renders
	if err := tt.Click("AddCorpus"); err != nil {
		t.Fatalf("click AddCorpus: %v", err)
	}
	app.CorpusTitle.Set("会议纪要")
	app.CorpusContent.Set("要点一：必须保持低内存占用")
	if err := tt.Click("SaveCorpus"); err != nil {
		t.Fatalf("click SaveCorpus: %v", err)
	}
	tt.Frame()
	if !tt.HasText("@C1") || !tt.HasText("会议纪要") {
		t.Fatalf("expected @C1 corpus chip, texts=%v", tt.Texts())
	}

	// 3. Write intent referencing @F1, @C1, and broken @F9 -> verify live TextRanges
	app.IntentText.Set("请根据 @F1 和 @C1 写一份总结，别漏了 @F9")
	ranges := app.computeRefRanges(app.IntentText.Peek())
	if len(ranges) != 3 {
		t.Fatalf("expected 3 styled ref ranges (@F1, @C1, @F9), got %d", len(ranges))
	}
	if ranges[2].BorderWidth == 0 {
		t.Fatalf("expected broken @F9 range to carry warning border")
	}

	// 4. Unreferenced resource triggers CopyIssuesDialog; test skipping unreferenced
	app.IntentText.Set("只看 @F1 即可")
	if err := tt.Click("CopyPrompt"); err != nil {
		t.Fatalf("click CopyPrompt: %v", err)
	}
	tt.Frame()
	if !app.ShowCopyIssues.Peek() {
		t.Fatalf("expected pre-copy check dialog for unreferenced @C1")
	}
	// Skip unreferenced and copy
	app.ExecuteCopy(app.CopyPendingBody, map[string]bool{"C1": true})
	tt.Frame()
	if !strings.Contains(host.clipboard, `id="F1"`) || strings.Contains(host.clipboard, `id="C1"`) {
		t.Fatalf("expected @C1 skipped in clipboard:\n%s", host.clipboard)
	}

	// 5. Clear draft and Undo Clear
	if err := tt.Click("ClearDraft"); err != nil {
		t.Fatalf("click ClearDraft: %v", err)
	}
	if app.IntentText.Peek() != "" || len(app.Files.Peek()) != 0 {
		t.Fatalf("expected draft cleared")
	}
	if err := tt.Click("UndoClear"); err != nil {
		t.Fatalf("click UndoClear: %v", err)
	}
	if len(app.Files.Peek()) != 1 || len(app.Corpora.Peek()) != 1 {
		t.Fatalf("expected undo clear to restore files & corpora")
	}

	// 6. Prompt Library: create, save, select as template -> verify context bar
	app.OpenPromptLibrary()
	app.NewPromptLibItem()
	app.PromptLibTitle.Set("代码审查模板")
	app.PromptLibContent.Set("## 审查目标\n请按清单审查")
	app.UsePromptLibItem(core.PromptModeTemplate)
	tt.Frame()
	if app.PromptSelection.Peek() == nil || !tt.HasText("代码审查模板 · 完整模板套用") {
		t.Fatalf("expected prompt context bar, texts=%v", tt.Texts())
	}

	// 7. Settings dialog opens and switches language reactively
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
	if !app.ShowSettings.Peek() {
		t.Fatalf("expected settings dialog open")
	}
	if err := tt.Click("CloseSettings"); err != nil {
		t.Fatalf("click CloseSettings: %v", err)
	}
	app.UILang.Set("en")
	tt.Frame()
	if !tt.HasText("Optimize") {
		t.Fatalf("expected English Optimize label after language switch")
	}

	// 8. Verify @ triggers WITHOUT preceding space (e.g. Chinese text directly before @)
	// while skipping email prefixes (e.g. user@)
	app.IntentText.Set("请修改@")
	app.IntentRef.SetTextSelection(len([]rune("请修改@")), len([]rune("请修改@")))
	app.updateAtState()
	if !app.AtOpen.Peek() {
		t.Fatalf("expected @ autocomplete to open after Chinese text with no space")
	}
	app.IntentText.Set("user@")
	app.IntentRef.SetTextSelection(len([]rune("user@")), len([]rune("user@")))
	app.updateAtState()
	if app.AtOpen.Peek() {
		t.Fatalf("expected @ autocomplete NOT to open after ASCII email prefix")
	}

	// 9. Verify drag-drop file into editor adds file AND inserts @F2
	dropped := filepath.Join(dir, "notes.txt")
	_ = os.WriteFile(dropped, []byte("hello"), 0o600)
	app.IntentText.Set("请看 ")
	app.IntentRef.SetTextSelection(len([]rune("请看 ")), len([]rune("请看 ")))
	app.AddFilesAndInsertRefs([]string{dropped})
	if len(app.Files.Peek()) != 2 || !strings.Contains(app.IntentText.Peek(), "@F2") {
		t.Fatalf("expected dropped file added and @F2 inserted, got files=%d intent=%q", len(app.Files.Peek()), app.IntentText.Peek())
	}

	// 10. Verify speech profile capsules CRUD
	app.NewSpeechProfile()
	app.SpeechName.Set("测试百炼")
	app.SaveSpeechForm()
	if len(app.SpeechProfiles.Peek()) < 2 {
		t.Fatalf("expected speech profile capsule created, got %d", len(app.SpeechProfiles.Peek()))
	}

	// 11. Verify Undo Clear automatically reverts when user types new text
	app.IntentText.Set("准备清空的内容")
	app.ClearDraft()
	if !app.CanUndoClear.Peek() {
		t.Fatalf("expected CanUndoClear true right after ClearDraft")
	}
	app.IntentText.Set("开始输入新内容")
	tt.Frame()
	if app.CanUndoClear.Peek() {
		t.Fatalf("expected CanUndoClear to clear automatically when user starts typing")
	}

	// 12. Verify custom style creation, renaming, and TopBar availability
	cid := app.NewCustomStyle()
	app.StyleEditName.Set("学术评审")
	app.StyleEditText.Set("请使用严谨学术语气")
	app.SaveSelectedStyleEdit()
	foundCustom := false
	for _, it := range app.StyleItems.Peek() {
		if it.ID == cid && !it.Builtin && it.Name == "学术评审" {
			foundCustom = true
		}
	}
	if !foundCustom {
		t.Fatalf("expected custom style saved cleanly")
	}
	app.DeleteSelectedStyle()
	for _, it := range app.StyleItems.Peek() {
		if it.ID == cid {
			t.Fatalf("expected custom style deleted")
		}
	}

	// 13. Verify toggling DarkMode while Settings dialog is open works cleanly (reactive background)
	app.OpenSettings(0)
	tt.Frame()
	app.DarkMode.Set(false)
	tt.Frame()
	app.DarkMode.Set(true)
	tt.Frame()
	app.ShowSettings.Set(false)
}

func TestOptimizeAndClarifyFlowWithMockLLM(t *testing.T) {
	round := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		round++
		w.Header().Set("Content-Type", "text/event-stream")
		if round == 1 {
			fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"【意图】写周报\n【模式】简单\n【提问】\n1. 给谁看？|团队内部|老板汇报"}}]}`)
			fmt.Fprintln(w, `data: [DONE]`)
			return
		}
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"【结果】\n请用 /review 帮我整理本周面向老板汇报的周报。"}}]}`)
		fmt.Fprintln(w, `data: [DONE]`)
	}))
	defer srv.Close()

	dir := t.TempDir()
	st := store.New(dir, store.NewMemorySecretStore())
	prof := store.DefaultProfile("p1", "Mock")
	prof.BaseURL = srv.URL + "/v1"
	prof.Model = "mock-chat"
	_, _ = st.SaveProfile(prof)
	_ = st.Secrets().Set("p1", "sk-mock")

	host := &fakeHost{}
	app := NewAppState(st, host)
	app.LLM = &llm.Client{HTTP: srv.Client()}
	// Run PostFn inline for deterministic async testing
	tt := ui.NewTester(app.RootView, 900, 720)
	app.PostFn = func(fn func()) { fn() }

	app.IntentText.Set("用 /review 帮我写周报")
	app.Optimize()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && !app.ClarifyOpen.Peek() {
		time.Sleep(15 * time.Millisecond)
	}
	if !app.ClarifyOpen.Peek() || len(app.ClarifyQuestions.Peek()) != 1 {
		t.Fatalf("expected clarify panel open with 1 question, notice=%q", app.NoticeText.Peek())
	}

	app.ClarifyAnswers.Set(map[string]core.ClarifyAnswer{
		"1": {State: core.AnswerChosen, Value: "老板汇报"},
	})
	app.SubmitClarify(false)

	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && app.Busy.Peek() {
		time.Sleep(15 * time.Millisecond)
	}
	tt.Frame()
	if !strings.Contains(app.ResultText.Peek(), "/review") || !strings.Contains(app.ResultText.Peek(), "老板汇报") {
		t.Fatalf("unexpected final optimized result: %q", app.ResultText.Peek())
	}
}
