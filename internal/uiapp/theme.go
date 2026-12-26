package uiapp

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaletteTokens holds cohesive Windows 11 Fluent UI (default) / macOS HIG tokens.
type PaletteTokens struct {
	WindowBg       s.Color
	BarBg          s.Color
	EditorBg       s.Color
	CardBg         s.Color
	ControlBg      s.Color
	ControlHover   s.Color
	ControlActive  s.Color
	TrackBg        s.Color
	ThumbBg        s.Color
	ThumbShadow    s.Color
	ChipBg         s.Color
	ChipBorder     s.Color
	Stroke         s.Color
	StrokeStrong   s.Color
	Accent         s.Color
	AccentHover    s.Color
	AccentSoft     s.Color
	AccentBorder   s.Color
	AccentText     s.Color
	Text           s.Color
	TextSecondary  s.Color
	TextMuted      s.Color
	DangerBg       s.Color
	DangerFg       s.Color
	RefValidFg     s.Color
	RefValidBg     s.Color
	RefBrokenFg    s.Color
	RefBrokenBg    s.Color
	RefBrokenBdr   s.Color
	NoticeInfoBg   s.Color
	NoticeWarnBg   s.Color
	NoticeErrBg    s.Color
	PopupBg        s.Color
	PopupShadow    s.Color
	CornerRadius   float32
	CardRadius     float32
}

// BuildTheme returns a clean Fluent UI (Windows/Linux) or HIG (macOS) *ui.Theme.
func BuildTheme(dark bool, fontFamily string, fontSize float32) *ui.Theme {
	isMac := runtime.GOOS == "darwin"
	radius := float32(4)
	if isMac {
		radius = 6
	}
	if fontSize < 11 || fontSize > 22 {
		fontSize = 13.5
	}

	if dark {
		t := ui.DarkTheme()
		t.Radius = radius
		t.FontSize = fontSize
		t.Font = fontFamily
		if isMac {
			t.Background = s.Hex("#1e1e1e")
			t.Surface = s.Hex("#2c2c2e")
			t.SurfaceHover = s.Hex("#3a3a3c")
			t.SurfacePressed = s.Hex("#48484a")
			t.Border = s.RGBA(255, 255, 255, 0.12)
			t.Accent = s.Hex("#0a84ff")
			t.AccentHover = s.Hex("#409cff")
			t.AccentPressed = s.Hex("#0070e0")
			t.AccentText = s.Hex("#ffffff")
		} else {
			// Official Fluent UI v9 Dark Neutrals (matching Electron Preface exactly)
			t.Background = s.Hex("#202020")
			t.Surface = s.Hex("#2b2b2b")
			t.SurfaceHover = s.Hex("#383838")
			t.SurfacePressed = s.Hex("#242424")
			t.Border = s.Hex("#3d3d3d")
			t.Text = s.Hex("#ffffff")
			t.TextMuted = s.Hex("#adadae")
			t.Accent = s.Hex("#115ea3")
			t.AccentHover = s.Hex("#0f6cbd")
			t.AccentPressed = s.Hex("#0c3b5e")
			t.AccentText = s.Hex("#ffffff")
			t.Selection = s.RGBA(71, 158, 245, 0.25)
			t.Focus = s.RGBA(71, 158, 245, 0.7)
		}
		return t
	}

	t := ui.LightTheme()
	t.Radius = radius
	t.FontSize = fontSize
	t.Font = fontFamily
	if isMac {
		t.Background = s.Hex("#f5f5f7")
		t.Surface = s.Hex("#ffffff")
		t.SurfaceHover = s.Hex("#efeff2")
		t.SurfacePressed = s.Hex("#e5e5ea")
		t.Border = s.RGBA(0, 0, 0, 0.10)
		t.Accent = s.Hex("#007aff")
		t.AccentHover = s.Hex("#0066d6")
		t.AccentPressed = s.Hex("#0055b3")
		t.AccentText = s.Hex("#ffffff")
	} else {
		// Official Fluent UI v9 Light Neutrals (matching Electron Preface exactly)
		t.Background = s.Hex("#f5f5f5")
		t.Surface = s.Hex("#ffffff")
		t.SurfaceHover = s.Hex("#f0f0f0")
		t.SurfacePressed = s.Hex("#e6e6e6")
		t.Border = s.Hex("#e0e0e0")
		t.Text = s.Hex("#242424")
		t.TextMuted = s.Hex("#616161")
		t.Accent = s.Hex("#0f6cbd")
		t.AccentHover = s.Hex("#115ea3")
		t.AccentPressed = s.Hex("#0c3b5e")
		t.AccentText = s.Hex("#ffffff")
		t.Selection = s.RGBA(15, 108, 189, 0.14)
		t.Focus = s.RGBA(15, 108, 189, 0.65)
	}
	return t
}

// TokensFor returns Preface Go's Fluent v9 / HIG semantic palette.
func TokensFor(dark bool) PaletteTokens {
	isMac := runtime.GOOS == "darwin"
	r, cr := float32(4), float32(8)
	if isMac {
		r, cr = 6, 10
	}
	if dark {
		return PaletteTokens{
			WindowBg:      s.Hex("#202020"),
			BarBg:         s.Hex("#202020"),
			EditorBg:      s.Hex("#141414"), // Fluent Background3 (deep editor)
			CardBg:        s.Hex("#292929"),
			ControlBg:     s.Hex("#2e2e2e"),
			ControlHover:  s.Hex("#3a3a3a"),
			ControlActive: s.Hex("#252525"),
			TrackBg:       s.Hex("#141414"),
			ThumbBg:       s.Hex("#333333"),
			ThumbShadow:   s.RGBA(0, 0, 0, 0.40),
			ChipBg:        s.Hex("#292929"),
			ChipBorder:    s.Hex("#3d3d3d"),
			Stroke:        s.Hex("#383838"),
			StrokeStrong:  s.Hex("#525252"),
			Accent:        s.Hex("#479ef5"),
			AccentHover:   s.Hex("#62abf5"),
			AccentSoft:    s.RGBA(71, 158, 245, 0.16),
			AccentBorder:  s.RGBA(71, 158, 245, 0.55),
			AccentText:    s.Hex("#ffffff"),
			Text:          s.Hex("#ffffff"),
			TextSecondary: s.Hex("#d6d6d6"),
			TextMuted:     s.Hex("#999999"),
			DangerBg:      s.RGBA(197, 15, 31, 0.85),
			DangerFg:      s.Hex("#ffffff"),
			RefValidFg:    s.Hex("#62abf5"),
			RefValidBg:    s.RGBA(71, 158, 245, 0.16),
			RefBrokenFg:   s.Hex("#fde300"),
			RefBrokenBg:   s.RGBA(253, 227, 0, 0.14),
			RefBrokenBdr:  s.RGBA(253, 227, 0, 0.55),
			NoticeInfoBg:  s.RGBA(71, 158, 245, 0.13),
			NoticeWarnBg:  s.RGBA(247, 99, 12, 0.16),
			NoticeErrBg:   s.RGBA(197, 15, 31, 0.20),
			PopupBg:       s.Hex("#2b2b2b"),
			PopupShadow:   s.RGBA(0, 0, 0, 0.50),
			CornerRadius:  r,
			CardRadius:    cr,
		}
	}
	return PaletteTokens{
		WindowBg:      s.Hex("#f5f5f5"),
		BarBg:         s.Hex("#ffffff"),
		EditorBg:      s.Hex("#ffffff"),
		CardBg:        s.Hex("#ffffff"),
		ControlBg:     s.Hex("#ffffff"),
		ControlHover:  s.Hex("#f0f0f0"),
		ControlActive: s.Hex("#e6e6e6"),
		TrackBg:       s.Hex("#eaeaea"),
		ThumbBg:       s.Hex("#ffffff"),
		ThumbShadow:   s.RGBA(0, 0, 0, 0.12),
		ChipBg:        s.Hex("#f0f0f0"),
		ChipBorder:    s.Hex("#e0e0e0"),
		Stroke:        s.Hex("#e0e0e0"),
		StrokeStrong:  s.Hex("#c7c7c7"),
		Accent:        s.Hex("#0f6cbd"),
		AccentHover:   s.Hex("#115ea3"),
		AccentSoft:    s.RGBA(15, 108, 189, 0.10),
		AccentBorder:  s.RGBA(15, 108, 189, 0.50),
		AccentText:    s.Hex("#ffffff"),
		Text:          s.Hex("#242424"),
		TextSecondary: s.Hex("#424242"),
		TextMuted:     s.Hex("#616161"),
		DangerBg:      s.Hex("#c50f1f"),
		DangerFg:      s.Hex("#ffffff"),
		RefValidFg:    s.Hex("#0f6cbd"),
		RefValidBg:    s.RGBA(15, 108, 189, 0.10),
		RefBrokenFg:   s.Hex("#b45309"),
		RefBrokenBg:   s.RGBA(245, 158, 11, 0.15),
		RefBrokenBdr:  s.RGBA(217, 119, 6, 0.55),
		NoticeInfoBg:  s.RGBA(15, 108, 189, 0.08),
		NoticeWarnBg:  s.RGBA(247, 99, 12, 0.11),
		NoticeErrBg:   s.RGBA(197, 15, 31, 0.10),
		PopupBg:       s.Hex("#ffffff"),
		PopupShadow:   s.RGBA(0, 0, 0, 0.16),
		CornerRadius:  r,
		CardRadius:    cr,
	}
}
