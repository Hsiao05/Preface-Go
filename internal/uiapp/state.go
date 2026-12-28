package uiapp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"preface-go/internal/core"
	"preface-go/internal/i18n"
	"preface-go/internal/llm"
	"preface-go/internal/speech"
	"preface-go/internal/store"
)

// Host abstracts desktop OS operations so the UI can be tested headlessly without a native window.
type Host interface {
	PickFiles() ([]string, error)
	PickFolders() ([]string, error)
	WriteClipboard(text string) error
	RevealInFolder(path string) error
	SetAlwaysOnTop(on bool)
	SetOpenAtLogin(on bool) error
	RegisterShortcut(acc string) error
	SystemDark() bool
	RefreshTrayMenu(lang, shortcut string)
	SetTrayIconStyle(style string)
	SetHideDockWhenHidden(on bool)
}

// PendingProtectedReplace holds a text transform result awaiting user confirmation because protected tokens changed.
type PendingProtectedReplace struct {
	Action string // tidy | expression | translate
	Target string // "intent" | "result"
	Result string
	Issues []core.ProtectedTokenIssue
}

// AppState owns all reactive signals and business logic controllers for Preface Go.
type AppState struct {
	Store   *store.Store
	LLM     *llm.Client
	Speech  *speech.Client
	Rec     *speech.Recorder
	Host    Host
	PostFn  func(func()) // bound to ui.Current().Post once view mounts

	// Settings & Theme
	Settings    *ui.Signal[store.Settings]
	UILang      *ui.Signal[string]
	DarkMode    *ui.Signal[bool]
	AlwaysOnTop *ui.Signal[bool]

	// Working Draft Signals
	DraftID         string
	IntentText      *ui.Signal[string]
	Files           *ui.Signal[[]core.FileResource]
	Corpora         *ui.Signal[[]core.CorpusResource]
	NextFileNo      int
	NextCorpusNo    int
	Target          *ui.Signal[string] // "local" | "web"
	Mode            *ui.Signal[string] // "auto" | "simple" | "markdown"
	StyleID         *ui.Signal[string]
	ReplyFormat     *ui.Signal[string] // "none" | "markdown" | "plain"
	PromptSelection *ui.Signal[*core.PromptSelection]

	// Result & Optimization State
	ActiveTab        *ui.Signal[int]  // 0 = Original, 1 = Result
	ResultText       *ui.Signal[string]
	ResultPreview    *ui.Signal[bool] // true = Markdown rendered, false = raw edit
	ResultStale      *ui.Signal[bool]
	ResultEdited     bool
	ResolvedMode     *ui.Signal[string]
	StreamingDone    *ui.Signal[bool]
	UsageText        *ui.Signal[string]
	ClarifyOpen        *ui.Signal[bool]
	ClarifyMode        *ui.Signal[string] // "optimize" | "cleanup"
	ClarifyIntent      *ui.Signal[string]
	ClarifyQuestions   *ui.Signal[[]core.ClarifyQuestion]
	ClarifyAnswers     *ui.Signal[map[string]core.ClarifyAnswer]
	ClarifyCorrect     *ui.Signal[string]
	ClarifyCorrectOpen *ui.Signal[bool]
	Session          *core.OptimizationState
	CleanupSession   *core.OptimizationState
	ActivePromptSnap *core.PromptSelection
	FallbackStreak   int

	// Autocomplete (@ref), Caret Tracking & Drag-Drop Indicators
	IntentRef         *ui.TextAreaElement
	IntentLines       ui.Reader[ui.TextLines]
	ResultRef         *ui.TextAreaElement
	ResultLines       ui.Reader[ui.TextLines]
	EditorAreaBox     ui.Element
	AtOpen            *ui.Signal[bool]
	AtQuery           *ui.Signal[string]
	AtStartRune       int
	AtSelected        *ui.Signal[int]
	AtPopupX          *ui.Signal[float32]
	AtPopupY          *ui.Signal[float32]
	EditorDragOn      *ui.Signal[bool]
	WindowFileDragOn  *ui.Signal[bool]
	EditorDragKind    *ui.Signal[string] // "" | "file" | "ref"
	EditorDragRefID   *ui.Signal[string]
	EditorDragTarget  *ui.Signal[string] // "intent" | "result"
	EditorDragMouseX  *ui.Signal[float32]
	EditorDragMouseY  *ui.Signal[float32]
	EditorDropCaretX  *ui.Signal[float32]
	EditorDropCaretY  *ui.Signal[float32]
	EditorDropCaretH  *ui.Signal[float32]
	EditorDropRuneOff *ui.Signal[int]

	// Transient Status
	Busy         *ui.Signal[bool]
	BusyStatus   *ui.Signal[string]
	Recording    *ui.Signal[bool]
	RecordLevel  *ui.Signal[float32]
	NoticeText       *ui.Signal[string]
	NoticeKind       *ui.Signal[string] // info | warn | error
	CopyFlash        *ui.Signal[bool]
	CanUndoClear     *ui.Signal[bool]
	ClearUndoSeconds *ui.Signal[int]

	// Dialog Open Signals & Editors
	ShowSettings      *ui.Signal[bool]
	SettingsTab       *ui.Signal[int]
	ShowPromptLib     *ui.Signal[bool]
	PromptLibItems    *ui.Signal[[]core.PromptLibraryItem]
	PromptLibSearch   *ui.Signal[string]
	PromptLibEditID   *ui.Signal[string]
	PromptLibTitle    *ui.Signal[string]
	PromptLibContent  *ui.Signal[string]

	ShowCorpusModal *ui.Signal[bool]
	CorpusEditID    string
	CorpusTitle     *ui.Signal[string]
	CorpusContent   *ui.Signal[string]

	ShowFileModal *ui.Signal[bool]
	FileEditID    *ui.Signal[string]
	FileNote      *ui.Signal[string]
	FilePerm      *ui.Signal[string]

	ShowAudioModal  *ui.Signal[bool]
	AudioFileID     *ui.Signal[string]
	AudioResult     *ui.Signal[string]
	AudioBusy       *ui.Signal[bool]

	ShowCopyIssues *ui.Signal[bool]
	CopyIssues     *ui.Signal[core.PreCopyCheckResult]
	CopyPendingBody string

	ShowProtectedDlg *ui.Signal[bool]
	PendingReplace   *ui.Signal[*PendingProtectedReplace]

	ShowUploadList *ui.Signal[bool]
	UploadFiles    *ui.Signal[[]core.FileResource]

	// Settings Form Signals
	Profiles         *ui.Signal[[]store.ModelProfile]
	SelectedProfID   *ui.Signal[string]
	ProfName         *ui.Signal[string]
	ProfFormat       *ui.Signal[string]
	ProfBaseURL      *ui.Signal[string]
	ProfModel        *ui.Signal[string]
	ProfTempStr      *ui.Signal[string]
	ProfMaxTokensStr *ui.Signal[string]
	ProfTimeoutStr   *ui.Signal[string]
	ProfAPIKey       *ui.Signal[string]
	ProfHasKey       *ui.Signal[bool]
	ProfTestMsg      *ui.Signal[string]
	SpeechProfiles   *ui.Signal[[]store.SpeechProfile]
	SelectedSpeechID *ui.Signal[string]
	SpeechName       *ui.Signal[string]
	SpeechPreset     *ui.Signal[string]
	SpeechBaseURL    *ui.Signal[string]
	SpeechModel      *ui.Signal[string]
	SpeechAPIType    *ui.Signal[string]
	SpeechLang       *ui.Signal[string]
	SpeechAPIKey     *ui.Signal[string]
	SpeechHasKey     *ui.Signal[bool]
	SpeechTestMsg    *ui.Signal[string]
	StyleItems       *ui.Signal[[]store.StyleItem]
	SelectedStyleID  *ui.Signal[string]
	StyleEditName    *ui.Signal[string]
	StyleEditText    *ui.Signal[string]
	StyleSamplesText *ui.Signal[string]
	StyleIsCustom    *ui.Signal[bool]
	StyleIsStyleKind *ui.Signal[bool]
	StyleSaveMsg     *ui.Signal[string]
	GeneralSaveMsg   *ui.Signal[string]
	HistorySnaps      *ui.Signal[[]store.DraftSnapshot]
	ShortcutInput     *ui.Signal[string]
	ShortcutRecording *ui.Signal[bool]
	ModelPresetSig    *ui.Signal[string]
	ZoomSig           *ui.Signal[float64]
	FontFamilySig     *ui.Signal[string]
	FontSizeSig       *ui.Signal[float64]
	SystemFonts       []string
	TransTargetInput  *ui.Signal[string]
	TransPresetSig    *ui.Signal[string]
	TransCustomSig    *ui.Signal[string]
	AutoLaunchSig     *ui.Signal[bool]
	HideDockSig       *ui.Signal[bool]
	ShowTokenSig      *ui.Signal[bool]
	ThemeChoice       *ui.Signal[string]
	TrayIconStyleSig  *ui.Signal[string]
	CorpusInfoChoice  *ui.Signal[string]
	MaxQuestionsStr   *ui.Signal[string]
	RetentionSig      *ui.Signal[string]
	DropInsertModeSig *ui.Signal[string]

	mu           sync.Mutex
	cancelRun    context.CancelFunc
	draftEpoch   uint64
	undoGen      uint64
	undoTimer    *time.Timer
	debounceMap  map[string]*time.Timer
	suppressSave bool
}

// NewAppState hydrates reactive signals from Store.
func NewAppState(st *store.Store, host Host) *AppState {
	cfg := st.LoadSettings()
	draft := st.LoadCurrentDraft()
	pl := st.LoadPromptLibrary()
	pf := st.LoadProfiles()
	spf := st.LoadSpeechProfiles()
	sf := st.LoadStyles()

	dark := false
	switch cfg.Theme {
	case "dark":
		dark = true
	case "light":
		dark = false
	default:
		if host != nil {
			dark = host.SystemDark()
		}
	}

	target := string(draft.Target)
	if target == "" {
		target = string(cfg.DefaultTarget)
	}
	mode := string(draft.Mode)
	if mode == "" {
		mode = string(cfg.DefaultMode)
	}
	styleID := draft.StyleID
	if styleID == "" {
		styleID = cfg.DefaultStyleID
	}
	replyFmt := string(draft.ReplyFormat)
	if replyFmt == "" {
		replyFmt = string(cfg.DefaultReplyFormat)
	}
	resText := ""
	resStale := false
	resEdited := false
	if draft.Result != nil {
		resText = draft.Result.Text
		resStale = draft.Result.Stale
		resEdited = draft.Result.EditedByUser
	}

	sysFonts := append([]string{""}, store.ListSystemFonts()...)
	if cfg.FontFamily != "" {
		found := false
		for _, f := range sysFonts {
			if f == cfg.FontFamily {
				found = true
				break
			}
		}
		if !found {
			sysFonts = append(sysFonts, cfg.FontFamily)
		}
	}
	transPreset := "__custom"
	transCustom := cfg.TranslationTarget
	for _, l := range core.TranslationLanguages {
		if l.ID == cfg.TranslationTarget {
			transPreset = l.ID
			transCustom = ""
			break
		}
	}
	zoom := cfg.Zoom
	if zoom < 0.7 || zoom > 1.5 {
		zoom = 1
	}
	fontSize := cfg.FontSize
	if fontSize < 11 || fontSize > 22 {
		fontSize = 13.5
	}

	stApp := &AppState{
		Store:            st,
		LLM:              llm.NewClient(),
		Speech:           speech.NewClient(),
		Rec:              &speech.Recorder{},
		Host:             host,
		Settings:         ui.NewSignalFunc(cfg, nil),
		UILang:           ui.NewSignal(cfg.UILanguage),
		DarkMode:         ui.NewSignal(dark),
		AlwaysOnTop:      ui.NewSignal(cfg.AlwaysOnTop),
		DraftID:          draft.ID,
		IntentText:       ui.NewSignal(draft.IntentText),
		Files:            ui.NewSignalFunc(draft.Files, nil),
		Corpora:          ui.NewSignalFunc(draft.Corpora, nil),
		NextFileNo:       max(1, draft.NextFileNo),
		NextCorpusNo:     max(1, draft.NextCorpusNo),
		Target:           ui.NewSignal(target),
		Mode:             ui.NewSignal(mode),
		StyleID:          ui.NewSignal(styleID),
		ReplyFormat:      ui.NewSignal(replyFmt),
		PromptSelection:  ui.NewSignalFunc(draft.PromptSelection, nil),
		ActiveTab:        ui.NewSignal(0),
		ResultText:       ui.NewSignal(resText),
		ResultPreview:    ui.NewSignal(false),
		ResultStale:      ui.NewSignal(resStale),
		ResultEdited:     resEdited,
		ResolvedMode:     ui.NewSignal(""),
		StreamingDone:    ui.NewSignal(true),
		UsageText:        ui.NewSignal(""),
		ClarifyOpen:        ui.NewSignal(false),
		ClarifyMode:        ui.NewSignal("optimize"),
		ClarifyIntent:      ui.NewSignal(""),
		ClarifyQuestions:   ui.NewSignalFunc([]core.ClarifyQuestion(nil), nil),
		ClarifyAnswers:     ui.NewSignalFunc(map[string]core.ClarifyAnswer{}, nil),
		ClarifyCorrect:     ui.NewSignal(""),
		ClarifyCorrectOpen: ui.NewSignal(false),
		Session:          draft.Optimization,
		FallbackStreak:   draft.FallbackStreak,
		AtOpen:           ui.NewSignal(false),
		AtQuery:          ui.NewSignal(""),
		AtSelected:       ui.NewSignal(0),
		AtPopupX:          ui.NewSignal(float32(14)),
		AtPopupY:          ui.NewSignal(float32(36)),
		EditorDragOn:      ui.NewSignal(false),
		WindowFileDragOn:  ui.NewSignal(false),
		EditorDragKind:    ui.NewSignal(""),
		EditorDragRefID:   ui.NewSignal(""),
		EditorDragTarget:  ui.NewSignal("intent"),
		EditorDragMouseX:  ui.NewSignal(float32(0)),
		EditorDragMouseY:  ui.NewSignal(float32(0)),
		EditorDropCaretX:  ui.NewSignal(float32(12)),
		EditorDropCaretY:  ui.NewSignal(float32(10)),
		EditorDropCaretH:  ui.NewSignal(float32(22)),
		EditorDropRuneOff: ui.NewSignal(-1),
		Busy:             ui.NewSignal(false),
		BusyStatus:       ui.NewSignal(""),
		Recording:        ui.NewSignal(false),
		RecordLevel:      ui.NewSignal(float32(0)),
		NoticeText:       ui.NewSignal(""),
		NoticeKind:       ui.NewSignal("info"),
		CopyFlash:        ui.NewSignal(false),
		CanUndoClear:     ui.NewSignal(false), // only active during the 10s window right after Clear
		ClearUndoSeconds: ui.NewSignal(0),
		ShowSettings:     ui.NewSignal(false),
		SettingsTab:      ui.NewSignal(0),
		ShowPromptLib:    ui.NewSignal(false),
		PromptLibItems:   ui.NewSignalFunc(pl.Items, nil),
		PromptLibSearch:  ui.NewSignal(""),
		PromptLibEditID:  ui.NewSignal(""),
		PromptLibTitle:   ui.NewSignal(""),
		PromptLibContent: ui.NewSignal(""),
		ShowCorpusModal:  ui.NewSignal(false),
		CorpusTitle:      ui.NewSignal(""),
		CorpusContent:    ui.NewSignal(""),
		ShowFileModal:    ui.NewSignal(false),
		FileEditID:       ui.NewSignal(""),
		FileNote:         ui.NewSignal(""),
		FilePerm:         ui.NewSignal(string(core.PermEditable)),
		ShowAudioModal:   ui.NewSignal(false),
		AudioFileID:      ui.NewSignal(""),
		AudioResult:      ui.NewSignal(""),
		AudioBusy:        ui.NewSignal(false),
		ShowCopyIssues:   ui.NewSignal(false),
		CopyIssues:       ui.NewSignalFunc(core.PreCopyCheckResult{}, nil),
		ShowProtectedDlg: ui.NewSignal(false),
		PendingReplace:   ui.NewSignalFunc[*PendingProtectedReplace](nil, nil),
		ShowUploadList:   ui.NewSignal(false),
		UploadFiles:      ui.NewSignalFunc([]core.FileResource(nil), nil),
		Profiles:         ui.NewSignalFunc(pf.Profiles, nil),
		SelectedProfID:   ui.NewSignal(""),
		ProfName:         ui.NewSignal(""),
		ProfFormat:       ui.NewSignal(string(core.FormatOpenAI)),
		ProfBaseURL:      ui.NewSignal(""),
		ProfModel:        ui.NewSignal(""),
		ProfTempStr:      ui.NewSignal("0.3"),
		ProfMaxTokensStr: ui.NewSignal("4096"),
		ProfTimeoutStr:   ui.NewSignal("120"),
		ProfAPIKey:       ui.NewSignal(""),
		ProfHasKey:       ui.NewSignal(false),
		ProfTestMsg:      ui.NewSignal(""),
		SpeechProfiles:   ui.NewSignalFunc(spf.Profiles, nil),
		SelectedSpeechID: ui.NewSignal(""),
		SpeechName:       ui.NewSignal(""),
		SpeechPreset:     ui.NewSignal(cfg.Speech.Preset),
		SpeechBaseURL:    ui.NewSignal(cfg.Speech.BaseURL),
		SpeechModel:      ui.NewSignal(cfg.Speech.Model),
		SpeechAPIType:    ui.NewSignal(cfg.Speech.APIType),
		SpeechLang:       ui.NewSignal(cfg.Speech.Language),
		SpeechAPIKey:     ui.NewSignal(""),
		SpeechHasKey:     ui.NewSignal(st.Secrets().Has(store.SpeechSecretKey)),
		SpeechTestMsg:    ui.NewSignal(""),
		StyleItems:       ui.NewSignalFunc(sf.Items, nil),
		SelectedStyleID:  ui.NewSignal("role"),
		StyleEditName:    ui.NewSignal(""),
		StyleEditText:    ui.NewSignal(""),
		StyleSamplesText: ui.NewSignal(""),
		StyleIsCustom:    ui.NewSignal(false),
		StyleIsStyleKind: ui.NewSignal(false),
		StyleSaveMsg:     ui.NewSignal(""),
		GeneralSaveMsg:   ui.NewSignal(""),
		HistorySnaps:      ui.NewSignalFunc([]store.DraftSnapshot(nil), nil),
		ShortcutInput:     ui.NewSignal(cfg.Shortcut),
		ShortcutRecording: ui.NewSignal(false),
		ModelPresetSig:    ui.NewSignal("deepseek"),
		ZoomSig:           ui.NewSignal(zoom),
		FontFamilySig:     ui.NewSignal(cfg.FontFamily),
		FontSizeSig:       ui.NewSignal(fontSize),
		SystemFonts:       sysFonts,
		TransTargetInput:  ui.NewSignal(cfg.TranslationTarget),
		TransPresetSig:    ui.NewSignal(transPreset),
		TransCustomSig:    ui.NewSignal(transCustom),
		AutoLaunchSig:     ui.NewSignal(cfg.AutoLaunch),
		HideDockSig:       ui.NewSignal(cfg.HideDockWhenHidden),
		ShowTokenSig:      ui.NewSignal(cfg.ShowTokenUsage),
		ThemeChoice:       ui.NewSignal(cfg.Theme),
		TrayIconStyleSig:  ui.NewSignal(cfg.TrayIconStyle),
		CorpusInfoChoice:  ui.NewSignal(cfg.CorpusInfo),
		MaxQuestionsStr:   ui.NewSignal(fmt.Sprintf("%d", cfg.MaxQuestions)),
		RetentionSig:      ui.NewSignal(fmt.Sprintf("%d", cfg.SnapshotRetentionMinutes)),
		DropInsertModeSig: ui.NewSignal(cfg.DropInsertMode),
	}

	if draft.Optimization != nil {
		stApp.ClarifyIntent.Set(draft.Optimization.Intent)
		stApp.ResolvedMode.Set(string(draft.Optimization.ResolvedMode))
		if len(draft.Optimization.Questions) > 0 && resText == "" {
			stApp.ClarifyQuestions.Set(draft.Optimization.Questions)
			if draft.Optimization.Answers != nil {
				stApp.ClarifyAnswers.Set(draft.Optimization.Answers)
			}
			stApp.ClarifyOpen.Set(true)
		}
	}
	stApp.loadSelectedProfileForm(pf)
	stApp.loadSelectedSpeechForm(spf)
	stApp.loadSelectedStyleForm("role")
	stApp.debounceMap = make(map[string]*time.Timer)
	return stApp
}

// debounce runs fn after delay d, canceling any earlier pending call with the same key.
func (a *AppState) debounce(key string, d time.Duration, fn func()) {
	a.mu.Lock()
	if a.debounceMap == nil {
		a.debounceMap = make(map[string]*time.Timer)
	}
	if old, ok := a.debounceMap[key]; ok {
		old.Stop()
	}
	a.debounceMap[key] = time.AfterFunc(d, func() {
		a.post(fn)
	})
	a.mu.Unlock()
}

// ClearUndoWindow cancels any active Undo Clear countdown and switches back to the Clear icon.
func (a *AppState) ClearUndoWindow() {
	a.mu.Lock()
	a.undoGen++
	if a.undoTimer != nil {
		a.undoTimer.Stop()
		a.undoTimer = nil
	}
	a.mu.Unlock()
	if a.CanUndoClear.Peek() {
		a.CanUndoClear.Set(false)
	}
	if a.ClearUndoSeconds.Peek() != 0 {
		a.ClearUndoSeconds.Set(0)
	}
}

func (a *AppState) startUndoWindow() {
	a.mu.Lock()
	a.undoGen++
	gen := a.undoGen
	if a.undoTimer != nil {
		a.undoTimer.Stop()
	}
	a.mu.Unlock()

	a.ClearUndoSeconds.Set(10)
	a.CanUndoClear.Set(true)

	var tick func(left int)
	tick = func(left int) {
		a.mu.Lock()
		if a.undoGen != gen {
			a.mu.Unlock()
			return
		}
		a.undoTimer = time.AfterFunc(1*time.Second, func() {
			a.post(func() {
				a.mu.Lock()
				if a.undoGen != gen {
					a.mu.Unlock()
					return
				}
				a.mu.Unlock()
				next := left - 1
				if next <= 0 {
					a.ClearUndoWindow()
					return
				}
				a.ClearUndoSeconds.Set(next)
				tick(next)
			})
		})
		a.mu.Unlock()
	}
	tick(10)
}

func (a *AppState) T(key string, params ...string) string {
	return i18n.T(a.UILang.Get(), key, params...)
}

func (a *AppState) TPeek(key string, params ...string) string {
	return i18n.T(a.UILang.Peek(), key, params...)
}

func (a *AppState) post(fn func()) {
	if a.PostFn != nil {
		a.PostFn(fn)
		return
	}
	fn()
}

func (a *AppState) SetNotice(kind, text string) {
	a.NoticeKind.Set(kind)
	a.NoticeText.Set(text)
}

func (a *AppState) ClearNotice() {
	a.NoticeText.Set("")
}

// SnapshotDraft serializes the current UI signals into a core.Draft.
func (a *AppState) SnapshotDraft() core.Draft {
	var res *core.DraftResult
	if txt := a.ResultText.Peek(); txt != "" {
		res = &core.DraftResult{
			Text:         txt,
			EditedByUser: a.ResultEdited,
			Stale:        a.ResultStale.Peek(),
		}
	}
	return core.Draft{
		ID:              a.DraftID,
		Status:          "editing",
		IntentText:      a.IntentText.Peek(),
		Files:           append([]core.FileResource(nil), a.Files.Peek()...),
		Corpora:         append([]core.CorpusResource(nil), a.Corpora.Peek()...),
		NextFileNo:      a.NextFileNo,
		NextCorpusNo:    a.NextCorpusNo,
		Target:          core.Target(a.Target.Peek()),
		Mode:            core.Mode(a.Mode.Peek()),
		StyleID:         a.StyleID.Peek(),
		ReplyFormat:     core.ReplyFormat(a.ReplyFormat.Peek()),
		Optimization:    a.Session,
		Result:          res,
		FallbackStreak:  a.FallbackStreak,
		PromptSelection: a.PromptSelection.Peek(),
		UpdatedAt:       time.Now().UnixMilli(),
	}
}

func (a *AppState) PersistDraft() {
	_ = a.Store.SaveCurrentDraft(a.SnapshotDraft())
}

func (a *AppState) MarkResultStaleIfNeeded() {
	if a.ResultText.Peek() != "" && !a.ResultStale.Peek() {
		a.ResultStale.Set(true)
	}
}

// ---------- Resources: Files & Corpora ----------

func (a *AppState) addFilesInternal(paths []string) (accepted []core.FileResource, duplicates []core.FileResource) {
	if len(paths) == 0 {
		return nil, nil
	}
	existing := a.Files.Peek()
	known := make(map[string]core.FileResource, len(existing))
	for _, f := range existing {
		known[strings.ToLower(f.Path)] = f
	}
	dupSeen := make(map[string]bool)

	skippedDirWeb := false
	isLocal := a.Target.Peek() == string(core.TargetLocal)
	for _, p := range paths {
		p = filepath.Clean(strings.TrimSpace(p))
		if p == "" || p == "." {
			continue
		}
		key := strings.ToLower(p)
		if exist, ok := known[key]; ok {
			if !dupSeen[key] {
				dupSeen[key] = true
				duplicates = append(duplicates, exist)
			}
			continue
		}
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if info.IsDir() {
			if !isLocal {
				skippedDirWeb = true
				continue
			}
			res := core.FileResource{
				Name:       filepath.Base(p),
				Path:       p,
				Ext:        "",
				Size:       0,
				MTime:      info.ModTime().UnixMilli(),
				Permission: core.PermEditable,
				IsDir:      true,
			}
			known[key] = res
			accepted = append(accepted, res)
			continue
		}
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), ".")
		res := core.FileResource{
			Name:       filepath.Base(p),
			Path:       p,
			Ext:        ext,
			Size:       info.Size(),
			MTime:      info.ModTime().UnixMilli(),
			Permission: core.PermEditable,
		}
		known[key] = res
		accepted = append(accepted, res)
	}
	if skippedDirWeb {
		a.SetNotice("warn", a.TPeek("res.folderWebIgnored"))
	}
	if len(accepted) == 0 {
		return nil, duplicates
	}

	alloc := core.AllocateIDs(core.AllocationInput{
		Files:        existing,
		Corpora:      a.Corpora.Peek(),
		IntentText:   a.IntentText.Peek(),
		NextFileNo:   a.NextFileNo,
		NextCorpusNo: a.NextCorpusNo,
	}, "file", len(accepted))

	for i := range accepted {
		accepted[i].ID = alloc.FileIDs[i]
	}
	a.NextFileNo = alloc.NextFileNo
	a.Files.Set(append(append([]core.FileResource(nil), existing...), accepted...))
	a.ClearUndoWindow()
	a.MarkResultStaleIfNeeded()
	a.PersistDraft()
	return accepted, duplicates
}

func formatDupItems(dups []core.FileResource) string {
	parts := make([]string, 0, len(dups))
	for _, f := range dups {
		parts = append(parts, fmt.Sprintf("%s (@%s)", f.Name, f.ID))
	}
	return strings.Join(parts, "、")
}

func (a *AppState) AddFiles(paths []string) []core.FileResource {
	added, dups := a.addFilesInternal(paths)
	if len(dups) > 0 {
		a.SetNotice("info", a.TPeek("res.dupSkipped", "items", formatDupItems(dups)))
	}
	return added
}

// AddFilesAndInsertRefs adds dropped files and inserts @F1 @F2 at the current caret.
func (a *AppState) AddFilesAndInsertRefs(paths []string) {
	a.AddFilesAndInsertRefsAt("intent", paths, -1)
}

// AddFilesAndInsertRefsAt adds dropped files and inserts @F1 @F2 into target ("intent" | "result")
// at runeOff (when DropInsertMode == "pointer" && runeOff >= 0) or at the current caret.
// Already-attached duplicate files are NOT duplicated in the list; instead their existing @ID is inserted directly.
func (a *AppState) AddFilesAndInsertRefsAt(target string, paths []string, runeOff int) {
	added, dups := a.addFilesInternal(paths)
	if len(added) == 0 && len(dups) == 0 {
		return
	}
	var sb strings.Builder
	for _, f := range added {
		sb.WriteString("@")
		sb.WriteString(f.ID)
		sb.WriteByte(' ')
	}
	for _, f := range dups {
		if f.ID != "" {
			sb.WriteString("@")
			sb.WriteString(f.ID)
			sb.WriteByte(' ')
		}
	}
	if sb.Len() > 0 {
		a.insertTokenAt(target, sb.String(), runeOff)
	}
	if len(dups) > 0 {
		a.SetNotice("info", a.TPeek("res.dupInserted", "items", formatDupItems(dups)))
	}
}

// InsertRefAtCaret inserts @F1 or @C1 into IntentText (replacing active @query if open).
func (a *AppState) InsertRefAtCaret(id string) {
	token := "@" + id + " "
	if a.IntentRef != nil {
		start, end := a.IntentRef.TextSelection()
		if a.AtOpen.Peek() && a.AtStartRune >= 0 && a.AtStartRune <= start {
			a.IntentRef.ReplaceText(a.AtStartRune, end, token)
		} else {
			a.IntentRef.ReplaceText(start, end, token)
		}
		a.AtOpen.Set(false)
		a.IntentRef.Focus()
	} else {
		cur := a.IntentText.Peek()
		if cur != "" && !strings.HasSuffix(cur, " ") && !strings.HasSuffix(cur, "\n") {
			cur += " "
		}
		a.IntentText.Set(cur + token)
		a.AtOpen.Set(false)
	}
	a.MarkResultStaleIfNeeded()
	a.PersistDraft()
}

// InsertRefAtActiveCaret inserts @F1 or @C1 at the cursor of whichever editor tab is active.
func (a *AppState) InsertRefAtActiveCaret(id string) {
	if a.ActiveTab.Peek() == 1 && !a.ResultPreview.Peek() {
		a.insertTokenAt("result", "@"+id+" ", -1)
		return
	}
	a.InsertRefAtCaret(id)
}

// InsertRefAtDrop inserts @F1 or @C1 into target ("intent" | "result") respecting DropInsertMode.
func (a *AppState) InsertRefAtDrop(target, id string, runeOff int) {
	a.insertTokenAt(target, "@"+id+" ", runeOff)
}

func (a *AppState) insertTokenAt(target, token string, runeOff int) {
	usePointer := a.DropInsertModeSig.Peek() != "caret" && runeOff >= 0
	var ta *ui.TextAreaElement
	var sig *ui.Signal[string]
	if target == "result" {
		ta = a.ResultRef
		sig = a.ResultText
	} else {
		ta = a.IntentRef
		sig = a.IntentText
	}

	cur := sig.Peek()
	totalRunes := utf8.RuneCountInString(cur)
	if usePointer {
		if runeOff > totalRunes {
			runeOff = totalRunes
		}
		if ta != nil {
			ta.ReplaceText(runeOff, runeOff, token)
			ta.Focus()
		} else {
			runes := []rune(cur)
			next := string(runes[:runeOff]) + token + string(runes[runeOff:])
			sig.Set(next)
		}
	} else if ta != nil {
		start, end := ta.TextSelection()
		ta.ReplaceText(start, end, token)
		ta.Focus()
	} else {
		if cur != "" && !strings.HasSuffix(cur, " ") && !strings.HasSuffix(cur, "\n") {
			cur += " "
		}
		sig.Set(cur + token)
	}

	if target == "result" {
		a.ResultEdited = true
	} else {
		a.AtOpen.Set(false)
		a.MarkResultStaleIfNeeded()
	}
	a.PersistDraft()
}

// clearEditorDrag resets transient editor drag overlay state.
func (a *AppState) clearEditorDrag() {
	if a.EditorDragOn.Peek() {
		a.EditorDragOn.Set(false)
	}
	if a.EditorDragKind.Peek() != "" {
		a.EditorDragKind.Set("")
	}
	if a.EditorDragRefID.Peek() != "" {
		a.EditorDragRefID.Set("")
	}
	a.EditorDropRuneOff.Set(-1)
}

// UpdateEditorDropPoint maps a window-space pointer coordinate during drag over an editor
// to local coordinates, snapped insertion caret coordinates, and exact rune offset.
func (a *AppState) UpdateEditorDropPoint(target, kind, refID string, winPt ui.Point) {
	var ta *ui.TextAreaElement
	var linesReader ui.Reader[ui.TextLines]
	var text string
	if target == "result" {
		ta = a.ResultRef
		linesReader = a.ResultLines
		text = a.ResultText.Peek()
	} else {
		ta = a.IntentRef
		linesReader = a.IntentLines
		text = a.IntentText.Peek()
	}

	localX, localY := float32(20), float32(20)
	if ta != nil {
		b := ta.Bounds()
		if b.W > 0 {
			localX = winPt.X - b.X
			localY = winPt.Y - b.Y
		}
	}

	fontSize := float32(a.FontSizeSig.Peek()) + 0.5
	if fontSize < 11 {
		fontSize = 14
	}
	lineH := fontSize * 1.58

	var l ui.TextLines
	if linesReader != nil {
		l = linesReader.Get()
	}
	caretX, caretY, runeOff := ComputeDropCaret(text, l, localX, localY, fontSize, lineH)

	a.EditorDragTarget.Set(target)
	a.EditorDragKind.Set(kind)
	a.EditorDragRefID.Set(refID)
	a.EditorDragOn.Set(true)
	a.EditorDragMouseX.Set(localX)
	a.EditorDragMouseY.Set(localY)
	a.EditorDropCaretX.Set(caretX)
	a.EditorDropCaretY.Set(caretY)
	a.EditorDropCaretH.Set(lineH)
	a.EditorDropRuneOff.Set(runeOff)

	if a.DropInsertModeSig.Peek() != "caret" && ta != nil && runeOff >= 0 {
		ta.SetTextSelection(runeOff, runeOff)
	}
}

// ComputeDropCaret resolves a local (x, y) inside a TextArea into the snapped caret (cx, cy) and rune offset.
func ComputeDropCaret(text string, l ui.TextLines, localX, localY, fontSize, lineH float32) (caretX, caretY float32, runeOff int) {
	originX := l.Origin.X
	originY := l.Origin.Y
	if originX <= 0 {
		originX = 12
	}
	if originY <= 0 {
		originY = 10
	}
	runes := []rune(text)
	if len(runes) == 0 {
		return originX, originY, 0
	}

	// Build paragraph rune spans [start, end)
	type paraSpan struct{ start, end int }
	var paras []paraSpan
	pStart := 0
	for i, r := range runes {
		if r == '\n' {
			paras = append(paras, paraSpan{pStart, i})
			pStart = i + 1
		}
	}
	paras = append(paras, paraSpan{pStart, len(runes)})

	contentY := localY - originY + l.ScrollY
	if contentY < 0 {
		contentY = 0
	}

	paraIdx := 0
	if l.Count() > 0 {
		paraIdx = l.At(contentY)
		if paraIdx < 0 {
			paraIdx = 0
		}
		if paraIdx >= len(paras) {
			paraIdx = len(paras) - 1
		}
	} else {
		paraIdx = int(contentY / lineH)
		if paraIdx < 0 {
			paraIdx = 0
		}
		if paraIdx >= len(paras) {
			paraIdx = len(paras) - 1
		}
	}

	ps := paras[paraIdx]
	paraLen := ps.end - ps.start

	// Determine wrapped visual row inside paragraph
	rows := []int{0}
	var paraTop float32
	if l.Count() > 0 && paraIdx < l.Count() {
		paraTop = l.Top(paraIdx)
		if r := l.Rows(paraIdx); len(r) > 0 {
			rows = r
		}
	} else {
		paraTop = float32(paraIdx) * lineH
	}

	rowH := lineH
	if l.Count() > 0 && paraIdx < l.Count() {
		nextTop := l.Top(paraIdx + 1)
		if nextTop > paraTop && len(rows) > 0 {
			rowH = (nextTop - paraTop) / float32(len(rows))
		}
	}

	relParaY := contentY - paraTop
	rowIdx := 0
	if relParaY > 0 && rowH > 0 {
		rowIdx = int(relParaY / rowH)
	}
	if rowIdx < 0 {
		rowIdx = 0
	}
	if rowIdx >= len(rows) {
		rowIdx = len(rows) - 1
	}

	rowStart := rows[rowIdx]
	rowEnd := paraLen
	if rowIdx+1 < len(rows) {
		rowEnd = rows[rowIdx+1]
	}
	if rowStart > paraLen {
		rowStart = paraLen
	}
	if rowEnd > paraLen {
		rowEnd = paraLen
	}

	// Horizontal character walk within this visual row
	relX := localX - originX
	if relX < 0 {
		relX = 0
	}
	var accX float32
	chosen := rowStart
	for i := rowStart; i < rowEnd; i++ {
		r := runes[ps.start+i]
		w := approxRuneWidth(r, fontSize)
		if relX < accX+w*0.5 {
			chosen = i
			break
		}
		accX += w
		chosen = i + 1
	}

	caretX = originX + accX
	caretY = originY + paraTop - l.ScrollY + float32(rowIdx)*rowH
	runeOff = ps.start + chosen
	return caretX, caretY, runeOff
}

func approxRuneWidth(r rune, fontSize float32) float32 {
	switch {
	case r == ' ':
		return fontSize * 0.30
	case r == '\t':
		return fontSize * 1.40
	case r > 0x7f:
		return fontSize * 1.00
	case (r >= 'A' && r <= 'Z') || r == 'm' || r == 'w' || r == '@':
		return fontSize * 0.66
	case r == 'i' || r == 'l' || r == 'I' || r == '.' || r == ',' || r == '!' || r == ':' || r == ';':
		return fontSize * 0.28
	default:
		return fontSize * 0.54
	}
}

func (a *AppState) PickAndAddFiles() {
	if a.Host == nil {
		return
	}
	go func() {
		paths, err := a.Host.PickFiles()
		if err != nil || len(paths) == 0 {
			return
		}
		a.post(func() { a.AddFiles(paths) })
	}()
}

// PickAndAddFolders lets the user select whole folders directly (only in Local Agent mode).
func (a *AppState) PickAndAddFolders() {
	if a.Host == nil || a.Target.Peek() != string(core.TargetLocal) {
		return
	}
	go func() {
		paths, err := a.Host.PickFolders()
		if err != nil || len(paths) == 0 {
			return
		}
		a.post(func() { a.AddFiles(paths) })
	}()
}

func (a *AppState) RemoveFile(id string) {
	files := a.Files.Peek()
	next := make([]core.FileResource, 0, len(files))
	for _, f := range files {
		if f.ID != id {
			next = append(next, f)
		}
	}
	a.Files.Set(next)
	a.MarkResultStaleIfNeeded()
	a.PersistDraft()
}

func (a *AppState) OpenFileModal(id string) {
	for _, f := range a.Files.Peek() {
		if f.ID == id {
			a.FileEditID.Set(f.ID)
			a.FileNote.Set(f.Note)
			a.FilePerm.Set(string(f.Permission))
			a.ShowFileModal.Set(true)
			return
		}
	}
}

func (a *AppState) SaveFileModal() {
	id := a.FileEditID.Peek()
	files := append([]core.FileResource(nil), a.Files.Peek()...)
	for i := range files {
		if files[i].ID == id {
			files[i].Note = strings.TrimSpace(a.FileNote.Peek())
			files[i].Permission = core.Permission(a.FilePerm.Peek())
			break
		}
	}
	a.Files.Set(files)
	a.ShowFileModal.Set(false)
	a.MarkResultStaleIfNeeded()
	a.PersistDraft()
}

func (a *AppState) OpenAddCorpus() {
	a.CorpusEditID = ""
	a.CorpusTitle.Set("")
	a.CorpusContent.Set("")
	a.ShowCorpusModal.Set(true)
}

func (a *AppState) OpenEditCorpus(id string) {
	for _, c := range a.Corpora.Peek() {
		if c.ID == id {
			a.CorpusEditID = c.ID
			a.CorpusTitle.Set(c.Title)
			a.CorpusContent.Set(c.Content)
			a.ShowCorpusModal.Set(true)
			return
		}
	}
}

func (a *AppState) SaveCorpusModal() {
	content := strings.TrimSpace(a.CorpusContent.Peek())
	if content == "" {
		a.ShowCorpusModal.Set(false)
		return
	}
	title := strings.TrimSpace(a.CorpusTitle.Peek())
	src := core.TitleSourceNone
	if title != "" {
		src = core.TitleSourceUser
	}
	corpora := append([]core.CorpusResource(nil), a.Corpora.Peek()...)

	if a.CorpusEditID != "" {
		for i := range corpora {
			if corpora[i].ID == a.CorpusEditID {
				corpora[i].Title = title
				corpora[i].TitleSource = src
				corpora[i].Content = content
				corpora[i].Chars = utf8.RuneCountInString(content)
				break
			}
		}
	} else {
		id, _, nextC := core.AllocateOneID(core.AllocationInput{
			Files:        a.Files.Peek(),
			Corpora:      corpora,
			IntentText:   a.IntentText.Peek(),
			NextFileNo:   a.NextFileNo,
			NextCorpusNo: a.NextCorpusNo,
		}, "corpus")
		a.NextCorpusNo = nextC
		corpora = append(corpora, core.CorpusResource{
			ID:          id,
			Title:       title,
			TitleSource: src,
			Content:     content,
			Chars:       utf8.RuneCountInString(content),
			CreatedAt:   time.Now().UnixMilli(),
		})
	}
	a.Corpora.Set(corpora)
	a.ShowCorpusModal.Set(false)
	a.ClearUndoWindow()
	a.MarkResultStaleIfNeeded()
	a.PersistDraft()
}

func (a *AppState) AddCorpusDirect(title, content string, src core.TitleSource) string {
	corpora := append([]core.CorpusResource(nil), a.Corpora.Peek()...)
	id, _, nextC := core.AllocateOneID(core.AllocationInput{
		Files:        a.Files.Peek(),
		Corpora:      corpora,
		IntentText:   a.IntentText.Peek(),
		NextFileNo:   a.NextFileNo,
		NextCorpusNo: a.NextCorpusNo,
	}, "corpus")
	a.NextCorpusNo = nextC
	corpora = append(corpora, core.CorpusResource{
		ID:          id,
		Title:       title,
		TitleSource: src,
		Content:     content,
		Chars:       utf8.RuneCountInString(content),
		CreatedAt:   time.Now().UnixMilli(),
	})
	a.Corpora.Set(corpora)
	a.MarkResultStaleIfNeeded()
	a.PersistDraft()
	return id
}

func (a *AppState) RemoveCorpus(id string) {
	corpora := a.Corpora.Peek()
	next := make([]core.CorpusResource, 0, len(corpora))
	for _, c := range corpora {
		if c.ID != id {
			next = append(next, c)
		}
	}
	a.Corpora.Set(next)
	a.MarkResultStaleIfNeeded()
	a.PersistDraft()
}

// AppendIntentText appends voice or transcribed text cleanly to IntentText.
func (a *AppState) AppendIntentText(extra string) {
	extra = strings.TrimSpace(extra)
	if extra == "" {
		return
	}
	cur := a.IntentText.Peek()
	if strings.TrimSpace(cur) == "" {
		a.IntentText.Set(extra)
	} else if strings.HasSuffix(cur, "\n") {
		a.IntentText.Set(cur + extra)
	} else {
		a.IntentText.Set(cur + "\n" + extra)
	}
	a.MarkResultStaleIfNeeded()
	a.PersistDraft()
}

// ---------- Clear & Undo Clear ----------

func (a *AppState) ClearDraft() {
	cur := a.SnapshotDraft()
	if strings.TrimSpace(cur.IntentText) == "" && len(cur.Files) == 0 && len(cur.Corpora) == 0 && cur.Result == nil {
		return
	}
	a.CancelActiveRun()
	_ = a.Store.SavePreviousDraft(cur)
	_ = a.Store.SaveSnapshot(cur)
	a.loadDraftIntoSignals(core.CreateDraft(core.NewDraftID(time.Now())))
	a.startUndoWindow()
	a.PersistDraft()
}

func (a *AppState) UndoClear() {
	prev, ok := a.Store.LoadPreviousDraft()
	if !ok || prev == nil {
		a.ClearUndoWindow()
		return
	}
	a.CancelActiveRun()
	a.ClearUndoWindow()
	a.loadDraftIntoSignals(*prev)
	a.PersistDraft()
}

func (a *AppState) loadDraftIntoSignals(d core.Draft) {
	a.mu.Lock()
	a.draftEpoch++
	a.mu.Unlock()

	cfg := a.Settings.Peek()
	a.DraftID = d.ID
	a.IntentText.Set(d.IntentText)
	a.Files.Set(append([]core.FileResource(nil), d.Files...))
	a.Corpora.Set(append([]core.CorpusResource(nil), d.Corpora...))
	a.NextFileNo = max(1, d.NextFileNo)
	a.NextCorpusNo = max(1, d.NextCorpusNo)
	if d.Target != "" {
		a.Target.Set(string(d.Target))
	} else {
		a.Target.Set(string(cfg.DefaultTarget))
	}
	if d.Mode != "" {
		a.Mode.Set(string(d.Mode))
	} else {
		a.Mode.Set(string(cfg.DefaultMode))
	}
	if d.StyleID != "" {
		a.StyleID.Set(d.StyleID)
	} else {
		a.StyleID.Set(cfg.DefaultStyleID)
	}
	if d.ReplyFormat != "" {
		a.ReplyFormat.Set(string(d.ReplyFormat))
	} else {
		a.ReplyFormat.Set(string(cfg.DefaultReplyFormat))
	}
	a.PromptSelection.Set(d.PromptSelection)
	a.Session = d.Optimization
	a.FallbackStreak = d.FallbackStreak
	a.ClarifyOpen.Set(false)
	a.ClarifyMode.Set("optimize")
	a.ClarifyQuestions.Set(nil)
	a.ClarifyAnswers.Set(map[string]core.ClarifyAnswer{})
	a.ClarifyCorrect.Set("")
	a.ClarifyCorrectOpen.Set(false)
	a.CleanupSession = nil
	a.UsageText.Set("")
	if d.Result != nil && d.Result.Text != "" {
		a.ResultText.Set(d.Result.Text)
		a.ResultStale.Set(d.Result.Stale)
		a.ResultEdited = d.Result.EditedByUser
		a.ActiveTab.Set(1)
	} else {
		a.ResultText.Set("")
		a.ResultStale.Set(false)
		a.ResultEdited = false
		a.ActiveTab.Set(0)
	}
}

// ---------- Copy Prompt Flow ----------

func (a *AppState) ActiveCopyBody() string {
	if a.ActiveTab.Peek() == 1 && strings.TrimSpace(a.ResultText.Peek()) != "" {
		return a.ResultText.Peek()
	}
	if strings.TrimSpace(a.ResultText.Peek()) != "" && !a.ResultStale.Peek() {
		return a.ResultText.Peek()
	}
	return a.IntentText.Peek()
}

func (a *AppState) StartCopyPrompt() {
	body := a.ActiveCopyBody()
	if strings.TrimSpace(body) == "" && len(a.Files.Peek()) == 0 && len(a.Corpora.Peek()) == 0 {
		return
	}
	draft := a.SnapshotDraft()
	missing := map[string]bool{}
	for _, f := range draft.Files {
		if _, err := os.Stat(f.Path); err != nil {
			missing[f.ID] = true
		}
	}
	cfg := a.Settings.Peek()
	check := core.PreCopyCheck(draft, body, missing, cfg.LengthWarnThreshold, a.UILang.Peek())
	if len(check.Issues) > 0 {
		a.CopyPendingBody = body
		a.CopyIssues.Set(check)
		a.ShowCopyIssues.Set(true)
		return
	}
	a.ExecuteCopy(body, nil)
}

func (a *AppState) ExecuteCopy(body string, excluded map[string]bool) {
	a.ShowCopyIssues.Set(false)
	draft := a.SnapshotDraft()
	cfg := a.Settings.Peek()
	assembled := core.AssembleFromDraft(draft, body, cfg.LengthWarnThreshold, excluded)
	if a.Host != nil {
		if err := a.Host.WriteClipboard(assembled.Text); err != nil {
			a.SetNotice("error", err.Error())
			return
		}
	}
	_ = a.Store.SaveSnapshot(draft)
	a.CopyFlash.Set(true)
	go func() {
		time.Sleep(1600 * time.Millisecond)
		a.post(func() { a.CopyFlash.Set(false) })
	}()
	if len(assembled.Uploads) > 0 {
		a.UploadFiles.Set(assembled.Uploads)
		a.ShowUploadList.Set(true)
	}
}

// ---------- LLM Helpers & Operations ----------

func (a *AppState) CancelActiveRun() {
	a.mu.Lock()
	cancel := a.cancelRun
	a.cancelRun = nil
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	a.Busy.Set(false)
	a.BusyStatus.Set("")
	a.StreamingDone.Set(true)
}

func (a *AppState) startRunContext() (context.Context, uint64) {
	a.CancelActiveRun()
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.cancelRun = cancel
	epoch := a.draftEpoch
	a.mu.Unlock()
	return ctx, epoch
}

func (a *AppState) isSameEpoch(epoch uint64) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.draftEpoch == epoch
}

func (a *AppState) currentLLMProfile() (store.ModelProfile, string, bool) {
	prof := a.Store.GetCurrentProfile()
	if prof == nil || strings.TrimSpace(prof.BaseURL) == "" || strings.TrimSpace(prof.Model) == "" {
		a.SetNotice("warn", a.TPeek("settings.needModel"))
		return store.ModelProfile{}, "", false
	}
	key, err := a.Store.Secrets().Get(prof.ID)
	if err != nil || strings.TrimSpace(key) == "" {
		a.SetNotice("warn", a.TPeek("settings.needModel"))
		return store.ModelProfile{}, "", false
	}
	return *prof, key, true
}

func formatUsageText(u *core.UsageInfo) string {
	if u == nil {
		return ""
	}
	if u.Cached > 0 {
		return fmt.Sprintf("in %d (cached %d) · out %d", u.Input, u.Cached, u.Output)
	}
	return fmt.Sprintf("in %d · out %d", u.Input, u.Output)
}

// Optimize runs Preface's full multi-turn prompt optimization flow with streaming & auto ref-remedy.
func (a *AppState) Optimize() {
	intent := strings.TrimSpace(a.IntentText.Peek())
	if intent == "" {
		return
	}
	prof, apiKey, ok := a.currentLLMProfile()
	if !ok {
		return
	}
	cfg := a.Settings.Peek()
	ov := a.Store.BuildPromptOverrides()
	sel := a.PromptSelection.Peek()
	a.ActivePromptSnap = sel

	sysPrompt := core.BuildSystemPrompt(a.StyleID.Peek(), cfg.MaxQuestions, ov, sel)
	userMsg := core.BuildOptimizeUserMessage(core.OptimizeInputParams{
		Mode:            core.Mode(a.Mode.Peek()),
		ReplyFormat:     core.ReplyFormat(a.ReplyFormat.Peek()),
		Files:           a.Files.Peek(),
		Corpora:         a.Corpora.Peek(),
		IntentText:      intent,
		MaxQuestions:    cfg.MaxQuestions,
		CorpusInfo:      cfg.CorpusInfo,
		PromptSelection: sel,
	})
	msgs := []core.ChatTurn{
		{Role: "system", Content: sysPrompt},
		{Role: "user", Content: userMsg},
	}

	ctx, epoch := a.startRunContext()
	a.ClearNotice()
	a.Busy.Set(true)
	a.BusyStatus.Set(a.TPeek("action.analyzing"))
	a.StreamingDone.Set(false)
	a.ClarifyOpen.Set(false)

	filesSnap := append([]core.FileResource(nil), a.Files.Peek()...)
	corporaSnap := append([]core.CorpusResource(nil), a.Corpora.Peek()...)
	isTpl := sel != nil && sel.Mode == core.PromptModeTemplate
	selectedMode := core.Mode(a.Mode.Peek())
	lang := a.UILang.Peek()

	go func() {
		var acc strings.Builder
		res, err := a.LLM.RunChat(ctx, llm.RunOptions{
			Profile:  prof,
			APIKey:   apiKey,
			Messages: msgs,
			Stream:   true,
			OnDelta: func(delta string) {
				acc.WriteString(delta)
				full := acc.String()
				phase := core.DetectStreamPhase(full)
				if phase == "result" {
					body := core.ExtractStreamResult(full)
					a.post(func() {
						if !a.isSameEpoch(epoch) {
							return
						}
						a.BusyStatus.Set(a.TPeek("action.streaming"))
						a.ActiveTab.Set(1)
						a.ResultText.Set(body)
					})
				}
			},
			OnUsage: func(u core.UsageInfo) {
				a.post(func() {
					if a.isSameEpoch(epoch) && a.Settings.Peek().ShowTokenUsage {
						a.UsageText.Set(formatUsageText(&u))
					}
				})
			},
		})
		if err != nil {
			a.post(func() {
				if !a.isSameEpoch(epoch) {
					return
				}
				a.Busy.Set(false)
				a.StreamingDone.Set(true)
				if !errors.Is(err, context.Canceled) {
					a.SetNotice("error", err.Error())
				}
			})
			return
		}
		if res.RetriedURL != "" {
			prof.BaseURL = res.RetriedURL
			_, _ = a.Store.SaveProfile(prof)
		}

		parsed := core.ParseReply(res.Text)
		// Apply AI-generated corpus titles immediately
		if len(parsed.Titles) > 0 {
			a.post(func() {
				if !a.isSameEpoch(epoch) {
					return
				}
				corpora := append([]core.CorpusResource(nil), a.Corpora.Peek()...)
				changed := false
				for i := range corpora {
					if strings.TrimSpace(corpora[i].Title) == "" {
						if t, ok := parsed.Titles[corpora[i].ID]; ok && t != "" {
							corpora[i].Title = t
							corpora[i].TitleSource = core.TitleSourceAI
							changed = true
						}
					}
				}
				if changed {
					a.Corpora.Set(corpora)
				}
			})
		}

		resolved := parsed.Mode
		if resolved == "" {
			if selectedMode == core.ModeMarkdown {
				resolved = core.ResolvedMarkdown
			} else {
				resolved = core.ResolvedSimple
			}
		}

		session := &core.OptimizationState{
			Messages: []core.ChatTurn{
				{Role: "user", Content: userMsg},
				{Role: "assistant", Content: res.Text},
			},
			Intent:       parsed.Intent,
			ResolvedMode: resolved,
			Questions:    parsed.Questions,
			Answers:      map[string]core.ClarifyAnswer{},
		}

		if len(parsed.Questions) > 0 && !parsed.HasResult {
			a.post(func() {
				if !a.isSameEpoch(epoch) {
					return
				}
				a.Session = session
				a.ResolvedMode.Set(string(resolved))
				a.ClarifyIntent.Set(parsed.Intent)
				a.ClarifyQuestions.Set(parsed.Questions)
				a.ClarifyAnswers.Set(map[string]core.ClarifyAnswer{})
				a.ClarifyCorrect.Set("")
				a.ClarifyCorrectOpen.Set(false)
				a.ClarifyMode.Set("optimize")
				a.ClarifyOpen.Set(true)
				a.Busy.Set(false)
				a.StreamingDone.Set(true)
				a.PersistDraft()
			})
			return
		}

		cleaned := core.CleanResultText(parsed.Result, resolved, isTpl)
		// Post-optimize @ref verification & 1-shot auto remedy
		refCheck := core.ValidateRefs(intent, cleaned, filesSnap, corporaSnap)
		if !refCheck.OK && !isTpl {
			remedyMsgs := []core.ChatTurn{
				{Role: "system", Content: sysPrompt},
				{Role: "user", Content: userMsg},
				{Role: "assistant", Content: res.Text},
				{Role: "user", Content: refCheck.RemedyMessage},
			}
			if remRes, remErr := a.LLM.RunChat(ctx, llm.RunOptions{
				Profile:  prof,
				APIKey:   apiKey,
				Messages: remedyMsgs,
				Stream:   false,
			}); remErr == nil {
				remParsed := core.ParseReply(remRes.Text)
				if remParsed.HasResult {
					cleaned = core.CleanResultText(remParsed.Result, resolved, isTpl)
					session.Messages = append(session.Messages,
						core.ChatTurn{Role: "user", Content: refCheck.RemedyMessage},
						core.ChatTurn{Role: "assistant", Content: remRes.Text},
					)
				}
			}
		}

		cmdWarn := core.BuildCommandWarning(intent, cleaned, lang)
		a.post(func() {
			if !a.isSameEpoch(epoch) {
				return
			}
			a.Session = session
			a.ResolvedMode.Set(string(resolved))
			a.ResultText.Set(cleaned)
			a.ResultStale.Set(false)
			a.ResultEdited = false
			a.ActiveTab.Set(1)
			a.Busy.Set(false)
			a.StreamingDone.Set(true)
			if res.Truncated {
				a.SetNotice("warn", "输出达到上限被截断，建议调大 Max Tokens 或切换非推理模型")
			} else if cmdWarn != "" {
				a.SetNotice("warn", cmdWarn)
			}
			a.PersistDraft()
		})
	}()
}

// SubmitClarify continues the cached multi-turn conversation with user answers.
func (a *AppState) SubmitClarify(skip bool) {
	if a.Session == nil {
		a.ClarifyOpen.Set(false)
		return
	}
	prof, apiKey, ok := a.currentLLMProfile()
	if !ok {
		return
	}
	cfg := a.Settings.Peek()
	ov := a.Store.BuildPromptOverrides()
	sel := a.ActivePromptSnap
	sysPrompt := core.BuildSystemPrompt(a.StyleID.Peek(), cfg.MaxQuestions, ov, sel)

	answers := a.ClarifyAnswers.Peek()
	if skip {
		answers = map[string]core.ClarifyAnswer{}
	}
	followMsg := core.BuildClarifyMessage(a.ClarifyQuestions.Peek(), answers, a.ClarifyCorrect.Peek())
	msgs := make([]core.ChatTurn, 0, len(a.Session.Messages)+2)
	msgs = append(msgs, core.ChatTurn{Role: "system", Content: sysPrompt})
	msgs = append(msgs, a.Session.Messages...)
	msgs = append(msgs, core.ChatTurn{Role: "user", Content: followMsg})

	ctx, epoch := a.startRunContext()
	a.ClarifyOpen.Set(false)
	a.Busy.Set(true)
	a.BusyStatus.Set(a.TPeek("action.streaming"))
	a.StreamingDone.Set(false)

	isTpl := sel != nil && sel.Mode == core.PromptModeTemplate
	resolved := core.ResolvedMode(a.ResolvedMode.Peek())
	intent := a.IntentText.Peek()
	lang := a.UILang.Peek()

	go func() {
		var acc strings.Builder
		res, err := a.LLM.RunChat(ctx, llm.RunOptions{
			Profile:  prof,
			APIKey:   apiKey,
			Messages: msgs,
			Stream:   true,
			OnDelta: func(delta string) {
				acc.WriteString(delta)
				if body := core.ExtractStreamResult(acc.String()); body != "" {
					a.post(func() {
						if a.isSameEpoch(epoch) {
							a.ActiveTab.Set(1)
							a.ResultText.Set(body)
						}
					})
				}
			},
		})
		if err != nil {
			a.post(func() {
				if a.isSameEpoch(epoch) {
					a.Busy.Set(false)
					a.StreamingDone.Set(true)
					if !errors.Is(err, context.Canceled) {
						a.SetNotice("error", err.Error())
					}
				}
			})
			return
		}
		parsed := core.ParseReply(res.Text)
		if parsed.Mode != "" {
			resolved = parsed.Mode
		}
		cleaned := core.CleanResultText(parsed.Result, resolved, isTpl)
		cmdWarn := core.BuildCommandWarning(intent, cleaned, lang)
		a.post(func() {
			if !a.isSameEpoch(epoch) {
				return
			}
			a.Session.Messages = append(a.Session.Messages,
				core.ChatTurn{Role: "user", Content: followMsg},
				core.ChatTurn{Role: "assistant", Content: res.Text},
			)
			a.ResolvedMode.Set(string(resolved))
			a.ResultText.Set(cleaned)
			a.ResultStale.Set(false)
			a.ActiveTab.Set(1)
			a.Busy.Set(false)
			a.StreamingDone.Set(true)
			if cmdWarn != "" {
				a.SetNotice("warn", cmdWarn)
			}
			a.PersistDraft()
		})
	}()
}

// SwitchResultMode appends a prefix-cached follow-up to switch between Simple and Markdown.
func (a *AppState) SwitchResultMode(target core.ResolvedMode) {
	if a.Session == nil {
		a.Mode.Set(string(target))
		a.Optimize()
		return
	}
	prof, apiKey, ok := a.currentLLMProfile()
	if !ok {
		return
	}
	cfg := a.Settings.Peek()
	ov := a.Store.BuildPromptOverrides()
	sel := a.ActivePromptSnap
	sysPrompt := core.BuildSystemPrompt(a.StyleID.Peek(), cfg.MaxQuestions, ov, sel)
	followMsg := core.BuildModeSwitchMessage(target)

	msgs := make([]core.ChatTurn, 0, len(a.Session.Messages)+2)
	msgs = append(msgs, core.ChatTurn{Role: "system", Content: sysPrompt})
	msgs = append(msgs, a.Session.Messages...)
	msgs = append(msgs, core.ChatTurn{Role: "user", Content: followMsg})

	ctx, epoch := a.startRunContext()
	a.Busy.Set(true)
	a.BusyStatus.Set(a.TPeek("action.streaming"))
	a.StreamingDone.Set(false)
	isTpl := sel != nil && sel.Mode == core.PromptModeTemplate

	go func() {
		var acc strings.Builder
		res, err := a.LLM.RunChat(ctx, llm.RunOptions{
			Profile:  prof,
			APIKey:   apiKey,
			Messages: msgs,
			Stream:   true,
			OnDelta: func(delta string) {
				acc.WriteString(delta)
				if body := core.ExtractStreamResult(acc.String()); body != "" {
					a.post(func() {
						if a.isSameEpoch(epoch) {
							a.ResultText.Set(body)
						}
					})
				}
			},
		})
		if err != nil {
			a.post(func() {
				if a.isSameEpoch(epoch) {
					a.Busy.Set(false)
					a.StreamingDone.Set(true)
					if !errors.Is(err, context.Canceled) {
						a.SetNotice("error", err.Error())
					}
				}
			})
			return
		}
		parsed := core.ParseReply(res.Text)
		cleaned := core.CleanResultText(parsed.Result, target, isTpl)
		a.post(func() {
			if !a.isSameEpoch(epoch) {
				return
			}
			a.Session.Messages = append(a.Session.Messages,
				core.ChatTurn{Role: "user", Content: followMsg},
				core.ChatTurn{Role: "assistant", Content: res.Text},
			)
			a.ResolvedMode.Set(string(target))
			a.ResultText.Set(cleaned)
			a.ResultStale.Set(false)
			a.Busy.Set(false)
			a.StreamingDone.Set(true)
			a.PersistDraft()
		})
	}()
}

// RunTextTransform executes Tidy / PolishExpression / Organize / Translate on IntentText with protected-token confirmation.
func (a *AppState) RunTextTransform(action string) {
	a.runTransformOn("intent", action, strings.TrimSpace(a.IntentText.Peek()))
}

// RunActiveOrganize organizes whichever tab is currently active:
// on the Result tab (when non-empty), it organizes ResultText in-place;
// on the Original tab, it organizes IntentText in-place.
func (a *AppState) RunActiveOrganize() {
	if a.ActiveTab.Peek() == 1 {
		if res := strings.TrimSpace(a.ResultText.Peek()); res != "" {
			a.runTransformOn("result", "organize", res)
			return
		}
	}
	a.runTransformOn("intent", "organize", strings.TrimSpace(a.IntentText.Peek()))
}

// RunResultTranslate translates ResultText into the user's configured target language in-place.
func (a *AppState) RunResultTranslate() {
	a.runTransformOn("result", "translate", strings.TrimSpace(a.ResultText.Peek()))
}

func (a *AppState) runTransformOn(target, action, source string) {
	if source == "" {
		return
	}
	prof, apiKey, ok := a.currentLLMProfile()
	if !ok {
		return
	}
	cfg := a.Settings.Peek()
	ov := a.Store.BuildPromptOverrides()

	var msgs []core.ChatTurn
	switch action {
	case "tidy":
		msgs = core.BuildTidyMessages(source, ov, a.StyleID.Peek(), cfg.TidyUseStyleSamples)
	case "expression":
		msgs = core.BuildExpressionMessages(source, ov)
	case "organize":
		msgs = core.BuildOrganizeMessages(source, ov, a.StyleID.Peek(), cfg.TidyUseStyleSamples)
	case "translate":
		msgs = core.BuildTranslateMessages(source, cfg.TranslationTarget, ov)
	default:
		return
	}

	ctx, epoch := a.startRunContext()
	a.ClearNotice()
	a.Busy.Set(true)
	a.BusyStatus.Set(a.TPeek("action.working"))

	go func() {
		res, err := a.LLM.RunChat(ctx, llm.RunOptions{
			Profile:  prof,
			APIKey:   apiKey,
			Messages: msgs,
			Stream:   false,
		})
		if err != nil {
			a.post(func() {
				if a.isSameEpoch(epoch) {
					a.Busy.Set(false)
					if !errors.Is(err, context.Canceled) {
						a.SetNotice("error", err.Error())
					}
				}
			})
			return
		}

		out := core.StripOuterCodeFence(res.Text)
		if action == "tidy" {
			out = core.StripMarkdown(core.StripPreamble(out))
		}
		issues := core.FindProtectedTokenIssues(source, out)

		a.post(func() {
			if !a.isSameEpoch(epoch) {
				return
			}
			a.Busy.Set(false)
			if len(issues) > 0 {
				a.PendingReplace.Set(&PendingProtectedReplace{Action: action, Target: target, Result: out, Issues: issues})
				a.ShowProtectedDlg.Set(true)
				return
			}
			a.ApplyTransformedTextTo(target, out)
		})
	}()
}

func (a *AppState) ApplyTransformedText(text string) {
	target := "intent"
	if p := a.PendingReplace.Peek(); p != nil && p.Target != "" {
		target = p.Target
	}
	a.ApplyTransformedTextTo(target, text)
}

func (a *AppState) ApplyTransformedTextTo(target, text string) {
	a.ShowProtectedDlg.Set(false)
	a.PendingReplace.Set(nil)
	if target == "result" {
		a.ResultText.Set(text)
		a.ResultEdited = true
		a.ActiveTab.Set(1)
		a.PersistDraft()
		return
	}
	a.IntentText.Set(text)
	a.ActiveTab.Set(0)
	a.MarkResultStaleIfNeeded()
	a.PersistDraft()
}

func readTextPreview(path string, maxBytes int64) (string, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return "", false, err
	}
	truncated := int64(len(data)) > maxBytes
	if truncated {
		data = data[:maxBytes]
		for len(data) > 0 && !utf8.Valid(data) {
			data = data[:len(data)-1]
		}
	}
	return string(data), truncated, nil
}

func isCleanupTextExt(ext string) bool {
	switch strings.ToLower(strings.TrimPrefix(ext, ".")) {
	case "csv", "tsv", "txt", "md", "markdown", "json", "log":
		return true
	default:
		return false
	}
}

func shouldPreviewCleanupResult(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" {
		return true
	}
	if strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
		return false
	}
	return true
}

// StartTextCleanup runs smart faithful cleanup & structure parsing (webpages, AI chats, social threads, CSV/tables).
// On the Result tab (when ResultText is non-empty), it cleans ResultText directly;
// on the Original tab, it cleans IntentText, attached corpora, and CSV/text files.
// When the format/condensation choice is ambiguous, it opens ClarifyOverlay in "cleanup" mode
// and streams the final cleaned output into the Result tab.
func (a *AppState) StartTextCleanup() {
	var srcText string
	var corpora []core.CorpusResource
	var files []core.FileResource

	if a.ActiveTab.Peek() == 1 && strings.TrimSpace(a.ResultText.Peek()) != "" {
		srcText = strings.TrimSpace(a.ResultText.Peek())
	} else {
		srcText = strings.TrimSpace(a.IntentText.Peek())
		corpora = append([]core.CorpusResource(nil), a.Corpora.Peek()...)
		files = append([]core.FileResource(nil), a.Files.Peek()...)
	}

	var fileName, fileExt string
	fileTruncated := false
	isTabular := core.DetectTabularHint("", srcText)

	// Read attached CSV/TSV files (or fallback text files when IntentText & Corpora are empty) safely up to 200 KB.
	for _, f := range files {
		if f.IsDir || !isCleanupTextExt(f.Ext) {
			continue
		}
		ext := strings.ToLower(strings.TrimPrefix(f.Ext, "."))
		isTableExt := ext == "csv" || ext == "tsv"
		if !isTableExt && (srcText != "" || len(corpora) > 0) {
			continue
		}
		content, trunc, err := readTextPreview(f.Path, 200*1024)
		if err != nil {
			continue
		}
		fileName = f.Name
		fileExt = ext
		fileTruncated = trunc
		if isTableExt {
			isTabular = true
		}
		if srcText == "" {
			srcText = content
		} else {
			corpora = append(corpora, core.CorpusResource{
				ID:      f.ID,
				Title:   f.Name,
				Content: content,
				Chars:   utf8.RuneCountInString(content),
			})
		}
		if trunc {
			a.SetNotice("info", a.TPeek("cleanup.fileTruncated", "name", f.Name))
		}
		break
	}

	if srcText == "" && len(corpora) == 0 {
		a.SetNotice("warn", a.TPeek("cleanup.empty"))
		return
	}

	prof, apiKey, ok := a.currentLLMProfile()
	if !ok {
		return
	}
	cfg := a.Settings.Peek()
	ov := a.Store.BuildPromptOverrides()

	combined := srcText
	for _, c := range corpora {
		combined += "\n" + c.Content
	}
	if !isTabular {
		isTabular = core.DetectTabularHint(fileExt, combined)
	}
	isSocial := core.DetectSocialThreadHint(combined)

	sysPrompt := core.BuildCleanupSystemPrompt(ov, cfg.MaxQuestions)
	userMsg := core.BuildCleanupUserMessage(core.CleanupInputParams{
		SourceText:    srcText,
		Corpora:       corpora,
		FileName:      fileName,
		FileExt:       fileExt,
		FileTruncated: fileTruncated,
		IsTabular:     isTabular,
		IsSocial:      isSocial,
		MaxQuestions:  cfg.MaxQuestions,
	})
	msgs := []core.ChatTurn{
		{Role: "system", Content: sysPrompt},
		{Role: "user", Content: userMsg},
	}

	ctx, epoch := a.startRunContext()
	if !fileTruncated {
		a.ClearNotice()
	}
	a.Busy.Set(true)
	a.BusyStatus.Set(a.TPeek("action.cleaning"))
	a.StreamingDone.Set(false)
	a.ClarifyOpen.Set(false)

	go func() {
		var acc strings.Builder
		res, err := a.LLM.RunChat(ctx, llm.RunOptions{
			Profile:  prof,
			APIKey:   apiKey,
			Messages: msgs,
			Stream:   true,
			OnDelta: func(delta string) {
				acc.WriteString(delta)
				full := acc.String()
				if core.DetectStreamPhase(full) == "result" {
					body := core.ExtractStreamResult(full)
					a.post(func() {
						if !a.isSameEpoch(epoch) {
							return
						}
						a.BusyStatus.Set(a.TPeek("action.streaming"))
						a.ActiveTab.Set(1)
						a.ResultPreview.Set(false)
						a.ResultText.Set(body)
					})
				}
			},
		})
		if err != nil {
			a.post(func() {
				if !a.isSameEpoch(epoch) {
					return
				}
				a.Busy.Set(false)
				a.StreamingDone.Set(true)
				if !errors.Is(err, context.Canceled) {
					a.SetNotice("error", err.Error())
				}
			})
			return
		}

		parsed := core.ParseReply(res.Text)
		session := &core.OptimizationState{
			Messages: []core.ChatTurn{
				{Role: "user", Content: userMsg},
				{Role: "assistant", Content: res.Text},
			},
			Intent:    parsed.Intent,
			Questions: parsed.Questions,
			Answers:   map[string]core.ClarifyAnswer{},
		}

		if len(parsed.Questions) > 0 && !parsed.HasResult {
			a.post(func() {
				if !a.isSameEpoch(epoch) {
					return
				}
				a.CleanupSession = session
				a.ClarifyMode.Set("cleanup")
				a.ClarifyIntent.Set(parsed.Intent)
				a.ClarifyQuestions.Set(parsed.Questions)
				a.ClarifyAnswers.Set(map[string]core.ClarifyAnswer{})
				a.ClarifyCorrect.Set("")
				a.ClarifyCorrectOpen.Set(false)
				a.ClarifyOpen.Set(true)
				a.Busy.Set(false)
				a.StreamingDone.Set(true)
			})
			return
		}

		finalOut := res.Text
		if parsed.HasResult {
			finalOut = parsed.Result
		}
		finalOut = strings.TrimSpace(finalOut)
		a.post(func() {
			if !a.isSameEpoch(epoch) {
				return
			}
			a.CleanupSession = session
			a.ResultPreview.Set(false)
			a.ResultText.Set(finalOut)
			a.ResultStale.Set(false)
			a.ResultEdited = false
			a.ActiveTab.Set(1)
			a.Busy.Set(false)
			a.StreamingDone.Set(true)
			a.PersistDraft()
		})
	}()
}

// SubmitCleanupClarify continues the text cleanup session with user format & condensation answers.
func (a *AppState) SubmitCleanupClarify(skip bool) {
	if a.CleanupSession == nil {
		a.ClarifyOpen.Set(false)
		return
	}
	prof, apiKey, ok := a.currentLLMProfile()
	if !ok {
		return
	}
	cfg := a.Settings.Peek()
	ov := a.Store.BuildPromptOverrides()
	sysPrompt := core.BuildCleanupSystemPrompt(ov, cfg.MaxQuestions)

	answers := a.ClarifyAnswers.Peek()
	if skip {
		answers = map[string]core.ClarifyAnswer{}
	}
	followMsg := core.BuildCleanupClarifyMessage(a.ClarifyQuestions.Peek(), answers, a.ClarifyCorrect.Peek())
	msgs := make([]core.ChatTurn, 0, len(a.CleanupSession.Messages)+2)
	msgs = append(msgs, core.ChatTurn{Role: "system", Content: sysPrompt})
	msgs = append(msgs, a.CleanupSession.Messages...)
	msgs = append(msgs, core.ChatTurn{Role: "user", Content: followMsg})

	ctx, epoch := a.startRunContext()
	a.ClarifyOpen.Set(false)
	a.Busy.Set(true)
	a.BusyStatus.Set(a.TPeek("action.cleaning"))
	a.StreamingDone.Set(false)

	go func() {
		var acc strings.Builder
		res, err := a.LLM.RunChat(ctx, llm.RunOptions{
			Profile:  prof,
			APIKey:   apiKey,
			Messages: msgs,
			Stream:   true,
			OnDelta: func(delta string) {
				acc.WriteString(delta)
				if body := core.ExtractStreamResult(acc.String()); body != "" {
					a.post(func() {
						if a.isSameEpoch(epoch) {
							a.ActiveTab.Set(1)
							a.ResultPreview.Set(false)
							a.ResultText.Set(body)
						}
					})
				}
			},
		})
		if err != nil {
			a.post(func() {
				if a.isSameEpoch(epoch) {
					a.Busy.Set(false)
					a.StreamingDone.Set(true)
					if !errors.Is(err, context.Canceled) {
						a.SetNotice("error", err.Error())
					}
				}
			})
			return
		}
		parsed := core.ParseReply(res.Text)
		finalOut := res.Text
		if parsed.HasResult {
			finalOut = parsed.Result
		}
		finalOut = strings.TrimSpace(finalOut)
		a.post(func() {
			if !a.isSameEpoch(epoch) {
				return
			}
			a.CleanupSession.Messages = append(a.CleanupSession.Messages,
				core.ChatTurn{Role: "user", Content: followMsg},
				core.ChatTurn{Role: "assistant", Content: res.Text},
			)
			a.ResultPreview.Set(false)
			a.ResultText.Set(finalOut)
			a.ResultStale.Set(false)
			a.ResultEdited = false
			a.ActiveTab.Set(1)
			a.Busy.Set(false)
			a.StreamingDone.Set(true)
			a.PersistDraft()
		})
	}()
}

// ---------- AI Title Helpers ----------

func (a *AppState) GenerateCorpusTitle() {
	content := strings.TrimSpace(a.CorpusContent.Peek())
	if content == "" {
		return
	}
	prof, apiKey, ok := a.currentLLMProfile()
	if !ok {
		return
	}
	ov := a.Store.BuildPromptOverrides()
	msgs := core.BuildTitleMessages(content, ov)
	go func() {
		res, err := a.LLM.RunChat(context.Background(), llm.RunOptions{
			Profile:   prof,
			APIKey:    apiKey,
			Messages:  msgs,
			Stream:    false,
			MaxTokens: 128,
		})
		if err != nil {
			a.post(func() { a.SetNotice("error", err.Error()) })
			return
		}
		title := strings.Trim(strings.TrimSpace(res.Text), `"'「」『』。.`)
		a.post(func() { a.CorpusTitle.Set(title) })
	}()
}

func (a *AppState) GeneratePromptLibTitle() {
	content := strings.TrimSpace(a.PromptLibContent.Peek())
	if content == "" {
		return
	}
	prof, apiKey, ok := a.currentLLMProfile()
	if !ok {
		return
	}
	msgs := core.BuildPromptTitleMessages(content)
	go func() {
		res, err := a.LLM.RunChat(context.Background(), llm.RunOptions{
			Profile:   prof,
			APIKey:    apiKey,
			Messages:  msgs,
			Stream:    false,
			MaxTokens: 128,
		})
		if err != nil {
			a.post(func() { a.SetNotice("error", err.Error()) })
			return
		}
		title := strings.Trim(strings.TrimSpace(res.Text), `"'「」『』。.`)
		a.post(func() { a.PromptLibTitle.Set(title) })
	}()
}

// ---------- Voice Recording & Audio File Transcription ----------

func (a *AppState) currentSpeechConfig() (store.SpeechSettings, string, bool) {
	if sp := a.Store.GetCurrentSpeechProfile(); sp != nil {
		if strings.TrimSpace(sp.BaseURL) == "" || strings.TrimSpace(sp.Model) == "" {
			a.SetNotice("warn", a.TPeek("settings.needSpeech"))
			return store.SpeechSettings{}, "", false
		}
		key, err := a.Store.Secrets().Get(store.SpeechSecretKeyFor(sp.ID))
		if err != nil || strings.TrimSpace(key) == "" {
			a.SetNotice("warn", a.TPeek("settings.needSpeech"))
			return store.SpeechSettings{}, "", false
		}
		return store.SpeechSettings{
			Preset:     sp.Preset,
			BaseURL:    sp.BaseURL,
			Model:      sp.Model,
			APIType:    sp.APIType,
			Language:   sp.Language,
			MaxSeconds: sp.MaxSeconds,
		}, key, true
	}
	cfg := a.Settings.Peek().Speech
	if strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.Model) == "" {
		a.SetNotice("warn", a.TPeek("settings.needSpeech"))
		return cfg, "", false
	}
	key, err := a.Store.Secrets().Get(store.SpeechSecretKey)
	if err != nil || strings.TrimSpace(key) == "" {
		a.SetNotice("warn", a.TPeek("settings.needSpeech"))
		return cfg, "", false
	}
	return cfg, key, true
}

func (a *AppState) ToggleRecord() {
	if a.Rec.Active() {
		a.StopAndTranscribeMic()
		return
	}
	if _, _, ok := a.currentSpeechConfig(); !ok {
		return
	}
	a.ClearNotice()
	err := a.Rec.Start(
		func(lv float32) {
			a.post(func() { a.RecordLevel.Set(lv) })
		},
		func(err error) {
			a.post(func() {
				a.Recording.Set(false)
				a.SetNotice("error", err.Error())
			})
		},
	)
	if err != nil {
		a.SetNotice("error", err.Error())
		return
	}
	a.Recording.Set(true)
}

func (a *AppState) StopAndTranscribeMic() {
	wavBytes, dur, err := a.Rec.Stop()
	a.Recording.Set(false)
	a.RecordLevel.Set(0)
	if err != nil {
		a.SetNotice("error", err.Error())
		return
	}
	if dur.Seconds() < core.MinRecordSeconds || len(wavBytes) == 0 {
		return
	}
	cfg, key, ok := a.currentSpeechConfig()
	if !ok {
		return
	}
	a.Busy.Set(true)
	a.BusyStatus.Set(a.TPeek("audio.transcribing"))
	go func() {
		text, err := a.Speech.Transcribe(context.Background(), wavBytes, cfg, key, "audio/wav", "audio.wav")
		a.post(func() {
			a.Busy.Set(false)
			a.BusyStatus.Set("")
			if err != nil {
				a.SetNotice("error", err.Error())
				return
			}
			if text == "" {
				a.SetNotice("info", "没有识别到语音")
				return
			}
			a.AppendIntentText(text)
		})
	}()
}

func (a *AppState) OpenAudioTranscribe(fileID string) {
	a.AudioFileID.Set(fileID)
	a.AudioResult.Set("")
	a.AudioBusy.Set(false)
	a.ShowAudioModal.Set(true)
}

func (a *AppState) StartAudioFileTranscribe() {
	fid := a.AudioFileID.Peek()
	var targetFile *core.FileResource
	for _, f := range a.Files.Peek() {
		if f.ID == fid {
			cp := f
			targetFile = &cp
			break
		}
	}
	if targetFile == nil {
		return
	}
	cfg, key, ok := a.currentSpeechConfig()
	if !ok {
		return
	}
	a.AudioBusy.Set(true)
	go func() {
		text, err := a.Speech.TranscribeFile(context.Background(), targetFile.Path, cfg, key)
		a.post(func() {
			a.AudioBusy.Set(false)
			if err != nil {
				a.SetNotice("error", err.Error())
				return
			}
			a.AudioResult.Set(text)
		})
	}()
}

// ---------- Prompt Library ----------

func (a *AppState) OpenPromptLibrary() {
	pl := a.Store.LoadPromptLibrary()
	a.PromptLibItems.Set(pl.Items)
	a.PromptLibSearch.Set("")
	if len(pl.Items) > 0 && a.PromptLibEditID.Peek() == "" {
		a.SelectPromptLibItem(pl.Items[0].ID)
	}
	a.ShowPromptLib.Set(true)
}

func (a *AppState) SelectPromptLibItem(id string) {
	for _, it := range a.PromptLibItems.Peek() {
		if it.ID == id {
			a.PromptLibEditID.Set(it.ID)
			a.PromptLibTitle.Set(it.Title)
			a.PromptLibContent.Set(it.Content)
			return
		}
	}
}

func (a *AppState) NewPromptLibItem() {
	id := fmt.Sprintf("pl_%d", time.Now().UnixMilli())
	now := time.Now().UnixMilli()
	item := core.PromptLibraryItem{
		ID:          id,
		Title:       "",
		Content:     "",
		TitleSource: core.TitleSourceNone,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	items := append([]core.PromptLibraryItem{item}, a.PromptLibItems.Peek()...)
	a.PromptLibItems.Set(items)
	a.PromptLibEditID.Set(id)
	a.PromptLibTitle.Set("")
	a.PromptLibContent.Set("")
}

func (a *AppState) SavePromptLibItem() {
	id := a.PromptLibEditID.Peek()
	if id == "" {
		return
	}
	title := core.NormalizePromptTitle(a.PromptLibTitle.Peek())
	content := a.PromptLibContent.Peek()
	items := append([]core.PromptLibraryItem(nil), a.PromptLibItems.Peek()...)
	for i := range items {
		if items[i].ID == id {
			items[i].Title = title
			items[i].Content = content
			items[i].TitleSource = core.TitleSourceUser
			items[i].UpdatedAt = time.Now().UnixMilli()
			break
		}
	}
	a.PromptLibItems.Set(items)
	_ = a.Store.SavePromptLibrary(store.PromptLibraryFile{Version: 1, Items: items})
}

func (a *AppState) DeletePromptLibItem(id string) {
	items := a.PromptLibItems.Peek()
	next := make([]core.PromptLibraryItem, 0, len(items))
	for _, it := range items {
		if it.ID != id {
			next = append(next, it)
		}
	}
	a.PromptLibItems.Set(next)
	_ = a.Store.SavePromptLibrary(store.PromptLibraryFile{Version: 1, Items: next})
	if len(next) > 0 {
		a.SelectPromptLibItem(next[0].ID)
	} else {
		a.PromptLibEditID.Set("")
		a.PromptLibTitle.Set("")
		a.PromptLibContent.Set("")
	}
}

func (a *AppState) UsePromptLibItem(mode core.PromptUsageMode) {
	a.SavePromptLibItem()
	id := a.PromptLibEditID.Peek()
	for _, it := range a.PromptLibItems.Peek() {
		if it.ID == id {
			sel := &core.PromptSelection{
				ID:      it.ID,
				Title:   core.NormalizePromptTitle(it.Title),
				Content: it.Content,
				Mode:    mode,
			}
			a.PromptSelection.Set(sel)
			a.ShowPromptLib.Set(false)
			a.PersistDraft()
			return
		}
	}
}

// ---------- Settings Management ----------

func (a *AppState) OpenSettings(tab int) {
	a.SettingsTab.Set(tab)
	a.HistorySnaps.Set(a.Store.ListSnapshots(a.Settings.Peek().SnapshotRetentionMinutes))
	a.StyleItems.Set(a.Store.LoadStyles().Items)
	a.loadSelectedStyleForm(a.SelectedStyleID.Peek())
	a.ShowSettings.Set(true)
}

func (a *AppState) loadSelectedProfileForm(pf store.ProfilesFile) {
	a.suppressSave = true
	defer func() { a.suppressSave = false }()

	var p *store.ModelProfile
	if pf.CurrentID != nil {
		for i := range pf.Profiles {
			if pf.Profiles[i].ID == *pf.CurrentID {
				p = &pf.Profiles[i]
				break
			}
		}
	}
	if p == nil && len(pf.Profiles) > 0 {
		p = &pf.Profiles[0]
	}
	if p == nil {
		a.SelectedProfID.Set("")
		a.ProfName.Set("DeepSeek")
		a.ProfFormat.Set(string(core.FormatOpenAI))
		a.ProfBaseURL.Set("https://api.deepseek.com/v1")
		a.ProfModel.Set("deepseek-chat")
		a.ProfTempStr.Set("0.3")
		a.ProfMaxTokensStr.Set("4096")
		a.ProfTimeoutStr.Set("120")
		a.ProfAPIKey.Set("")
		a.ProfHasKey.Set(false)
		a.ModelPresetSig.Set("deepseek")
		return
	}
	a.SelectedProfID.Set(p.ID)
	a.ProfName.Set(p.Name)
	a.ProfFormat.Set(string(p.Format))
	a.ProfBaseURL.Set(p.BaseURL)
	a.ProfModel.Set(p.Model)
	temp := p.Temperature
	if temp < 0 || temp > 2 {
		temp = 0.3
	}
	maxTok := p.MaxTokens
	if maxTok < 256 {
		maxTok = 4096
	}
	timeoutSec := p.TimeoutMs / 1000
	if timeoutSec < 10 {
		timeoutSec = 120
	}
	a.ProfTempStr.Set(strconv.FormatFloat(temp, 'f', -1, 64))
	a.ProfMaxTokensStr.Set(strconv.Itoa(maxTok))
	a.ProfTimeoutStr.Set(strconv.Itoa(timeoutSec))
	a.ProfAPIKey.Set("")
	a.ProfHasKey.Set(a.Store.Secrets().Has(p.ID))
	a.ModelPresetSig.Set(core.MatchTextModelPreset(p.BaseURL, p.Format))
}

// ApplyTextModelPreset populates Format, BaseURL, Model (and Name if blank/default) from a preset.
func (a *AppState) ApplyTextModelPreset(presetID string) {
	a.ModelPresetSig.Set(presetID)
	for _, p := range core.TextModelPresets {
		if p.ID == presetID && p.ID != "custom" {
			curName := strings.TrimSpace(a.ProfName.Peek())
			replaceName := curName == "" || curName == "New Model" || curName == "Model"
			if !replaceName {
				for _, other := range core.TextModelPresets {
					if other.Name == curName {
						replaceName = true
						break
					}
				}
			}
			if replaceName {
				a.ProfName.Set(p.Name)
			}
			a.ProfFormat.Set(string(p.Format))
			a.ProfBaseURL.Set(p.BaseURL)
			a.ProfModel.Set(p.Model)
			return
		}
	}
}

func (a *AppState) SelectProfile(id string) {
	pf := a.Store.LoadProfiles()
	pf.CurrentID = &id
	_ = a.Store.SaveProfiles(pf)
	a.Profiles.Set(pf.Profiles)
	a.loadSelectedProfileForm(pf)
	a.ProfTestMsg.Set("")
}

func (a *AppState) NewProfile() {
	a.suppressSave = true
	id := fmt.Sprintf("prof_%d", time.Now().UnixMilli())
	a.SelectedProfID.Set(id)
	a.ProfName.Set("New Model")
	a.ProfFormat.Set(string(core.FormatOpenAI))
	a.ProfBaseURL.Set("")
	a.ProfModel.Set("")
	a.ProfTempStr.Set("0.3")
	a.ProfMaxTokensStr.Set("4096")
	a.ProfTimeoutStr.Set("120")
	a.ProfAPIKey.Set("")
	a.ProfHasKey.Set(false)
	a.ProfTestMsg.Set("")
	a.suppressSave = false
	a.SaveCurrentProfileForm()
}

func (a *AppState) SaveCurrentProfileForm() {
	id := a.SelectedProfID.Peek()
	if id == "" {
		id = fmt.Sprintf("prof_%d", time.Now().UnixMilli())
		a.SelectedProfID.Set(id)
	}
	prof := store.DefaultProfile(id, strings.TrimSpace(a.ProfName.Peek()))
	if prof.Name == "" {
		prof.Name = "Model"
	}
	prof.Format = core.APIFormat(a.ProfFormat.Peek())
	prof.BaseURL = strings.TrimSpace(a.ProfBaseURL.Peek())
	prof.Model = strings.TrimSpace(a.ProfModel.Peek())
	if v, err := strconv.ParseFloat(strings.TrimSpace(a.ProfTempStr.Peek()), 64); err == nil && v >= 0 && v <= 2 {
		prof.Temperature = v
	}
	if v, err := strconv.Atoi(strings.TrimSpace(a.ProfMaxTokensStr.Peek())); err == nil && v >= 256 && v <= 128000 {
		prof.MaxTokens = v
	}
	if v, err := strconv.Atoi(strings.TrimSpace(a.ProfTimeoutStr.Peek())); err == nil && v >= 10 && v <= 600 {
		prof.TimeoutMs = v * 1000
	}

	pf, err := a.Store.SaveProfile(prof)
	if err != nil {
		a.ProfTestMsg.Set(err.Error())
		return
	}
	pf.CurrentID = &id
	_ = a.Store.SaveProfiles(pf)
	a.Profiles.Set(pf.Profiles)

	if key := strings.TrimSpace(a.ProfAPIKey.Peek()); key != "" {
		if err := a.Store.Secrets().Set(id, key); err != nil {
			a.ProfTestMsg.Set(err.Error())
			return
		}
		a.suppressSave = true
		a.ProfAPIKey.Set("")
		a.suppressSave = false
		a.ProfHasKey.Set(true)
	}
	a.ProfTestMsg.Set(a.TPeek("settings.autoSaved"))
}

func (a *AppState) DeleteSelectedProfile() {
	id := a.SelectedProfID.Peek()
	if id == "" {
		return
	}
	pf, _ := a.Store.DeleteProfile(id)
	a.Profiles.Set(pf.Profiles)
	a.loadSelectedProfileForm(pf)
}

func (a *AppState) TestCurrentProfile() {
	a.SaveCurrentProfileForm()
	prof, key, ok := a.currentLLMProfile()
	if !ok {
		a.ProfTestMsg.Set(a.TPeek("settings.needModel"))
		return
	}
	a.ProfTestMsg.Set("测试中… / Testing…")
	go func() {
		dur, _, err := a.LLM.TestConnection(context.Background(), prof, key)
		a.post(func() {
			if err != nil {
				a.ProfTestMsg.Set("失败: " + err.Error())
			} else {
				a.ProfTestMsg.Set(fmt.Sprintf("连接成功 (%d ms)", dur.Milliseconds()))
			}
		})
	}()
}

func (a *AppState) loadSelectedSpeechForm(sf store.SpeechProfilesFile) {
	a.suppressSave = true
	defer func() { a.suppressSave = false }()

	var p *store.SpeechProfile
	if sf.CurrentID != nil {
		for i := range sf.Profiles {
			if sf.Profiles[i].ID == *sf.CurrentID {
				p = &sf.Profiles[i]
				break
			}
		}
	}
	if p == nil && len(sf.Profiles) > 0 {
		p = &sf.Profiles[0]
	}
	if p == nil {
		a.SelectedSpeechID.Set("")
		a.SpeechName.Set("硅基流动")
		a.SpeechPreset.Set("siliconflow")
		a.SpeechBaseURL.Set("https://api.siliconflow.cn/v1")
		a.SpeechModel.Set("FunAudioLLM/SenseVoiceSmall")
		a.SpeechAPIType.Set("transcriptions")
		a.SpeechLang.Set("auto")
		a.SpeechAPIKey.Set("")
		a.SpeechHasKey.Set(false)
		return
	}
	a.SelectedSpeechID.Set(p.ID)
	a.SpeechName.Set(p.Name)
	a.SpeechPreset.Set(p.Preset)
	a.SpeechBaseURL.Set(p.BaseURL)
	a.SpeechModel.Set(p.Model)
	a.SpeechAPIType.Set(p.APIType)
	a.SpeechLang.Set(p.Language)
	a.SpeechAPIKey.Set("")
	a.SpeechHasKey.Set(a.Store.Secrets().Has(store.SpeechSecretKeyFor(p.ID)))
}

func (a *AppState) SelectSpeechProfile(id string) {
	sf := a.Store.LoadSpeechProfiles()
	sf.CurrentID = &id
	_ = a.Store.SaveSpeechProfiles(sf)
	a.SpeechProfiles.Set(sf.Profiles)
	a.loadSelectedSpeechForm(sf)
	a.SpeechTestMsg.Set("")
}

func (a *AppState) NewSpeechProfile() {
	a.suppressSave = true
	id := fmt.Sprintf("sp_%d", time.Now().UnixMilli())
	a.SelectedSpeechID.Set(id)
	a.SpeechName.Set("新语音服务")
	a.SpeechPreset.Set("siliconflow")
	a.SpeechBaseURL.Set("https://api.siliconflow.cn/v1")
	a.SpeechModel.Set("FunAudioLLM/SenseVoiceSmall")
	a.SpeechAPIType.Set("transcriptions")
	a.SpeechLang.Set("auto")
	a.SpeechAPIKey.Set("")
	a.SpeechHasKey.Set(false)
	a.SpeechTestMsg.Set("")
	a.suppressSave = false
	a.SaveSpeechForm()
}

func (a *AppState) DeleteSpeechProfile(id string) {
	if id == "" {
		return
	}
	sf, _ := a.Store.DeleteSpeechProfile(id)
	a.SpeechProfiles.Set(sf.Profiles)
	a.loadSelectedSpeechForm(sf)
	a.SpeechTestMsg.Set("")
}

func (a *AppState) SaveSpeechForm() {
	id := a.SelectedSpeechID.Peek()
	if id == "" {
		id = fmt.Sprintf("sp_%d", time.Now().UnixMilli())
		a.SelectedSpeechID.Set(id)
	}
	name := strings.TrimSpace(a.SpeechName.Peek())
	if name == "" {
		name = "语音服务"
	}
	sp := store.SpeechProfile{
		ID:         id,
		Name:       name,
		Preset:     a.SpeechPreset.Peek(),
		BaseURL:    strings.TrimSpace(a.SpeechBaseURL.Peek()),
		Model:      strings.TrimSpace(a.SpeechModel.Peek()),
		APIType:    a.SpeechAPIType.Peek(),
		Language:   a.SpeechLang.Peek(),
		MaxSeconds: 300,
	}
	sf, err := a.Store.SaveSpeechProfile(sp)
	if err != nil {
		a.SpeechTestMsg.Set(err.Error())
		return
	}
	a.SpeechProfiles.Set(sf.Profiles)
	cfg := a.Store.LoadSettings()
	a.Settings.Set(cfg)

	if key := strings.TrimSpace(a.SpeechAPIKey.Peek()); key != "" {
		if err := a.Store.Secrets().Set(store.SpeechSecretKeyFor(id), key); err != nil {
			a.SpeechTestMsg.Set(err.Error())
			return
		}
		a.suppressSave = true
		a.SpeechAPIKey.Set("")
		a.suppressSave = false
		a.SpeechHasKey.Set(true)
	}
	a.SpeechTestMsg.Set(a.TPeek("settings.autoSaved"))
}

func (a *AppState) ApplySpeechPreset(presetID string) {
	a.SpeechPreset.Set(presetID)
	for _, p := range core.SpeechPresets {
		if p.ID == presetID && p.ID != "custom" {
			if strings.TrimSpace(a.SpeechName.Peek()) == "" || a.SpeechName.Peek() == "新语音服务" {
				a.SpeechName.Set(p.NameZh)
			}
			a.SpeechBaseURL.Set(p.BaseURL)
			a.SpeechModel.Set(p.Model)
			a.SpeechAPIType.Set(p.APIType)
			return
		}
	}
}

// EffectiveTransTarget resolves the dropdown preset + optional custom language input.
func (a *AppState) EffectiveTransTarget() string {
	preset := a.TransPresetSig.Peek()
	if preset != "" && preset != "__custom" {
		return core.SanitizeTranslationTarget(preset)
	}
	if custom := strings.TrimSpace(a.TransCustomSig.Peek()); custom != "" {
		return core.SanitizeTranslationTarget(custom)
	}
	return core.DefaultTransTarget
}

// ChangeZoom steps UI zoom between 0.7 and 1.5 (delta == 0 resets to 1.0).
func (a *AppState) ChangeZoom(delta float64) {
	next := 1.0
	if delta != 0 {
		next = math.Round((a.ZoomSig.Peek()+delta)*10) / 10
	}
	if next < 0.7 {
		next = 0.7
	}
	if next > 1.5 {
		next = 1.5
	}
	a.ZoomSig.Set(next)
	a.ApplyGeneralSettings()
}

// ChangeFontSize steps UI & editor font size between 11 and 22 (delta == 0 resets to 13.5).
func (a *AppState) ChangeFontSize(delta float64) {
	next := 13.5
	if delta != 0 {
		next = math.Round((a.FontSizeSig.Peek()+delta)*2) / 2
	}
	if next < 11 {
		next = 11
	}
	if next > 22 {
		next = 22
	}
	a.FontSizeSig.Set(next)
	a.ApplyGeneralSettings()
}

// ResetSettingField restores a single General setting to its default value and auto-saves.
func (a *AppState) ResetSettingField(field string) {
	def := store.DefaultSettings()
	switch field {
	case "uiLanguage":
		a.UILang.Set(def.UILanguage)
	case "theme":
		a.ThemeChoice.Set(def.Theme)
	case "trayIconStyle":
		a.TrayIconStyleSig.Set(def.TrayIconStyle)
	case "shortcut":
		a.ShortcutRecording.Set(false)
		a.ShortcutInput.Set(def.Shortcut)
	case "zoom":
		a.ZoomSig.Set(def.Zoom)
	case "fontFamily":
		a.FontFamilySig.Set(def.FontFamily)
	case "fontSize":
		a.FontSizeSig.Set(def.FontSize)
	case "translationTarget":
		a.TransPresetSig.Set(def.TranslationTarget)
		a.TransCustomSig.Set("")
		a.TransTargetInput.Set(def.TranslationTarget)
	case "corpusInfo":
		a.CorpusInfoChoice.Set(def.CorpusInfo)
	case "maxQuestions":
		a.MaxQuestionsStr.Set(fmt.Sprintf("%d", def.MaxQuestions))
	case "autoLaunch":
		a.AutoLaunchSig.Set(def.AutoLaunch)
	case "hideDockWhenHidden":
		a.HideDockSig.Set(def.HideDockWhenHidden)
	case "alwaysOnTop":
		a.AlwaysOnTop.Set(def.AlwaysOnTop)
	case "showTokenUsage":
		a.ShowTokenSig.Set(def.ShowTokenUsage)
	case "dropInsertMode":
		a.DropInsertModeSig.Set(def.DropInsertMode)
	case "snapshotRetentionMinutes":
		a.RetentionSig.Set(fmt.Sprintf("%d", def.SnapshotRetentionMinutes))
		a.ApplyHistoryRetention(def.SnapshotRetentionMinutes)
		return
	}
	a.ApplyGeneralSettings()
}

// ApplyHistoryRetention saves the draft history retention duration (minutes; 0 = never)
// and immediately prunes expired snapshots and refreshes the history list.
func (a *AppState) ApplyHistoryRetention(minutes int) {
	if minutes < 0 {
		minutes = 0
	}
	cfg := a.Settings.Peek()
	cfg.SnapshotRetentionMinutes = minutes
	a.Settings.Set(cfg)
	_ = a.Store.SaveSettings(cfg)
	a.HistorySnaps.Set(a.Store.ListSnapshots(minutes))
	a.GeneralSaveMsg.Set(a.TPeek("settings.historyPruned"))
}

func (a *AppState) ApplyGeneralSettings() {
	cfg := a.Settings.Peek()
	cfg.UILanguage = a.UILang.Peek()
	cfg.Theme = a.ThemeChoice.Peek()
	cfg.TrayIconStyle = a.TrayIconStyleSig.Peek()
	if cfg.TrayIconStyle != "auto" && cfg.TrayIconStyle != "color" && cfg.TrayIconStyle != "black" && cfg.TrayIconStyle != "white" {
		cfg.TrayIconStyle = store.DefaultTrayIconStyle()
	}
	cfg.Shortcut = strings.TrimSpace(a.ShortcutInput.Peek())
	cfg.Zoom = a.ZoomSig.Peek()
	if cfg.Zoom < 0.7 || cfg.Zoom > 1.5 {
		cfg.Zoom = 1
	}
	cfg.FontFamily = a.FontFamilySig.Peek()
	cfg.FontSize = a.FontSizeSig.Peek()
	if cfg.FontSize < 11 || cfg.FontSize > 22 {
		cfg.FontSize = 13.5
	}
	effTrans := a.EffectiveTransTarget()
	cfg.TranslationTarget = effTrans
	if a.TransTargetInput.Peek() != effTrans {
		a.suppressSave = true
		a.TransTargetInput.Set(effTrans)
		a.suppressSave = false
	}
	cfg.AutoLaunch = a.AutoLaunchSig.Peek()
	cfg.HideDockWhenHidden = a.HideDockSig.Peek()
	cfg.AlwaysOnTop = a.AlwaysOnTop.Peek()
	cfg.ShowTokenUsage = a.ShowTokenSig.Peek()
	cfg.DropInsertMode = a.DropInsertModeSig.Peek()
	if cfg.DropInsertMode != "caret" {
		cfg.DropInsertMode = "pointer"
	}
	cfg.CorpusInfo = a.CorpusInfoChoice.Peek()
	var mq int
	if _, err := fmt.Sscanf(a.MaxQuestionsStr.Peek(), "%d", &mq); err == nil && mq >= 0 && mq <= 5 {
		cfg.MaxQuestions = mq
	}
	a.Settings.Set(cfg)
	_ = a.Store.SaveSettings(cfg)

	switch cfg.Theme {
	case "dark":
		a.DarkMode.Set(true)
	case "light":
		a.DarkMode.Set(false)
	default:
		if a.Host != nil {
			a.DarkMode.Set(a.Host.SystemDark())
		}
	}
	if a.Host != nil {
		a.Host.SetAlwaysOnTop(cfg.AlwaysOnTop)
		_ = a.Host.SetOpenAtLogin(cfg.AutoLaunch)
		_ = a.Host.RegisterShortcut(cfg.Shortcut)
		a.Host.RefreshTrayMenu(cfg.UILanguage, cfg.Shortcut)
		a.Host.SetTrayIconStyle(cfg.TrayIconStyle)
		a.Host.SetHideDockWhenHidden(cfg.HideDockWhenHidden)
	}
	a.GeneralSaveMsg.Set(a.TPeek("settings.autoSaved"))
}

func splitStyleSamples(raw string) []string {
	parts := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n---\n")
	var out []string
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func (a *AppState) loadSelectedStyleForm(id string) {
	a.suppressSave = true
	defer func() { a.suppressSave = false }()

	a.SelectedStyleID.Set(id)
	a.StyleSaveMsg.Set("")
	for _, it := range a.StyleItems.Peek() {
		if it.ID == id {
			a.StyleEditName.Set(it.Name)
			a.StyleEditText.Set(it.Text)
			a.StyleSamplesText.Set(strings.Join(it.Samples, "\n---\n"))
			a.StyleIsCustom.Set(!it.Builtin)
			a.StyleIsStyleKind.Set(it.Kind == "style")
			return
		}
	}
}

func (a *AppState) SaveSelectedStyleEdit() {
	id := a.SelectedStyleID.Peek()
	if id == "" || id == "protocol" {
		return
	}
	items := append([]store.StyleItem(nil), a.StyleItems.Peek()...)
	for i := range items {
		if items[i].ID == id {
			items[i].Text = a.StyleEditText.Peek()
			if !items[i].Builtin {
				if n := strings.TrimSpace(a.StyleEditName.Peek()); n != "" {
					items[i].Name = n
				}
			}
			if items[i].Kind == "style" {
				items[i].Samples = splitStyleSamples(a.StyleSamplesText.Peek())
			}
			if items[i].Builtin {
				if def, ok := core.BuiltinBlocks[id]; ok {
					items[i].Edited = items[i].Text != def
				} else if def, ok := core.BuiltinTemplates[id]; ok {
					items[i].Edited = items[i].Text != def
				} else if st, ok := core.FindBuiltinStyle(id); ok {
					items[i].Edited = items[i].Text != st.Text
				} else if id == "extra" {
					items[i].Edited = items[i].Text != ""
				}
			}
			break
		}
	}
	a.StyleItems.Set(items)
	_ = a.Store.SaveStyles(store.StylesFile{Items: items})
	a.StyleSaveMsg.Set(a.TPeek("settings.autoSaved"))
}

// NewCustomStyle creates a new custom expression style that immediately appears in the TopBar dropdown.
func (a *AppState) NewCustomStyle() string {
	id := fmt.Sprintf("style_%d", time.Now().UnixMilli())
	name := a.TPeek("settings.styleNewName")
	item := store.StyleItem{
		ID:      id,
		Kind:    "style",
		Name:    name,
		Builtin: false,
		Edited:  false,
		Text:    "请按我要求的语气与结构改写提示词。",
		Samples: []string{},
	}
	items := append(append([]store.StyleItem(nil), a.StyleItems.Peek()...), item)
	a.StyleItems.Set(items)
	_ = a.Store.SaveStyles(store.StylesFile{Items: items})
	a.loadSelectedStyleForm(id)
	a.StyleSaveMsg.Set(a.TPeek("settings.autoSaved"))
	return id
}

// DuplicateSelectedStyle copies the selected style into a new editable custom style.
func (a *AppState) DuplicateSelectedStyle() string {
	curID := a.SelectedStyleID.Peek()
	var src *store.StyleItem
	for _, it := range a.StyleItems.Peek() {
		if it.ID == curID && it.Kind == "style" {
			cp := it
			src = &cp
			break
		}
	}
	if src == nil {
		return a.NewCustomStyle()
	}
	id := fmt.Sprintf("style_%d", time.Now().UnixMilli())
	item := store.StyleItem{
		ID:      id,
		Kind:    "style",
		Name:    fmt.Sprintf("%s · %s", src.Name, a.TPeek("settings.styleCopySuffix")),
		Builtin: false,
		Text:    src.Text,
		Samples: append([]string(nil), src.Samples...),
	}
	items := append(append([]store.StyleItem(nil), a.StyleItems.Peek()...), item)
	a.StyleItems.Set(items)
	_ = a.Store.SaveStyles(store.StylesFile{Items: items})
	a.loadSelectedStyleForm(id)
	a.StyleSaveMsg.Set(a.TPeek("settings.autoSaved"))
	return id
}

// DeleteSelectedStyle deletes a user-created custom style (built-in items cannot be deleted).
func (a *AppState) DeleteSelectedStyle() {
	id := a.SelectedStyleID.Peek()
	items := a.StyleItems.Peek()
	next := make([]store.StyleItem, 0, len(items))
	deleted := false
	for _, it := range items {
		if it.ID == id && !it.Builtin {
			deleted = true
			continue
		}
		next = append(next, it)
	}
	if !deleted {
		return
	}
	a.StyleItems.Set(next)
	_ = a.Store.SaveStyles(store.StylesFile{Items: next})
	if a.StyleID.Peek() == id {
		a.StyleID.Set(core.DefaultStyleID)
	}
	a.loadSelectedStyleForm(core.DefaultStyleID)
}

func (a *AppState) ResetSelectedStyle() {
	id := a.SelectedStyleID.Peek()
	items := append([]store.StyleItem(nil), a.StyleItems.Peek()...)
	for i := range items {
		if items[i].ID == id && items[i].Builtin {
			if txt, ok := core.BuiltinBlocks[id]; ok {
				items[i].Text = txt
			} else if txt, ok := core.BuiltinTemplates[id]; ok {
				items[i].Text = txt
			} else if st, ok := core.FindBuiltinStyle(id); ok {
				items[i].Text = st.Text
			} else if id == "extra" {
				items[i].Text = ""
			}
			items[i].Edited = false
			items[i].BuiltinVersion = core.BuiltinVersions[id]
			if items[i].Kind == "style" {
				items[i].Samples = []string{}
			}
			a.suppressSave = true
			a.StyleEditText.Set(items[i].Text)
			a.StyleSamplesText.Set("")
			a.suppressSave = false
			break
		}
	}
	a.StyleItems.Set(items)
	_ = a.Store.SaveStyles(store.StylesFile{Items: items})
	a.StyleSaveMsg.Set(a.TPeek("settings.autoSaved"))
}

func (a *AppState) ImportFromElectron() {
	dir := store.DetectElectronDataDir()
	if dir == "" {
		a.SetNotice("warn", a.TPeek("settings.noElectronData"))
		return
	}
	n, err := a.Store.ImportFromElectron(dir)
	if err != nil || n == 0 {
		a.SetNotice("warn", a.TPeek("settings.noElectronData"))
		return
	}
	cfg := a.Store.LoadSettings()
	a.Settings.Set(cfg)
	a.UILang.Set(cfg.UILanguage)
	a.ThemeChoice.Set(cfg.Theme)
	a.ShortcutInput.Set(cfg.Shortcut)
	a.TransTargetInput.Set(cfg.TranslationTarget)
	a.SpeechPreset.Set(cfg.Speech.Preset)
	a.SpeechBaseURL.Set(cfg.Speech.BaseURL)
	a.SpeechModel.Set(cfg.Speech.Model)
	a.SpeechAPIType.Set(cfg.Speech.APIType)
	a.SpeechLang.Set(cfg.Speech.Language)

	pf := a.Store.LoadProfiles()
	a.Profiles.Set(pf.Profiles)
	a.loadSelectedProfileForm(pf)
	spf := a.Store.LoadSpeechProfiles()
	a.SpeechProfiles.Set(spf.Profiles)
	a.loadSelectedSpeechForm(spf)
	a.PromptLibItems.Set(a.Store.LoadPromptLibrary().Items)
	a.StyleItems.Set(a.Store.LoadStyles().Items)
	a.loadDraftIntoSignals(a.Store.LoadCurrentDraft())
	a.SetNotice("info", a.TPeek("settings.importedOk"))
}
