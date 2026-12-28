package uiapp

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"preface-go/internal/core"
	"preface-go/internal/store"
)

// resetDefaultBtn displays a subtle refresh icon when a setting differs from its default.
func (a *AppState) resetDefaultBtn(label string, show *ui.Memo[bool], onReset func()) {
	ui.Show(show, func() {
		btn := ui.Button("").Label(label).Tooltip(func() string { return a.T("settings.resetDefault") }).Style(
			s.Size(24, 24),
			s.Padding(0),
			s.Radius(4),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.BorderWidth(0),
			s.Background(s.Transparent),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			animHover,
		).OnClick(onReset)
		btn.Children(func() {
			ui.Icon(iconReset16).Style(s.Size(14, 14))
		})
	})
}

// keyEventToAccelerator converts a MyGo ui.KeyEvent into a canonical Electron/MyGo accelerator.
func keyEventToAccelerator(ev ui.KeyEvent) (string, bool) {
	// Ignore bare modifier presses
	if ev.Key == ui.KeyUnknown {
		return "", false
	}
	var mods []string
	if ev.Mods&ui.Ctrl != 0 || (runtime.GOOS == "darwin" && ev.Mods&ui.Super != 0) {
		mods = append(mods, "CommandOrControl")
	} else if ev.Mods&ui.Super != 0 {
		mods = append(mods, "Super")
	}
	if ev.Mods&ui.Alt != 0 {
		mods = append(mods, "Alt")
	}
	if ev.Mods&ui.Shift != 0 {
		mods = append(mods, "Shift")
	}

	var keyName string
	switch {
	case ev.Key >= ui.KeyA && ev.Key <= ui.KeyZ:
		keyName = string(rune('A' + (ev.Key - ui.KeyA)))
	case ev.Key >= ui.Key0 && ev.Key <= ui.Key9:
		keyName = string(rune('0' + (ev.Key - ui.Key0)))
	case ev.Key >= ui.KeyF1 && ev.Key <= ui.KeyF12:
		keyName = fmt.Sprintf("F%d", int(ev.Key-ui.KeyF1)+1)
	case ev.Key == ui.KeySpace:
		keyName = "Space"
	case ev.Key == ui.KeyEnter:
		keyName = "Enter"
	case ev.Key == ui.KeyTab:
		keyName = "Tab"
	case ev.Key == ui.KeyMinus:
		keyName = "-"
	case ev.Key == ui.KeyEqual:
		keyName = "="
	case ev.Key == ui.KeyComma:
		keyName = ","
	case ev.Key == ui.KeyPeriod:
		keyName = "."
	case ev.Key == ui.KeySlash:
		keyName = "/"
	case ev.Key == ui.KeySemicolon:
		keyName = ";"
	case ev.Key == ui.KeyQuote:
		keyName = "'"
	case ev.Key == ui.KeyBracketLeft:
		keyName = "["
	case ev.Key == ui.KeyBracketRight:
		keyName = "]"
	case ev.Key == ui.KeyBackslash:
		keyName = `\`
	case ev.Key == ui.KeyBackquote:
		keyName = "`"
	case ev.Key == ui.KeyUp:
		keyName = "Up"
	case ev.Key == ui.KeyDown:
		keyName = "Down"
	case ev.Key == ui.KeyLeft:
		keyName = "Left"
	case ev.Key == ui.KeyRight:
		keyName = "Right"
	case ev.Key == ui.KeyHome:
		keyName = "Home"
	case ev.Key == ui.KeyEnd:
		keyName = "End"
	case ev.Key == ui.KeyPageUp:
		keyName = "PageUp"
	case ev.Key == ui.KeyPageDown:
		keyName = "PageDown"
	case ev.Key == ui.KeyInsert:
		keyName = "Insert"
	default:
		return "", false
	}

	// Require at least one modifier for non-function keys
	isFn := ev.Key >= ui.KeyF1 && ev.Key <= ui.KeyF12
	if len(mods) == 0 && !isFn {
		return "", false
	}
	return strings.Join(append(mods, keyName), "+"), true
}

// modalPanelStyle returns fully REACTIVE Fluent modal styling that adapts smoothly
// to small windows and high UI zoom levels so dialogs never clip off-screen.
// Never pass a static a.DarkMode.Get() boolean here, or open dialogs stay stuck on the old theme!
func (a *AppState) modalPanelStyle(width float32) s.Attr {
	winSize := ui.Current().Size()
	return s.Of(
		s.Width(func() float32 {
			sz := winSize.Get()
			avail := max(float32(280), sz.Width-24)
			return min(width, avail)
		}),
		s.MaxHeight(func() float32 {
			sz := winSize.Get()
			return min(float32(640), max(float32(240), sz.Height-24))
		}),
		s.Padding(func() float32 {
			if winSize.Get().Width < 560 {
				return 12
			}
			return 18
		}),
		s.Gap(10),
		s.Radius(func() float32 { return TokensFor(a.DarkMode.Get()).CardRadius }),
		s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).CardBg }),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.30)}),
		s.Enter(s.Opacity(0), s.Scale(0.97), s.Y(6)),
		s.Exit(s.Opacity(0), s.Scale(0.98), s.Y(4)),
		animPanel,
	)
}

func (a *AppState) corpusDialogView() {
	ui.Dialog(a.ShowCorpusModal, func(panel ui.Element) {
		panel.Style(a.modalPanelStyle(560))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			titleKey := "corpus.addTitle"
			if a.CorpusEditID != "" {
				titleKey = "corpus.editTitle"
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T(titleKey) }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				fluentSubtleBtn("CloseCorpus", iconDismiss20, nil, func() { a.ShowCorpusModal.Set(false) }).Style(s.Padding(4))
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.CorpusTitle).Placeholder(func() string { return a.T("corpus.title") }).Style(s.Grow(1))
				fluentOutlineBtn("CorpusAITitle", iconSparkle16, func() string { return a.T("corpus.aiTitle") }, func() {
					a.GenerateCorpusTitle()
				})
			})

			ui.TextArea(a.CorpusContent).
				Placeholder(func() string { return a.T("corpus.content") }).
				Label("CorpusContentInput").
				Style(
					s.Width(s.Fill),
					s.MinHeight(200),
					s.MaxHeight(320),
					s.Padding(10),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
				)

			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				if a.CorpusEditID != "" {
					cid := a.CorpusEditID
					fluentOutlineBtn("DeleteCorpus", iconDelete16, func() string { return a.T("corpus.delete") }, func() {
						a.RemoveCorpus(cid)
						a.ShowCorpusModal.Set(false)
					})
				} else {
					ui.Spacer()
				}
				ui.Row().Style(s.Gap(8)).Children(func() {
					fluentOutlineBtn("CancelCorpus", nil, func() string { return a.T("corpus.cancel") }, func() {
						a.ShowCorpusModal.Set(false)
					})
					ui.PrimaryButton(func() string { return a.T("corpus.save") }).Label("SaveCorpus").OnClick(func() {
						a.SaveCorpusModal()
					})
				})
			})
		})
	})
}

func (a *AppState) fileDialogView() {
	ui.Dialog(a.ShowFileModal, func(panel ui.Element) {
		panel.Style(a.modalPanelStyle(500))
		fid := a.FileEditID.Peek()
		var file *core.FileResource
		for _, f := range a.Files.Peek() {
			if f.ID == fid {
				cp := f
				file = &cp
				break
			}
		}
		if file == nil {
			a.ShowFileModal.Set(false)
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			titleKey := "file.editTitle"
			pathLine := fmt.Sprintf("%s: %s (%s)", a.T("file.path"), file.Path, core.FormatSize(file.Size))
			if file.IsDir {
				titleKey = "file.editFolderTitle"
				pathLine = fmt.Sprintf("%s: %s", a.T("file.path"), file.Path)
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(fmt.Sprintf("%s · @%s %s", a.T(titleKey), file.ID, file.Name)).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				fluentSubtleBtn("CloseFileModal", iconDismiss20, nil, func() { a.ShowFileModal.Set(false) }).Style(s.Padding(4))
			})
			ui.Text(pathLine).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

			ui.Text(func() string { return a.T("file.note") }).Style(s.FontSize(12.5), s.FontWeight(s.Medium))
			ui.TextInput(a.FileNote).Placeholder("主稿 / 参考资料").Style(s.Width(s.Fill))

			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T("file.permission") }).Style(s.FontSize(12.5))
				ui.SelectNamed(a.FilePerm, []string{string(core.PermEditable), string(core.PermReadonly)}, func(v string) string {
					if v == string(core.PermReadonly) {
						return a.T("file.readonly")
					}
					return a.T("file.editable")
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Wrap(true), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Gap(6)).Children(func() {
					fluentOutlineBtn("OpenFolder", iconFolderOpen20, func() string { return a.T("file.openFolder") }, func() {
						if a.Host != nil {
							_ = a.Host.RevealInFolder(file.Path)
						}
					})
					if core.IsAudioFileExt(file.Ext) {
						fluentOutlineBtn("TranscribeAudio", iconMic16, func() string { return a.T("file.transcribe") }, func() {
							a.ShowFileModal.Set(false)
							a.OpenAudioTranscribe(file.ID)
						})
					}
				})
				ui.Row().Style(s.Gap(8)).Children(func() {
					fluentOutlineBtn("CancelFile", nil, func() string { return a.T("corpus.cancel") }, func() { a.ShowFileModal.Set(false) })
					ui.PrimaryButton(func() string { return a.T("corpus.save") }).OnClick(func() { a.SaveFileModal() })
				})
			})
		})
	})
}

func (a *AppState) audioTranscribeDialogView() {
	ui.Dialog(a.ShowAudioModal, func(panel ui.Element) {
		panel.Style(a.modalPanelStyle(540))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T("audio.title") }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				fluentSubtleBtn("CloseAudio", iconDismiss20, nil, func() { a.ShowAudioModal.Set(false) }).Style(s.Padding(4))
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				btn := ui.PrimaryButton("").Label("StartAudioTranscribe").Disabled(a.AudioBusy).OnClick(func() {
					a.StartAudioFileTranscribe()
				})
				btn.Style(s.Gap(6), s.PaddingX(12), s.PaddingY(6))
				btn.Children(func() {
					ui.Icon(iconMic16).Style(s.Size(15, 15))
					ui.Text(func() string {
						if a.AudioBusy.Get() {
							return a.T("audio.transcribing")
						}
						return a.T("audio.start")
					}).Style(s.FontSize(13))
				})
			})

			ui.TextArea(a.AudioResult).Style(
				s.Width(s.Fill),
				s.MinHeight(160),
				s.Padding(10),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
			)

			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				fluentOutlineBtn("CloseAudioBtn", nil, func() string { return a.T("plib.close") }, func() { a.ShowAudioModal.Set(false) })
				fluentOutlineBtn("SaveAudioCorpus", iconTextAdd, func() string { return a.T("audio.asCorpus") }, func() {
					if txt := strings.TrimSpace(a.AudioResult.Peek()); txt != "" {
						a.AddCorpusDirect("音频转录", txt, core.TitleSourceUser)
						a.ShowAudioModal.Set(false)
					}
				})
				ui.PrimaryButton(func() string { return a.T("audio.append") }).OnClick(func() {
					if txt := strings.TrimSpace(a.AudioResult.Peek()); txt != "" {
						a.AppendIntentText(txt)
						a.ShowAudioModal.Set(false)
					}
				})
			})
		})
	})
}

func (a *AppState) promptLibraryDialogView() {
	ui.Dialog(a.ShowPromptLib, func(panel ui.Element) {
		panel.Style(a.modalPanelStyle(760))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(iconLibrary20).Style(s.Size(18, 18), s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }))
					ui.Text(func() string { return a.T("plib.title") }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				})
				ui.Row().Style(s.Gap(6)).Children(func() {
					fluentOutlineBtn("NewPromptLib", iconAdd, func() string { return a.T("plib.new") }, func() { a.NewPromptLibItem() })
					fluentSubtleBtn("ClosePromptLib", iconDismiss20, nil, func() { a.ShowPromptLib.Set(false) }).Style(s.Padding(4))
				})
			})

			ui.TextInput(a.PromptLibSearch).Placeholder(func() string { return a.T("plib.search") }).Style(s.Width(s.Fill))

			filtered := ui.NewMemoFunc(func() []core.PromptLibraryItem {
				q := strings.ToLower(strings.TrimSpace(a.PromptLibSearch.Get()))
				items := a.PromptLibItems.Get()
				if q == "" {
					return items
				}
				var out []core.PromptLibraryItem
				for _, it := range items {
					if strings.Contains(strings.ToLower(it.Title+" "+it.Content), q) {
						out = append(out, it)
					}
				}
				return out
			}, nil)

			winSize := ui.Current().Size()
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(func() float32 { return min(float32(360), max(float32(180), winSize.Get().Height-170)) }),
				s.Gap(10),
			).Children(func() {
				ui.ScrollView().Style(
					s.Width(func() float32 {
						if winSize.Get().Width < 600 {
							return 145
						}
						return 210
					}),
					s.Height(s.Fill),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Radius(6),
					s.Padding(6),
				).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						isEmpty := ui.NewMemo(func() bool { return len(filtered.Get()) == 0 })
						ui.Show(isEmpty, func() {
							ui.Text(func() string { return a.T("plib.empty") }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(6))
						})
						ui.For(filtered, func(it core.PromptLibraryItem) string { return it.ID }, func(it core.PromptLibraryItem) {
							id := it.ID
							sel := ui.NewMemo(func() bool { return a.PromptLibEditID.Get() == id })
							ui.Box().Style(
								s.Width(s.Fill),
								s.PaddingX(8),
								s.PaddingY(7),
								s.Radius(4),
								s.Cursor(s.CursorPointer),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.When(sel, s.Background(s.Palette.Selection)),
							).OnClick(func() { a.SelectPromptLibItem(id) }).Children(func() {
								ui.Text(core.NormalizePromptTitle(it.Title)).Style(s.FontSize(12.5), s.SingleLine(true), s.Ellipsis("…"))
							})
						})
					})
				})

				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						ui.TextInput(a.PromptLibTitle).Placeholder(func() string { return a.T("plib.name") }).Style(s.Grow(1))
						fluentOutlineBtn("PromptLibAITitle", iconSparkle16, func() string { return a.T("plib.aiTitle") }, func() {
							a.GeneratePromptLibTitle()
						})
					})
					ui.TextArea(a.PromptLibContent).Placeholder(func() string { return a.T("plib.content") }).Style(
						s.Width(s.Fill),
						s.Grow(1),
						s.Padding(10),
						s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
					)
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(6)).Children(func() {
						ui.Row().Style(s.Gap(6)).Children(func() {
							fluentOutlineBtn("SavePromptLib", nil, func() string { return a.T("plib.save") }, func() { a.SavePromptLibItem() })
							fluentOutlineBtn("DeletePromptLib", iconDelete16, func() string { return a.T("plib.delete") }, func() {
								a.DeletePromptLibItem(a.PromptLibEditID.Peek())
							})
						})
						ui.Row().Style(s.Gap(6)).Children(func() {
							fluentOutlineBtn("UsePromptRef", nil, func() string { return a.T("plib.useRef") }, func() {
								a.UsePromptLibItem(core.PromptModeReference)
							})
							ui.PrimaryButton(func() string { return a.T("plib.useTemplate") }).OnClick(func() {
								a.UsePromptLibItem(core.PromptModeTemplate)
							})
						})
					})
				})
			})
		})
	})
}

func (a *AppState) copyIssuesDialogView() {
	ui.Dialog(a.ShowCopyIssues, func(panel ui.Element) {
		panel.Style(a.modalPanelStyle(500))
		check := a.CopyIssues.Peek()
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Text(func() string { return a.T("copy.issuesTitle") }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			for _, iss := range check.Issues {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(10),
					s.Radius(6),
					s.Gap(3),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).NoticeWarnBg }),
				).Children(func() {
					ui.Text(iss.Title).Style(s.FontWeight(s.Semibold), s.FontSize(13))
					ui.Text(iss.Detail).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.Wrap(true)).Children(func() {
				fluentOutlineBtn("CancelCopyIssues", nil, func() string { return a.T("corpus.cancel") }, func() { a.ShowCopyIssues.Set(false) })
				if len(check.UnreferencedIDs) > 0 {
					fluentOutlineBtn("SkipUnrefCopy", nil, func() string { return a.T("copy.skipUnref") }, func() {
						excl := make(map[string]bool, len(check.UnreferencedIDs))
						for _, id := range check.UnreferencedIDs {
							excl[id] = true
						}
						a.ExecuteCopy(a.CopyPendingBody, excl)
					})
					ui.PrimaryButton(func() string { return a.T("copy.includeAll") }).OnClick(func() {
						a.ExecuteCopy(a.CopyPendingBody, nil)
					})
				} else {
					ui.PrimaryButton(func() string { return a.T("copy.copyAnyway") }).OnClick(func() {
						a.ExecuteCopy(a.CopyPendingBody, nil)
					})
				}
			})
		})
	})
}

func (a *AppState) protectedReplaceDialogView() {
	ui.Dialog(a.ShowProtectedDlg, func(panel ui.Element) {
		panel.Style(a.modalPanelStyle(520))
		pending := a.PendingReplace.Peek()
		if pending == nil {
			a.ShowProtectedDlg.Set(false)
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconWarning16).Style(s.Size(16, 16), s.TextColor(s.Palette.Warning))
				ui.Text(func() string { return a.T("protected.title") }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			})
			ui.Text(func() string { return a.T("protected.desc") }).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			for _, iss := range pending.Issues {
				ui.Text(fmt.Sprintf("%s: %s", iss.Kind, strings.Join(iss.Tokens, ", "))).Style(s.FontSize(12.5))
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				fluentOutlineBtn("KeepOrig", nil, func() string { return a.T("protected.keepOriginal") }, func() {
					a.ShowProtectedDlg.Set(false)
					a.PendingReplace.Set(nil)
				})
				ui.PrimaryButton(func() string { return a.T("protected.apply") }).OnClick(func() {
					a.ApplyTransformedText(pending.Result)
				})
			})
		})
	})
}

func (a *AppState) uploadListDialogView() {
	ui.Dialog(a.ShowUploadList, func(panel ui.Element) {
		panel.Style(a.modalPanelStyle(520))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Text(func() string { return a.T("uploads.title") }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Text(func() string { return a.T("uploads.hint") }).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))

			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.For(a.UploadFiles, func(f core.FileResource) string { return f.ID }, func(f core.FileResource) {
					p := f.Path
					ui.Row().Style(
						s.Width(s.Fill),
						s.PaddingX(10),
						s.PaddingY(8),
						s.Radius(6),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).ChipBg }),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.Cursor(s.CursorPointer),
					).DragDataFrom(func() transfer.Data {
						d, _ := transfer.FileData(p)
						return d
					}).Children(func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Icon(iconDocument16).Style(s.Size(15, 15), s.TextColor(s.Palette.TextMuted))
							ui.Text(fmt.Sprintf("@%s  %s (%s)", f.ID, f.Name, core.FormatSize(f.Size))).Style(s.FontSize(12.5))
						})
						fluentOutlineBtn("RevealUpload", iconFolderOpen20, func() string { return a.T("file.openFolder") }, func() {
							if a.Host != nil {
								_ = a.Host.RevealInFolder(p)
							}
						})
					})
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				ui.PrimaryButton(func() string { return a.T("plib.close") }).OnClick(func() { a.ShowUploadList.Set(false) })
			})
		})
	})
}

func (a *AppState) settingsDialogView() {
	ui.Dialog(a.ShowSettings, func(panel ui.Element) {
		winSize := ui.Current().Size()
		panel.Style(
			a.modalPanelStyle(780),
			s.Height(func() float32 {
				sz := winSize.Get()
				return min(float32(580), max(float32(260), sz.Height-24))
			}),
		)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Icon(iconSettings).Style(s.Size(18, 18), s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }))
					ui.Text(func() string { return a.T("settings.title") }).Style(s.FontSize(16), s.FontWeight(s.Semibold))
				})
				fluentSubtleBtn("CloseSettings", iconDismiss20, nil, func() { a.ShowSettings.Set(false) }).Style(s.Padding(4))
			})

			// Fluent underline tab bar
			tabKeys := []string{
				"settings.tab.general",
				"settings.tab.model",
				"settings.tab.speech",
				"settings.tab.prompts",
				"settings.tab.history",
				"settings.tab.about",
			}
			ui.Row().Style(
				s.Width(s.Fill),
				s.Gap(4),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
				s.Wrap(true),
			).Children(func() {
				for idx, key := range tabKeys {
					i := idx
					active := ui.NewMemo(func() bool { return a.SettingsTab.Get() == i })
					a.underlineTab(key, "SettingsTab"+key, active, func() { a.SettingsTab.Set(i) })
				}
			})

			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				isTab := func(i int) *ui.Memo[bool] {
					return ui.NewMemo(func() bool { return a.SettingsTab.Get() == i })
				}
				ui.Show(isTab(0), func() { a.settingsGeneralTab() })
				ui.Show(isTab(1), func() { a.settingsModelTab() })
				ui.Show(isTab(2), func() { a.settingsSpeechTab() })
				ui.Show(isTab(3), func() { a.settingsPromptsTab() })
				ui.Show(isTab(4), func() { a.settingsHistoryTab() })
				ui.Show(isTab(5), func() { a.settingsAboutTab() })
			})
		})
	})
}

func (a *AppState) settingsGeneralTab() {
	def := store.DefaultSettings()
	langModified := ui.NewMemo(func() bool { return a.UILang.Get() != def.UILanguage })
	themeModified := ui.NewMemo(func() bool { return a.ThemeChoice.Get() != def.Theme })
	trayIconModified := ui.NewMemo(func() bool { return a.TrayIconStyleSig.Get() != def.TrayIconStyle })
	shortcutModified := ui.NewMemo(func() bool { return strings.TrimSpace(a.ShortcutInput.Get()) != def.Shortcut })
	zoomModified := ui.NewMemo(func() bool { return math.Abs(a.ZoomSig.Get()-def.Zoom) > 0.01 })
	fontModified := ui.NewMemo(func() bool { return a.FontFamilySig.Get() != def.FontFamily })
	fontSizeModified := ui.NewMemo(func() bool { return math.Abs(a.FontSizeSig.Get()-def.FontSize) > 0.01 })
	transModified := ui.NewMemo(func() bool {
		p := a.TransPresetSig.Get()
		if p == "__custom" {
			c := strings.TrimSpace(a.TransCustomSig.Get())
			return c != "" && c != def.TranslationTarget
		}
		return p != def.TranslationTarget
	})
	corpusModified := ui.NewMemo(func() bool { return a.CorpusInfoChoice.Get() != def.CorpusInfo })
	dropModeModified := ui.NewMemo(func() bool { return a.DropInsertModeSig.Get() != def.DropInsertMode })
	maxQModified := ui.NewMemo(func() bool { return strings.TrimSpace(a.MaxQuestionsStr.Get()) != fmt.Sprintf("%d", def.MaxQuestions) })
	autoLaunchMod := ui.NewMemo(func() bool { return a.AutoLaunchSig.Get() != def.AutoLaunch })
	hideDockMod := ui.NewMemo(func() bool { return a.HideDockSig.Get() != def.HideDockWhenHidden })
	alwaysTopMod := ui.NewMemo(func() bool { return a.AlwaysOnTop.Get() != def.AlwaysOnTop })
	showTokenMod := ui.NewMemo(func() bool { return a.ShowTokenSig.Get() != def.ShowTokenUsage })

	transOptions := make([]string, 0, len(core.TranslationLanguages)+1)
	for _, l := range core.TranslationLanguages {
		transOptions = append(transOptions, l.ID)
	}
	transOptions = append(transOptions, "__custom")
	isCustomTrans := ui.NewMemo(func() bool { return a.TransPresetSig.Get() == "__custom" })

	winSize := ui.Current().Size()
	labelW := func() float32 {
		if winSize.Get().Width < 560 {
			return 120
		}
		return 165
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(11), s.Padding(6)).Children(func() {
		// UI Language
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.language") }).Style(s.Width(labelW), s.FontSize(13))
			ui.SelectNamed(a.UILang, []string{"zh", "en"}, func(v string) string {
				if v == "en" {
					return "English"
				}
				return "简体中文"
			})
			a.resetDefaultBtn("ResetLanguage", langModified, func() { a.ResetSettingField("uiLanguage") })
		})

		// Appearance Theme
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.theme") }).Style(s.Width(labelW), s.FontSize(13))
			ui.SelectNamed(a.ThemeChoice, []string{"system", "light", "dark"}, func(v string) string {
				return a.T("settings.theme." + v)
			})
			a.resetDefaultBtn("ResetTheme", themeModified, func() { a.ResetSettingField("theme") })
		})

		// Tray / Menu Bar Icon Style (Auto Monochrome / Color / Black / White)
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.trayIcon") }).Style(s.Width(labelW), s.FontSize(13))
			ui.SelectNamed(a.TrayIconStyleSig, []string{"auto", "color", "black", "white"}, func(v string) string {
				return a.T("settings.trayIcon." + v)
			}).Label("TrayIconStyleSelect")
			a.resetDefaultBtn("ResetTrayIcon", trayIconModified, func() { a.ResetSettingField("trayIconStyle") })
		})

		// Interactive Global Shortcut Recorder (no manual typing!)
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.shortcut") }).Style(s.Width(labelW), s.FontSize(13))
			recBox := ui.Row().Label("ShortcutRecorder").Focusable().Tooltip(func() string {
				return a.T("settings.shortcutRecordHint")
			}).Style(
				s.Grow(1),
				s.MinWidth(160),
				s.PaddingX(10),
				s.PaddingY(6),
				s.Gap(8),
				s.Align(s.Center),
				s.Radius(4),
				s.Cursor(s.CursorPointer),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color {
					if a.ShortcutRecording.Get() {
						return TokensFor(a.DarkMode.Get()).Accent
					}
					return TokensFor(a.DarkMode.Get()).Stroke
				}),
				s.Background(func() s.Color {
					if a.ShortcutRecording.Get() {
						return TokensFor(a.DarkMode.Get()).AccentSoft
					}
					return TokensFor(a.DarkMode.Get()).EditorBg
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				animHover,
			)
			recBox.OnClick(func() {
				recBox.Focus()
				a.ShortcutRecording.Set(true)
			}).OnFocusLeave(func() {
				a.ShortcutRecording.Set(false)
			}).OnKey(func(ev ui.KeyEvent) bool {
				if !a.ShortcutRecording.Peek() {
					return false
				}
				if ev.Key == ui.KeyEscape {
					a.ShortcutRecording.Set(false)
					return true
				}
				if (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) && ev.Mods == 0 {
					a.ShortcutInput.Set("")
					a.ShortcutRecording.Set(false)
					a.ApplyGeneralSettings()
					return true
				}
				if acc, ok := keyEventToAccelerator(ev); ok {
					a.ShortcutInput.Set(acc)
					a.ShortcutRecording.Set(false)
					a.ApplyGeneralSettings()
					return true
				}
				return true
			}).Children(func() {
				ui.Icon(iconKeyboard16).Style(s.Size(15, 15), s.TextColor(func() s.Color {
					if a.ShortcutRecording.Get() {
						return TokensFor(a.DarkMode.Get()).Accent
					}
					return s.Palette.TextMuted
				}))
				ui.Text(func() string {
					if a.ShortcutRecording.Get() {
						return a.T("settings.shortcutRecording")
					}
					acc := strings.TrimSpace(a.ShortcutInput.Get())
					if acc == "" {
						return a.T("settings.shortcutEmpty")
					}
					return core.FormatShortcutLabel(acc, runtime.GOOS, a.UILang.Get())
				}).Style(s.FontSize(13), s.NoWrap(true))
			})
			a.resetDefaultBtn("ResetShortcut", shortcutModified, func() { a.ResetSettingField("shortcut") })
		})

		// UI Zoom (0.7 - 1.5, matching Electron Preface)
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.zoom") }).Style(s.Width(labelW), s.FontSize(13))
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				fluentOutlineBtn("ZoomOut", iconZoomOut16, nil, func() { a.ChangeZoom(-0.1) }).Style(s.Padding(5))
				ui.Text(func() string {
					return fmt.Sprintf("%d%%", int(math.Round(a.ZoomSig.Get()*100)))
				}).Style(s.Width(48), s.FontSize(13), s.TextAlign(s.Center))
				fluentOutlineBtn("ZoomIn", iconZoomIn16, nil, func() { a.ChangeZoom(0.1) }).Style(s.Padding(5))
			})
			a.resetDefaultBtn("ResetZoom", zoomModified, func() { a.ResetSettingField("zoom") })
		})

		// System Font Family selector
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.font") }).Style(s.Width(labelW), s.FontSize(13))
			ui.SelectNamed(a.FontFamilySig, a.SystemFonts, func(f string) string {
				if f == "" {
					return a.T("settings.fontSystem")
				}
				return f
			}).Label("FontFamilySelect").Style(s.MaxWidth(func() float32 {
				return max(float32(160), min(float32(280), winSize.Get().Width-220))
			}))
			a.resetDefaultBtn("ResetFont", fontModified, func() { a.ResetSettingField("fontFamily") })
		})

		// Font Size control (11 - 22 px)
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.fontSize") }).Style(s.Width(labelW), s.FontSize(13))
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				fluentOutlineBtn("FontSizeDown", nil, func() string { return "−" }, func() { a.ChangeFontSize(-0.5) }).Style(s.PaddingX(9), s.PaddingY(3))
				ui.Text(func() string {
					return fmt.Sprintf("%.1f px", a.FontSizeSig.Get())
				}).Style(s.Width(58), s.FontSize(13), s.TextAlign(s.Center))
				fluentOutlineBtn("FontSizeUp", nil, func() string { return "+" }, func() { a.ChangeFontSize(0.5) }).Style(s.PaddingX(9), s.PaddingY(3))
			})
			a.resetDefaultBtn("ResetFontSize", fontSizeModified, func() { a.ResetSettingField("fontSize") })
		})

		// Translation Target Language (Electron-style dropdown + Custom Language input)
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Text(func() string { return a.T("settings.transTarget") }).Style(s.Width(labelW), s.FontSize(13))
				ui.SelectNamed(a.TransPresetSig, transOptions, func(id string) string {
					if id == "__custom" {
						return a.T("settings.transCustom")
					}
					return core.TranslationLanguageLabel(id, a.UILang.Get())
				}).Label("TransTargetSelect")
				a.resetDefaultBtn("ResetTransTarget", transModified, func() { a.ResetSettingField("translationTarget") })
			})
			ui.Show(isCustomTrans, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(labelW))
					ui.TextInput(a.TransCustomSig).
						Placeholder(func() string { return a.T("settings.transCustomPh") }).
						Label("TransCustomInput").
						Style(s.Grow(1), s.MinWidth(0))
				})
			})
		})

		// Drop Insert Position (follow mouse drop point vs current blinking cursor)
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.dropInsertMode") }).Style(s.Width(labelW), s.FontSize(13))
			ui.SelectNamed(a.DropInsertModeSig, []string{"pointer", "caret"}, func(v string) string {
				return a.T("settings.dropInsert." + v)
			}).Label("DropInsertModeSelect")
			a.resetDefaultBtn("ResetDropInsertMode", dropModeModified, func() { a.ResetSettingField("dropInsertMode") })
		})

		// Corpus Info
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.corpusInfo") }).Style(s.Width(labelW), s.FontSize(13))
			ui.SelectNamed(a.CorpusInfoChoice, []string{"title", "excerpt300", "full"}, func(v string) string {
				switch v {
				case "excerpt300":
					return "前 300 字摘录 / Excerpt 300"
				case "full":
					return "全文 / Full Text"
				default:
					return "仅标题与字数 / Title & Count"
				}
			})
			a.resetDefaultBtn("ResetCorpusInfo", corpusModified, func() { a.ResetSettingField("corpusInfo") })
		})

		// Max Clarify Questions
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.maxQuestions") }).Style(s.Width(labelW), s.FontSize(13))
			ui.TextInput(a.MaxQuestionsStr).Style(s.Width(72))
			a.resetDefaultBtn("ResetMaxQuestions", maxQModified, func() { a.ResetSettingField("maxQuestions") })
		})

		// Toggle Switches
		ui.Row().Style(s.Gap(16), s.Wrap(true), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Switch(a.AutoLaunchSig, "")
				ui.Text(func() string { return a.T("settings.autoLaunch") }).Style(s.FontSize(13))
				a.resetDefaultBtn("ResetAutoLaunch", autoLaunchMod, func() { a.ResetSettingField("autoLaunch") })
			})
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Switch(a.AlwaysOnTop, "")
				ui.Text(func() string { return a.T("settings.alwaysOnTop") }).Style(s.FontSize(13))
				a.resetDefaultBtn("ResetAlwaysOnTop", alwaysTopMod, func() { a.ResetSettingField("alwaysOnTop") })
			})
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Switch(a.ShowTokenSig, "")
				ui.Text(func() string { return a.T("settings.showTokens") }).Style(s.FontSize(13))
				a.resetDefaultBtn("ResetShowTokens", showTokenMod, func() { a.ResetSettingField("showTokenUsage") })
			})
			if runtime.GOOS == "darwin" {
				ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
					ui.Switch(a.HideDockSig, "")
					ui.Text(func() string { return a.T("settings.hideDock") }).Style(s.FontSize(13))
					a.resetDefaultBtn("ResetHideDock", hideDockMod, func() { a.ResetSettingField("hideDockWhenHidden") })
				})
			}
		})

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center)).Children(func() {
			ui.Text(a.GeneralSaveMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// serviceCapsule renders a clickable service pill with optional key badge & inline delete button.
func (a *AppState) serviceCapsule(name string, active *ui.Memo[bool], hasKey bool, onSelect, onDelete func()) {
	ui.Row().Style(
		s.PaddingLeft(10),
		s.PaddingRight(6),
		s.PaddingY(5),
		s.Gap(6),
		s.Align(s.Center),
		s.Radius(16),
		s.Cursor(s.CursorPointer),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if active.Get() {
				return TokensFor(a.DarkMode.Get()).Accent
			}
			return TokensFor(a.DarkMode.Get()).Stroke
		}),
		s.Background(func() s.Color {
			if active.Get() {
				return TokensFor(a.DarkMode.Get()).AccentSoft
			}
			return TokensFor(a.DarkMode.Get()).ChipBg
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).OnClick(onSelect).Children(func() {
		if hasKey {
			ui.Icon(iconKey20).Style(s.Size(13, 13), s.TextColor(func() s.Color {
				if active.Get() {
					return TokensFor(a.DarkMode.Get()).Accent
				}
				return s.Palette.TextMuted
			}))
		}
		ui.Text(name).Style(
			s.FontSize(12.5),
			s.NoWrap(true),
			s.FontWeight(func() s.Weight {
				if active.Get() {
					return s.Semibold
				}
				return s.Regular
			}),
		)
		ui.Box().Style(
			s.Padding(2),
			s.Radius(8),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfacePressed)),
		).Label("Delete " + name).OnClick(onDelete).Children(func() {
			ui.Icon(iconDismiss12).Style(s.Size(10, 10), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// settingsModelTab puts [+ 新增配置] on the left and saved LLM services as capsules to its right.
func (a *AppState) settingsModelTab() {
	winSize := ui.Current().Size()
	labelW := func() float32 {
		if winSize.Get().Width < 560 {
			return 96
		}
		return 130
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			fluentOutlineBtn("AddModelProfile", iconAdd, func() string { return a.T("settings.newProfile") }, func() {
				a.NewProfile()
			})
			ui.For(a.Profiles, func(p store.ModelProfile) string { return p.ID }, func(p store.ModelProfile) {
				pid := p.ID
				active := ui.NewMemo(func() bool { return a.SelectedProfID.Get() == pid })
				hasKey := a.Store.Secrets().Has(pid)
				a.serviceCapsule(p.Name, active, hasKey,
					func() { a.SelectProfile(pid) },
					func() {
						a.SelectedProfID.Set(pid)
						a.DeleteSelectedProfile()
					},
				)
			})
		})

		ui.Divider()

		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.modelPreset") }).Style(s.Width(labelW), s.FontSize(13))
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Wrap(true)).Children(func() {
				for _, p := range core.TextModelPresets {
					presetID := p.ID
					presetLabel := p.Name
					active := ui.NewMemo(func() bool { return a.ModelPresetSig.Get() == presetID })
					ui.Button(func() string {
						if presetID == "custom" && a.UILang.Get() == "en" {
							return "Custom"
						}
						return presetLabel
					}).Label("ModelPreset_"+presetID).Style(
						s.PaddingX(9), s.PaddingY(4), s.Radius(4),
						s.When(active, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderColor(s.Palette.Accent)),
					).OnClick(func() { a.ApplyTextModelPreset(presetID) })
				}
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.profileName") }).Style(s.Width(labelW), s.FontSize(13))
			ui.TextInput(a.ProfName).Style(s.Grow(1), s.MinWidth(0))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.format") }).Style(s.Width(labelW), s.FontSize(13))
			ui.SelectNamed(a.ProfFormat, []string{string(core.FormatOpenAI), string(core.FormatAnthropic)}, func(v string) string {
				if v == string(core.FormatAnthropic) {
					return "Anthropic"
				}
				return "OpenAI Compatible"
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.baseUrl") }).Style(s.Width(labelW), s.FontSize(13))
			ui.TextInput(a.ProfBaseURL).Placeholder("https://api.deepseek.com/v1").Style(s.Grow(1), s.MinWidth(0))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.model") }).Style(s.Width(labelW), s.FontSize(13))
			ui.TextInput(a.ProfModel).Placeholder("deepseek-chat").Style(s.Grow(1), s.MinWidth(0))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text("API Key").Style(s.Width(labelW), s.FontSize(13))
			ui.TextInput(a.ProfAPIKey).Password(true).Placeholder(func() string {
				if a.ProfHasKey.Get() {
					return a.T("settings.apiKeySet")
				}
				return a.T("settings.apiKey")
			}).Style(s.Grow(1), s.MinWidth(0))
		})

		tempMod := ui.NewMemo(func() bool { return strings.TrimSpace(a.ProfTempStr.Get()) != "0.3" })
		maxTokMod := ui.NewMemo(func() bool { return strings.TrimSpace(a.ProfMaxTokensStr.Get()) != "4096" })
		timeoutMod := ui.NewMemo(func() bool { return strings.TrimSpace(a.ProfTimeoutStr.Get()) != "120" })

		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T("settings.temperature") }).Style(s.FontSize(12.5), s.NoWrap(true))
				ui.TextInput(a.ProfTempStr).Label("ProfTempInput").Placeholder("0.3").Style(s.Width(68))
				a.resetDefaultBtn("ResetProfTemp", tempMod, func() {
					a.ProfTempStr.Set("0.3")
					a.SaveCurrentProfileForm()
				})
			})
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T("settings.maxTokens") }).Style(s.FontSize(12.5), s.NoWrap(true))
				ui.TextInput(a.ProfMaxTokensStr).Label("ProfMaxTokensInput").Placeholder("4096").Style(s.Width(84))
				a.resetDefaultBtn("ResetProfMaxTokens", maxTokMod, func() {
					a.ProfMaxTokensStr.Set("4096")
					a.SaveCurrentProfileForm()
				})
			})
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T("settings.timeoutSec") }).Style(s.FontSize(12.5), s.NoWrap(true))
				ui.TextInput(a.ProfTimeoutStr).Label("ProfTimeoutInput").Placeholder("120").Style(s.Width(72))
				a.resetDefaultBtn("ResetProfTimeout", timeoutMod, func() {
					a.ProfTimeoutStr.Set("120")
					a.SaveCurrentProfileForm()
				})
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			fluentOutlineBtn("TestLLM", iconCheck16, func() string { return a.T("settings.testConn") }, func() { a.TestCurrentProfile() })
			fluentOutlineBtn("DeleteLLM", iconDelete16, func() string { return a.T("settings.deleteProfile") }, func() { a.DeleteSelectedProfile() })
			ui.Spacer()
			ui.Text(a.ProfTestMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// settingsSpeechTab mirrors ModelTab: [+ 新增配置] on the left and saved speech services as capsules to its right.
func (a *AppState) settingsSpeechTab() {
	winSize := ui.Current().Size()
	labelW := func() float32 {
		if winSize.Get().Width < 560 {
			return 96
		}
		return 130
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			fluentOutlineBtn("AddSpeechProfile", iconAdd, func() string { return a.T("settings.newProfile") }, func() {
				a.NewSpeechProfile()
			})
			ui.For(a.SpeechProfiles, func(p store.SpeechProfile) string { return p.ID }, func(p store.SpeechProfile) {
				pid := p.ID
				active := ui.NewMemo(func() bool { return a.SelectedSpeechID.Get() == pid })
				hasKey := a.Store.Secrets().Has(store.SpeechSecretKeyFor(pid))
				a.serviceCapsule(p.Name, active, hasKey,
					func() { a.SelectSpeechProfile(pid) },
					func() { a.DeleteSpeechProfile(pid) },
				)
			})
		})

		ui.Divider()

		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.profileName") }).Style(s.Width(labelW), s.FontSize(13))
			ui.TextInput(a.SpeechName).Style(s.Grow(1), s.MinWidth(0))
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechPreset") }).Style(s.Width(labelW), s.FontSize(13))
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Wrap(true)).Children(func() {
				for _, p := range core.SpeechPresets {
					presetID := p.ID
					active := ui.NewMemo(func() bool { return a.SpeechPreset.Get() == presetID })
					ui.Button(func() string {
						if a.UILang.Get() == "en" {
							return p.NameEn
						}
						return p.NameZh
					}).Style(
						s.PaddingX(9), s.PaddingY(4), s.Radius(4),
						s.When(active, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderColor(s.Palette.Accent)),
					).OnClick(func() { a.ApplySpeechPreset(presetID) })
				}
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.baseUrl") }).Style(s.Width(labelW), s.FontSize(13))
			ui.TextInput(a.SpeechBaseURL).Style(s.Grow(1), s.MinWidth(0))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.model") }).Style(s.Width(labelW), s.FontSize(13))
			ui.TextInput(a.SpeechModel).Style(s.Grow(1), s.MinWidth(0))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechApiType") }).Style(s.Width(labelW), s.FontSize(13))
			ui.SelectNamed(a.SpeechAPIType, []string{"transcriptions", "chat-audio"}, func(v string) string {
				if v == "chat-audio" {
					return "Chat Audio (/chat/completions)"
				}
				return "Transcriptions (/audio/transcriptions)"
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechLang") }).Style(s.Width(labelW), s.FontSize(13))
			ui.SelectNamed(a.SpeechLang, []string{"auto", "zh", "en"}, func(v string) string {
				switch v {
				case "zh":
					return "中文"
				case "en":
					return "English"
				default:
					return "自动 / Auto"
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechKey") }).Style(s.Width(labelW), s.FontSize(13))
			ui.TextInput(a.SpeechAPIKey).Password(true).Placeholder(func() string {
				if a.SpeechHasKey.Get() {
					return a.T("settings.apiKeySet")
				}
				return a.T("settings.apiKey")
			}).Style(s.Grow(1), s.MinWidth(0))
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			fluentOutlineBtn("DeleteSpeech", iconDelete16, func() string { return a.T("settings.deleteProfile") }, func() {
				a.DeleteSpeechProfile(a.SelectedSpeechID.Peek())
			})
			ui.Spacer()
			ui.Text(a.SpeechTestMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (a *AppState) settingsPromptsTab() {
	winSize := ui.Current().Size()
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(func() float32 { return max(float32(220), min(float32(420), winSize.Get().Height-175)) }),
		s.Gap(8),
		s.Padding(4),
	).Children(func() {
		// Top bar: create / duplicate custom styles
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			fluentOutlineBtn("NewCustomStyle", iconAdd, func() string { return a.T("settings.styleNew") }, func() {
				a.NewCustomStyle()
			})
			fluentOutlineBtn("DuplicateStyle", iconCopy20, func() string { return a.T("settings.styleDuplicate") }, func() {
				a.DuplicateSelectedStyle()
			}).Disabled(func() bool { return !a.StyleIsStyleKind.Get() })
			ui.Spacer()
			ui.Text(a.StyleSaveMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})

		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(10)).Children(func() {
			ui.ScrollView().Style(
				s.Width(func() float32 {
					if winSize.Get().Width < 600 {
						return 140
					}
					return 190
				}),
				s.Height(s.Fill),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Radius(6),
				s.Padding(6),
			).Children(func() {
				ui.Column().Style(s.Gap(3)).Children(func() {
					ui.For(a.StyleItems, func(it store.StyleItem) string { return it.ID }, func(it store.StyleItem) {
						id := it.ID
						isCustom := !it.Builtin
						sel := ui.NewMemo(func() bool { return a.SelectedStyleID.Get() == id })
						ui.Row().Style(
							s.Width(s.Fill),
							s.PaddingX(8),
							s.PaddingY(6),
							s.Gap(6),
							s.Align(s.Center),
							s.Justify(s.SpaceBetween),
							s.Radius(4),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
							s.When(sel, s.Background(s.Palette.Selection)),
							animHover,
						).OnClick(func() { a.loadSelectedStyleForm(id) }).Children(func() {
							ui.Text(func() string {
								for _, cur := range a.StyleItems.Get() {
									if cur.ID == id {
										return cur.Name
									}
								}
								return it.Name
							}).Style(s.FontSize(12.5), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1))
							if isCustom {
								ui.Text(func() string { return a.T("settings.styleCustomTag") }).Style(s.FontSize(10.5), s.TextColor(func() s.Color { return TokensFor(a.DarkMode.Get()).Accent }), s.NoWrap(true))
							} else if id == "protocol" {
								ui.Text(func() string { return a.T("settings.styleLockedTag") }).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
							}
						})
					})
				})
			})

			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Gap(8)).Children(func() {
				// Editable name field for custom styles
				ui.Show(a.StyleIsCustom, func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(func() string { return a.T("settings.styleName") }).Style(s.FontSize(12.5), s.NoWrap(true))
						ui.TextInput(a.StyleEditName).Style(s.Grow(1))
					})
				})

				isLocked := ui.NewMemo(func() bool { return a.SelectedStyleID.Get() == "protocol" })
				ui.TextArea(a.StyleEditText).ReadOnly(isLocked).Style(
					s.Width(s.Fill),
					s.Grow(1),
					s.MinHeight(120),
					s.Padding(10),
					s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
				)

				// Style samples editor for expression styles (including "我的风格")
				ui.Show(a.StyleIsStyleKind, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text(func() string { return a.T("settings.styleSamples") }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						ui.TextArea(a.StyleSamplesText).Style(
							s.Width(s.Fill),
							s.Height(86),
							s.Padding(8),
							s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
						)
					})
				})

				ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
					ui.Show(a.StyleIsCustom, func() {
						fluentOutlineBtn("DeleteCustomStyle", iconDelete16, func() string { return a.T("settings.deleteProfile") }, func() {
							a.DeleteSelectedStyle()
						})
					}, func() {
						fluentOutlineBtn("ResetStyle", iconReset16, func() string { return a.T("settings.resetDefault") }, func() {
							a.ResetSelectedStyle()
						}).Tooltip(func() string { return a.T("settings.resetDefault") }).Disabled(isLocked)
					})
				})
			})
		})
	})
}

func (a *AppState) settingsHistoryTab() {
	defRetention := fmt.Sprintf("%d", store.DefaultSettings().SnapshotRetentionMinutes)
	retentionOptions := []string{"10", "30", "60", "120", "300", "720", "1440", "0"}
	retentionLabel := func(v string) string {
		var m int
		_, _ = fmt.Sscanf(v, "%d", &m)
		if m <= 0 {
			return a.T("settings.historyNever")
		}
		if m < 60 {
			return a.T("settings.historyMin", "n", fmt.Sprintf("%d", m))
		}
		return a.T("settings.historyHour", "n", fmt.Sprintf("%d", m/60))
	}
	retModified := ui.NewMemo(func() bool { return a.RetentionSig.Get() != defRetention })

	ui.Watch(func() string { return a.RetentionSig.Get() }, func(val, prev string) {
		if val == prev || prev == "" {
			return
		}
		var m int
		if _, err := fmt.Sscanf(val, "%d", &m); err == nil {
			a.ApplyHistoryRetention(m)
		}
	})

	ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T("settings.historyRetention") }).Style(s.FontSize(13))
				ui.SelectNamed(a.RetentionSig, retentionOptions, retentionLabel).Label("HistoryRetentionSelect")
				a.resetDefaultBtn("ResetHistoryRetention", retModified, func() {
					a.ResetSettingField("snapshotRetentionMinutes")
				})
			})
			fluentOutlineBtn("ClearHistory", iconDelete16, func() string { return a.T("settings.historyClear") }, func() {
				_ = a.Store.ClearSnapshots()
				a.HistorySnaps.Set(nil)
			})
		})
		isEmpty := ui.NewMemo(func() bool { return len(a.HistorySnaps.Get()) == 0 })
		ui.Show(isEmpty, func() {
			ui.Text(func() string { return a.T("settings.historyEmpty") }).Style(s.TextColor(s.Palette.TextMuted))
		})
		ui.For(a.HistorySnaps, func(sn store.DraftSnapshot) string { return sn.Filename }, func(sn store.DraftSnapshot) {
			draftCopy := sn.Draft
			ts := time.UnixMilli(sn.UpdatedAt).Format("01-02 15:04")
			ui.Row().Style(
				s.Width(s.Fill),
				s.PaddingX(10),
				s.PaddingY(8),
				s.Radius(6),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).ChipBg }),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
					ui.Text(sn.Preview).Style(s.FontSize(12.5), s.SingleLine(true), s.Ellipsis("…"))
					ui.Text(fmt.Sprintf("%s · %d files · %d corpora", ts, len(draftCopy.Files), len(draftCopy.Corpora))).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
				fluentOutlineBtn("RestoreSnap", iconUndo16, func() string { return a.T("settings.historyRestore") }, func() {
					a.loadDraftIntoSignals(draftCopy)
					a.ShowSettings.Set(false)
					a.PersistDraft()
				})
			})
		})
	})
}

func (a *AppState) settingsAboutTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(10)).Children(func() {
		ui.Text("序 · Preface Go  v0.5.5").Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.Text(func() string { return a.T("settings.aboutDesc") }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Text("Data directory: " + a.Store.Dir()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Text("Engine: Go + MyGo Native UI (Fluent v9 Icons · Zero WebView · Zero CGO)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}
