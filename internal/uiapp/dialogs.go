package uiapp

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"preface-go/internal/core"
	"preface-go/internal/store"
)

// modalPanelStyle returns fully REACTIVE Fluent modal styling + crisp GPU enter/exit animation.
// Never pass a static a.DarkMode.Get() boolean here, or open dialogs stay stuck on the old theme!
func (a *AppState) modalPanelStyle(width float32) s.Attr {
	return s.Of(
		s.Width(width),
		s.MaxHeight(640),
		s.Padding(18),
		s.Gap(12),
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
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(fmt.Sprintf("%s · @%s %s", a.T("file.editTitle"), file.ID, file.Name)).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				fluentSubtleBtn("CloseFileModal", iconDismiss20, nil, func() { a.ShowFileModal.Set(false) }).Style(s.Padding(4))
			})
			ui.Text(fmt.Sprintf("%s: %s (%s)", a.T("file.path"), file.Path, core.FormatSize(file.Size))).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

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

			ui.Row().Style(s.Width(s.Fill), s.Height(360), s.Gap(12)).Children(func() {
				ui.ScrollView().Style(
					s.Width(220),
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

				ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Gap(8)).Children(func() {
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
		panel.Style(a.modalPanelStyle(780))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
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

			ui.ScrollView().Style(s.Width(s.Fill), s.Height(420)).Children(func() {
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
	ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(6)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.language") }).Style(s.Width(180), s.FontSize(13))
			ui.SelectNamed(a.UILang, []string{"zh", "en"}, func(v string) string {
				if v == "en" {
					return "English"
				}
				return "简体中文"
			})
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.theme") }).Style(s.Width(180), s.FontSize(13))
			ui.SelectNamed(a.ThemeChoice, []string{"system", "light", "dark"}, func(v string) string {
				return a.T("settings.theme." + v)
			})
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.shortcut") }).Style(s.Width(180), s.FontSize(13))
			ui.TextInput(a.ShortcutInput).Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.transTarget") }).Style(s.Width(180), s.FontSize(13))
			ui.TextInput(a.TransTargetInput).Placeholder("en / ja / fr / …").Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.corpusInfo") }).Style(s.Width(180), s.FontSize(13))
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
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.maxQuestions") }).Style(s.Width(180), s.FontSize(13))
			ui.TextInput(a.MaxQuestionsStr).Style(s.Width(80))
		})
		ui.Row().Style(s.Gap(18), s.Wrap(true)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Switch(a.AutoLaunchSig, "")
				ui.Text(func() string { return a.T("settings.autoLaunch") }).Style(s.FontSize(13))
			})
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Switch(a.AlwaysOnTop, "")
				ui.Text(func() string { return a.T("settings.alwaysOnTop") }).Style(s.FontSize(13))
			})
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Switch(a.ShowTokenSig, "")
				ui.Text(func() string { return a.T("settings.showTokens") }).Style(s.FontSize(13))
			})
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

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.profileName") }).Style(s.Width(130), s.FontSize(13))
			ui.TextInput(a.ProfName).Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.format") }).Style(s.Width(130), s.FontSize(13))
			ui.SelectNamed(a.ProfFormat, []string{string(core.FormatOpenAI), string(core.FormatAnthropic)}, func(v string) string {
				if v == string(core.FormatAnthropic) {
					return "Anthropic"
				}
				return "OpenAI Compatible"
			})
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.baseUrl") }).Style(s.Width(130), s.FontSize(13))
			ui.TextInput(a.ProfBaseURL).Placeholder("https://api.deepseek.com/v1").Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.model") }).Style(s.Width(130), s.FontSize(13))
			ui.TextInput(a.ProfModel).Placeholder("deepseek-chat").Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text("API Key").Style(s.Width(130), s.FontSize(13))
			ui.TextInput(a.ProfAPIKey).Password(true).Placeholder(func() string {
				if a.ProfHasKey.Get() {
					return a.T("settings.apiKeySet")
				}
				return a.T("settings.apiKey")
			}).Style(s.Grow(1))
		})

		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			fluentOutlineBtn("TestLLM", iconCheck16, func() string { return a.T("settings.testConn") }, func() { a.TestCurrentProfile() })
			fluentOutlineBtn("DeleteLLM", iconDelete16, func() string { return a.T("settings.deleteProfile") }, func() { a.DeleteSelectedProfile() })
			ui.Spacer()
			ui.Text(a.ProfTestMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// settingsSpeechTab mirrors ModelTab: [+ 新增配置] on the left and saved speech services as capsules to its right.
func (a *AppState) settingsSpeechTab() {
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

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.profileName") }).Style(s.Width(130), s.FontSize(13))
			ui.TextInput(a.SpeechName).Style(s.Grow(1))
		})

		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechPreset") }).Style(s.Width(130), s.FontSize(13))
			ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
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

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.baseUrl") }).Style(s.Width(130), s.FontSize(13))
			ui.TextInput(a.SpeechBaseURL).Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.model") }).Style(s.Width(130), s.FontSize(13))
			ui.TextInput(a.SpeechModel).Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechApiType") }).Style(s.Width(130), s.FontSize(13))
			ui.SelectNamed(a.SpeechAPIType, []string{"transcriptions", "chat-audio"}, func(v string) string {
				if v == "chat-audio" {
					return "Chat Audio (/chat/completions)"
				}
				return "Transcriptions (/audio/transcriptions)"
			})
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechLang") }).Style(s.Width(130), s.FontSize(13))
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
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechKey") }).Style(s.Width(130), s.FontSize(13))
			ui.TextInput(a.SpeechAPIKey).Password(true).Placeholder(func() string {
				if a.SpeechHasKey.Get() {
					return a.T("settings.apiKeySet")
				}
				return a.T("settings.apiKey")
			}).Style(s.Grow(1))
		})

		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			fluentOutlineBtn("DeleteSpeech", iconDelete16, func() string { return a.T("settings.deleteProfile") }, func() {
				a.DeleteSpeechProfile(a.SelectedSpeechID.Peek())
			})
			ui.Spacer()
			ui.Text(a.SpeechTestMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (a *AppState) settingsPromptsTab() {
	ui.Column().Style(s.Width(s.Fill), s.Height(395), s.Gap(8), s.Padding(4)).Children(func() {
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
			ui.ScrollView().Style(s.Width(195), s.Height(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6), s.Padding(6)).Children(func() {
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
						fluentOutlineBtn("ResetStyle", iconUndo16, func() string { return a.T("settings.promptReset") }, func() {
							a.ResetSelectedStyle()
						}).Disabled(isLocked)
					})
				})
			})
		})
	})
}

func (a *AppState) settingsHistoryTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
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
		ui.Text("序 · Preface Go  v0.5.2").Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.Text(func() string { return a.T("settings.aboutDesc") }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Text("Data directory: " + a.Store.Dir()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Text("Engine: Go + MyGo Native UI (Fluent v9 Icons · Zero WebView · Zero CGO)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}
