package uiapp

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaletteTokens holds Preface Go's adaptive Fluent UI (Windows) / SwiftUI (macOS) tokens.
type PaletteTokens struct {
	EditorBg       s.Color
	BarBg          s.Color
	CardBg         s.Color
	ChipBg         s.Color
	ChipHover      s.Color
	RefValidFg     s.Color
	RefValidBg     s.Color
	RefBrokenFg    s.Color
	RefBrokenBg    s.Color
	RefBrokenBdr   s.Color
	NoticeInfoBg   s.Color
	NoticeWarnBg   s.Color
	NoticeErrBg    s.Color
	Hairline       s.Color
	CornerRadius   float32
	CardRadius     float32
	ControlPadding float32
}

// BuildTheme returns an OS-adaptive Fluent UI (Windows) or SwiftUI (macOS/Linux) *ui.Theme.
func BuildTheme(dark bool) *ui.Theme {
	isMac := runtime.GOOS == "darwin"
	radius := float32(6)
	if isMac {
		radius = 8
	}

	if dark {
		t := ui.DarkTheme()
		t.Radius = radius
		t.FontSize = 13.5
		if isMac {
			t.Background = s.Hex("#1e1e1e")
			t.Surface = s.Hex("#2c2c2e")
			t.SurfaceHover = s.Hex("#3a3a3c")
			t.SurfacePressed = s.Hex("#48484a")
			t.Border = s.RGBA(255, 255, 255, 0.12)
			t.Accent = s.Hex("#0a84ff")
			t.AccentHover = s.Hex("#409cff")
			t.AccentPressed = s.Hex("#0070e0")
		} else {
			// Windows 11 Fluent Dark (deep canvas + refined subtle stroke)
			t.Background = s.Hex("#202020")
			t.Surface = s.Hex("#2b2b2b")
			t.SurfaceHover = s.Hex("#353535")
			t.SurfacePressed = s.Hex("#262626")
			t.Border = s.RGBA(255, 255, 255, 0.09)
			t.Text = s.Hex("#f3f3f3")
			t.TextMuted = s.Hex("#a6a6a6")
			t.Accent = s.Hex("#4cc2ff")
			t.AccentHover = s.Hex("#6bd0ff")
			t.AccentPressed = s.Hex("#39a9e0")
			t.AccentText = s.Hex("#0b1924")
		}
		return t
	}

	t := ui.LightTheme()
	t.Radius = radius
	t.FontSize = 13.5
	if isMac {
		t.Background = s.Hex("#f5f5f7")
		t.Surface = s.Hex("#ffffff")
		t.SurfaceHover = s.Hex("#f0f0f2")
		t.SurfacePressed = s.Hex("#e5e5ea")
		t.Border = s.RGBA(0, 0, 0, 0.10)
		t.Accent = s.Hex("#007aff")
		t.AccentHover = s.Hex("#0066d6")
		t.AccentPressed = s.Hex("#0055b3")
	} else {
		// Windows 11 Fluent Light
		t.Background = s.Hex("#f3f3f3")
		t.Surface = s.Hex("#fbfbfb")
		t.SurfaceHover = s.Hex("#f0f0f0")
		t.SurfacePressed = s.Hex("#e6e6e6")
		t.Border = s.RGBA(0, 0, 0, 0.09)
		t.Text = s.Hex("#1b1b1b")
		t.TextMuted = s.Hex("#5c5c5c")
		t.Accent = s.Hex("#0067c0")
		t.AccentHover = s.Hex("#005aa8")
		t.AccentPressed = s.Hex("#004c8f")
		t.AccentText = s.Hex("#ffffff")
	}
	return t
}

// TokensFor returns custom Preface tokens matching the active Light/Dark Fluent or SwiftUI theme.
func TokensFor(dark bool) PaletteTokens {
	isMac := runtime.GOOS == "darwin"
	r, cr := float32(6), float32(8)
	if isMac {
		r, cr = 8, 10
	}
	if dark {
		return PaletteTokens{
			// Explicit user rule from SPEC.md: deep #141414 editor surface (Fluent Background3)
			EditorBg:       s.Hex("#141414"),
			BarBg:          s.Hex("#252525"),
			CardBg:         s.Hex("#292929"),
			ChipBg:         s.Hex("#2f2f32"),
			ChipHover:      s.Hex("#3a3a3f"),
			RefValidFg:     s.Hex("#6bd0ff"),
			RefValidBg:     s.RGBA(76, 194, 255, 0.16),
			RefBrokenFg:    s.Hex("#fbbf24"),
			RefBrokenBg:    s.RGBA(245, 158, 11, 0.18),
			RefBrokenBdr:   s.RGBA(245, 158, 11, 0.55),
			NoticeInfoBg:   s.RGBA(59, 130, 246, 0.15),
			NoticeWarnBg:   s.RGBA(245, 158, 11, 0.16),
			NoticeErrBg:    s.RGBA(239, 68, 68, 0.16),
			Hairline:       s.RGBA(255, 255, 255, 0.09),
			CornerRadius:   r,
			CardRadius:     cr,
			ControlPadding: 6,
		}
	}
	return PaletteTokens{
		EditorBg:       s.Hex("#ffffff"),
		BarBg:          s.Hex("#f7f7f8"),
		CardBg:         s.Hex("#ffffff"),
		ChipBg:         s.Hex("#eceef1"),
		ChipHover:      s.Hex("#e2e5ea"),
		RefValidFg:     s.Hex("#005fb8"),
		RefValidBg:     s.RGBA(0, 103, 192, 0.11),
		RefBrokenFg:    s.Hex("#b45309"),
		RefBrokenBg:    s.RGBA(245, 158, 11, 0.16),
		RefBrokenBdr:   s.RGBA(217, 119, 6, 0.55),
		NoticeInfoBg:   s.RGBA(0, 103, 192, 0.08),
		NoticeWarnBg:   s.RGBA(245, 158, 11, 0.12),
		NoticeErrBg:    s.RGBA(220, 38, 38, 0.10),
		Hairline:       s.RGBA(0, 0, 0, 0.08),
		CornerRadius:   r,
		CardRadius:     cr,
		ControlPadding: 6,
	}
}
