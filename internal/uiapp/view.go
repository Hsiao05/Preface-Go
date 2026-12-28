package uiapp

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"preface-go/internal/core"
	"preface-go/internal/store"
)

type atCandidate struct {
	ID    string
	Label string
	Meta  string
	Kind  string // "file" | "corpus"
}

func (a *AppState) atCandidates() []atCandidate {
	q := strings.ToLower(strings.TrimSpace(a.AtQuery.Get()))
	var out []atCandidate
	for _, f := range a.Files.Get() {
		if q == "" || strings.Contains(strings.ToLower(f.ID+" "+f.Name+" "+f.Note), q) {
			kind := "file"
			meta := core.FormatSize(f.Size)
			if f.IsDir {
				kind = "folder"
				meta = a.T("res.folder")
			}
			out = append(out, atCandidate{
				ID:    f.ID,
				Label: f.Name,
				Meta:  meta,
				Kind:  kind,
			})
		}
	}
	for _, c := range a.Corpora.Get() {
		title := strings.TrimSpace(c.Title)
		if title == "" {
			title = a.T("res.untitledCorpus")
		}
		if q == "" || strings.Contains(strings.ToLower(c.ID+" "+title), q) {
			out = append(out, atCandidate{
				ID:    c.ID,
				Label: title,
				Meta:  fmt.Sprintf("%d字", c.Chars),
				Kind:  "corpus",
			})
		}
	}
	return out
}

// isEmailPrefixChar returns true only for ASCII identifier characters that precede '@'
// in email addresses (e.g. foo@bar.com). Chinese text like "修改@" WILL trigger autocomplete.
func isEmailPrefixChar(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') || r == '_' || r == '.' || r == '%' || r == '+' || r == '-'
}

func (a *AppState) updateAtState() {
	if a.IntentRef == nil {
		return
	}
	start, end := a.IntentRef.TextSelection()
	if start != end || start == 0 {
		a.AtOpen.Set(false)
		return
	}
	runes := []rune(a.IntentText.Peek())
	if start > len(runes) {
		a.AtOpen.Set(false)
		return
	}

	// Scan backward from caret until whitespace or '@' — no preceding space required!
	pos := start - 1
	for pos >= 0 {
		r := runes[pos]
		if r == '@' {
			// Trigger unless immediately preceded by ASCII identifier (avoid emails like user@domain)
			if pos == 0 || !isEmailPrefixChar(runes[pos-1]) {
				query := string(runes[pos+1 : start])
				if len(a.Files.Peek())+len(a.Corpora.Peek()) > 0 {
					a.AtStartRune = pos
					a.AtQuery.Set(query)
					a.AtSelected.Set(0)
					a.updateAtPopupPos(runes, start)
					a.AtOpen.Set(true)
					return
				}
			}
			break
		}
		if unicode.IsSpace(r) {
			break
		}
		pos--
	}
	a.AtOpen.Set(false)
}

// updateAtPopupPos estimates the caret coordinates using MyGo's TextLines tracker
// so the @ autocomplete popover floats right beside the cursor.
func (a *AppState) updateAtPopupPos(runes []rune, caretRune int) {
	const (
		fontSize   float32 = 14.0
		lineHeight float32 = 22.0
		popupW     float32 = 260.0
		popupEstH  float32 = 190.0
	)

	var l ui.TextLines
	if a.IntentLines != nil {
		l = a.IntentLines.Get()
	}
	originX := l.Origin.X
	originY := l.Origin.Y
	if originX <= 0 {
		originX = 12
	}
	if originY <= 0 {
		originY = 12
	}

	// Find paragraph index and offset inside paragraph
	paraIdx := 0
	paraStart := 0
	for i := 0; i < caretRune && i < len(runes); i++ {
		if runes[i] == '\n' {
			paraIdx++
			paraStart = i + 1
		}
	}
	localOff := caretRune - paraStart

	// Find wrapped visual row inside paragraph
	rowIdx := 0
	rowStart := 0
	if l.Count() > 0 && paraIdx < l.Count() {
		rows := l.Rows(paraIdx)
		for idx, rs := range rows {
			if localOff >= rs {
				rowIdx = idx
				rowStart = rs
			}
		}
	}

	// Estimate X width of characters from rowStart to localOff
	var xOff float32
	for i := paraStart + rowStart; i < caretRune && i < len(runes); i++ {
		r := runes[i]
		if r > 0x7f {
			xOff += fontSize * 1.0
		} else {
			xOff += fontSize * 0.56
		}
	}

	editorW, editorH := float32(780), float32(360)
	if a.IntentRef != nil {
		b := a.IntentRef.Bounds()
		if b.W > 100 {
			editorW = b.W
		}
		if b.H > 100 {
			editorH = b.H
		}
	}

	x := originX + xOff
	if x+popupW > editorW-12 {
		x = max(12, editorW-popupW-12)
	}

	var topY float32
	if l.Count() > 0 && paraIdx < l.Count() {
		topY = originY + l.Top(paraIdx) - l.ScrollY + float32(rowIdx)*lineHeight
	} else {
		topY = originY + float32(paraIdx)*lineHeight - l.ScrollY
	}

	y := topY + lineHeight + 6
	// Flip above caret if too close to the bottom edge
	if y+popupEstH > editorH-8 && topY-popupEstH-6 > 8 {
		y = topY - popupEstH - 6
	}
	if y < 6 {
		y = 6
	}

	a.AtPopupX.Set(x)
	a.AtPopupY.Set(y)
}

func (a *AppState) knownResourceIDs() map[string]bool {
	m := make(map[string]bool)
	for _, f := range a.Files.Get() {
		m[f.ID] = true
	}
	for _, c := range a.Corpora.Get() {
		m[c.ID] = true
	}
	return m
}

func (a *AppState) computeRefRanges(text string) []ui.TextRange {
	spans := core.FindRefRuneRanges(text)
	if len(spans) == 0 {
		return nil
	}
	known := a.knownResourceIDs()
	tok := TokensFor(a.DarkMode.Get())
	out := make([]ui.TextRange, 0, len(spans))
	for _, sp := range spans {
		if known[sp.ID] {
			out = append(out, ui.TextRange{
				Start:      sp.Start,
				End:        sp.End,
				Color:      tok.RefValidFg,
				Weight:     s.Semibold,
				Background: tok.RefValidBg,
				Radius:     4,
				PaddingX:   3,
			})
		} else {
			out = append(out, ui.TextRange{
				Start:       sp.Start,
				End:         sp.End,
				Color:       tok.RefBrokenFg,
				Weight:      s.Semibold,
				Background:  tok.RefBrokenBg,
				Radius:      4,
				BorderWidth: 1,
				BorderColor: tok.RefBrokenBdr,
				PaddingX:    3,
			})
		}
	}
	return out
}

var (
	animHover = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 95 * time.Millisecond, Ease: ui.EaseOut},
		Colors:    true,
	})
	animPanel = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
	})
	animPopup = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut},
	})
	animBar = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
		Colors:    true,
		Opacity:   true,
		Size:      true,
	})
)

// fluentSubtleBtn renders a clean borderless Fluent subtle button with smooth GPU hover fade.
func fluentSubtleBtn(label string, icon *ui.SVG, textFn func() string, onClick func()) ui.Element {
	btn := ui.Button("").Label(label).Style(
		s.PaddingX(8),
		s.PaddingY(5),
		s.Gap(6),
		s.Radius(4),
		s.BorderWidth(0),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		animHover,
	).OnClick(onClick)
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Size(16, 16))
		}
		if textFn != nil {
			ui.Text(textFn).Style(s.NoWrap(true), s.FontSize(13))
		}
	})
	return btn
}

// fluentOutlineBtn renders a standard Windows 11 Fluent secondary button with smooth GPU hover fade.
func fluentOutlineBtn(label string, icon *ui.SVG, textFn func() string, onClick func()) ui.Element {
	btn := ui.Button("").Label(label).Style(
		s.PaddingX(11),
		s.PaddingY(6),
		s.Gap(6),
		s.Radius(4),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		animHover,
	).OnClick(onClick)
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Size(16, 16))
		}
		if textFn != nil {
			ui.Text(textFn).Style(s.NoWrap(true), s.FontSize(13))
		}
	})
	return btn
}

// RootView mounts the reactive Preface Go Native UI following the Electron Fluent layout.
func (a *AppState) RootView() {
	c := ui.Current()
	a.PostFn = c.Post

	ui.Watch(func() string { return a.IntentText.Get() }, func(val, prev string) {
		if val != prev && strings.TrimSpace(val) != "" {
			a.ClearUndoWindow()
		}
		a.updateAtState()
		a.MarkResultStaleIfNeeded()
		a.PersistDraft()
	})
	ui.Watch(func() string { return a.ResultText.Get() }, func(val, prev string) {
		if val != prev && !a.Busy.Peek() {
			a.ResultEdited = true
			a.PersistDraft()
		}
	})
	ui.Watch(func() string { return a.Target.Get() + "|" + a.Mode.Get() + "|" + a.StyleID.Get() + "|" + a.ReplyFormat.Get() }, func(_, _ string) {
		a.PersistDraft()
	})

	// Reactive auto-save watchers for Settings (General / Model / Speech / Prompts & Styles / Prompt Library).
	c.SetZoom(float32(a.ZoomSig.Peek()))
	ui.Watch(func() float64 { return a.ZoomSig.Get() }, func(z, _ float64) {
		c.SetZoom(float32(z))
	})

	ui.Watch(func() string {
		return fmt.Sprintf("%s|%s|%s|%v|%v|%v|%v|%s|%s|%.1f|%.1f|%s|%s",
			a.UILang.Get(), a.ThemeChoice.Get(), a.TrayIconStyleSig.Get(),
			a.AutoLaunchSig.Get(), a.HideDockSig.Get(), a.AlwaysOnTop.Get(), a.ShowTokenSig.Get(),
			a.CorpusInfoChoice.Get(), a.FontFamilySig.Get(), a.ZoomSig.Get(), a.FontSizeSig.Get(),
			a.TransPresetSig.Get(), a.DropInsertModeSig.Get())
	}, func(_, prev string) {
		if prev == "" || a.suppressSave {
			return
		}
		a.ApplyGeneralSettings()
	})
	ui.Watch(func() string {
		return a.ShortcutInput.Get() + "|" + a.TransCustomSig.Get() + "|" + a.MaxQuestionsStr.Get()
	}, func(_, prev string) {
		if prev == "" || a.suppressSave {
			return
		}
		a.debounce("general", 500*time.Millisecond, a.ApplyGeneralSettings)
	})
	ui.Watch(func() string {
		return a.ProfName.Get() + "|" + a.ProfFormat.Get() + "|" + a.ProfBaseURL.Get() + "|" + a.ProfModel.Get() + "|" + a.ProfTempStr.Get() + "|" + a.ProfMaxTokensStr.Get() + "|" + a.ProfTimeoutStr.Get() + "|" + a.ProfAPIKey.Get()
	}, func(_, prev string) {
		if prev == "" || a.suppressSave || !a.ShowSettings.Peek() {
			return
		}
		a.debounce("model", 450*time.Millisecond, a.SaveCurrentProfileForm)
	})
	ui.Watch(func() string {
		return a.SpeechName.Get() + "|" + a.SpeechPreset.Get() + "|" + a.SpeechBaseURL.Get() + "|" + a.SpeechModel.Get() + "|" + a.SpeechAPIType.Get() + "|" + a.SpeechLang.Get() + "|" + a.SpeechAPIKey.Get()
	}, func(_, prev string) {
		if prev == "" || a.suppressSave || !a.ShowSettings.Peek() {
			return
		}
		a.debounce("speech", 450*time.Millisecond, a.SaveSpeechForm)
	})
	ui.Watch(func() string {
		return a.StyleEditName.Get() + "\x00" + a.StyleEditText.Get() + "\x00" + a.StyleSamplesText.Get()
	}, func(_, prev string) {
		if prev == "" || a.suppressSave || !a.ShowSettings.Peek() {
			return
		}
		a.debounce("style", 400*time.Millisecond, a.SaveSelectedStyleEdit)
	})
	ui.Watch(func() string {
		return a.PromptLibTitle.Get() + "\x00" + a.PromptLibContent.Get()
	}, func(_, prev string) {
		if prev == "" || a.suppressSave || !a.ShowPromptLib.Peek() {
			return
		}
		a.debounce("plib", 400*time.Millisecond, a.SavePromptLibItem)
	})

	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.OpenSettings(0) })
	ui.Shortcut(ui.Cmd, ui.KeyL, func() { a.OpenPromptLibrary() })
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyC, func() { a.StartCopyPrompt() })
	ui.Shortcut(ui.Cmd, ui.KeyEqual, func() { a.ChangeZoom(0.1) })
	ui.Shortcut(ui.Cmd, ui.KeyMinus, func() { a.ChangeZoom(-0.1) })
	ui.Shortcut(ui.Cmd, ui.Key0, func() { a.ChangeZoom(0) })
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		if !a.Busy.Peek() {
			a.Optimize()
		}
	})

	themeMemo := ui.NewMemo(func() *ui.Theme {
		return BuildTheme(a.DarkMode.Get(), a.FontFamilySig.Get(), float32(a.FontSizeSig.Get()))
	})

	ui.Themed(themeMemo).Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Position(s.Relative),
		s.Background(s.Palette.Background),
		s.TextColor(s.Palette.Text),
	).OnFileDragHover(func(over bool) {
		a.WindowFileDragOn.Set(over)
		if !over {
			a.clearEditorDrag()
		}
	}).OnFileDrop(func(paths []string) {
		a.WindowFileDragOn.Set(false)
		a.clearEditorDrag()
		a.AddFiles(paths)
	}).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
		).Children(func() {
			a.topBarView()
			a.resourceBarView()
			a.noticeBarView()
			a.editorAreaView()
			a.bottomBarView()
		})

		// Non-editor window file-drop overlay ("松开添加到文件列表")
		a.windowDropOverlayView()

		// Fullscreen Clarify overlay covering the entire window
		a.clarifyPanelView()

		// Modal dialogs
		a.corpusDialogView()
		a.fileDialogView()
		a.audioTranscribeDialogView()
		a.promptLibraryDialogView()
		a.copyIssuesDialogView()
		a.protectedReplaceDialogView()
		a.uploadListDialogView()
		a.settingsDialogView()
	})
}

// topBarView renders the top toolbar:
// Left: [上传文件] [上传文件夹(本地)] [粘贴语料] | Spacer | 目标 [本地 Agent / 网页聊天/Work] [置顶] [设置]
func (a *AppState) topBarView() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.PaddingX(12),
		s.PaddingY(8),
		s.Gap(8),
		s.Align(s.Center),
		s.Wrap(true),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
		s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).BarBg }),
	).Children(func() {
		fluentSubtleBtn("AddFile", iconAdd, func() string { return a.T("res.addFile") }, func() {
			a.PickAndAddFiles()
		})
		isLocalTarget := ui.NewMemo(func() bool { return a.Target.Get() == string(core.TargetLocal) })
		ui.Show(isLocalTarget, func() {
			fluentSubtleBtn("AddFolder", iconFolderOpen20, func() string { return a.T("res.addFolder") }, func() {
				a.PickAndAddFolders()
			})
		})
		fluentSubtleBtn("AddCorpus", iconTextAdd, func() string { return a.T("res.addCorpus") }, func() {
			a.OpenAddCorpus()
		})

		ui.Spacer()

		// Target selector: 本地 Agent / 网页聊天/Work
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("top.target") }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			ui.SelectNamed(a.Target, []string{"local", "web"}, func(v string) string {
				return a.T("top.target." + v)
			}).Label("Target")
		})

		// Pin toggle icon button
		pinBtn := ui.Button("").Label("PinWindow").Tooltip(func() string { return a.T("top.pin") }).Style(
			s.Padding(6),
			s.Radius(4),
			s.BorderWidth(0),
			s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.When(a.AlwaysOnTop, s.TextColor(s.Palette.Accent)),
		).OnClick(func() {
			next := !a.AlwaysOnTop.Peek()
			a.AlwaysOnTop.Set(next)
			a.ApplyGeneralSettings()
		})
		pinBtn.Children(func() {
			ui.Show(a.AlwaysOnTop, func() {
				ui.Icon(iconPinOff16).Style(s.Size(16, 16))
			}, func() {
				ui.Icon(iconPin16).Style(s.Size(16, 16))
			})
		})

		// Settings gear icon button
		fluentSubtleBtn("Settings", iconSettings, nil, func() { a.OpenSettings(0) }).
			Tooltip(func() string { return a.T("top.settings") }).
			Style(s.Padding(6))
	})
}

func (a *AppState) resourceBarView() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.PaddingX(12),
		s.PaddingY(7),
		s.Gap(6),
		s.Align(s.Center),
		s.Wrap(true),
		s.MaxHeight(124),
		s.Overflow(s.Scroll),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		isEmpty := ui.NewMemo(func() bool {
			return len(a.Files.Get()) == 0 && len(a.Corpora.Get()) == 0
		})
		ui.Show(isEmpty, func() {
			ui.Text(func() string { return a.T("res.emptyHint") }).Style(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			)
		})

		// File chips: draggable internally to editor (inserts @F1) AND externally (Transfer FileData)
		ui.For(a.Files, func(f core.FileResource) string { return f.ID }, func(f core.FileResource) {
			fileID := f.ID
			filePath := f.Path
			isAudio := core.IsAudioFileExt(f.Ext)
			ui.Row().Style(
				s.PaddingX(7),
				s.PaddingY(3),
				s.Gap(5),
				s.Align(s.Center),
				s.Radius(4),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).ChipBg }),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Drag(fileID).DragDataFrom(func() transfer.Data {
				d, _ := transfer.FileData(filePath)
				return d
			}).Children(func() {
				if f.IsDir {
					ui.Icon(iconFolderOpen20).Style(s.Size(14, 14), s.TextColor(s.Palette.Accent))
				} else if isAudio {
					ui.Icon(iconMic16).Style(s.Size(14, 14), s.TextColor(s.Palette.Accent))
				} else {
					ui.Icon(iconDocument16).Style(s.Size(14, 14), s.TextColor(s.Palette.TextMuted))
				}

				ui.Row().Style(s.Gap(0), s.Align(s.Center)).Children(func() {
					ui.Text("@").Label("InsertRef_" + fileID).Style(
						s.FontSize(12),
						s.FontWeight(s.Semibold),
						s.PaddingX(2),
						s.Radius(3),
						s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).RefValidFg }),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(s.Palette.SurfacePressed)),
					).Tooltip(func() string { return a.T("res.insertRef") }).OnClick(func() {
						a.InsertRefAtActiveCaret(fileID)
					})
					ui.Text(fileID).Label("EditID_" + fileID).Style(
						s.FontSize(12),
						s.FontWeight(s.Semibold),
						s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).RefValidFg }),
						s.Cursor(s.CursorPointer),
					).Tooltip(func() string { return a.T("res.editDetail") }).OnClick(func() {
						a.OpenFileModal(fileID)
					})
				})

				ui.Text(f.Name).Style(
					s.FontSize(12),
					s.Cursor(s.CursorPointer),
					s.MaxWidth(180),
					s.SingleLine(true),
					s.Ellipsis("…"),
				).OnClick(func() { a.OpenFileModal(fileID) })

				if isAudio {
					ui.Box().Style(
						s.Padding(2),
						s.Radius(3),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(s.Palette.SurfacePressed)),
					).Tooltip(func() string { return a.T("res.transcribe") }).OnClick(func() {
						a.OpenAudioTranscribe(fileID)
					}).Children(func() {
						ui.Icon(iconSparkle16).Style(s.Size(13, 13), s.TextColor(s.Palette.Accent))
					})
				}

				ui.Box().Style(
					s.Padding(2),
					s.Radius(3),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfacePressed)),
				).Label("Remove " + fileID).OnClick(func() { a.RemoveFile(fileID) }).Children(func() {
					ui.Icon(iconDismiss12).Style(s.Size(11, 11), s.TextColor(s.Palette.TextMuted))
				})
			})
		})

		// Corpus chips
		ui.For(a.Corpora, func(c core.CorpusResource) string { return c.ID }, func(c core.CorpusResource) {
			cid := c.ID
			title := strings.TrimSpace(c.Title)
			ui.Row().Style(
				s.PaddingX(7),
				s.PaddingY(3),
				s.Gap(5),
				s.Align(s.Center),
				s.Radius(4),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).ChipBg }),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Drag(cid).Children(func() {
				ui.Icon(iconTextQuote16).Style(s.Size(14, 14), s.TextColor(s.Palette.TextMuted))

				ui.Row().Style(s.Gap(0), s.Align(s.Center)).Children(func() {
					ui.Text("@").Label("InsertRef_" + cid).Style(
						s.FontSize(12),
						s.FontWeight(s.Semibold),
						s.PaddingX(2),
						s.Radius(3),
						s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).RefValidFg }),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(s.Palette.SurfacePressed)),
					).Tooltip(func() string { return a.T("res.insertRef") }).OnClick(func() {
						a.InsertRefAtActiveCaret(cid)
					})
					ui.Text(cid).Label("EditID_" + cid).Style(
						s.FontSize(12),
						s.FontWeight(s.Semibold),
						s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).RefValidFg }),
						s.Cursor(s.CursorPointer),
					).Tooltip(func() string { return a.T("res.editDetail") }).OnClick(func() {
						a.OpenEditCorpus(cid)
					})
				})

				ui.Text(func() string {
					if title != "" {
						return title
					}
					return a.T("res.untitledCorpus")
				}).Style(
					s.FontSize(12),
					s.Cursor(s.CursorPointer),
					s.MaxWidth(160),
					s.SingleLine(true),
					s.Ellipsis("…"),
				).OnClick(func() { a.OpenEditCorpus(cid) })

				ui.Text(fmt.Sprintf("%d字", c.Chars)).Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
				)

				ui.Box().Style(
					s.Padding(2),
					s.Radius(3),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfacePressed)),
				).Label("Remove " + cid).OnClick(func() { a.RemoveCorpus(cid) }).Children(func() {
					ui.Icon(iconDismiss12).Style(s.Size(11, 11), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}

func (a *AppState) noticeBarView() {
	hasNotice := ui.NewMemo(func() bool { return a.NoticeText.Get() != "" })
	ui.Show(hasNotice, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.PaddingX(12),
			s.PaddingY(7),
			s.Gap(8),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Border),
			s.Background(func() s.Color {
				tok := TokensFor(a.DarkMode.Get())
				switch a.NoticeKind.Get() {
				case "error":
					return tok.NoticeErrBg
				case "warn":
					return tok.NoticeWarnBg
				default:
					return tok.NoticeInfoBg
				}
			}),
			s.Enter(s.Opacity(0), s.Collapse(true)),
			s.Exit(s.Opacity(0), s.Collapse(true)),
			animBar,
		).Children(func() {
			ui.Box().Style(s.Size(16, 16), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				isWarn := ui.NewMemo(func() bool { return a.NoticeKind.Get() == "warn" })
				isErr := ui.NewMemo(func() bool { return a.NoticeKind.Get() == "error" })
				ui.Show(isErr, func() {
					ui.Icon(iconError16).Style(s.Size(15, 15), s.TextColor(s.Palette.Danger))
				}, func() {
					ui.Show(isWarn, func() {
						ui.Icon(iconWarning16).Style(s.Size(15, 15), s.TextColor(s.Palette.Warning))
					}, func() {
						ui.Icon(iconInfo16).Style(s.Size(15, 15), s.TextColor(s.Palette.Accent))
					})
				})
			})
			ui.Text(a.NoticeText).Style(s.FontSize(12.5), s.Grow(1))
			ui.Box().Style(
				s.Padding(3),
				s.Radius(3),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Label("DismissNotice").OnClick(func() { a.ClearNotice() }).Children(func() {
				ui.Icon(iconDismiss16).Style(s.Size(13, 13), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

func (a *AppState) underlineTab(labelKey string, label string, active *ui.Memo[bool], onClick func()) {
	ui.Column().Style(
		s.PaddingX(10),
		s.PaddingTop(8),
		s.PaddingBottom(0),
		s.Gap(6),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(label).OnClick(onClick).Children(func() {
		ui.Text(func() string {
			txt := a.T(labelKey)
			if labelKey == "tab.result" && a.ResultText.Get() != "" && a.ResultStale.Get() {
				txt += " *"
			}
			return txt
		}).Style(
			s.FontSize(13),
			s.NoWrap(true),
			s.FontWeight(func() s.Weight {
				if active.Get() {
					return s.Semibold
				}
				return s.Regular
			}),
			s.TextColor(func() s.Color {
				if active.Get() {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}),
		)
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(2),
			s.Radius(1),
			s.Background(func() s.Color {
				if active.Get() {
					return TokensFor(a.DarkMode.Get()).Accent
				}
				return s.Transparent
			}),
		)
	})
}

func (a *AppState) editorAreaView() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
	).Children(func() {
		// Tab row matching Electron: [原文] [优化结果]  |  PromptContextBar  |  [清空 / 撤销清空]
		ui.Row().Style(
			s.Width(s.Fill),
			s.PaddingX(12),
			s.Gap(8),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Border),
		).Children(func() {
			isIntent := ui.NewMemo(func() bool { return a.ActiveTab.Get() == 0 })
			isResult := ui.NewMemo(func() bool { return a.ActiveTab.Get() == 1 })
			a.underlineTab("tab.intent", "TabOriginal", isIntent, func() { a.ActiveTab.Set(0) })
			a.underlineTab("tab.result", "TabResult", isResult, func() { a.ActiveTab.Set(1) })

			// Prompt Context Pill inside tab row
			hasSel := ui.NewMemo(func() bool { return a.PromptSelection.Get() != nil })
			ui.Show(hasSel, func() {
				ui.Row().Style(
					s.PaddingX(8),
					s.PaddingY(3),
					s.Gap(5),
					s.Align(s.Center),
					s.Radius(12),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).AccentSoft }),
					s.BorderWidth(1),
					s.BorderColor(func() s.Color { return TokensFor(a.DarkMode.Get()).AccentBorder }),
				).Children(func() {
					ui.Icon(iconLibrary20).Style(s.Size(13, 13), s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }))
					ui.Text(func() string {
						sel := a.PromptSelection.Get()
						if sel == nil {
							return ""
						}
						m := a.T("plib.modeRef")
						if sel.Mode == core.PromptModeTemplate {
							m = a.T("plib.modeTemplate")
						}
						return fmt.Sprintf("%s · %s", core.NormalizePromptTitle(sel.Title), m)
					}).Style(s.FontSize(12), s.SingleLine(true), s.MaxWidth(260), s.Ellipsis("…"))
					ui.Box().Style(
						s.Padding(2),
						s.Radius(3),
						s.Cursor(s.CursorPointer),
					).Label("ClearSelectedPrompt").OnClick(func() {
						a.PromptSelection.Set(nil)
						a.PersistDraft()
					}).Children(func() {
						ui.Icon(iconDismiss12).Style(s.Size(10, 10), s.TextColor(s.Palette.TextMuted))
					})
				})
			})

			ui.Spacer()

			// Clear / 10-second Undo Clear countdown aligned right in the tab row
			ui.Show(a.CanUndoClear, func() {
				fluentSubtleBtn("UndoClear", iconUndo16, func() string {
					if sec := a.ClearUndoSeconds.Get(); sec > 0 {
						return a.T("top.undoClearSec", "sec", fmt.Sprintf("%d", sec))
					}
					return a.T("top.undoClear")
				}, func() {
					a.UndoClear()
				}).Style(s.PaddingY(4), s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }))
			}, func() {
				fluentSubtleBtn("ClearDraft", iconDelete16, func() string { return a.T("top.clear") }, func() {
					a.ClearDraft()
				}).Style(s.PaddingY(4))
			})
		})

		// Editor body (Original vs Result)
		edBox := ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.PaddingX(12), s.PaddingTop(8), s.PaddingBottom(10))
		a.EditorAreaBox = edBox
		edBox.Children(func() {
			isIntentTab := ui.NewMemo(func() bool { return a.ActiveTab.Get() == 0 })
			ui.Show(isIntentTab, func() {
				a.intentEditorView()
			}, func() {
				a.resultEditorView()
			})
		})
	})
}

func (a *AppState) intentEditorView() {
	// Outer wrapper supports OS file drop AND internal resource-chip drag drop with live spotlight & drop caret!
	wrap := ui.Box().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinHeight(180),
		s.Position(s.Relative),
	).OnFileDrop(func(paths []string) {
		off := a.EditorDropRuneOff.Peek()
		a.WindowFileDragOn.Set(false)
		a.clearEditorDrag()
		a.AddFilesAndInsertRefsAt("intent", paths, off)
	}).OnFileDragOver(func(over bool) {
		if over {
			a.EditorDragTarget.Set("intent")
			a.EditorDragKind.Set("file")
			a.EditorDragOn.Set(true)
		} else if a.EditorDragTarget.Peek() == "intent" && a.EditorDragKind.Peek() == "file" {
			a.clearEditorDrag()
		}
	}).OnFileDragMove(func(at ui.Point) {
		a.UpdateEditorDropPoint("intent", "file", "", at)
	}).OnDragOver(func(refID string, over bool) {
		if over {
			a.EditorDragTarget.Set("intent")
			a.EditorDragKind.Set("ref")
			a.EditorDragRefID.Set(refID)
			a.EditorDragOn.Set(true)
		} else if a.EditorDragTarget.Peek() == "intent" && a.EditorDragKind.Peek() == "ref" {
			a.clearEditorDrag()
		}
	}).OnDragMove(func(refID string, at ui.Point) {
		a.UpdateEditorDropPoint("intent", "ref", refID, at)
	}).OnDrop(func(refID string, at ui.Point) {
		a.UpdateEditorDropPoint("intent", "ref", refID, at)
		off := a.EditorDropRuneOff.Peek()
		a.clearEditorDrag()
		a.InsertRefAtDrop("intent", refID, off)
	})

	wrap.Children(func() {
		ta := ui.TextArea(a.IntentText).
			Placeholder(func() string { return a.T("editor.placeholder") }).
			TextRanges(func() []ui.TextRange {
				return a.computeRefRanges(a.IntentText.Get())
			}).
			OnTextKey(func(k ui.TextKey) bool {
				if !a.AtOpen.Peek() {
					return false
				}
				cands := a.atCandidates()
				if len(cands) == 0 {
					a.AtOpen.Set(false)
					return false
				}
				switch k.Key {
				case ui.KeyDown:
					a.AtSelected.Set((a.AtSelected.Peek() + 1) % len(cands))
					return true
				case ui.KeyUp:
					idx := a.AtSelected.Peek() - 1
					if idx < 0 {
						idx = len(cands) - 1
					}
					a.AtSelected.Set(idx)
					return true
				case ui.KeyEnter, ui.KeyTab:
					idx := a.AtSelected.Peek()
					if idx >= 0 && idx < len(cands) {
						a.InsertRefAtCaret(cands[idx].ID)
						return true
					}
				case ui.KeyEscape:
					a.AtOpen.Set(false)
					return true
				}
				return false
			}).
			OnSubmit(func() {
				if !a.Busy.Peek() {
					a.Optimize()
				}
			})
		a.IntentRef = ta
		a.IntentLines = ta.TrackLines()

		ta.Label("IntentEditor").Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.PaddingLeft(12),
			s.PaddingRight(12),
			s.PaddingTop(10),
			s.PaddingBottom(48), // leave clean space for floating translate/mic buttons
			s.FontSize(func() float32 { return float32(a.FontSizeSig.Get()) + 0.5 }),
			s.LineHeight(1.58),
			s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CornerRadius }),
			s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
			s.BorderWidth(func() float32 {
				if a.EditorDragOn.Get() {
					return 2
				}
				return 1
			}),
			s.BorderColor(func() s.Color {
				if a.EditorDragOn.Get() {
					return TokensFor(a.DarkMode.Get()).Accent
				}
				return TokensFor(a.DarkMode.Get()).Stroke
			}),
		)

		// Floating @ autocomplete popup right beside caret
		ui.Show(a.AtOpen, func() {
			candsMemo := ui.NewMemoFunc(func() []atCandidate { return a.atCandidates() }, nil)
			hasCands := ui.NewMemo(func() bool { return len(candsMemo.Get()) > 0 })
			ui.Show(hasCands, func() {
				ui.Column().Style(
					s.Position(s.Absolute),
					s.Left(a.AtPopupX),
					s.Top(a.AtPopupY),
					s.Width(260),
					s.MaxHeight(200),
					s.Overflow(s.Scroll),
					s.Padding(4),
					s.Gap(2),
					s.Radius(6),
					s.ZIndex(30),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).PopupBg }),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: s.RGBA(0, 0, 0, 0.28)}),
					s.Enter(s.Opacity(0), s.Y(-4), s.Scale(0.98)),
					s.Exit(s.Opacity(0), s.Y(-2)),
					animPopup,
				).Children(func() {
					ui.For(candsMemo, func(c atCandidate) string { return c.ID }, func(c atCandidate) {
						cid := c.ID
						isSel := ui.NewMemo(func() bool {
							list := candsMemo.Get()
							idx := a.AtSelected.Get()
							return idx >= 0 && idx < len(list) && list[idx].ID == cid
						})
						ui.Row().Style(
							s.Width(s.Fill),
							s.PaddingX(8),
							s.PaddingY(6),
							s.Gap(8),
							s.Align(s.Center),
							s.Radius(4),
							s.Cursor(s.CursorPointer),
							s.Background(func() s.Color {
								if isSel.Get() {
									return TokensFor(a.DarkMode.Get()).AccentSoft
								}
								return s.Transparent
							}),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
						).OnClick(func() { a.InsertRefAtCaret(cid) }).Children(func() {
							if c.Kind == "folder" {
								ui.Icon(iconFolderOpen20).Style(s.Size(14, 14), s.TextColor(s.Palette.Accent))
							} else if c.Kind == "file" {
								ui.Icon(iconDocument16).Style(s.Size(14, 14), s.TextColor(s.Palette.TextMuted))
							} else {
								ui.Icon(iconTextQuote16).Style(s.Size(14, 14), s.TextColor(s.Palette.TextMuted))
							}
							ui.Text("@"+c.ID).Style(
								s.FontSize(12),
								s.FontWeight(s.Semibold),
								s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).RefValidFg }),
								s.NoWrap(true),
							)
							ui.Text(c.Label).Style(
								s.FontSize(12),
								s.Grow(1),
								s.SingleLine(true),
								s.Ellipsis("…"),
							)
							ui.Text(c.Meta).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
						})
					})
				})
			})
		})

		// Floating bottom-left Translate button (matching Electron EditorArea!)
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Left(10),
			s.Bottom(8),
			s.ZIndex(5),
		).Children(func() {
			ui.Button("").Label("Translate").Disabled(a.Busy).Style(
				s.PaddingX(9),
				s.PaddingY(4),
				s.Gap(5),
				s.Radius(4),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).OnClick(func() { a.RunTextTransform("translate") }).Children(func() {
				ui.Icon(iconTranslate20).Style(s.Size(15, 15))
				ui.Text(func() string {
					tgt := core.TranslationLanguageLabel(a.Settings.Get().TranslationTarget, a.UILang.Get())
					return a.T("editor.translateTo", "lang", tgt)
				}).Style(s.NoWrap(true), s.FontSize(12))
			})
		})

		// Spotlight-faded drag overlay + high-visibility drop caret indicator
		a.editorDropOverlayView("intent")

		// Floating bottom-right circular Mic button (matching Electron MicButton!)
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Right(10),
			s.Bottom(8),
			s.ZIndex(5),
		).Children(func() {
			ui.Button("").Label("VoiceRecord").Tooltip(func() string {
				if a.Recording.Get() {
					return a.T("action.micStop")
				}
				return a.T("action.mic")
			}).Style(
				s.Size(34, 34),
				s.Radius(17),
				s.Padding(0),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Background(func() s.Color {
					if a.Recording.Get() {
						return TokensFor(a.DarkMode.Get()).DangerBg
					}
					return TokensFor(a.DarkMode.Get()).ControlBg
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.When(a.Recording, s.TextColor(s.Hex("#ffffff")), s.BorderColor(s.Palette.Danger)),
			).OnClick(func() { a.ToggleRecord() }).Children(func() {
				ui.Show(a.Recording, func() {
					ui.Icon(iconStop20).Style(s.Size(16, 16))
				}, func() {
					ui.Icon(iconMic20).Style(s.Size(16, 16))
				})
			})
		})
	})
}

func (a *AppState) resultEditorView() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(6)).Children(func() {
		ui.Show(a.ResultStale, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.PaddingX(10),
				s.PaddingY(6),
				s.Gap(6),
				s.Align(s.Center),
				s.Radius(4),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).NoticeWarnBg }),
			).Children(func() {
				ui.Icon(iconWarning16).Style(s.Size(14, 14), s.TextColor(s.Palette.Warning))
				ui.Text(func() string { return a.T("result.stale") }).Style(s.FontSize(12))
			})
		})

		// Fixed-height status strip matching Electron (prevents layout jump!)
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinHeight(28),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(8),
		).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					if a.Busy.Get() && a.BusyStatus.Get() != "" {
						return a.BusyStatus.Get()
					}
					mode := a.ResolvedMode.Get()
					var parts []string
					if mode == string(core.ResolvedMarkdown) {
						parts = append(parts, "Markdown")
					} else if mode == string(core.ResolvedSimple) {
						parts = append(parts, a.T("top.mode.simple"))
					}
					if u := a.UsageText.Get(); u != "" && a.Settings.Get().ShowTokenUsage {
						parts = append(parts, u)
					}
					return strings.Join(parts, " · ")
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})

			hasRes := ui.NewMemo(func() bool { return a.ResultText.Get() != "" })
			ui.Show(hasRes, func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Button("").Label("TogglePreview").Style(
						s.PaddingX(7), s.PaddingY(3), s.Gap(4), s.Radius(4),
						s.BorderWidth(0), s.Background(s.Transparent),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					).OnClick(func() { a.ResultPreview.Set(!a.ResultPreview.Peek()) }).Children(func() {
						ui.Show(a.ResultPreview, func() {
							ui.Icon(iconCode16).Style(s.Size(14, 14))
							ui.Text(func() string { return a.T("result.editRaw") }).Style(s.FontSize(12))
						}, func() {
							ui.Icon(iconEye16).Style(s.Size(14, 14))
							ui.Text(func() string { return a.T("result.previewMd") }).Style(s.FontSize(12))
						})
					})

					fluentSubtleBtn("SwitchMode", iconArrowSync16, func() string {
						if a.ResolvedMode.Get() == string(core.ResolvedMarkdown) {
							return a.T("result.switchSimple")
						}
						return a.T("result.switchMarkdown")
					}, func() {
						if a.ResolvedMode.Peek() == string(core.ResolvedMarkdown) {
							a.SwitchResultMode(core.ResolvedSimple)
						} else {
							a.SwitchResultMode(core.ResolvedMarkdown)
						}
					}).Disabled(a.Busy)

					fluentSubtleBtn("DiscardResult", iconDismiss16, func() string { return a.T("result.revert") }, func() {
						a.ResultText.Set("")
						a.ResultStale.Set(false)
						a.Session = nil
						a.ActiveTab.Set(0)
						a.PersistDraft()
					})
				})
			})
		})

		showPreview := ui.NewMemo(func() bool {
			return a.ResultPreview.Get() && a.ResultText.Get() != ""
		})
		resEmptyOrBusy := ui.NewMemo(func() bool {
			return a.Busy.Get() || strings.TrimSpace(a.ResultText.Get()) == ""
		})

		resWrap := ui.Box().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(160),
			s.Position(s.Relative),
		).OnFileDrop(func(paths []string) {
			off := a.EditorDropRuneOff.Peek()
			a.WindowFileDragOn.Set(false)
			a.clearEditorDrag()
			a.AddFilesAndInsertRefsAt("result", paths, off)
		}).OnFileDragOver(func(over bool) {
			if over {
				a.EditorDragTarget.Set("result")
				a.EditorDragKind.Set("file")
				a.EditorDragOn.Set(true)
			} else if a.EditorDragTarget.Peek() == "result" && a.EditorDragKind.Peek() == "file" {
				a.clearEditorDrag()
			}
		}).OnFileDragMove(func(at ui.Point) {
			a.UpdateEditorDropPoint("result", "file", "", at)
		}).OnDragOver(func(refID string, over bool) {
			if over {
				a.EditorDragTarget.Set("result")
				a.EditorDragKind.Set("ref")
				a.EditorDragRefID.Set(refID)
				a.EditorDragOn.Set(true)
			} else if a.EditorDragTarget.Peek() == "result" && a.EditorDragKind.Peek() == "ref" {
				a.clearEditorDrag()
			}
		}).OnDragMove(func(refID string, at ui.Point) {
			a.UpdateEditorDropPoint("result", "ref", refID, at)
		}).OnDrop(func(refID string, at ui.Point) {
			a.UpdateEditorDropPoint("result", "ref", refID, at)
			off := a.EditorDropRuneOff.Peek()
			a.clearEditorDrag()
			a.InsertRefAtDrop("result", refID, off)
		})

		resWrap.Children(func() {
			ui.Show(showPreview, func() {
				a.ResultRef = nil
				a.ResultLines = nil
				mdOpts := &markdown.Options{}
				ui.ScrollView().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.PaddingLeft(14),
					s.PaddingRight(14),
					s.PaddingTop(14),
					s.PaddingBottom(52),
					s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CornerRadius }),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					markdown.Stream(a.ResultText, a.StreamingDone, mdOpts)
				})
			}, func() {
				rta := ui.TextArea(a.ResultText).
					Placeholder(func() string { return a.T("result.placeholder") }).
					TextRanges(func() []ui.TextRange {
						return a.computeRefRanges(a.ResultText.Get())
					})
				a.ResultRef = rta
				a.ResultLines = rta.TrackLines()
				rta.Label("ResultEditor").
					Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.PaddingLeft(12),
						s.PaddingRight(12),
						s.PaddingTop(10),
						s.PaddingBottom(48),
						s.FontSize(func() float32 { return float32(a.FontSizeSig.Get()) + 0.5 }),
						s.LineHeight(1.6),
						s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CornerRadius }),
						s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
					)
			})

			// Spotlight-faded drag overlay + high-visibility drop caret indicator on Result tab too
			a.editorDropOverlayView("result")

			// Floating bottom-left Translate button on Result tab (matching Original tab)
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(10),
				s.Bottom(8),
				s.ZIndex(5),
			).Children(func() {
				ui.Button("").Label("ResultTranslate").Disabled(resEmptyOrBusy).Style(
					s.PaddingX(9),
					s.PaddingY(4),
					s.Gap(5),
					s.Radius(4),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).OnClick(func() { a.RunResultTranslate() }).Children(func() {
					ui.Icon(iconTranslate20).Style(s.Size(15, 15))
					ui.Text(func() string {
						tgt := core.TranslationLanguageLabel(a.Settings.Get().TranslationTarget, a.UILang.Get())
						return a.T("editor.translateTo", "lang", tgt)
					}).Style(s.NoWrap(true), s.FontSize(12))
				})
			})
		})
	})
}

func (a *AppState) clarifyOptionRow(selected *ui.Memo[bool], labelFn func() string, onClick func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.PaddingX(12),
		s.PaddingY(9),
		s.Gap(10),
		s.Align(s.Center),
		s.Radius(6),
		s.Cursor(s.CursorPointer),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if selected.Get() {
				return TokensFor(a.DarkMode.Get()).Accent
			}
			return TokensFor(a.DarkMode.Get()).Stroke
		}),
		s.Background(func() s.Color {
			if selected.Get() {
				return TokensFor(a.DarkMode.Get()).AccentSoft
			}
			return TokensFor(a.DarkMode.Get()).EditorBg
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		animHover,
	).OnClick(onClick).Children(func() {
		// Radio indicator circle
		ui.Box().Style(
			s.Size(16, 16),
			s.Radius(8),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.BorderWidth(1.5),
			s.BorderColor(func() s.Color {
				if selected.Get() {
					return TokensFor(a.DarkMode.Get()).Accent
				}
				return TokensFor(a.DarkMode.Get()).StrokeStrong
			}),
			s.Background(s.Transparent),
		).Children(func() {
			ui.Show(selected, func() {
				ui.Box().Style(
					s.Size(8, 8),
					s.Radius(4),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }),
				)
			})
		})
		ui.Text(labelFn).Style(s.FontSize(13.5), s.Grow(1))
	})
}

// clarifyPanelView renders a fullscreen overlay covering the whole window, with
// dynamically sized question cards and strictly vertical one-option-per-line layout.
func (a *AppState) clarifyPanelView() {
	ui.Show(a.ClarifyOpen, func() {
		ui.Column().Label("ClarifyOverlay").Style(
			s.Position(s.Absolute),
			s.Top(0),
			s.Left(0),
			s.Right(0),
			s.Bottom(0),
			s.ZIndex(40),
			s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).WindowBg }),
			s.Enter(s.Opacity(0), s.Y(8)),
			s.Exit(s.Opacity(0), s.Y(6)),
			animPanel,
		).Children(func() {
			// Fullscreen Header
			ui.Column().Style(
				s.Width(s.Fill),
				s.PaddingX(20),
				s.PaddingY(14),
				s.Gap(8),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).BarBg }),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
					ui.Text(func() string {
						if a.ClarifyMode.Get() == "cleanup" {
							return a.T("cleanup.clarifyTitle")
						}
						return a.T("clarify.title")
					}).Style(s.FontWeight(s.Semibold), s.FontSize(16))
					fluentSubtleBtn("CorrectIntentToggle", iconEdit16, func() string { return a.T("clarify.correctBtn") }, func() {
						a.ClarifyCorrectOpen.Set(!a.ClarifyCorrectOpen.Peek())
					})
				})

				hasIntent := ui.NewMemo(func() bool { return a.ClarifyIntent.Get() != "" })
				ui.Show(hasIntent, func() {
					ui.Text(func() string { return a.T("clarify.intent") + a.ClarifyIntent.Get() }).Style(
						s.FontSize(13),
						s.TextColor(s.Palette.TextMuted),
					)
				})

				ui.Show(a.ClarifyCorrectOpen, func() {
					ui.TextInput(a.ClarifyCorrect).
						Placeholder(func() string { return a.T("clarify.correction") }).
						Style(s.Width(s.Fill))
				})
			})

			// Scrollable body with dynamically sized question cards (no fixed height cap!)
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.PaddingX(24),
					s.PaddingY(18),
					s.Gap(16),
					s.MaxWidth(760),
				).Children(func() {
					ui.For(a.ClarifyQuestions, func(q core.ClarifyQuestion) int { return q.No }, func(q core.ClarifyQuestion) {
						qKey := fmt.Sprintf("%d", q.No)
						customSig := ui.NewSignal("")
						ui.Watch(func() string { return customSig.Get() }, func(v, prev string) {
							if v == prev {
								return
							}
							trimmed := strings.TrimSpace(v)
							if trimmed != "" {
								m := copyAnswers(a.ClarifyAnswers.Peek())
								m[qKey] = core.ClarifyAnswer{State: core.AnswerCustom, Value: trimmed}
								a.ClarifyAnswers.Set(m)
							}
						})

						ui.Column().Style(
							s.Width(s.Fill),
							s.Padding(16),
							s.Gap(10),
							s.Radius(8),
							s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).CardBg }),
							s.BorderWidth(1),
							s.BorderColor(s.Palette.Border),
						).Children(func() {
							ui.Text(fmt.Sprintf("%d. %s", q.No, q.Question)).Style(
								s.FontSize(14.5),
								s.FontWeight(s.Semibold),
								s.LineHeight(1.5),
							)

							// Strictly vertical: ONE option per line
							ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
								for _, opt := range q.Options {
									optVal := opt
									selected := ui.NewMemo(func() bool {
										ans, ok := a.ClarifyAnswers.Get()[qKey]
										return ok && ans.State == core.AnswerChosen && ans.Value == optVal
									})
									a.clarifyOptionRow(selected, func() string { return optVal }, func() {
										m := copyAnswers(a.ClarifyAnswers.Peek())
										m[qKey] = core.ClarifyAnswer{State: core.AnswerChosen, Value: optVal}
										a.ClarifyAnswers.Set(m)
									})
								}

								// Subtle separator before fixed actions
								ui.Divider()

								delegated := ui.NewMemo(func() bool {
									ans, ok := a.ClarifyAnswers.Get()[qKey]
									return ok && ans.State == core.AnswerDelegated
								})
								a.clarifyOptionRow(delegated, func() string { return a.T("clarify.delegate") }, func() {
									m := copyAnswers(a.ClarifyAnswers.Peek())
									m[qKey] = core.ClarifyAnswer{State: core.AnswerDelegated}
									a.ClarifyAnswers.Set(m)
								})

								isCustom := ui.NewMemo(func() bool {
									ans, ok := a.ClarifyAnswers.Get()[qKey]
									return ok && ans.State == core.AnswerCustom
								})
								a.clarifyOptionRow(isCustom, func() string { return a.T("clarify.custom") }, func() {
									m := copyAnswers(a.ClarifyAnswers.Peek())
									m[qKey] = core.ClarifyAnswer{State: core.AnswerCustom, Value: strings.TrimSpace(customSig.Peek())}
									a.ClarifyAnswers.Set(m)
								})
								ui.Show(isCustom, func() {
									ui.TextInput(customSig).
										Placeholder(func() string { return a.T("clarify.customPh") }).
										Style(s.Width(s.Fill), s.MarginTop(2))
								})
							})
						})
					})
				})
			})

			// Fullscreen Footer
			ui.Row().Style(
				s.Width(s.Fill),
				s.PaddingX(20),
				s.PaddingY(12),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(8),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(s.Palette.Border),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).BarBg }),
			).Children(func() {
				ui.Text(func() string { return a.T("clarify.unansweredHint") }).Style(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				)
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					fluentOutlineBtn("SkipClarify", nil, func() string {
						if a.ClarifyMode.Get() == "cleanup" {
							return a.T("cleanup.skip")
						}
						return a.T("clarify.skip")
					}, func() {
						if a.ClarifyMode.Peek() == "cleanup" {
							a.SubmitCleanupClarify(true)
							return
						}
						a.SubmitClarify(true)
					})
					fluentOutlineBtn("CloseClarify", nil, func() string { return a.T("clarify.close") }, func() { a.ClarifyOpen.Set(false) })
					ui.PrimaryButton(func() string { return a.T("clarify.submit") }).Label("SubmitClarify").OnClick(func() {
						if a.ClarifyMode.Peek() == "cleanup" {
							a.SubmitCleanupClarify(false)
							return
						}
						a.SubmitClarify(false)
					})
				})
			})
		})
	})
}

// bottomBarView mirrors Electron's 2-row BottomBar exactly:
// Row 1 (centered): Sliding Segmented Control [ Markdown | 自动 | 简单 ]
// Row 2: [整理碎碎念] [优化表达]  <spacer>  [Prompt 库] [优化提示词 (Primary)] [复制提示词]
func (a *AppState) bottomBarView() {
	modeIdx := ui.NewSignal(1) // 0=markdown, 1=auto, 2=simple
	modeToIdx := func(m string) int {
		switch core.Mode(m) {
		case core.ModeMarkdown:
			return 0
		case core.ModeSimple:
			return 2
		default:
			return 1
		}
	}
	initIdx := modeToIdx(a.Mode.Peek())
	modeIdx.Set(initIdx)
	lastProgIdx := initIdx

	ui.Watch(func() int { return modeIdx.Get() }, func(idx, prev int) {
		if idx == prev {
			return
		}
		// Skip if this change came from programmatic a.Mode.Set sync
		if idx == lastProgIdx {
			return
		}
		lastProgIdx = idx
		var newMode string
		switch idx {
		case 0:
			newMode = string(core.ModeMarkdown)
		case 2:
			newMode = string(core.ModeSimple)
		default:
			newMode = string(core.ModeAuto)
		}
		a.Mode.Set(newMode)

		// On Result tab with an active optimization result, clicking Markdown or 简单
		// switches the result directly via prefix-cached follow-up while keeping the config!
		if (idx == 0 || idx == 2) &&
			a.ActiveTab.Peek() == 1 &&
			strings.TrimSpace(a.ResultText.Peek()) != "" &&
			a.Session != nil &&
			!a.Busy.Peek() {
			sel := a.ActivePromptSnap
			isTpl := sel != nil && sel.Mode == core.PromptModeTemplate
			if !isTpl {
				target := core.ResolvedSimple
				if idx == 0 {
					target = core.ResolvedMarkdown
				}
				if core.ResolvedMode(a.ResolvedMode.Peek()) != target {
					a.SwitchResultMode(target)
				}
			}
		}
	})
	ui.Watch(func() string { return a.Mode.Get() }, func(m, _ string) {
		idx := modeToIdx(m)
		lastProgIdx = idx
		if modeIdx.Peek() != idx {
			modeIdx.Set(idx)
		}
	})

	ui.Column().Style(
		s.Width(s.Fill),
		s.PaddingX(12),
		s.PaddingTop(8),
		s.PaddingBottom(10),
		s.Gap(8),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Border),
		s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).BarBg }),
	).Children(func() {
		// Style list memo for Row 1 right-aligned Style selector
		styleIDs := ui.NewMemoFunc(func() []string {
			var ids []string
			for _, it := range a.StyleItems.Get() {
				if it.Kind == "style" {
					if it.ID == core.MyStyleID && len(it.Samples) == 0 {
						continue
					}
					ids = append(ids, it.ID)
				}
			}
			if len(ids) == 0 {
				ids = []string{core.DefaultStyleID}
			}
			return ids
		}, nil)

		// Shared reactive width so [Prompt 库] and [整理表达] stay strictly equal-width
		// without ever clipping text even if the user increases FontSize.
		leftBtnWidth := func() float32 {
			w := float32(a.FontSizeSig.Get()) * 8.6
			if w < 116 {
				return 116
			}
			return w
		}

		// Row 1: 3-column symmetric row keeps [Markdown | 自动 | 简单] mathematically centered,
		// places [Prompt 库] flush-left and [风格] flush-right with zero overlap.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Justify(s.Start), s.Align(s.Center)).Children(func() {
				fluentOutlineBtn("PromptLibrary", iconLibrary20, func() string { return a.T("top.promptLib") }, func() {
					a.OpenPromptLibrary()
				}).Style(s.Width(leftBtnWidth), s.Justify(s.Center), s.PaddingX(10), s.Shrink(0))
			})
			seg := ui.Segmented(modeIdx, "Markdown", a.TPeek("top.mode.auto"), a.TPeek("top.mode.simple"))
			seg.Label("ModeSegmented").Style(
				s.Padding(2),
				s.Radius(6),
				s.Shrink(0),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).TrackBg }),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			)
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Justify(s.End), s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Text(func() string { return a.T("top.style") }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				a.styleUpDownSelect(styleIDs)
			})
		})

		isResultTab := ui.NewMemo(func() bool { return a.ActiveTab.Get() == 1 })

		// Row 2: Action buttons
		// Left: [整理表达] [文本清洗]  |  Spacer  |  Status  [优化提示词]  [一键复制]
		ui.Row().Style(
			s.Width(s.Fill),
			s.Gap(8),
			s.Align(s.Center),
			s.Wrap(true),
		).Children(func() {
			fluentOutlineBtn("OrganizeBtn", iconEdit20, func() string { return a.T("action.organize") }, func() {
				a.RunActiveOrganize()
			}).Disabled(a.Busy).Style(s.Width(leftBtnWidth), s.Justify(s.Center), s.PaddingX(10), s.Shrink(0))

			fluentOutlineBtn("TextCleanup", iconTidy20, func() string { return a.T("action.cleanup") }, func() {
				a.StartTextCleanup()
			}).Disabled(a.Busy).Style(s.Shrink(0))

			ui.Spacer()

			// Status / char count hint
			ui.Text(func() string {
				if a.Busy.Get() && a.BusyStatus.Get() != "" {
					return a.BusyStatus.Get()
				}
				if a.Recording.Get() {
					return a.T("action.recording")
				}
				n := utf8.RuneCountInString(a.IntentText.Get())
				if n == 0 {
					return ""
				}
				return fmt.Sprintf("%d 字", n)
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

			// Optimize vs Cancel: Primary blue on Original tab; standard neutral outline on Result tab
			ui.Show(a.Busy, func() {
				fluentOutlineBtn("CancelRun", iconDismiss20, func() string { return a.T("action.cancel") }, func() {
					a.CancelActiveRun()
				})
			}, func() {
				ui.Show(isResultTab, func() {
					fluentOutlineBtn("OptimizePrompt", iconSparkle20, func() string { return a.T("action.optimize") }, func() {
						a.Optimize()
					})
				}, func() {
					optBtn := ui.PrimaryButton("").Label("OptimizePrompt").Style(
						s.PaddingX(14),
						s.PaddingY(6),
						s.Gap(6),
						s.Radius(4),
					).OnClick(func() { a.Optimize() })
					optBtn.Children(func() {
						ui.Icon(iconSparkle20).Style(s.Size(16, 16))
						ui.Text(func() string { return a.T("action.optimize") }).Style(s.NoWrap(true), s.FontSize(13), s.FontWeight(s.Semibold))
					})
				})
			})

			// Copy button: neutral "复制提示词" on Original tab; Primary blue "一键复制" on Result tab
			ui.Show(isResultTab, func() {
				copyBtn := ui.PrimaryButton("").Label("CopyPrompt").Disabled(a.Busy).Style(
					s.PaddingX(14),
					s.PaddingY(6),
					s.Gap(6),
					s.Radius(4),
				).OnClick(func() { a.StartCopyPrompt() })
				copyBtn.Children(func() {
					ui.Icon(iconCopy20).Style(s.Size(16, 16))
					ui.Text(func() string {
						if a.CopyFlash.Get() {
							return a.T("action.copied")
						}
						return a.T("action.copyOneClick")
					}).Style(s.NoWrap(true), s.FontSize(13), s.FontWeight(s.Semibold))
				})
			}, func() {
				fluentOutlineBtn("CopyPrompt", iconCopy20, func() string {
					if a.CopyFlash.Get() {
						return a.T("action.copied")
					}
					return a.T("action.copy")
				}, func() { a.StartCopyPrompt() }).Disabled(a.Busy)
			})
		})
	})
}

func (a *AppState) styleNameByID(id string) string {
	for _, it := range a.StyleItems.Get() {
		if it.ID == id {
			if it.Builtin {
				if st, ok := core.FindBuiltinStyle(id); ok {
					if a.UILang.Get() == "en" {
						return st.NameEn
					}
					return st.NameZh
				}
			}
			return it.Name
		}
	}
	return id
}

// styleUpDownSelect renders a native SelectBase with an up-down double chevron,
// suited for bottom-bar placement where the option list opens upward.
func (a *AppState) styleUpDownSelect(styleIDs *ui.Memo[[]string]) {
	sel := ui.SelectBase(a.StyleID)
	sel.Trigger.Label("Style").Style(
		s.MinWidth(112),
		s.MaxWidth(148),
		s.PaddingX(10),
		s.PaddingY(5),
		s.Gap(6),
		s.Radius(4),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		animHover,
	).Children(func() {
		ui.Text(func() string { return a.styleNameByID(a.StyleID.Get()) }).Style(
			s.FontSize(13),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.Grow(1),
		)
		ui.Icon(iconChevronUpDown16).Style(s.Size(14, 14), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
	})

	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.MinWidth(140),
			s.Padding(4),
			s.Gap(2),
			s.Radius(6),
			s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).PopupBg }),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: -4, Blur: 14, Color: s.RGBA(0, 0, 0, 0.25)}),
		)
		for _, id := range styleIDs.Get() {
			optID := id
			item := sel.Item(optID)
			item.Label(func() string { return a.styleNameByID(optID) }).Style(
				s.Width(s.Fill),
				s.PaddingX(8),
				s.PaddingY(6),
				s.Gap(6),
				s.Radius(4),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Children(func() {
				isSelected := ui.NewMemo(func() bool { return a.StyleID.Get() == optID })
				ui.Box().Style(s.Size(14, 14), s.Align(s.Center), s.Justify(s.Center), s.Shrink(0)).Children(func() {
					ui.Show(isSelected, func() {
						ui.Icon(iconCheck16).Style(s.Size(13, 13), s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }))
					})
				})
				ui.Text(func() string { return a.styleNameByID(optID) }).Style(s.FontSize(13), s.NoWrap(true))
			})
		}
	})
}

// windowDropOverlayView renders a pass-through translucent overlay around non-editor areas
// whenever OS files/folders are dragged into the window — even while hovering over the editor,
// so the user always sees that dropping outside the editor adds files to the file list only.
func (a *AppState) windowDropOverlayView() {
	ui.Show(a.WindowFileDragOn, func() {
		inEditor := ui.NewMemo(func() bool { return a.EditorDragKind.Get() != "" })
		layer := ui.Box().Label("WindowDropOverlay").PassThrough(true).Style(
			s.Position(s.Absolute),
			s.Top(0),
			s.Left(0),
			s.Right(0),
			s.Bottom(0),
			s.ZIndex(35),
		)
		layer.Draw(func(p *ui.Painter, r ui.Rect) {
			dark := a.DarkMode.Get()
			tok := TokensFor(dark)
			overEd := a.EditorDragKind.Peek() != ""

			veilAlpha := float32(0.72)
			if overEd {
				veilAlpha = 0.56
			}
			veil := s.RGBA(240, 246, 255, veilAlpha)
			if dark {
				veil = s.RGBA(18, 24, 34, veilAlpha)
			}

			// Punch out the editor area so its own spotlight overlay is never double-tinted
			ed := a.EditorAreaBox.Bounds()
			if overEd && ed.W > 20 && ed.H > 20 {
				ex0 := max(r.X, ed.X+12)
				ey0 := max(r.Y, ed.Y+8)
				ex1 := min(r.X+r.W, ed.X+ed.W-12)
				ey1 := min(r.Y+r.H, ed.Y+ed.H-10)

				// Top strip (TopBar + ResourceBar + TabRow)
				if topH := ey0 - r.Y; topH > 0 {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: topH}, veil, 0)
					if topH > 16 {
						p.StrokeDashed(ui.Rect{X: r.X + 8, Y: r.Y + 6, W: max(0, r.W-16), H: topH - 12}, tok.Accent, 6, 1.5)
					}
				}
				// Bottom strip (BottomBar)
				if botH := (r.Y + r.H) - ey1; botH > 0 {
					p.Fill(ui.Rect{X: r.X, Y: ey1, W: r.W, H: botH}, veil, 0)
				}
				// Left & Right thin margins beside editor
				midH := max(0, ey1-ey0)
				if leftW := ex0 - r.X; leftW > 0 && midH > 0 {
					p.Fill(ui.Rect{X: r.X, Y: ey0, W: leftW, H: midH}, veil, 0)
				}
				if rightW := (r.X + r.W) - ex1; rightW > 0 && midH > 0 {
					p.Fill(ui.Rect{X: ex1, Y: ey0, W: rightW, H: midH}, veil, 0)
				}
				return
			}

			// Hovering outside editor: highlight the whole non-editor drop zone clearly
			p.Fill(r, veil, 0)
			inset := ui.Rect{X: r.X + 8, Y: r.Y + 8, W: max(0, r.W-16), H: max(0, r.H-16)}
			p.StrokeDashed(inset, tok.Accent, 8, 2)
		})

		ui.Effect(func() {
			_ = a.EditorDragKind.Get()
			_ = a.DarkMode.Get()
			_ = a.WindowFileDragOn.Get()
			layer.Repaint()
		})

		layer.Children(func() {
			ui.Column().PassThrough(true).Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Align(s.Center),
				s.Justify(func() s.Alignment {
					if inEditor.Get() {
						return s.Start
					}
					return s.Center
				}),
				s.PaddingTop(func() float32 {
					if inEditor.Get() {
						return 18
					}
					return 0
				}),
			).Children(func() {
				ui.Row().PassThrough(true).Style(
					s.PaddingX(16),
					s.PaddingY(9),
					s.Gap(8),
					s.Align(s.Center),
					s.Radius(10),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).PopupBg }),
					s.BorderWidth(1.5),
					s.BorderColor(func() s.Color {
						if inEditor.Get() {
							return TokensFor(a.DarkMode.Get()).AccentBorder
						}
						return TokensFor(a.DarkMode.Get()).Accent
					}),
					s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.RGBA(0, 0, 0, 0.22)}),
				).Children(func() {
					ui.Icon(iconFolderOpen20).Style(s.Size(18, 18), s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }))
					ui.Text(func() string {
						if inEditor.Get() {
							return a.T("drag.windowDropHint")
						}
						return a.T("drag.windowAddFiles")
					}).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.NoWrap(true))
				})
			})
		})
	})
}

// editorDropOverlayView paints a GPU radial-gradient spotlight around the mouse pointer
// (fading the translucent veil near the cursor so text stays crystal clear) together with
// a prominent glowing insertion caret and a smart cursor-dodging hint pill.
func (a *AppState) editorDropOverlayView(target string) {
	active := ui.NewMemo(func() bool {
		return a.EditorDragOn.Get() && a.EditorDragTarget.Get() == target && a.EditorDragKind.Get() != ""
	})
	ui.Show(active, func() {
		overlay := ui.Box().Label("EditorDropOverlay_"+target).PassThrough(true).Style(
			s.Position(s.Absolute),
			s.Top(0),
			s.Left(0),
			s.Right(0),
			s.Bottom(0),
			s.ZIndex(25),
		)

		overlay.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 2 || r.H <= 2 {
				return
			}
			dark := a.DarkMode.Get()
			tok := TokensFor(dark)
			kind := a.EditorDragKind.Peek()
			mx := a.EditorDragMouseX.Peek()
			my := a.EditorDragMouseY.Peek()
			cx := a.EditorDropCaretX.Peek()
			cy := a.EditorDropCaretY.Peek()
			ch := a.EditorDropCaretH.Peek()
			if ch < 14 {
				ch = 22
			}

			// Normalized spotlight center clamped strictly inside (0.01, 0.99)
			fx := min(max(mx/r.W, 0.01), 0.99)
			fy := min(max(my/r.H, 0.01), 0.99)

			// Base translucent veil color (cool Fluent tint)
			var rC, gC, bC uint8
			if dark {
				rC, gC, bC = 18, 28, 42
			} else {
				rC, gC, bC = 232, 243, 255
			}
			if kind == "file" {
				// External file/folder drag: translucent editor overlay with clear spotlight around mouse
				p.FillRadialGradient(r, ui.RadialGradient{
					Center: ui.Point{X: fx, Y: fy},
					Radius: 155,
					Stops: []ui.GradientStop{
						{Color: s.RGBA(rC, gC, bC, 0.02), At: 0.0},
						{Color: s.RGBA(rC, gC, bC, 0.07), At: 0.42},
						{Color: s.RGBA(rC, gC, bC, 0.46), At: 0.78},
						{Color: s.RGBA(rC, gC, bC, 0.62), At: 1.0},
					},
				}, tok.CornerRadius)
			} else {
				// Internal @ref chip drag: lighter vignette around spotlight for effortless aiming
				p.FillRadialGradient(r, ui.RadialGradient{
					Center: ui.Point{X: fx, Y: fy},
					Radius: 145,
					Stops: []ui.GradientStop{
						{Color: s.RGBA(rC, gC, bC, 0.0), At: 0.0},
						{Color: s.RGBA(rC, gC, bC, 0.04), At: 0.48},
						{Color: s.RGBA(rC, gC, bC, 0.24), At: 1.0},
					},
				}, tok.CornerRadius)
			}

			// Dashed accent border around editor
			p.StrokeDashed(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, tok.Accent, tok.CornerRadius, 2)

			// High-visibility insertion caret when DropInsertMode == "pointer" (and TextArea is active)
			hasTA := (target == "intent" && a.IntentRef != nil) || (target == "result" && a.ResultRef != nil)
			if a.DropInsertModeSig.Peek() != "caret" && hasTA && cy >= -ch && cy <= r.H+4 {
				clampedX := min(max(cx, 6), r.W-6)
				clampedY := min(max(cy, 4), r.H-ch-4)

				// 1. Subtle highlight band across the target line
				lineTint := s.RGBA(15, 108, 189, 0.09)
				haloColor := s.RGBA(15, 108, 189, 0.24)
				if dark {
					lineTint = s.RGBA(71, 158, 245, 0.12)
					haloColor = s.RGBA(71, 158, 245, 0.28)
				}
				p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + clampedY - 1, W: max(0, r.W-8), H: ch + 2}, lineTint, 3)

				// 2. Soft vertical glow halo
				p.Fill(ui.Rect{X: r.X + clampedX - 5.5, Y: r.Y + clampedY - 3, W: 11, H: ch + 6}, haloColor, 5.5)

				// 3. Crisp 3px bright accent caret bar
				p.Fill(ui.Rect{X: r.X + clampedX - 1.5, Y: r.Y + clampedY - 2, W: 3, H: ch + 4}, tok.Accent, 1.5)

				// 4. Prominent top pin head (9px circle + white center dot) & bottom anchor dot
				p.Fill(ui.Rect{X: r.X + clampedX - 4.5, Y: r.Y + clampedY - 7.5, W: 9, H: 9}, tok.Accent, 4.5)
				p.Fill(ui.Rect{X: r.X + clampedX - 1.5, Y: r.Y + clampedY - 4.5, W: 3, H: 3}, s.Hex("#ffffff"), 1.5)
				p.Fill(ui.Rect{X: r.X + clampedX - 2.5, Y: r.Y + clampedY + ch + 0.5, W: 5, H: 5}, tok.Accent, 2.5)
			}
		})

		ui.Effect(func() {
			_ = a.EditorDragMouseX.Get()
			_ = a.EditorDragMouseY.Get()
			_ = a.EditorDropCaretX.Get()
			_ = a.EditorDropCaretY.Get()
			_ = a.EditorDragKind.Get()
			_ = a.DropInsertModeSig.Get()
			_ = a.DarkMode.Get()
			overlay.Repaint()
		})

		// Smart floating hint pill that dodges the mouse pointer vertically so it never blocks the drop point
		pillAtTop := ui.NewMemo(func() bool { return a.EditorDragMouseY.Get() > 110 })
		overlay.Children(func() {
			ui.Column().PassThrough(true).Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Padding(12),
				s.Align(s.Center),
				s.Justify(func() s.Alignment {
					if pillAtTop.Get() {
						return s.Start
					}
					return s.End
				}),
			).Children(func() {
				ui.Row().PassThrough(true).Style(
					s.PaddingX(14),
					s.PaddingY(7),
					s.Gap(8),
					s.Align(s.Center),
					s.Radius(16),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).PopupBg }),
					s.BorderWidth(1),
					s.BorderColor(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }),
					s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: s.RGBA(0, 0, 0, 0.22)}),
				).Children(func() {
					ui.Icon(iconSparkle16).Style(s.Size(15, 15), s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }))
					ui.Text(func() string {
						if a.EditorDragKind.Get() == "ref" {
							id := a.EditorDragRefID.Get()
							if id != "" {
								return a.T("drag.editorInsertRef", "id", id)
							}
						}
						return a.T("drag.editorAddLink")
					}).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.NoWrap(true))
				})
			})
		})
	})
}

func copyAnswers(in map[string]core.ClarifyAnswer) map[string]core.ClarifyAnswer {
	out := make(map[string]core.ClarifyAnswer, len(in)+1)
	for k, v := range in {
		out[k] = v
	}
	return out
}

// Keep unused store import reference clean if needed
var _ = store.DefaultProfile
