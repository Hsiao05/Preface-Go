package main

import (
	_ "embed"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"preface-go/internal/store"
	"preface-go/internal/uiapp"
)

//go:embed assets/icon.png
var appIconPNG []byte

//go:embed assets/tray.png
var trayIconPNG []byte

type desktopHost struct {
	mu             sync.Mutex
	win            *mygo.Window
	tray           *mygo.Tray
	appState       *uiapp.AppState
	registeredAcc  string
}

func (h *desktopHost) PickFiles() ([]string, error) {
	h.mu.Lock()
	win := h.win
	h.mu.Unlock()
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:   win,
		Title:    "Select files / 选择文件",
		Multiple: true,
	})
}

func (h *desktopHost) PickFolders() ([]string, error) {
	h.mu.Lock()
	win := h.win
	h.mu.Unlock()
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    win,
		Title:     "Select folders / 选择文件夹",
		Directory: true,
		Multiple:  true,
	})
}

func (h *desktopHost) WriteClipboard(text string) error {
	mygo.Clipboard.WriteText(text)
	return nil
}

func (h *desktopHost) RevealInFolder(path string) error {
	return mygo.Shell.RevealItem(path)
}

func (h *desktopHost) SetAlwaysOnTop(on bool) {
	h.mu.Lock()
	win := h.win
	h.mu.Unlock()
	if win != nil {
		win.SetAlwaysOnTop(on)
	}
}

func (h *desktopHost) SetOpenAtLogin(on bool) error {
	return mygo.App.SetOpenAtLogin(on)
}

func (h *desktopHost) RegisterShortcut(acc string) error {
	h.mu.Lock()
	prev := h.registeredAcc
	h.mu.Unlock()

	if prev != "" {
		mygo.GlobalShortcut.Unregister(prev)
	}
	if strings.TrimSpace(acc) == "" {
		return nil
	}
	if err := mygo.GlobalShortcut.Register(acc, func() { h.toggleWindow() }); err != nil {
		return err
	}
	h.mu.Lock()
	h.registeredAcc = acc
	h.mu.Unlock()
	return nil
}

func (h *desktopHost) registerWithFallback(preferred string) string {
	candidates := []string{
		preferred,
		"CommandOrControl+Alt+X",
		"CommandOrControl+Alt+U",
		"CommandOrControl+Alt+K",
		"CommandOrControl+Shift+Space",
	}
	seen := map[string]bool{}
	for _, acc := range candidates {
		acc = strings.TrimSpace(acc)
		if acc == "" || seen[acc] {
			continue
		}
		seen[acc] = true
		if err := h.RegisterShortcut(acc); err == nil {
			return acc
		}
	}
	return ""
}

func (h *desktopHost) SystemDark() bool {
	if !mygo.App.IsReady() {
		return false
	}
	return mygo.Theme.IsDark()
}

func (h *desktopHost) toggleWindow() {
	h.mu.Lock()
	win := h.win
	h.mu.Unlock()
	if win == nil {
		return
	}
	if win.IsVisible() && win.IsFocused() {
		win.Hide()
		return
	}
	if win.IsMinimized() {
		win.Restore()
	}
	win.Show()
	win.Focus()
}

func (h *desktopHost) showWindow() {
	h.mu.Lock()
	win := h.win
	h.mu.Unlock()
	if win == nil {
		return
	}
	if win.IsMinimized() {
		win.Restore()
	}
	win.Show()
	win.Focus()
}

func (h *desktopHost) buildTrayMenu(lang string) *mygo.Menu {
	showLbl, settingsLbl, quitLbl := "显示 / 隐藏窗口", "设置", "退出 序 · Preface Go"
	if lang == "en" {
		showLbl, settingsLbl, quitLbl = "Show / Hide Window", "Settings", "Quit Preface Go"
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{
			ID:    "toggle",
			Label: showLbl,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) { h.toggleWindow() },
		},
		{
			ID:    "settings",
			Label: settingsLbl,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				h.showWindow()
				if h.appState != nil {
					h.appState.OpenSettings(0)
				}
			},
		},
		{Type: mygo.MenuItemSeparator},
		{
			ID:    "quit",
			Label: quitLbl,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) { mygo.App.Quit() },
		},
	})
}

func (h *desktopHost) RefreshTrayLanguage(lang string) {
	h.mu.Lock()
	tray := h.tray
	h.mu.Unlock()
	if tray != nil {
		tray.SetMenu(h.buildTrayMenu(lang))
	}
}

func (h *desktopHost) SetTrayIconStyle(style string) {
	h.mu.Lock()
	tray := h.tray
	h.mu.Unlock()
	if tray == nil {
		return
	}
	pngBytes, err := uiapp.BuildTrayIconPNG(appIconPNG, style)
	if err != nil {
		pngBytes = trayIconPNG
	}
	tray.SetIcon(pngBytes, false)
}

func main() {
	// Keep dev builds isolated from production data and single-instance lock.
	isDev := os.Getenv("PREFACE_GO_DEV") == "1"
	appID := "com.preface.go"
	if isDev {
		appID = "com.preface.go.dev"
	}

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	st := store.New(store.DefaultUserDataDir(isDev), store.NewOSSecretStore(appID))
	host := &desktopHost{}

	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		host.showWindow()
	})

	mygo.App.WhenReady(func() {
		appState := uiapp.NewAppState(st, host)
		host.appState = appState

		cfg := st.LoadSettings()
		if cfg.Theme == "system" {
			appState.DarkMode.Set(mygo.Theme.IsDark())
		}

		ws, hasBounds := st.LoadWindowState()
		opts := mygo.WindowOptions{
			Title:       "序 · Preface Go",
			Width:       ws.Width,
			Height:      ws.Height,
			MinWidth:    640,
			MinHeight:   520,
			AlwaysOnTop: cfg.AlwaysOnTop,
			Maximized:   ws.Maximized,
			Content:     ui.View(appState.RootView),
		}
		if hasBounds && (ws.X != 0 || ws.Y != 0) {
			opts.Position = &mygo.Point{X: ws.X, Y: ws.Y}
		}
		// OS-native surface materials: Windows 11 Mica / macOS UnderWindow Vibrancy
		switch runtime.GOOS {
		case "windows":
			opts.Vibrancy = mygo.VibrancyMica
		case "darwin":
			opts.Vibrancy = mygo.VibrancyUnderWindow
		}

		win := mygo.NewWindow(opts)
		_ = win.SetIcon(appIconPNG)

		host.mu.Lock()
		host.win = win
		host.mu.Unlock()

		// Hide to system tray on window close; quit cleanly when App.Quit() is invoked.
		win.OnClose(func(e *mygo.CloseEvent) {
			b := win.Bounds()
			_ = st.SaveWindowState(store.WindowState{
				X:      b.X,
				Y:      b.Y,
				Width:  b.Width,
				Height: b.Height,
			})
			appState.PersistDraft()
			if !e.Quitting {
				e.PreventDefault()
				win.Hide()
			}
		})

		saveBounds := func() {
			b := win.Bounds()
			if b.Width >= 400 && b.Height >= 300 {
				_ = st.SaveWindowState(store.WindowState{
					X:      b.X,
					Y:      b.Y,
					Width:  b.Width,
					Height: b.Height,
				})
			}
		}
		win.OnResize(saveBounds)
		win.OnMove(saveBounds)

		// System tray / menu bar icon (respects saved color / black / white style)
		initTrayIcon, err := uiapp.BuildTrayIconPNG(appIconPNG, cfg.TrayIconStyle)
		if err != nil {
			initTrayIcon = trayIconPNG
		}
		tray, err := mygo.NewTray(mygo.TrayOptions{
			ID:             appID,
			Icon:           initTrayIcon,
			IconIsTemplate: false,
			ToolTip:        "序 · Preface Go",
			Menu:           host.buildTrayMenu(cfg.UILanguage),
		})
		if err == nil {
			host.mu.Lock()
			host.tray = tray
			host.mu.Unlock()
			tray.OnClick(func() { host.toggleWindow() })
		}

		// Global shortcut with automatic fallback (non-fatal on Wayland / conflicts)
		if actual := host.registerWithFallback(cfg.Shortcut); actual != "" && actual != cfg.Shortcut {
			cfg.Shortcut = actual
			_ = st.SaveSettings(cfg)
			appState.Settings.Set(cfg)
			appState.ShortcutInput.Set(actual)
		}

		// Follow OS dark/light theme changes when Theme == "system"
		mygo.Theme.OnUpdated(func() {
			if appState.Settings.Peek().Theme == "system" {
				dark := mygo.Theme.IsDark()
				if appState.PostFn != nil {
					appState.PostFn(func() { appState.DarkMode.Set(dark) })
				}
			}
		})

		mygo.App.OnWillQuit(func(_ *mygo.QuitEvent) {
			appState.CancelActiveRun()
			appState.Rec.Cancel()
			appState.PersistDraft()
			mygo.GlobalShortcut.UnregisterAll()
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
