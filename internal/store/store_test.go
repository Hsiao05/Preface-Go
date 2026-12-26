package store

import (
	"os"
	"path/filepath"
	"testing"

	"preface-go/internal/core"
)

func TestStoreSettingsAndMigration(t *testing.T) {
	dir := t.TempDir()
	// Simulate an Electron Preface settings.json with legacy shortcut K
	raw := `{"shortcut":"CommandOrControl+Alt+K","uiLanguage":"en","maxQuestions":2,"speech":{"preset":"dashscope","baseUrl":"https://dashscope.aliyuncs.com/compatible-mode/v1","model":"qwen3-asr-flash","apiType":"chat-audio","language":"auto","maxSeconds":300}}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(dir, NewMemorySecretStore())
	cfg := s.LoadSettings()
	if cfg.Shortcut != "CommandOrControl+Alt+X" {
		t.Fatalf("expected migrated shortcut X, got %s", cfg.Shortcut)
	}
	if cfg.UILanguage != "en" || cfg.Speech.APIType != "chat-audio" || cfg.MaxQuestions != 2 {
		t.Fatalf("settings fields not preserved: %+v", cfg)
	}
}

func TestStoreStylesBuiltinUpgradeRules(t *testing.T) {
	dir := t.TempDir()
	// Unedited rules v1 should upgrade to v3; edited tidy v1 should keep user text & version 1.
	old := `{"items":[{"id":"rules","kind":"block","name":"改写规则","builtin":true,"builtinVersion":1,"edited":false,"text":"old rules"},{"id":"tidy","kind":"template","name":"整理碎碎念","builtin":true,"builtinVersion":1,"edited":true,"text":"my custom tidy"}]}`
	if err := os.WriteFile(filepath.Join(dir, "styles.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(dir, NewMemorySecretStore())
	sf := s.LoadStyles()
	foundRules, foundTidy := false, false
	for _, it := range sf.Items {
		if it.ID == "rules" {
			foundRules = true
			if it.BuiltinVersion != 3 || it.Text != core.BlockRules {
				t.Fatalf("expected rules upgraded to v3, got v%d", it.BuiltinVersion)
			}
		}
		if it.ID == "tidy" {
			foundTidy = true
			if it.BuiltinVersion != 1 || it.Text != "my custom tidy" {
				t.Fatalf("edited item must preserve text and old version: %+v", it)
			}
		}
	}
	if !foundRules || !foundTidy {
		t.Fatalf("missing expected items")
	}
}

func TestStoreDraftsAndElectronImport(t *testing.T) {
	electronDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(electronDir, "prompt-library.json"), []byte(`{"version":1,"items":[{"id":"p1","title":"周报","content":"请写周报","titleSource":"user","createdAt":1,"updatedAt":1}]}`), 0o600)
	_ = os.WriteFile(filepath.Join(electronDir, "settings.json"), []byte(`{"uiLanguage":"zh","translationTarget":"ja"}`), 0o600)

	goDir := t.TempDir()
	s := New(goDir, NewMemorySecretStore())
	n, err := s.ImportFromElectron(electronDir)
	if err != nil || n != 2 {
		t.Fatalf("import failed: n=%d err=%v", n, err)
	}
	pl := s.LoadPromptLibrary()
	if len(pl.Items) != 1 || pl.Items[0].Title != "周报" {
		t.Fatalf("imported prompt library mismatch: %+v", pl)
	}
	cfg := s.LoadSettings()
	if cfg.TranslationTarget != "ja" {
		t.Fatalf("imported settings mismatch: %+v", cfg)
	}

	// Draft snapshot & restore
	d := core.CreateDraft("d_test")
	d.IntentText = "重构 Preface"
	if err := s.SaveSnapshot(d); err != nil {
		t.Fatal(err)
	}
	snaps := s.ListSnapshots(1440)
	if len(snaps) != 1 || snaps[0].Draft.IntentText != "重构 Preface" {
		t.Fatalf("snapshot mismatch: %+v", snaps)
	}
}

func TestListSystemFonts(t *testing.T) {
	fonts := ListSystemFonts()
	if len(fonts) == 0 {
		t.Log("no system fonts enumerated in this environment (non-fatal)")
	}
	for i := 1; i < len(fonts); i++ {
		if fonts[i] == "" {
			t.Fatalf("empty font name at index %d", i)
		}
	}
}
