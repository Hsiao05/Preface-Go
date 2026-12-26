package uiapp

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"preface-go/internal/core"
)

type atCandidate struct {
	ID    string
	Label string
	Kind  string // "file" | "corpus"
}

func (a *AppState) atCandidates() []atCandidate {
	q := strings.ToLower(strings.TrimSpace(a.AtQuery.Get()))
	var out []atCandidate
	for _, f := range a.Files.Get() {
		lbl := fmt.Sprintf("@%s  %s", f.ID, f.Name)
		if q == "" || strings.Contains(strings.ToLower(f.ID+" "+f.Name+" "+f.Note), q) {
			out = append(out, atCandidate{ID: f.ID, Label: lbl, Kind: "file"})
		}
	}
	for _, c := range a.Corpora.Get() {
		title := strings.TrimSpace(c.Title)
		if title == "" {
			title = a.T("res.untitledCorpus")
		}
		lbl := fmt.Sprintf("@%s  %s", c.ID, title)
		if q == "" || strings.Contains(strings.ToLower(c.ID+" "+title), q) {
			out = append(out, atCandidate{ID: c.ID, Label: lbl, Kind: "corpus"})
		}
	}
	return out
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
	// Scan backward from caret until whitespace or '@'
	pos := start - 1
	for pos >= 0 {
		r := runes[pos]
		if r == '@' {
			// Ensure '@' is at start or preceded by whitespace / punctuation
			if pos == 0 || strings.ContainsRune(" \t\n\r([（【「“，。、；：", runes[pos-1]) {
				query := string(runes[pos+1 : start])
				if len(a.Files.Peek())+len(a.Corpora.Peek()) > 0 {
					a.AtStartRune = pos
					a.AtQuery.Set(query)
					a.AtSelected.Set(0)
					a.AtOpen.Set(true)
					return
				}
			}
			break
		}
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			break
		}
		pos--
	}
	a.AtOpen.Set(false)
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

// RootView mounts the entire reactive Preface Go Native UI tree once.
func (a *AppState) RootView() {
	c := ui.Current()
	a.PostFn = c.Post

	// Auto-save draft changes and keep @ autocomplete synced.
	ui.Watch(func() string { return a.IntentText.Get() }, func(_, _ string) {
		a.updateAtState()
		a.MarkResultStaleIfNeeded()
		a.PersistDraft()
	})
	ui.Watch(func() string { return a.Target.Get() + "|" + a.Mode.Get() + "|" + a.StyleID.Get() + "|" + a.ReplyFormat.Get() }, func(_, _ string) {
		a.PersistDraft()
	})

	// App-level keyboard shortcuts.
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.OpenSettings(0) })
	ui.Shortcut(ui.Cmd, ui.KeyL, func() { a.OpenPromptLibrary() })
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyC, func() { a.StartCopyPrompt() })
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		if !a.Busy.Peek() {
			a.Optimize()
		}
	})

	themeMemo := ui.NewMemo(func() *ui.Theme {
		return BuildTheme(a.DarkMode.Get())
	})

	ui.Themed(themeMemo).Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	).OnFileDrop(func(paths []string) {
		a.AddFiles(paths)
	}).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
		).Children(func() {
			a.topBarView()
			a.noticeBarView()
			a.resourceBarView()
			a.promptContextBarView()
			a.editorAreaView()
			a.bottomBarView()
		})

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
		// Target: Local / Web
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("top.target") }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.SelectNamed(a.Target, []string{"local", "web"}, func(v string) string {
				return a.T("top.target." + v)
			}).Label("Target")
		})

		// Mode: Auto / Simple / Markdown
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("top.mode") }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.SelectNamed(a.Mode, []string{"auto", "simple", "markdown"}, func(v string) string {
				return a.T("top.mode." + v)
			}).Label("Mode")
		})

		// Style selector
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
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("top.style") }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.SelectNamed(a.StyleID, styleIDs, func(id string) string {
				if st, ok := core.FindBuiltinStyle(id); ok {
					if a.UILang.Get() == "en" {
						return st.NameEn
					}
					return st.NameZh
				}
				for _, it := range a.StyleItems.Get() {
					if it.ID == id {
						return it.Name
					}
				}
				return id
			}).Label("Style")
		})

		// Reply format
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("top.reply") }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.SelectNamed(a.ReplyFormat, []string{"none", "markdown", "plain"}, func(v string) string {
				return a.T("top.reply." + v)
			}).Label("ReplyFormat")
		})

		ui.Spacer()

		// Right-side utility buttons
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Button("").Label("PromptLibrary").Tooltip(func() string { return a.T("top.promptLib") }).OnClick(func() {
				a.OpenPromptLibrary()
			}).Children(func() {
				ui.Icon(iconBook).Style(s.Size(14, 14))
				ui.Text(func() string { return a.T("top.promptLib") }).Style(s.NoWrap(true), s.FontSize(12.5))
			})

			ui.Show(a.CanUndoClear, func() {
				ui.Button("").Label("UndoClear").Tooltip(func() string { return a.T("top.undoClear") }).OnClick(func() {
					a.UndoClear()
				}).Children(func() {
					ui.Icon(iconUndo).Style(s.Size(14, 14))
					ui.Text(func() string { return a.T("top.undoClear") }).Style(s.NoWrap(true), s.FontSize(12.5))
				})
			}, func() {
				ui.Button("").Label("ClearDraft").Tooltip(func() string { return a.T("top.clear") }).OnClick(func() {
					a.ClearDraft()
				}).Children(func() {
					ui.Icon(iconTrash).Style(s.Size(14, 14))
				})
			})

			ui.Button("").Label("PinWindow").Tooltip(func() string { return a.T("top.pin") }).Style(
				s.When(a.AlwaysOnTop, s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent)),
			).OnClick(func() {
				next := !a.AlwaysOnTop.Peek()
				a.AlwaysOnTop.Set(next)
				a.ApplyGeneralSettings()
			}).Children(func() {
				ui.Icon(iconPin).Style(s.Size(14, 14))
			})

			ui.Button("").Label("Settings").Tooltip(func() string { return a.T("top.settings") }).OnClick(func() {
				a.OpenSettings(0)
			}).Children(func() {
				ui.Icon(iconSettings).Style(s.Size(14, 14))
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
			s.Justify(s.SpaceBetween),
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
		).Children(func() {
			ui.Text(a.NoticeText).Style(s.FontSize(12.5), s.Grow(1))
			ui.Button("").Label("DismissNotice").OnClick(func() { a.ClearNotice() }).Children(func() {
				ui.Icon(iconClose).Style(s.Size(12, 12))
			})
		})
	})
}

func (a *AppState) resourceBarView() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.PaddingX(12),
		s.PaddingY(8),
		s.Gap(6),
		s.Align(s.Center),
		s.Wrap(true),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Button("").Label("AddFile").OnClick(func() { a.PickAndAddFiles() }).Children(func() {
			ui.Icon(iconFile).Style(s.Size(13, 13))
			ui.Text(func() string { return a.T("res.addFile") }).Style(s.NoWrap(true), s.FontSize(12.5))
		})
		ui.Button("").Label("AddCorpus").OnClick(func() { a.OpenAddCorpus() }).Children(func() {
			ui.Icon(iconCorpus).Style(s.Size(13, 13))
			ui.Text(func() string { return a.T("res.addCorpus") }).Style(s.NoWrap(true), s.FontSize(12.5))
		})

		isEmpty := ui.NewMemo(func() bool {
			return len(a.Files.Get()) == 0 && len(a.Corpora.Get()) == 0
		})
		ui.Show(isEmpty, func() {
			ui.Text(func() string { return a.T("res.emptyHint") }).Style(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.PaddingX(4),
			)
		})

		// File chips (click to edit/inspect, right action to insert @ref or remove; DragData for outbound file drag!)
		ui.For(a.Files, func(f core.FileResource) string { return f.ID }, func(f core.FileResource) {
			fileID := f.ID
			filePath := f.Path
			isAudio := core.IsAudioFileExt(f.Ext)
			permTag := "res.editable"
			if f.Permission == core.PermReadonly {
				permTag = "res.readonly"
			}
			ui.Row().Style(
				s.PaddingX(8),
				s.PaddingY(4),
				s.Gap(5),
				s.Align(s.Center),
				s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CornerRadius }),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).ChipBg }),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).DragDataFrom(func() transfer.Data {
				d, _ := transfer.FileData(filePath)
				return d
			}).Children(func() {
				ui.Text("@"+fileID).Style(
					s.FontSize(12),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Accent),
					s.Cursor(s.CursorPointer),
				).OnClick(func() { a.InsertRefAtCaret(fileID) })

				ui.Text(f.Name).Style(
					s.FontSize(12),
					s.Cursor(s.CursorPointer),
					s.MaxWidth(180),
					s.SingleLine(true),
					s.Ellipsis("…"),
				).OnClick(func() { a.OpenFileModal(fileID) })

				ui.Text(func() string { return a.T(permTag) }).Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
				)

				if isAudio {
					ui.Box().Style(
						s.PaddingX(4),
						s.PaddingY(1),
						s.Radius(4),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					).Tooltip(func() string { return a.T("res.transcribe") }).OnClick(func() {
						a.OpenAudioTranscribe(fileID)
					}).Children(func() {
						ui.Icon(iconMic).Style(s.Size(12, 12), s.TextColor(s.Palette.Accent))
					})
				}

				ui.Box().Style(
					s.Padding(2),
					s.Radius(4),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Label("Remove " + fileID).OnClick(func() { a.RemoveFile(fileID) }).Children(func() {
					ui.Icon(iconClose).Style(s.Size(11, 11), s.TextColor(s.Palette.TextMuted))
				})
			})
		})

		// Corpus chips
		ui.For(a.Corpora, func(c core.CorpusResource) string { return c.ID }, func(c core.CorpusResource) {
			cid := c.ID
			title := strings.TrimSpace(c.Title)
			ui.Row().Style(
				s.PaddingX(8),
				s.PaddingY(4),
				s.Gap(5),
				s.Align(s.Center),
				s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CornerRadius }),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).ChipBg }),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).Children(func() {
				ui.Text("@"+cid).Style(
					s.FontSize(12),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Accent),
					s.Cursor(s.CursorPointer),
				).OnClick(func() { a.InsertRefAtCaret(cid) })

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
					s.Radius(4),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Label("Remove " + cid).OnClick(func() { a.RemoveCorpus(cid) }).Children(func() {
					ui.Icon(iconClose).Style(s.Size(11, 11), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}

func (a *AppState) promptContextBarView() {
	hasSel := ui.NewMemo(func() bool { return a.PromptSelection.Get() != nil })
	ui.Show(hasSel, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.PaddingX(12),
			s.PaddingY(6),
			s.Gap(8),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Border),
			s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).NoticeInfoBg }),
		).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconBook).Style(s.Size(13, 13), s.TextColor(s.Palette.Accent))
				ui.Text(func() string {
					sel := a.PromptSelection.Get()
					if sel == nil {
						return ""
					}
					modeStr := a.T("plib.modeRef")
					if sel.Mode == core.PromptModeTemplate {
						modeStr = a.T("plib.modeTemplate")
					}
					return fmt.Sprintf("%s · %s", core.NormalizePromptTitle(sel.Title), modeStr)
				}).Style(s.FontSize(12.5), s.FontWeight(s.Medium))
			})
			ui.Button(func() string { return a.T("plib.clearSelected") }).OnClick(func() {
				a.PromptSelection.Set(nil)
				a.PersistDraft()
			})
		})
	})
}

func (a *AppState) editorAreaView() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Padding(12),
		s.Gap(8),
	).Children(func() {
		// Tab header row + Result controls
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				isIntent := ui.NewMemo(func() bool { return a.ActiveTab.Get() == 0 })
				isResult := ui.NewMemo(func() bool { return a.ActiveTab.Get() == 1 })

				ui.Button(func() string { return a.T("tab.intent") }).Label("TabOriginal").Style(
					s.When(isIntent, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderColor(s.Palette.Accent)),
				).OnClick(func() { a.ActiveTab.Set(0) })

				ui.Button(func() string {
					lbl := a.T("tab.result")
					if a.ResultText.Get() != "" && a.ResultStale.Get() {
						lbl += " *"
					}
					return lbl
				}).Label("TabResult").Style(
					s.When(isResult, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderColor(s.Palette.Accent)),
				).OnClick(func() { a.ActiveTab.Set(1) })
			})

			// Result-only quick toolbar
			showResTools := ui.NewMemo(func() bool {
				return a.ActiveTab.Get() == 1 && a.ResultText.Get() != ""
			})
			ui.Show(showResTools, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Button(func() string {
						if a.ResultPreview.Get() {
							return a.T("result.editRaw")
						}
						return a.T("result.previewMd")
					}).OnClick(func() {
						a.ResultPreview.Set(!a.ResultPreview.Peek())
					})

					ui.Button(func() string {
						if a.ResolvedMode.Get() == string(core.ResolvedMarkdown) {
							return a.T("result.switchSimple")
						}
						return a.T("result.switchMarkdown")
					}).Disabled(a.Busy).OnClick(func() {
						if a.ResolvedMode.Peek() == string(core.ResolvedMarkdown) {
							a.SwitchResultMode(core.ResolvedSimple)
						} else {
							a.SwitchResultMode(core.ResolvedMarkdown)
						}
					})

					ui.Button(func() string { return a.T("result.revert") }).OnClick(func() {
						a.ResultText.Set("")
						a.ResultStale.Set(false)
						a.Session = nil
						a.ActiveTab.Set(0)
						a.PersistDraft()
					})
				})
			})
		})

		// Clarify panel (when optimizer asked clarifying questions)
		a.clarifyPanelView()

		// Main Editor surface (Original vs Result)
		isIntentTab := ui.NewMemo(func() bool { return a.ActiveTab.Get() == 0 })
		ui.Show(isIntentTab, func() {
			a.intentEditorView()
		}, func() {
			a.resultEditorView()
		})
	})
}

func (a *AppState) intentEditorView() {
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(6)).Children(func() {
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

		ta.Label("IntentEditor").Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(180),
			s.Padding(12),
			s.FontSize(14),
			s.LineHeight(1.55),
			s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CardRadius }),
			s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
		)

		// Inline @ autocomplete suggestion bar
		ui.Show(a.AtOpen, func() {
			candsMemo := ui.NewMemoFunc(func() []atCandidate { return a.atCandidates() }, nil)
			hasCands := ui.NewMemo(func() bool { return len(candsMemo.Get()) > 0 })
			ui.Show(hasCands, func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(6),
					s.Gap(6),
					s.Wrap(true),
					s.Radius(6),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).CardBg }),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Accent),
				).Children(func() {
					ui.For(candsMemo, func(c atCandidate) string { return c.ID }, func(c atCandidate) {
						cid := c.ID
						ui.Button(c.Label).OnClick(func() { a.InsertRefAtCaret(cid) })
					})
				})
			})
		})
	})
}

func (a *AppState) resultEditorView() {
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(6)).Children(func() {
		ui.Show(a.ResultStale, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.PaddingX(10),
				s.PaddingY(6),
				s.Radius(6),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).NoticeWarnBg }),
			).Children(func() {
				ui.Text(func() string { return a.T("result.stale") }).Style(s.FontSize(12))
			})
		})

		showPreview := ui.NewMemo(func() bool {
			return a.ResultPreview.Get() && a.ResultText.Get() != ""
		})

		ui.Show(showPreview, func() {
			mdOpts := &markdown.Options{}
			ui.ScrollView().Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinHeight(180),
				s.Padding(14),
				s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CardRadius }),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				markdown.Stream(a.ResultText, a.StreamingDone, mdOpts)
			})
		}, func() {
			ui.TextArea(a.ResultText).
				Placeholder(func() string { return a.T("result.placeholder") }).
				TextRanges(func() []ui.TextRange {
					return a.computeRefRanges(a.ResultText.Get())
				}).
				Label("ResultEditor").
				Style(
					s.Width(s.Fill),
					s.Grow(1),
					s.MinHeight(180),
					s.Padding(12),
					s.FontSize(14),
					s.LineHeight(1.55),
					s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CardRadius }),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				)
		})
	})
}

func (a *AppState) clarifyPanelView() {
	ui.Show(a.ClarifyOpen, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(12),
			s.Gap(10),
			s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CardRadius }),
			s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).CardBg }),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Accent),
			s.MaxHeight(280),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T("clarify.title") }).Style(s.FontWeight(s.Semibold), s.FontSize(13.5))
				ui.Button(func() string { return a.T("clarify.close") }).OnClick(func() { a.ClarifyOpen.Set(false) })
			})

			hasIntent := ui.NewMemo(func() bool { return a.ClarifyIntent.Get() != "" })
			ui.Show(hasIntent, func() {
				ui.Text(func() string { return a.T("clarify.intent") + a.ClarifyIntent.Get() }).Style(
					s.FontSize(12.5),
					s.TextColor(s.Palette.TextMuted),
				)
			})

			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
				ui.Column().Style(s.Gap(10)).Children(func() {
					ui.For(a.ClarifyQuestions, func(q core.ClarifyQuestion) int { return q.No }, func(q core.ClarifyQuestion) {
						qKey := fmt.Sprintf("%d", q.No)
						customSig := ui.NewSignal("")
						ui.Column().Style(s.Gap(6)).Children(func() {
							ui.Text(fmt.Sprintf("%d. %s", q.No, q.Question)).Style(s.FontSize(13), s.FontWeight(s.Medium))
							ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
								for _, opt := range q.Options {
									optVal := opt
									selected := ui.NewMemo(func() bool {
										ans, ok := a.ClarifyAnswers.Get()[qKey]
										return ok && ans.State == core.AnswerChosen && ans.Value == optVal
									})
									ui.Button(optVal).Style(
										s.When(selected, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
									).OnClick(func() {
										m := copyAnswers(a.ClarifyAnswers.Peek())
										m[qKey] = core.ClarifyAnswer{State: core.AnswerChosen, Value: optVal}
										a.ClarifyAnswers.Set(m)
									})
								}
								delegated := ui.NewMemo(func() bool {
									ans, ok := a.ClarifyAnswers.Get()[qKey]
									return ok && ans.State == core.AnswerDelegated
								})
								ui.Button(func() string { return a.T("clarify.delegate") }).Style(
									s.When(delegated, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
								).OnClick(func() {
									m := copyAnswers(a.ClarifyAnswers.Peek())
									m[qKey] = core.ClarifyAnswer{State: core.AnswerDelegated}
									a.ClarifyAnswers.Set(m)
								})
							})
							ui.TextInput(customSig).Placeholder(func() string { return a.T("clarify.custom") }).OnSubmit(func() {
								if v := strings.TrimSpace(customSig.Peek()); v != "" {
									m := copyAnswers(a.ClarifyAnswers.Peek())
									m[qKey] = core.ClarifyAnswer{State: core.AnswerCustom, Value: v}
									a.ClarifyAnswers.Set(m)
								}
							}).Style(s.Width(s.Fill))
						})
					})

					ui.TextInput(a.ClarifyCorrect).Placeholder(func() string { return a.T("clarify.correction") }).Style(s.Width(s.Fill))
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button(func() string { return a.T("clarify.skip") }).OnClick(func() { a.SubmitClarify(true) })
				ui.PrimaryButton(func() string { return a.T("clarify.submit") }).OnClick(func() { a.SubmitClarify(false) })
			})
		})
	})
}

func (a *AppState) bottomBarView() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.PaddingX(12),
		s.PaddingY(9),
		s.Gap(8),
		s.Align(s.Center),
		s.Wrap(true),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Border),
		s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).BarBg }),
	).Children(func() {
		// Left secondary tools: Voice, Tidy, Polish Expression, Translate
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Button("").Label("VoiceRecord").Style(
				s.When(a.Recording, s.Background(s.Palette.Danger), s.TextColor(s.Hex("#ffffff")), s.BorderColor(s.Palette.Danger)),
			).OnClick(func() { a.ToggleRecord() }).Children(func() {
				ui.Show(a.Recording, func() {
					ui.Icon(iconStop).Style(s.Size(13, 13))
					ui.Text(func() string { return a.T("action.micStop") }).Style(s.NoWrap(true), s.FontSize(12.5))
				}, func() {
					ui.Icon(iconMic).Style(s.Size(13, 13))
					ui.Text(func() string { return a.T("action.mic") }).Style(s.NoWrap(true), s.FontSize(12.5))
				})
			})

			ui.Button(func() string { return a.T("action.tidy") }).Disabled(a.Busy).OnClick(func() {
				a.RunTextTransform("tidy")
			})
			ui.Button(func() string { return a.T("action.expression") }).Disabled(a.Busy).OnClick(func() {
				a.RunTextTransform("expression")
			})
			ui.Button("").Label("Translate").Disabled(a.Busy).OnClick(func() {
				a.RunTextTransform("translate")
			}).Children(func() {
				ui.Icon(iconGlobe).Style(s.Size(13, 13))
				ui.Text(func() string {
					tgt := core.TranslationLanguageLabel(a.Settings.Get().TranslationTarget, a.UILang.Get())
					return a.T("action.translate") + " → " + tgt
				}).Style(s.NoWrap(true), s.FontSize(12.5))
			})
		})

		ui.Spacer()

		// Status / Char count / Token usage
		ui.Text(func() string {
			if a.Busy.Get() && a.BusyStatus.Get() != "" {
				return a.BusyStatus.Get()
			}
			if a.Recording.Get() {
				return a.T("action.recording")
			}
			if u := a.UsageText.Get(); u != "" && a.Settings.Get().ShowTokenUsage {
				return u
			}
			n := utf8.RuneCountInString(a.IntentText.Get())
			if n == 0 {
				return ""
			}
			return fmt.Sprintf("%d 字", n)
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

		// Right primary actions: Cancel (if busy) | Optimize | Copy Prompt
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Show(a.Busy, func() {
				ui.Button(func() string { return a.T("action.cancel") }).OnClick(func() { a.CancelActiveRun() })
			}, func() {
				ui.Button("").Label("OptimizePrompt").OnClick(func() { a.Optimize() }).Children(func() {
					ui.Icon(iconSparkle).Style(s.Size(14, 14))
					ui.Text(func() string { return a.T("action.optimize") }).Style(s.NoWrap(true), s.FontSize(12.5))
				})
			})

			ui.PrimaryButton("").Label("CopyPrompt").OnClick(func() { a.StartCopyPrompt() }).Children(func() {
				ui.Icon(iconCopy).Style(s.Size(14, 14))
				ui.Text(func() string {
					if a.CopyFlash.Get() {
						return a.T("action.copied")
					}
					return a.T("action.copy")
				}).Style(s.NoWrap(true), s.FontSize(12.5))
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
