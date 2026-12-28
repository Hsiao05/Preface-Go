package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"preface-go/internal/core"
)

// SpeechSettings stores speech recognition preferences.
type SpeechSettings struct {
	Preset     string `json:"preset"`
	BaseURL    string `json:"baseUrl"`
	Model      string `json:"model"`
	APIType    string `json:"apiType"`
	Language   string `json:"language"`
	MaxSeconds int    `json:"maxSeconds"`
}

// Settings is JSON-compatible with Electron Preface 0.4.0 settings.json.
type Settings struct {
	Shortcut                 string         `json:"shortcut"`
	AutoLaunch               bool           `json:"autoLaunch"`
	AlwaysOnTop              bool           `json:"alwaysOnTop"`
	HideDockWhenHidden       bool           `json:"hideDockWhenHidden"`
	Theme                    string         `json:"theme"` // system | light | dark
	TrayIconStyle            string         `json:"trayIconStyle"` // auto | color | black | white
	Zoom                     float64        `json:"zoom"`
	FontFamily               string         `json:"fontFamily"` // "" = system default
	FontSize                 float64        `json:"fontSize"`   // 0 or 13.5 = default
	UILanguage               string         `json:"uiLanguage"` // zh | en
	TranslationTarget        string         `json:"translationTarget"`
	DefaultTarget            core.Target    `json:"defaultTarget"`
	DefaultMode              core.Mode      `json:"defaultMode"`
	DefaultStyleID           string         `json:"defaultStyleId"`
	DefaultReplyFormat       core.ReplyFormat `json:"defaultReplyFormat"`
	CurrentProfileID         *string        `json:"currentProfileId"`
	CorpusInfo               string         `json:"corpusInfo"` // title | excerpt300 | full
	MaxQuestions             int            `json:"maxQuestions"`
	TidyUseStyleSamples      bool           `json:"tidyUseStyleSamples"`
	ShowTokenUsage           bool           `json:"showTokenUsage"`
	DropInsertMode           string         `json:"dropInsertMode"` // pointer | caret
	LengthWarnThreshold      int            `json:"lengthWarnThreshold"`
	CopyToWorkDir            bool           `json:"copyToWorkDir"`
	WorkDir                  string         `json:"workDir"`
	SnapshotRetentionMinutes int            `json:"snapshotRetentionMinutes"`
	Speech                   SpeechSettings `json:"speech"`
	DebugLog                 bool           `json:"debugLog"`
	KeepRecentSends          bool           `json:"keepRecentSends"`
}

// DefaultTrayIconStyle returns "auto" on macOS (native template image matching menu bar)
// and "color" on Windows/Linux.
func DefaultTrayIconStyle() string {
	if runtime.GOOS == "darwin" {
		return "auto"
	}
	return "color"
}

// DefaultSettings returns Preface's standard defaults.
func DefaultSettings() Settings {
	return Settings{
		Shortcut:                 "CommandOrControl+Alt+X",
		AutoLaunch:               false,
		AlwaysOnTop:              false,
		HideDockWhenHidden:       false,
		Theme:                    "system",
		TrayIconStyle:            DefaultTrayIconStyle(),
		Zoom:                     1,
		FontFamily:               "",
		FontSize:                 13.5,
		UILanguage:               "zh",
		TranslationTarget:        "en",
		DefaultTarget:            core.TargetLocal,
		DefaultMode:              core.ModeAuto,
		DefaultStyleID:           core.DefaultStyleID,
		DefaultReplyFormat:       core.ReplyFormatNone,
		CorpusInfo:               "title",
		MaxQuestions:             3,
		TidyUseStyleSamples:      false,
		ShowTokenUsage:           true,
		DropInsertMode:           "pointer",
		LengthWarnThreshold:      60000,
		SnapshotRetentionMinutes: 1440,
		Speech: SpeechSettings{
			Preset:     "siliconflow",
			BaseURL:    "https://api.siliconflow.cn/v1",
			Model:      "FunAudioLLM/SenseVoiceSmall",
			APIType:    "transcriptions",
			Language:   "auto",
			MaxSeconds: 300,
		},
	}
}

// ModelProfile represents one saved LLM endpoint configuration (API key stored in OS Secrets).
type ModelProfile struct {
	ID                 string         `json:"id"`
	Name               string         `json:"name"`
	Format             core.APIFormat `json:"format"`
	BaseURL            string         `json:"baseUrl"`
	Model              string         `json:"model"`
	Temperature        float64        `json:"temperature"`
	MaxTokens          int            `json:"maxTokens"`
	TimeoutMs          int            `json:"timeoutMs"`
	PrivacyNoticeShown bool           `json:"privacyNoticeShown"`
}

// DefaultProfile returns a new OpenAI-compatible profile with safe defaults.
func DefaultProfile(id, name string) ModelProfile {
	return ModelProfile{
		ID:          id,
		Name:        name,
		Format:      core.FormatOpenAI,
		Temperature: 0.3,
		MaxTokens:   4096,
		TimeoutMs:   120000,
	}
}

// SpeechProfile represents one saved STT service capsule (API key stored in OS Secrets under speechSecretID).
type SpeechProfile struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Preset     string `json:"preset"`
	BaseURL    string `json:"baseUrl"`
	Model      string `json:"model"`
	APIType    string `json:"apiType"`
	Language   string `json:"language"`
	MaxSeconds int    `json:"maxSeconds"`
}

// SpeechProfilesFile stores multiple speech service configurations as capsules.
type SpeechProfilesFile struct {
	Profiles  []SpeechProfile `json:"profiles"`
	CurrentID *string         `json:"currentId"`
}

// SpeechSecretKeyFor returns the OS credential key for a speech profile.
func SpeechSecretKeyFor(id string) string {
	if id == "" || id == "default" {
		return SpeechSecretKey
	}
	return "__speech__:" + id
}

// ProfilesFile matches Electron Preface's profiles.json schema.
type ProfilesFile struct {
	Profiles  []ModelProfile `json:"profiles"`
	CurrentID *string        `json:"currentId"`
}

// StyleItem matches Electron Preface's styles.json item schema.
type StyleItem struct {
	ID             string   `json:"id"`
	Kind           string   `json:"kind"` // block | template | style | extra
	Name           string   `json:"name"`
	Builtin        bool     `json:"builtin"`
	BuiltinVersion int      `json:"builtinVersion"`
	Edited         bool     `json:"edited"`
	Text           string   `json:"text"`
	Samples        []string `json:"samples,omitempty"`
}

type StylesFile struct {
	Items []StyleItem `json:"items"`
}

// PromptLibraryFile matches Electron Preface's prompt-library.json schema.
type PromptLibraryFile struct {
	Version int                      `json:"version"`
	Items   []core.PromptLibraryItem `json:"items"`
}

// WindowState persists window bounds across launches.
type WindowState struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximized bool `json:"maximized"`
}

// DraftSnapshot is a lightweight history entry.
type DraftSnapshot struct {
	Filename  string     `json:"filename"`
	ID        string     `json:"id"`
	Preview   string     `json:"preview"`
	UpdatedAt int64      `json:"updatedAt"`
	Draft     core.Draft `json:"draft"`
}

// Store manages all local JSON persistence with atomic temp+rename writes.
type Store struct {
	dir     string
	secrets SecretStore
	mu      sync.Mutex
}

// New creates a Store rooted at dir.
func New(dir string, secrets SecretStore) *Store {
	if secrets == nil {
		secrets = NewMemorySecretStore()
	}
	return &Store{dir: dir, secrets: secrets}
}

func (s *Store) Dir() string         { return s.dir }
func (s *Store) Secrets() SecretStore { return s.secrets }

// DefaultUserDataDir returns an isolated data directory for preface-go.
func DefaultUserDataDir(dev bool) string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	name := "preface-go"
	if dev {
		name = "preface-go-dev"
	}
	return filepath.Join(base, name)
}

// DetectElectronDataDir finds an existing Electron Preface userData directory if present.
func DetectElectronDataDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return ""
	}
	cand := filepath.Join(base, "preface")
	if info, err := os.Stat(cand); err == nil && info.IsDir() {
		return cand
	}
	return ""
}

func (s *Store) writeJSON(relPath string, v any) error {
	full := filepath.Join(s.dir, relPath)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := full + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, full)
}

func (s *Store) readJSON(relPath string, dst any) (bool, error) {
	full := filepath.Join(s.dir, relPath)
	data, err := os.ReadFile(full)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	if err := json.Unmarshal(data, dst); err != nil {
		_ = os.WriteFile(full+".bak", data, 0o600)
		return true, err
	}
	return true, nil
}

// ---------- Settings ----------

func (s *Store) LoadSettings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := DefaultSettings()
	ok, err := s.readJSON("settings.json", &cfg)
	if !ok || err != nil {
		return DefaultSettings()
	}
	if cfg.Shortcut == "CommandOrControl+Alt+K" {
		cfg.Shortcut = "CommandOrControl+Alt+X"
		_ = s.writeJSON("settings.json", cfg)
	}
	if cfg.Zoom < 0.7 || cfg.Zoom > 1.5 {
		cfg.Zoom = 1
	}
	if cfg.FontSize < 11 || cfg.FontSize > 22 {
		cfg.FontSize = 13.5
	}
	if cfg.DropInsertMode != "caret" {
		cfg.DropInsertMode = "pointer"
	}
	if cfg.TrayIconStyle != "auto" && cfg.TrayIconStyle != "color" && cfg.TrayIconStyle != "black" && cfg.TrayIconStyle != "white" {
		cfg.TrayIconStyle = DefaultTrayIconStyle()
	}
	if cfg.UILanguage != "en" {
		cfg.UILanguage = "zh"
	}
	if cfg.Speech.MaxSeconds < 5 {
		cfg.Speech.MaxSeconds = 300
	}
	if cfg.Speech.APIType == "" {
		cfg.Speech.APIType = "transcriptions"
	}
	if cfg.Speech.Language == "" {
		cfg.Speech.Language = "auto"
	}
	return cfg
}

func (s *Store) SaveSettings(cfg Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON("settings.json", cfg)
}

// ---------- Profiles ----------

func (s *Store) LoadProfiles() ProfilesFile {
	s.mu.Lock()
	defer s.mu.Unlock()
	var pf ProfilesFile
	ok, err := s.readJSON("profiles.json", &pf)
	if !ok || err != nil {
		return ProfilesFile{Profiles: []ModelProfile{}}
	}
	if pf.Profiles == nil {
		pf.Profiles = []ModelProfile{}
	}
	return pf
}

func (s *Store) SaveProfiles(pf ProfilesFile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON("profiles.json", pf)
}

func (s *Store) SaveProfile(p ModelProfile) (ProfilesFile, error) {
	pf := s.LoadProfiles()
	found := false
	for i := range pf.Profiles {
		if pf.Profiles[i].ID == p.ID {
			pf.Profiles[i] = p
			found = true
			break
		}
	}
	if !found {
		pf.Profiles = append(pf.Profiles, p)
	}
	if pf.CurrentID == nil || *pf.CurrentID == "" {
		id := p.ID
		pf.CurrentID = &id
	}
	return pf, s.SaveProfiles(pf)
}

func (s *Store) DeleteProfile(id string) (ProfilesFile, error) {
	pf := s.LoadProfiles()
	next := make([]ModelProfile, 0, len(pf.Profiles))
	for _, p := range pf.Profiles {
		if p.ID != id {
			next = append(next, p)
		}
	}
	pf.Profiles = next
	if pf.CurrentID != nil && *pf.CurrentID == id {
		if len(next) > 0 {
			nid := next[0].ID
			pf.CurrentID = &nid
		} else {
			pf.CurrentID = nil
		}
	}
	_ = s.secrets.Remove(id)
	return pf, s.SaveProfiles(pf)
}

func (s *Store) GetCurrentProfile() *ModelProfile {
	pf := s.LoadProfiles()
	if pf.CurrentID == nil {
		return nil
	}
	for i := range pf.Profiles {
		if pf.Profiles[i].ID == *pf.CurrentID {
			p := pf.Profiles[i]
			return &p
		}
	}
	return nil
}

// ---------- Speech Profiles (Capsules) ----------

func (s *Store) LoadSpeechProfiles() SpeechProfilesFile {
	cfg := s.LoadSettings()
	s.mu.Lock()
	defer s.mu.Unlock()
	var sf SpeechProfilesFile
	ok, err := s.readJSON("speech-profiles.json", &sf)
	if !ok || err != nil || len(sf.Profiles) == 0 {
		// Seed first capsule from legacy settings.speech so existing configs migrate seamlessly.
		id := "default"
		name := "默认语音服务"
		for _, p := range core.SpeechPresets {
			if p.ID == cfg.Speech.Preset {
				name = p.NameZh
				break
			}
		}
		seeded := SpeechProfilesFile{
			Profiles: []SpeechProfile{{
				ID:         id,
				Name:       name,
				Preset:     cfg.Speech.Preset,
				BaseURL:    cfg.Speech.BaseURL,
				Model:      cfg.Speech.Model,
				APIType:    cfg.Speech.APIType,
				Language:   cfg.Speech.Language,
				MaxSeconds: cfg.Speech.MaxSeconds,
			}},
			CurrentID: &id,
		}
		return seeded
	}
	if sf.CurrentID == nil || *sf.CurrentID == "" {
		id := sf.Profiles[0].ID
		sf.CurrentID = &id
	}
	return sf
}

func (s *Store) SaveSpeechProfiles(sf SpeechProfilesFile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON("speech-profiles.json", sf)
}

func (s *Store) SaveSpeechProfile(p SpeechProfile) (SpeechProfilesFile, error) {
	sf := s.LoadSpeechProfiles()
	found := false
	for i := range sf.Profiles {
		if sf.Profiles[i].ID == p.ID {
			sf.Profiles[i] = p
			found = true
			break
		}
	}
	if !found {
		sf.Profiles = append(sf.Profiles, p)
	}
	id := p.ID
	sf.CurrentID = &id
	if err := s.SaveSpeechProfiles(sf); err != nil {
		return sf, err
	}
	// Keep settings.speech mirrored with the active capsule for compatibility.
	cfg := s.LoadSettings()
	cfg.Speech = SpeechSettings{
		Preset:     p.Preset,
		BaseURL:    p.BaseURL,
		Model:      p.Model,
		APIType:    p.APIType,
		Language:   p.Language,
		MaxSeconds: p.MaxSeconds,
	}
	_ = s.SaveSettings(cfg)
	return sf, nil
}

func (s *Store) DeleteSpeechProfile(id string) (SpeechProfilesFile, error) {
	sf := s.LoadSpeechProfiles()
	next := make([]SpeechProfile, 0, len(sf.Profiles))
	for _, p := range sf.Profiles {
		if p.ID != id {
			next = append(next, p)
		}
	}
	sf.Profiles = next
	if sf.CurrentID != nil && *sf.CurrentID == id {
		if len(next) > 0 {
			nid := next[0].ID
			sf.CurrentID = &nid
		} else {
			sf.CurrentID = nil
		}
	}
	_ = s.secrets.Remove(SpeechSecretKeyFor(id))
	return sf, s.SaveSpeechProfiles(sf)
}

func (s *Store) GetCurrentSpeechProfile() *SpeechProfile {
	sf := s.LoadSpeechProfiles()
	if sf.CurrentID == nil {
		return nil
	}
	for i := range sf.Profiles {
		if sf.Profiles[i].ID == *sf.CurrentID {
			p := sf.Profiles[i]
			return &p
		}
	}
	return nil
}

// ---------- Styles & Prompt Overrides ----------

func DefaultStyleItems() []StyleItem {
	blockOrder := []struct {
		id   string
		name string
	}{
		{"role", "角色与任务"},
		{"rules", "改写规则"},
		{"simple", "简单模式写法"},
		{"markdown", "Markdown 模式写法"},
		{"protocol", "输出协议"},
	}
	tplOrder := []struct {
		id   string
		name string
	}{
		{"tidy", "整理碎碎念"},
		{"title", "语料标题"},
		{"translate", "翻译"},
		{"expression", "优化表达"},
		{"organize", "整理表达"},
		{"cleanup", "文本清洗"},
	}

	items := make([]StyleItem, 0, len(blockOrder)+len(tplOrder)+len(core.BuiltinStyles)+1)
	for _, b := range blockOrder {
		items = append(items, StyleItem{
			ID:             b.id,
			Kind:           "block",
			Name:           b.name,
			Builtin:        true,
			BuiltinVersion: core.BuiltinVersions[b.id],
			Text:           core.BuiltinBlocks[b.id],
		})
	}
	for _, t := range tplOrder {
		items = append(items, StyleItem{
			ID:             t.id,
			Kind:           "template",
			Name:           t.name,
			Builtin:        true,
			BuiltinVersion: core.BuiltinVersions[t.id],
			Text:           core.BuiltinTemplates[t.id],
		})
	}
	for _, st := range core.BuiltinStyles {
		items = append(items, StyleItem{
			ID:             st.ID,
			Kind:           "style",
			Name:           st.NameZh,
			Builtin:        true,
			BuiltinVersion: core.BuiltinVersions[st.ID],
			Text:           st.Text,
			Samples:        []string{},
		})
	}
	items = append(items, StyleItem{
		ID:             "extra",
		Kind:           "extra",
		Name:           "我的附加要求",
		Builtin:        true,
		BuiltinVersion: 1,
		Text:           "",
	})
	return items
}

func (s *Store) LoadStyles() StylesFile {
	s.mu.Lock()
	defer s.mu.Unlock()
	var sf StylesFile
	ok, err := s.readJSON("styles.json", &sf)
	if !ok || err != nil {
		return StylesFile{Items: DefaultStyleItems()}
	}
	existing := make(map[string]bool, len(sf.Items))
	changed := false
	for i := range sf.Items {
		item := &sf.Items[i]
		existing[item.ID] = true
		if item.Builtin {
			curVer := core.BuiltinVersions[item.ID]
			if curVer > item.BuiltinVersion && !item.Edited {
				if txt, ok := builtinDefaultText(item.ID, item.Kind); ok {
					item.Text = txt
					item.BuiltinVersion = curVer
					changed = true
				}
			}
		}
	}
	for _, def := range DefaultStyleItems() {
		if !existing[def.ID] {
			sf.Items = append(sf.Items, def)
			changed = true
		}
	}
	if changed {
		_ = s.writeJSON("styles.json", sf)
	}
	return sf
}

func builtinDefaultText(id, kind string) (string, bool) {
	switch kind {
	case "block":
		t, ok := core.BuiltinBlocks[id]
		return t, ok
	case "template":
		t, ok := core.BuiltinTemplates[id]
		return t, ok
	case "style":
		if st, ok := core.FindBuiltinStyle(id); ok {
			return st.Text, true
		}
	case "extra":
		return "", true
	}
	return "", false
}

func (s *Store) SaveStyles(sf StylesFile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON("styles.json", sf)
}

// BuildPromptOverrides converts stored StyleItems into core.PromptOverrides.
func (s *Store) BuildPromptOverrides() *core.PromptOverrides {
	sf := s.LoadStyles()
	ov := &core.PromptOverrides{
		Blocks:       map[string]string{},
		Templates:    map[string]string{},
		Styles:       map[string]string{},
		StyleSamples: map[string][]string{},
	}
	for _, it := range sf.Items {
		switch it.Kind {
		case "block":
			if it.ID != "protocol" {
				ov.Blocks[it.ID] = it.Text
			}
		case "template":
			ov.Templates[it.ID] = it.Text
		case "style":
			ov.Styles[it.ID] = it.Text
			if len(it.Samples) > 0 {
				ov.StyleSamples[it.ID] = it.Samples
			}
		case "extra":
			ov.Extra = it.Text
		}
	}
	return ov
}

// ---------- Prompt Library ----------

func (s *Store) LoadPromptLibrary() PromptLibraryFile {
	s.mu.Lock()
	defer s.mu.Unlock()
	var pl PromptLibraryFile
	ok, err := s.readJSON("prompt-library.json", &pl)
	if !ok || err != nil {
		return PromptLibraryFile{Version: 1, Items: []core.PromptLibraryItem{}}
	}
	if pl.Version == 0 {
		pl.Version = 1
	}
	if pl.Items == nil {
		pl.Items = []core.PromptLibraryItem{}
	}
	return pl
}

func (s *Store) SavePromptLibrary(pl PromptLibraryFile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pl.Version = 1
	return s.writeJSON("prompt-library.json", pl)
}

// ---------- Drafts & History ----------

func (s *Store) LoadCurrentDraft() core.Draft {
	s.mu.Lock()
	defer s.mu.Unlock()
	var d core.Draft
	ok, err := s.readJSON(filepath.Join("drafts", "current.json"), &d)
	if !ok || err != nil || d.ID == "" {
		return core.CreateDraft(core.NewDraftID(time.Now()))
	}
	if d.Files == nil {
		d.Files = []core.FileResource{}
	}
	if d.Corpora == nil {
		d.Corpora = []core.CorpusResource{}
	}
	if d.NextFileNo < 1 {
		d.NextFileNo = 1
	}
	if d.NextCorpusNo < 1 {
		d.NextCorpusNo = 1
	}
	return d
}

func (s *Store) SaveCurrentDraft(d core.Draft) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d.UpdatedAt = time.Now().UnixMilli()
	return s.writeJSON(filepath.Join("drafts", "current.json"), d)
}

func (s *Store) SavePreviousDraft(d core.Draft) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON(filepath.Join("drafts", "previous.json"), d)
}

func (s *Store) LoadPreviousDraft() (*core.Draft, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var d core.Draft
	ok, err := s.readJSON(filepath.Join("drafts", "previous.json"), &d)
	if !ok || err != nil || d.ID == "" {
		return nil, false
	}
	return &d, true
}

func (s *Store) SaveSnapshot(d core.Draft) error {
	if strings.TrimSpace(d.IntentText) == "" && len(d.Files) == 0 && len(d.Corpora) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	name := fmt.Sprintf("%d_%s.json", time.Now().UnixMilli(), d.ID)
	return s.writeJSON(filepath.Join("drafts", "history", name), d)
}

func (s *Store) ListSnapshots(retentionMinutes int) []DraftSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	histDir := filepath.Join(s.dir, "drafts", "history")
	entries, err := os.ReadDir(histDir)
	if err != nil {
		return nil
	}
	now := time.Now()
	var out []DraftSnapshot
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json") {
			continue
		}
		full := filepath.Join(histDir, ent.Name())
		if retentionMinutes > 0 {
			if info, err := ent.Info(); err == nil {
				if now.Sub(info.ModTime()) > time.Duration(retentionMinutes)*time.Minute {
					_ = os.Remove(full)
					continue
				}
			}
		}
		data, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		var d core.Draft
		if err := json.Unmarshal(data, &d); err != nil {
			continue
		}
		preview := strings.TrimSpace(d.IntentText)
		if preview == "" && d.Result != nil {
			preview = strings.TrimSpace(d.Result.Text)
		}
		runes := []rune(strings.ReplaceAll(preview, "\n", " "))
		if len(runes) > 60 {
			preview = string(runes[:60]) + "…"
		}
		out = append(out, DraftSnapshot{
			Filename:  ent.Name(),
			ID:        d.ID,
			Preview:   preview,
			UpdatedAt: d.UpdatedAt,
			Draft:     d,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt > out[j].UpdatedAt })
	return out
}

func (s *Store) ClearSnapshots() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.RemoveAll(filepath.Join(s.dir, "drafts", "history"))
}

// ---------- Window State ----------

func (s *Store) LoadWindowState() (WindowState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ws WindowState
	ok, err := s.readJSON("window-state.json", &ws)
	if !ok || err != nil || ws.Width < 400 || ws.Height < 300 {
		return WindowState{Width: 850, Height: 720}, false
	}
	return ws, true
}

func (s *Store) SaveWindowState(ws WindowState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON("window-state.json", ws)
}

// ---------- Electron Import ----------

// ImportFromElectron copies compatible JSON files (settings, profiles, styles, prompt-library, current draft)
// from an existing Electron Preface data directory. Encrypted secrets.bin cannot be decrypted across apps.
func (s *Store) ImportFromElectron(electronDir string) (int, error) {
	if electronDir == "" {
		return 0, errors.New("electron directory not found")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	files := []string{
		"settings.json",
		"profiles.json",
		"styles.json",
		"prompt-library.json",
		filepath.Join("drafts", "current.json"),
	}
	copied := 0
	for _, rel := range files {
		src := filepath.Join(electronDir, rel)
		data, err := os.ReadFile(src)
		if err != nil {
			continue
		}
		dst := filepath.Join(s.dir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return copied, err
		}
		if err := os.WriteFile(dst, data, 0o600); err != nil {
			return copied, err
		}
		copied++
	}
	return copied, nil
}
