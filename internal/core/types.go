package core

import (
	"fmt"
	"time"
)

// Target specifies where the assembled prompt will be pasted.
type Target string

const (
	TargetLocal Target = "local"
	TargetWeb   Target = "web"
)

// Mode controls the rewrite style requested from the optimizer.
type Mode string

const (
	ModeAuto     Mode = "auto"
	ModeSimple   Mode = "simple"
	ModeMarkdown Mode = "markdown"
)

// ResolvedMode is the concrete mode selected after auto detection.
type ResolvedMode string

const (
	ResolvedSimple   ResolvedMode = "simple"
	ResolvedMarkdown ResolvedMode = "markdown"
)

// ReplyFormat instructs the target AI Agent on its reply format.
type ReplyFormat string

const (
	ReplyFormatNone     ReplyFormat = "none"
	ReplyFormatMarkdown ReplyFormat = "markdown"
	ReplyFormatPlain    ReplyFormat = "plain"
)

// Permission indicates whether the target Agent may modify a referenced file.
type Permission string

const (
	PermEditable Permission = "editable"
	PermReadonly Permission = "readonly"
)

// TitleSource records how a corpus or prompt library title was produced.
type TitleSource string

const (
	TitleSourceUser TitleSource = "user"
	TitleSourceAI   TitleSource = "ai"
	TitleSourceNone TitleSource = "none"
)

// PromptUsageMode controls how a saved Prompt Library item guides optimization.
type PromptUsageMode string

const (
	PromptModeReference PromptUsageMode = "reference"
	PromptModeTemplate  PromptUsageMode = "template"
)

// FileResource holds file or folder metadata only; Preface never reads file content except explicit audio transcription.
type FileResource struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Path       string     `json:"path"`
	Ext        string     `json:"ext"`
	Size       int64      `json:"size"`
	MTime      int64      `json:"mtime"`
	Note       string     `json:"note"`
	Permission Permission `json:"permission"`
	IsDir      bool       `json:"isDir,omitempty"`
}

// CorpusResource holds a pasted or transcribed text block.
type CorpusResource struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	TitleSource TitleSource `json:"titleSource"`
	Content     string      `json:"content"`
	Chars       int         `json:"chars"`
	CreatedAt   int64       `json:"createdAt"`
}

// ClarifyQuestion is a clarifying question asked by the optimizer.
type ClarifyQuestion struct {
	No       int      `json:"no"`
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

// AnswerState tracks how the user answered a clarifying question.
type AnswerState string

const (
	AnswerChosen    AnswerState = "chosen"
	AnswerCustom    AnswerState = "custom"
	AnswerDelegated AnswerState = "delegated"
)

// ClarifyAnswer records one answer to a ClarifyQuestion.
type ClarifyAnswer struct {
	State AnswerState `json:"state"`
	Value string      `json:"value"`
}

// Usage records LLM token usage.
type Usage struct {
	Input     int  `json:"input"`
	Output    int  `json:"output"`
	Cached    int  `json:"cached"`
	Estimated bool `json:"estimated"`
}

// ChatTurn is one turn of the multi-round optimization dialogue.
type ChatTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// OptimizationState persists the active multi-turn optimization session.
type OptimizationState struct {
	Messages         []ChatTurn               `json:"messages"`
	Intent           string                   `json:"intent"`
	ResolvedMode     ResolvedMode             `json:"resolvedMode,omitempty"`
	Questions        []ClarifyQuestion        `json:"questions"`
	Answers          map[string]ClarifyAnswer `json:"answers"`
	IntentCorrection string                   `json:"intentCorrection,omitempty"`
	Usage            *Usage                   `json:"usage"`
}

// DraftResult stores the current optimized/result text.
type DraftResult struct {
	Text         string `json:"text"`
	EditedByUser bool   `json:"editedByUser"`
	Stale        bool   `json:"stale"`
}

// PromptLibraryItem is a reusable prompt saved in the user's Prompt Library.
type PromptLibraryItem struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Content     string      `json:"content"`
	TitleSource TitleSource `json:"titleSource"`
	CreatedAt   int64       `json:"createdAt"`
	UpdatedAt   int64       `json:"updatedAt"`
}

// PromptSelection is a frozen snapshot of the selected Prompt Library item for a draft.
type PromptSelection struct {
	ID      string          `json:"id"`
	Title   string          `json:"title"`
	Content string          `json:"content"`
	Mode    PromptUsageMode `json:"mode"`
}

// Draft is the JSON-compatible working document (compatible with Electron Preface 0.4.0).
type Draft struct {
	ID              string             `json:"id"`
	Status          string             `json:"status"` // "editing" | "copied"
	IntentText      string             `json:"intentText"`
	Files           []FileResource     `json:"files"`
	Corpora         []CorpusResource   `json:"corpora"`
	NextFileNo      int                `json:"nextFileNo"`
	NextCorpusNo    int                `json:"nextCorpusNo"`
	Target          Target             `json:"target"`
	Mode            Mode               `json:"mode"`
	StyleID         string             `json:"styleId"`
	ReplyFormat     ReplyFormat        `json:"replyFormat"`
	Optimization    *OptimizationState `json:"optimization"`
	Result          *DraftResult       `json:"result"`
	LastAction      string             `json:"lastAction,omitempty"` // "" | "optimize" | "tidy"
	FallbackStreak  int                `json:"fallbackStreak"`
	PromptSelection *PromptSelection   `json:"promptSelection"`
	UpdatedAt       int64              `json:"updatedAt"`
}

// AssembleWarning represents a check warning produced during prompt assembly.
type AssembleWarning struct {
	Kind    string `json:"kind"` // missing-ref | missing-file | unreferenced | too-long | duplicate-name
	Message string `json:"message"`
}

// AssembleResult is the output of AssemblePrompt.
type AssembleResult struct {
	Text     string            `json:"text"`
	Uploads  []FileResource    `json:"uploads"`
	Warnings []AssembleWarning `json:"warnings"`
}

// CreateDraft creates an empty draft with standard defaults.
func CreateDraft(id string) Draft {
	return Draft{
		ID:           id,
		Status:       "editing",
		Files:        []FileResource{},
		Corpora:      []CorpusResource{},
		NextFileNo:   1,
		NextCorpusNo: 1,
		Target:       TargetLocal,
		Mode:         ModeAuto,
		StyleID:      DefaultStyleID,
		ReplyFormat:  ReplyFormatNone,
		UpdatedAt:    time.Now().UnixMilli(),
	}
}

// NewDraftID formats a draft ID matching Preface's convention: d_YYYYMMDD_HHMMSS.
func NewDraftID(now time.Time) string {
	return fmt.Sprintf("d_%04d%02d%02d_%02d%02d%02d",
		now.Year(), int(now.Month()), now.Day(),
		now.Hour(), now.Minute(), now.Second())
}
