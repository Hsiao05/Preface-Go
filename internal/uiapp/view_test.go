package uiapp

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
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
	clipboard     string
	pinned        bool
	dark          bool
	trayIconStyle string
	trayShortcut  string
	hideDock      bool
}

func (f *fakeHost) PickFiles() ([]string, error)        { return nil, nil }
func (f *fakeHost) PickFolders() ([]string, error)      { return nil, nil }
func (f *fakeHost) WriteClipboard(s string) error       { f.clipboard = s; return nil }
func (f *fakeHost) RevealInFolder(path string) error    { return nil }
func (f *fakeHost) SetAlwaysOnTop(on bool)              { f.pinned = on }
func (f *fakeHost) SetOpenAtLogin(on bool) error        { return nil }
func (f *fakeHost) RegisterShortcut(acc string) error   { return nil }
func (f *fakeHost) SystemDark() bool                    { return f.dark }
func (f *fakeHost) RefreshTrayMenu(lang, acc string)    { f.trayShortcut = acc }
func (f *fakeHost) SetTrayIconStyle(style string)       { f.trayIconStyle = style }
func (f *fakeHost) SetHideDockWhenHidden(on bool)       { f.hideDock = on }

func TestNativeUIWorkspaceEndToEnd(t *testing.T) {
	dir := t.TempDir()
	st := store.New(dir, store.NewMemorySecretStore())
	host := &fakeHost{dark: true}
	app := NewAppState(st, host)

	tt := ui.NewTester(app.RootView, 900, 720)

	// 1. Add a real temp file & verify @ and F1 split chip renders
	sampleFile := filepath.Join(dir, "spec.md")
	_ = os.WriteFile(sampleFile, []byte("# spec"), 0o600)
	app.AddFiles([]string{sampleFile})
	tt.Frame()
	if !tt.HasText("F1") || !tt.HasText("spec.md") {
		t.Fatalf("expected F1 chip in resource bar, texts=%v", tt.Texts())
	}
	// Clicking F1 opens File edit modal; clicking @ inserts @F1 at caret
	if err := tt.Click("EditID_F1"); err != nil {
		t.Fatalf("click EditID_F1: %v", err)
	}
	tt.Frame()
	if !app.ShowFileModal.Peek() {
		t.Fatalf("expected clicking F1 to open file edit modal")
	}
	app.ShowFileModal.Set(false)
	tt.Frame()
	if err := tt.Click("InsertRef_F1"); err != nil {
		t.Fatalf("click InsertRef_F1: %v", err)
	}
	if !strings.Contains(app.IntentText.Peek(), "@F1") {
		t.Fatalf("expected clicking @ to insert @F1 into editor, got %q", app.IntentText.Peek())
	}

	// 2. Open Corpus dialog, fill content, save -> verify C1 chip renders & click C1 edits
	if err := tt.Click("AddCorpus"); err != nil {
		t.Fatalf("click AddCorpus: %v", err)
	}
	app.CorpusTitle.Set("会议纪要")
	app.CorpusContent.Set("要点一：必须保持低内存占用")
	if err := tt.Click("SaveCorpus"); err != nil {
		t.Fatalf("click SaveCorpus: %v", err)
	}
	tt.Frame()
	if !tt.HasText("C1") || !tt.HasText("会议纪要") {
		t.Fatalf("expected C1 corpus chip, texts=%v", tt.Texts())
	}
	if err := tt.Click("EditID_C1"); err != nil {
		t.Fatalf("click EditID_C1: %v", err)
	}
	if !app.ShowCorpusModal.Peek() {
		t.Fatalf("expected clicking C1 to open corpus edit modal")
	}
	app.ShowCorpusModal.Set(false)
	tt.Frame()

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

	// 14. Verify Settings tabs renamed to 文字模型 / 语音模型
	if !tt.HasText("文字模型") && !tt.HasText("Text Models") {
		t.Fatalf("expected renamed Text Models tab, texts=%v", tt.Texts())
	}
	if !tt.HasText("语音模型") && !tt.HasText("Speech Models") {
		t.Fatalf("expected renamed Speech Models tab, texts=%v", tt.Texts())
	}

	// 15. Verify Translation Target preset + custom language updates translate button dynamically
	app.UILang.Set("zh")
	app.TransPresetSig.Set("ja")
	app.ApplyGeneralSettings()
	tt.Frame()
	if !tt.HasText("翻译成日语") {
		t.Fatalf("expected dynamic translate button 翻译成日语, texts=%v", tt.Texts())
	}
	app.TransPresetSig.Set("__custom")
	app.TransCustomSig.Set("俄语")
	app.ApplyGeneralSettings()
	tt.Frame()
	if !tt.HasText("翻译成俄语") {
		t.Fatalf("expected dynamic custom translate button 翻译成俄语, texts=%v", tt.Texts())
	}
	app.ResetSettingField("translationTarget")
	tt.Frame()
	if !tt.HasText("翻译成英语") {
		t.Fatalf("expected reset translation target to 英语, texts=%v", tt.Texts())
	}

	// 16. Verify zoom clamping, font size clamping, and reset
	app.ChangeZoom(0.2)
	if app.ZoomSig.Peek() != 1.2 {
		t.Fatalf("expected zoom 1.2, got %v", app.ZoomSig.Peek())
	}
	app.ChangeZoom(1.0)
	if app.ZoomSig.Peek() != 1.5 {
		t.Fatalf("expected zoom clamped at 1.5, got %v", app.ZoomSig.Peek())
	}
	app.ResetSettingField("zoom")
	if app.ZoomSig.Peek() != 1.0 {
		t.Fatalf("expected zoom reset to 1.0, got %v", app.ZoomSig.Peek())
	}
	app.ChangeFontSize(2.0)
	if app.FontSizeSig.Peek() != 15.5 {
		t.Fatalf("expected fontSize 15.5, got %v", app.FontSizeSig.Peek())
	}
	app.ResetSettingField("fontSize")
	if app.FontSizeSig.Peek() != 13.5 {
		t.Fatalf("expected fontSize reset to 13.5, got %v", app.FontSizeSig.Peek())
	}

	// 17. Verify Text Model presets apply format/URL/model
	app.NewProfile()
	app.ApplyTextModelPreset("claude")
	if app.ProfFormat.Peek() != string(core.FormatAnthropic) || !strings.Contains(app.ProfBaseURL.Peek(), "anthropic.com") {
		t.Fatalf("expected claude preset applied, got format=%q url=%q", app.ProfFormat.Peek(), app.ProfBaseURL.Peek())
	}

	// 17b. Verify Speech Models tab does NOT render DeepSeek/MiniMax text model presets
	app.SettingsTab.Set(2)
	tt.Frame()
	if tt.HasText("DeepSeek") || tt.HasText("MiniMax") || tt.HasText("OpenRouter") {
		t.Fatalf("speech tab must not show text model presets, texts=%v", tt.Texts())
	}

	// 17c. Verify Draft History tab exposes retention duration & reset
	app.SettingsTab.Set(4)
	tt.Frame()
	if !tt.HasText("默认保存时间") {
		t.Fatalf("expected history retention selector, texts=%v", tt.Texts())
	}
	app.ApplyHistoryRetention(60)
	if app.Settings.Peek().SnapshotRetentionMinutes != 60 || st.LoadSettings().SnapshotRetentionMinutes != 60 {
		t.Fatalf("expected retention persisted as 60, got %d", st.LoadSettings().SnapshotRetentionMinutes)
	}
	app.ApplyHistoryRetention(0)
	if st.LoadSettings().SnapshotRetentionMinutes != 0 {
		t.Fatalf("expected retention 0 (never delete) persisted, got %d", st.LoadSettings().SnapshotRetentionMinutes)
	}
	app.ResetSettingField("snapshotRetentionMinutes")
	if st.LoadSettings().SnapshotRetentionMinutes != 1440 {
		t.Fatalf("expected retention reset to 1440, got %d", st.LoadSettings().SnapshotRetentionMinutes)
	}

	app.ShowSettings.Set(false)
	tt.Frame()

	// 18. Verify Result tab also shows floating Translate button
	app.ResultText.Set("请帮我审查这个 PR。")
	app.ActiveTab.Set(1)
	tt.Frame()
	if !tt.HasText("翻译成英语") {
		t.Fatalf("expected Result tab to render floating translate button, texts=%v", tt.Texts())
	}

	// 19. Verify folder upload allowed ONLY in Local Agent mode
	folderPath := filepath.Join(dir, "my-folder")
	_ = os.MkdirAll(folderPath, 0o755)
	app.Target.Set(string(core.TargetLocal))
	tt.Frame()
	if !tt.HasText("上传文件夹") {
		t.Fatalf("expected AddFolder button visible in Local Agent mode, texts=%v", tt.Texts())
	}
	addedDirs := app.AddFiles([]string{folderPath})
	if len(addedDirs) != 1 || !addedDirs[0].IsDir || addedDirs[0].Name != "my-folder" {
		t.Fatalf("expected folder accepted in Local Agent mode, got %+v", addedDirs)
	}
	app.Target.Set(string(core.TargetWeb))
	tt.Frame()
	if tt.HasText("上传文件夹") {
		t.Fatalf("expected AddFolder button hidden in Web Chat mode")
	}
	folderPath2 := filepath.Join(dir, "web-blocked-folder")
	_ = os.MkdirAll(folderPath2, 0o755)
	if blocked := app.AddFiles([]string{folderPath2}); len(blocked) != 0 {
		t.Fatalf("expected folder rejected in Web Chat mode, got %+v", blocked)
	}

	// 20. Verify BottomBar reorganization: 整理表达 (merged), Prompt 库, 文本清洗, no TopBar model switcher,
	// and Result tab switches Copy button to 一键复制 while Original tab keeps 复制提示词
	if !tt.HasText("整理表达") || tt.HasText("整理碎碎念") || tt.HasText("优化表达") {
		t.Fatalf("expected merged 整理表达 button only, texts=%v", tt.Texts())
	}
	if !tt.HasText("Prompt 库") || !tt.HasText("文本清洗") || !tt.HasText("风格") {
		t.Fatalf("expected Prompt 库, 文本清洗, and 风格 controls, texts=%v", tt.Texts())
	}
	if tt.HasText("未配置") {
		t.Fatalf("expected model switcher removed from main window, texts=%v", tt.Texts())
	}
	app.CopyFlash.Set(false)
	app.ActiveTab.Set(1)
	tt.Frame()
	if !tt.HasText("一键复制") {
		t.Fatalf("expected Result tab to show 一键复制 button, texts=%v", tt.Texts())
	}
	app.ActiveTab.Set(0)
	tt.Frame()
	if !tt.HasText("一键复制") {
		t.Fatalf("expected Original tab to also show 一键复制 button, texts=%v", tt.Texts())
	}
}

func TestTextCleanupClarifyFlowWithMockLLM(t *testing.T) {
	round := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		round++
		w.Header().Set("Content-Type", "text/event-stream")
		if round == 1 {
			fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"【意图】含杂乱换行的 CSV 表格\n【提问】\n1. 希望转换成什么格式？|JSON|Markdown|CSV|纯文本"}}]}`)
			fmt.Fprintln(w, `data: [DONE]`)
			return
		}
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"【结果】\n[{\"name\":\"Alice\",\"role\":\"PM\"}]"}}]}`)
		fmt.Fprintln(w, `data: [DONE]`)
	}))
	defer srv.Close()

	dir := t.TempDir()
	csvFile := filepath.Join(dir, "messy.csv")
	_ = os.WriteFile(csvFile, []byte("name,role,note\nAlice,PM,hello\nBob,Dev,world\n"), 0o600)

	st := store.New(dir, store.NewMemorySecretStore())
	prof := store.DefaultProfile("p1", "Mock")
	prof.BaseURL = srv.URL + "/v1"
	prof.Model = "mock-chat"
	_, _ = st.SaveProfile(prof)
	_ = st.Secrets().Set("p1", "sk-mock")

	app := NewAppState(st, &fakeHost{})
	app.LLM = &llm.Client{HTTP: srv.Client()}
	tt := ui.NewTester(app.RootView, 900, 720)
	app.PostFn = func(fn func()) { fn() }

	app.AddFiles([]string{csvFile})
	app.StartTextCleanup()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && !app.ClarifyOpen.Peek() {
		time.Sleep(15 * time.Millisecond)
	}
	if !app.ClarifyOpen.Peek() || app.ClarifyMode.Peek() != "cleanup" {
		t.Fatalf("expected fullscreen clarify overlay in cleanup mode, notice=%q", app.NoticeText.Peek())
	}
	tt.Frame()
	if !tt.HasText("选择文本清洗方式") || !tt.HasText("JSON") || !tt.HasText("Markdown") {
		t.Fatalf("expected cleanup clarify title and format options, texts=%v", tt.Texts())
	}

	app.ClarifyAnswers.Set(map[string]core.ClarifyAnswer{
		"1": {State: core.AnswerChosen, Value: "JSON"},
	})
	app.SubmitCleanupClarify(false)

	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && app.Busy.Peek() {
		time.Sleep(15 * time.Millisecond)
	}
	tt.Frame()
	if app.ActiveTab.Peek() != 1 || !strings.Contains(app.ResultText.Peek(), "Alice") || app.ResultPreview.Peek() {
		t.Fatalf("expected raw JSON result in Result tab, tab=%d preview=%v text=%q",
			app.ActiveTab.Peek(), app.ResultPreview.Peek(), app.ResultText.Peek())
	}
}

func TestActiveTabTargetsForOrganizeAndCleanup(t *testing.T) {
	var seenBodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var bodyBuf strings.Builder
		buf := make([]byte, 4096)
		for {
			n, err := r.Body.Read(buf)
			if n > 0 {
				bodyBuf.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		seenBodies = append(seenBodies, bodyBuf.String())
		if strings.Contains(bodyBuf.String(), `"stream":true`) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"【结果】\n清洗后的结果内容"}}]}`)
			fmt.Fprintln(w, `data: [DONE]`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"choices":[{"message":{"content":"整理后的结果内容"}}]}`)
	}))
	defer srv.Close()

	dir := t.TempDir()
	st := store.New(dir, store.NewMemorySecretStore())
	prof := store.DefaultProfile("p1", "Mock")
	prof.BaseURL = srv.URL + "/v1"
	prof.Model = "mock-chat"
	_, _ = st.SaveProfile(prof)
	_ = st.Secrets().Set("p1", "sk-mock")

	app := NewAppState(st, &fakeHost{})
	app.LLM = &llm.Client{HTTP: srv.Client()}
	_ = ui.NewTester(app.RootView, 900, 720)
	app.PostFn = func(fn func()) { fn() }

	app.IntentText.Set("ORIGINAL_SENTINEL")
	app.ResultText.Set("RESULT_SENTINEL")

	// 1. On Result tab: RunActiveOrganize must send RESULT_SENTINEL and update ResultText (preserving IntentText)
	app.ActiveTab.Set(1)
	app.RunActiveOrganize()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && app.Busy.Peek() {
		time.Sleep(15 * time.Millisecond)
	}
	if len(seenBodies) != 1 || !strings.Contains(seenBodies[0], "RESULT_SENTINEL") || strings.Contains(seenBodies[0], "ORIGINAL_SENTINEL") {
		t.Fatalf("expected organize on Result tab to read ResultText only, body=%v", seenBodies)
	}
	if app.ResultText.Peek() != "整理后的结果内容" || app.IntentText.Peek() != "ORIGINAL_SENTINEL" {
		t.Fatalf("expected ResultText updated and IntentText preserved, intent=%q result=%q", app.IntentText.Peek(), app.ResultText.Peek())
	}

	// 2. On Result tab: StartTextCleanup must read current ResultText directly
	app.StartTextCleanup()
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && app.Busy.Peek() {
		time.Sleep(15 * time.Millisecond)
	}
	if len(seenBodies) != 2 || !strings.Contains(seenBodies[1], "整理后的结果内容") || strings.Contains(seenBodies[1], "ORIGINAL_SENTINEL") {
		t.Fatalf("expected cleanup on Result tab to read ResultText only, body=%v", seenBodies)
	}
	if app.ResultText.Peek() != "清洗后的结果内容" {
		t.Fatalf("expected cleaned result in ResultText, got %q", app.ResultText.Peek())
	}

	// 3. On Original tab: RunActiveOrganize must read IntentText
	app.ActiveTab.Set(0)
	app.RunActiveOrganize()
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && app.Busy.Peek() {
		time.Sleep(15 * time.Millisecond)
	}
	if len(seenBodies) != 3 || !strings.Contains(seenBodies[2], "ORIGINAL_SENTINEL") {
		t.Fatalf("expected organize on Original tab to read IntentText, body=%v", seenBodies)
	}
}

func TestDropCaretPositionAndOverlays(t *testing.T) {
	// 1. Verify ComputeDropCaret maps vertical rows and horizontal character positions cleanly
	text := "第一行中文\n第二行测试文本"
	cx, cy, off := ComputeDropCaret(text, ui.TextLines{}, 12+14*2.1, 10+22*1.2, 14, 22)
	if off < len([]rune("第一行中文\n")) || off > len([]rune(text)) {
		t.Fatalf("expected drop offset on line 2, got off=%d cx=%.1f cy=%.1f", off, cx, cy)
	}

	// 2. Verify DropInsertMode setting toggle ("pointer" vs "caret") & reset-to-default
	dir := t.TempDir()
	st := store.New(dir, store.NewMemorySecretStore())
	app := NewAppState(st, &fakeHost{})
	tt := ui.NewTester(app.RootView, 900, 720)

	if app.DropInsertModeSig.Peek() != "pointer" {
		t.Fatalf("expected default dropInsertMode=pointer, got %q", app.DropInsertModeSig.Peek())
	}

	// Pointer mode inserts at explicit runeOff
	app.IntentText.Set("前后")
	app.InsertRefAtDrop("intent", "F1", 1)
	if app.IntentText.Peek() != "前@F1 后" {
		t.Fatalf("expected pointer insert at index 1, got %q", app.IntentText.Peek())
	}

	// Caret mode ignores explicit runeOff and uses current TextSelection
	app.DropInsertModeSig.Set("caret")
	app.ApplyGeneralSettings()
	if st.LoadSettings().DropInsertMode != "caret" {
		t.Fatalf("expected caret mode persisted")
	}
	app.IntentText.Set("甲乙")
	app.IntentRef.SetTextSelection(2, 2)
	app.InsertRefAtDrop("intent", "F2", 0)
	if app.IntentText.Peek() != "甲乙@F2 " {
		t.Fatalf("expected caret mode to insert at selection end, got %q", app.IntentText.Peek())
	}

	// Reset restores pointer mode
	app.ResetSettingField("dropInsertMode")
	if app.DropInsertModeSig.Peek() != "pointer" {
		t.Fatalf("expected reset to pointer mode, got %q", app.DropInsertModeSig.Peek())
	}

	// 3. Verify window-level file drag overlay & editor spotlight overlay render without panic
	app.WindowFileDragOn.Set(true)
	tt.Frame()
	if !tt.HasText("松开添加到文件列表") {
		t.Fatalf("expected window file drop overlay hint, texts=%v", tt.Texts())
	}

	app.UpdateEditorDropPoint("intent", "file", "", ui.Point{X: 120, Y: 220})
	tt.Frame()
	if !tt.HasText("松开添加到文本中作为 @引用") {
		t.Fatalf("expected editor file drop spotlight hint, texts=%v", tt.Texts())
	}
	if !tt.HasText("拖到此处：添加到文件列表") {
		t.Fatalf("expected surrounding non-editor reminder visible while hovering editor, texts=%v", tt.Texts())
	}

	// 4. Verify duplicate file drop feedback:
	// - onto window/list: skips & shows notice with @F1
	// - onto editor (Option A): skips duplicating in list, directly inserts existing @F1 at drop point, and shows notice
	dupFile := filepath.Join(dir, "dup.md")
	_ = os.WriteFile(dupFile, []byte("hello"), 0o600)
	app.AddFiles([]string{dupFile})
	app.ClearNotice()
	app.AddFiles([]string{dupFile})
	if len(app.Files.Peek()) != 1 || !strings.Contains(app.NoticeText.Peek(), "重复文件") || !strings.Contains(app.NoticeText.Peek(), "@F1") {
		t.Fatalf("expected duplicate file skip notice, files=%d notice=%q", len(app.Files.Peek()), app.NoticeText.Peek())
	}
	app.IntentText.Set("头尾")
	app.AddFilesAndInsertRefsAt("intent", []string{dupFile}, 1)
	if len(app.Files.Peek()) != 1 || app.IntentText.Peek() != "头@F1 尾" || !strings.Contains(app.NoticeText.Peek(), "@F1") {
		t.Fatalf("expected Option A duplicate editor drop to insert existing @F1 without duplicating list, files=%d text=%q notice=%q",
			len(app.Files.Peek()), app.IntentText.Peek(), app.NoticeText.Peek())
	}

	// 5. Verify TrayIconStyle setting & BuildTrayIconPNG (color / black / white knocked-out bars)
	host := app.Host.(*fakeHost)
	app.TrayIconStyleSig.Set("black")
	app.ApplyGeneralSettings()
	if host.trayIconStyle != "black" || st.LoadSettings().TrayIconStyle != "black" {
		t.Fatalf("expected trayIconStyle=black applied & persisted, got host=%q store=%q", host.trayIconStyle, st.LoadSettings().TrayIconStyle)
	}
	app.ResetSettingField("trayIconStyle")
	if host.trayIconStyle != "color" || st.LoadSettings().TrayIconStyle != "color" {
		t.Fatalf("expected trayIconStyle reset to color")
	}

	rawIcon, err := os.ReadFile(filepath.Join("..", "..", "assets", "icon.png"))
	if err != nil {
		t.Fatalf("read assets/icon.png: %v", err)
	}
	for _, styleName := range []string{"color", "black", "white"} {
		outPNG, err := BuildTrayIconPNG(rawIcon, styleName)
		if err != nil {
			t.Fatalf("BuildTrayIconPNG(%s): %v", styleName, err)
		}
		img, err := png.Decode(bytes.NewReader(outPNG))
		if err != nil {
			t.Fatalf("decode %s png: %v", styleName, err)
		}
		if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 64 {
			t.Fatalf("expected 64x64 icon for %s, got %v", styleName, img.Bounds())
		}
		// (8, 32) is solid squircle body; (25, 27) is inside a white horizontal bar
		bodyPx := color.NRGBAModel.Convert(img.At(8, 32)).(color.NRGBA)
		barPx := color.NRGBAModel.Convert(img.At(25, 27)).(color.NRGBA)
		switch styleName {
		case "black":
			if bodyPx.A < 250 || bodyPx.R != 0 || bodyPx.G != 0 || bodyPx.B != 0 {
				t.Fatalf("expected pure opaque black body, got %+v", bodyPx)
			}
			if barPx.A != 0 {
				t.Fatalf("expected white bar knocked out to transparent in black icon, got %+v", barPx)
			}
		case "white":
			if bodyPx.A < 250 || bodyPx.R != 255 || bodyPx.G != 255 || bodyPx.B != 255 {
				t.Fatalf("expected pure opaque white body, got %+v", bodyPx)
			}
			if barPx.A != 0 {
				t.Fatalf("expected white bar knocked out to transparent in white icon, got %+v", barPx)
			}
		case "color":
			if bodyPx.A < 250 || bodyPx.B < 150 || barPx.A < 250 || barPx.R < 240 {
				t.Fatalf("expected blue body and white bar in color icon, body=%+v bar=%+v", bodyPx, barPx)
			}
		}
	}

	app.UpdateEditorDropPoint("intent", "ref", "F1", ui.Point{X: 120, Y: 220})
	tt.Frame()
	if !tt.HasText("松开在此处插入 @F1") {
		t.Fatalf("expected internal ref drop hint, texts=%v", tt.Texts())
	}
	app.WindowFileDragOn.Set(false)
	app.clearEditorDrag()
	tt.Frame()
}

func TestSettingsDialogFitsSmallWindowAndHighZoom(t *testing.T) {
	dir := t.TempDir()
	st := store.New(dir, store.NewMemorySecretStore())
	app := NewAppState(st, &fakeHost{})

	// Small minimum-size window (640x520) AND zoomed to 150% (effective 426x346 DIPs)
	tt := ui.NewTester(app.RootView, 640, 520)
	app.OpenSettings(0)
	tt.Frame()
	if !tt.HasText("设置") || !tt.HasText("通用") {
		t.Fatalf("expected Settings dialog visible at 640x520")
	}

	tt.SetZoom(1.5)
	tt.Frame()
	for tab := 0; tab <= 5; tab++ {
		app.SettingsTab.Set(tab)
		tt.Frame()
	}
	if err := tt.Click("CloseSettings"); err != nil {
		t.Fatalf("CloseSettings button must remain clickable inside small zoomed window: %v", err)
	}
	if app.ShowSettings.Peek() {
		t.Fatalf("expected Settings dialog closed cleanly")
	}

	// Verify Result page is directly editable by default (ResultPreview == false)
	if app.ResultPreview.Peek() {
		t.Fatalf("expected ResultPreview=false by default so Result page is directly editable")
	}
	app.ActiveTab.Set(1)
	app.ResultText.Set("可以直接编辑的结果")
	tt.Frame()
	if app.ResultRef == nil {
		t.Fatalf("expected ResultEditor TextArea mounted and editable on Result tab")
	}

	// Verify TrayMenu shortcut sync, auto tray icon style, and hideDockWhenHidden persistence
	host := app.Host.(*fakeHost)
	app.ShortcutInput.Set("CommandOrControl+Shift+P")
	app.TrayIconStyleSig.Set("auto")
	app.HideDockSig.Set(true)
	app.ApplyGeneralSettings()
	if host.trayShortcut != "CommandOrControl+Shift+P" || host.trayIconStyle != "auto" || !host.hideDock {
		t.Fatalf("expected host synced: shortcut=%q icon=%q hideDock=%v", host.trayShortcut, host.trayIconStyle, host.hideDock)
	}
	if !st.LoadSettings().HideDockWhenHidden || st.LoadSettings().TrayIconStyle != "auto" {
		t.Fatalf("expected settings persisted: %+v", st.LoadSettings())
	}

	// Verify Text Model Temperature / MaxTokens / Timeout persistence
	app.NewProfile()
	app.ProfName.Set("CustomTemp")
	app.ProfBaseURL.Set("https://api.deepseek.com/v1")
	app.ProfModel.Set("deepseek-chat")
	app.ProfTempStr.Set("0.7")
	app.ProfMaxTokensStr.Set("8192")
	app.ProfTimeoutStr.Set("180")
	app.SaveCurrentProfileForm()

	saved := st.GetCurrentProfile()
	if saved == nil || saved.Temperature != 0.7 || saved.MaxTokens != 8192 || saved.TimeoutMs != 180000 {
		t.Fatalf("expected temperature=0.7 maxTokens=8192 timeoutMs=180000, got %+v", saved)
	}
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
	tt.Frame()
	if !tt.HasText("交给 AI 判断") || !tt.HasText("写下自己的答案") || !tt.HasText("跳过，直接优化") {
		t.Fatalf("expected fullscreen clarify overlay options, texts=%v", tt.Texts())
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

	// Verify programmatic Mode change keeps segment synced without firing extra LLM calls,
	// and SwitchResultMode updates the result while keeping Mode config.
	prevRound := round
	app.Mode.Set(string(core.ModeMarkdown))
	tt.Frame()
	time.Sleep(30 * time.Millisecond)
	if round != prevRound {
		t.Fatalf("programmatic Mode.Set must not trigger extra LLM call (round %d -> %d)", prevRound, round)
	}
	app.SwitchResultMode(core.ResolvedMarkdown)
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && app.Busy.Peek() {
		time.Sleep(15 * time.Millisecond)
	}
	if app.ResolvedMode.Peek() != string(core.ResolvedMarkdown) {
		t.Fatalf("expected resolved mode markdown, got %q", app.ResolvedMode.Peek())
	}
	if app.Mode.Peek() != string(core.ModeMarkdown) {
		t.Fatalf("expected user mode config preserved as markdown, got %q", app.Mode.Peek())
	}
}
