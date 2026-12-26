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

func modalPanelStyle(dark bool, width float32) s.Attr {
	tok := TokensFor(dark)
	return s.Of(
		s.Width(width),
		s.MaxHeight(600),
		s.Padding(16),
		s.Gap(12),
		s.Radius(tok.CardRadius),
		s.Background(tok.CardBg),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
}

func (a *AppState) corpusDialogView() {
	ui.Dialog(a.ShowCorpusModal, func(panel ui.Element) {
		panel.Style(modalPanelStyle(a.DarkMode.Get(), 560))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			titleKey := "corpus.addTitle"
			if a.CorpusEditID != "" {
				titleKey = "corpus.editTitle"
			}
			ui.Text(func() string { return a.T(titleKey) }).Style(s.FontSize(15), s.FontWeight(s.Semibold))

			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.CorpusTitle).Placeholder(func() string { return a.T("corpus.title") }).Style(s.Grow(1))
				ui.Button(func() string { return a.T("corpus.aiTitle") }).OnClick(func() { a.GenerateCorpusTitle() })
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
					ui.Button(func() string { return a.T("corpus.delete") }).OnClick(func() {
						a.RemoveCorpus(cid)
						a.ShowCorpusModal.Set(false)
					})
				} else {
					ui.Spacer()
				}
				ui.Row().Style(s.Gap(8)).Children(func() {
					ui.Button(func() string { return a.T("corpus.cancel") }).OnClick(func() { a.ShowCorpusModal.Set(false) })
					ui.PrimaryButton(func() string { return a.T("corpus.save") }).Label("SaveCorpus").OnClick(func() { a.SaveCorpusModal() })
				})
			})
		})
	})
}

func (a *AppState) fileDialogView() {
	ui.Dialog(a.ShowFileModal, func(panel ui.Element) {
		panel.Style(modalPanelStyle(a.DarkMode.Get(), 500))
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
			ui.Text(fmt.Sprintf("%s  @%s · %s", a.T("file.editTitle"), file.ID, file.Name)).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Text(fmt.Sprintf("%s: %s (%s)", a.T("file.path"), file.Path, core.FormatSize(file.Size))).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

			ui.Text(func() string { return a.T("file.note") }).Style(s.FontSize(12.5), s.FontWeight(s.Medium))
			ui.TextInput(a.FileNote).Placeholder("e.g. 主稿 / 参考资料").Style(s.Width(s.Fill))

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
					ui.Button(func() string { return a.T("file.openFolder") }).OnClick(func() {
						if a.Host != nil {
							_ = a.Host.RevealInFolder(file.Path)
						}
					})
					if core.IsAudioFileExt(file.Ext) {
						ui.Button(func() string { return a.T("file.transcribe") }).OnClick(func() {
							a.ShowFileModal.Set(false)
							a.OpenAudioTranscribe(file.ID)
						})
					}
				})
				ui.Row().Style(s.Gap(8)).Children(func() {
					ui.Button(func() string { return a.T("corpus.cancel") }).OnClick(func() { a.ShowFileModal.Set(false) })
					ui.PrimaryButton(func() string { return a.T("corpus.save") }).OnClick(func() { a.SaveFileModal() })
				})
			})
		})
	})
}

func (a *AppState) audioTranscribeDialogView() {
	ui.Dialog(a.ShowAudioModal, func(panel ui.Element) {
		panel.Style(modalPanelStyle(a.DarkMode.Get(), 540))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Text(func() string { return a.T("audio.title") }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.PrimaryButton(func() string {
					if a.AudioBusy.Get() {
						return a.T("audio.transcribing")
					}
					return a.T("audio.start")
				}).Disabled(a.AudioBusy).OnClick(func() { a.StartAudioFileTranscribe() })
			})

			ui.TextArea(a.AudioResult).Style(
				s.Width(s.Fill),
				s.MinHeight(160),
				s.Padding(10),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
			)

			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button(func() string { return a.T("plib.close") }).OnClick(func() { a.ShowAudioModal.Set(false) })
				ui.Button(func() string { return a.T("audio.asCorpus") }).OnClick(func() {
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
		panel.Style(modalPanelStyle(a.DarkMode.Get(), 740))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T("plib.title") }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Row().Style(s.Gap(6)).Children(func() {
					ui.Button(func() string { return a.T("plib.new") }).OnClick(func() { a.NewPromptLibItem() })
					ui.Button(func() string { return a.T("plib.close") }).OnClick(func() { a.ShowPromptLib.Set(false) })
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
				// Left list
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
								s.Radius(5),
								s.Cursor(s.CursorPointer),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.When(sel, s.Background(s.Palette.Selection)),
							).OnClick(func() { a.SelectPromptLibItem(id) }).Children(func() {
								ui.Text(core.NormalizePromptTitle(it.Title)).Style(s.FontSize(12.5), s.SingleLine(true), s.Ellipsis("…"))
							})
						})
					})
				})

				// Right editor
				ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						ui.TextInput(a.PromptLibTitle).Placeholder(func() string { return a.T("plib.name") }).Style(s.Grow(1))
						ui.Button(func() string { return a.T("plib.aiTitle") }).OnClick(func() { a.GeneratePromptLibTitle() })
					})
					ui.TextArea(a.PromptLibContent).Placeholder(func() string { return a.T("plib.content") }).Style(
						s.Width(s.Fill),
						s.Grow(1),
						s.Padding(10),
						s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
					)
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(6)).Children(func() {
						ui.Row().Style(s.Gap(6)).Children(func() {
							ui.Button(func() string { return a.T("plib.save") }).OnClick(func() { a.SavePromptLibItem() })
							ui.Button(func() string { return a.T("plib.delete") }).OnClick(func() { a.DeletePromptLibItem(a.PromptLibEditID.Peek()) })
						})
						ui.Row().Style(s.Gap(6)).Children(func() {
							ui.Button(func() string { return a.T("plib.useRef") }).OnClick(func() { a.UsePromptLibItem(core.PromptModeReference) })
							ui.PrimaryButton(func() string { return a.T("plib.useTemplate") }).OnClick(func() { a.UsePromptLibItem(core.PromptModeTemplate) })
						})
					})
				})
			})
		})
	})
}

func (a *AppState) copyIssuesDialogView() {
	ui.Dialog(a.ShowCopyIssues, func(panel ui.Element) {
		panel.Style(modalPanelStyle(a.DarkMode.Get(), 500))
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
				ui.Button(func() string { return a.T("corpus.cancel") }).OnClick(func() { a.ShowCopyIssues.Set(false) })
				if len(check.UnreferencedIDs) > 0 {
					ui.Button(func() string { return a.T("copy.skipUnref") }).OnClick(func() {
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
		panel.Style(modalPanelStyle(a.DarkMode.Get(), 520))
		pending := a.PendingReplace.Peek()
		if pending == nil {
			a.ShowProtectedDlg.Set(false)
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Text(func() string { return a.T("protected.title") }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Text(func() string { return a.T("protected.desc") }).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			for _, iss := range pending.Issues {
				ui.Text(fmt.Sprintf("• %s: %s", iss.Kind, strings.Join(iss.Tokens, ", "))).Style(s.FontSize(12.5))
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button(func() string { return a.T("protected.keepOriginal") }).OnClick(func() {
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
		panel.Style(modalPanelStyle(a.DarkMode.Get(), 520))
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
						ui.Text(fmt.Sprintf("@%s  %s (%s)", f.ID, f.Name, core.FormatSize(f.Size))).Style(s.FontSize(12.5))
						ui.Button(func() string { return a.T("file.openFolder") }).OnClick(func() {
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
		panel.Style(modalPanelStyle(a.DarkMode.Get(), 720))
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.T("settings.title") }).Style(s.FontSize(16), s.FontWeight(s.Semibold))
				ui.Button(func() string { return a.T("plib.close") }).Label("CloseSettings").OnClick(func() { a.ShowSettings.Set(false) })
			})

			// Tab bar
			tabKeys := []string{
				"settings.tab.general",
				"settings.tab.model",
				"settings.tab.prompts",
				"settings.tab.speech",
				"settings.tab.history",
				"settings.tab.about",
			}
			ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
				for idx, key := range tabKeys {
					i := idx
					k := key
					active := ui.NewMemo(func() bool { return a.SettingsTab.Get() == i })
					ui.Button(func() string { return a.T(k) }).Style(
						s.When(active, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
					).OnClick(func() { a.SettingsTab.Set(i) })
				}
			})

			ui.Divider()

			ui.ScrollView().Style(s.Width(s.Fill), s.Height(390)).Children(func() {
				isTab := func(i int) *ui.Memo[bool] {
					return ui.NewMemo(func() bool { return a.SettingsTab.Get() == i })
				}
				ui.Show(isTab(0), func() { a.settingsGeneralTab() })
				ui.Show(isTab(1), func() { a.settingsModelTab() })
				ui.Show(isTab(2), func() { a.settingsPromptsTab() })
				ui.Show(isTab(3), func() { a.settingsSpeechTab() })
				ui.Show(isTab(4), func() { a.settingsHistoryTab() })
				ui.Show(isTab(5), func() { a.settingsAboutTab() })
			})
		})
	})
}

func (a *AppState) settingsGeneralTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(4)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.language") }).Style(s.Width(170))
			ui.SelectNamed(a.UILang, []string{"zh", "en"}, func(v string) string {
				if v == "en" {
					return "English"
				}
				return "简体中文"
			})
		})

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.theme") }).Style(s.Width(170))
			ui.SelectNamed(a.ThemeChoice, []string{"system", "light", "dark"}, func(v string) string {
				return a.T("settings.theme." + v)
			})
		})

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.shortcut") }).Style(s.Width(170))
			ui.TextInput(a.ShortcutInput).Style(s.Grow(1))
		})

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.transTarget") }).Style(s.Width(170))
			ui.TextInput(a.TransTargetInput).Placeholder("en / ja / fr / …").Style(s.Grow(1))
		})

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.corpusInfo") }).Style(s.Width(170))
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
			ui.Text(func() string { return a.T("settings.maxQuestions") }).Style(s.Width(170))
			ui.TextInput(a.MaxQuestionsStr).Style(s.Width(80))
		})

		ui.Row().Style(s.Gap(16), s.Wrap(true)).Children(func() {
			ui.Switch(a.AutoLaunchSig, a.TPeek("settings.autoLaunch"))
			ui.Switch(a.AlwaysOnTop, a.TPeek("settings.alwaysOnTop"))
			ui.Switch(a.ShowTokenSig, a.TPeek("settings.showTokens"))
		})

		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.PrimaryButton(func() string { return a.T("corpus.save") }).Label("SaveGeneralSettings").OnClick(func() {
				a.ApplyGeneralSettings()
				a.SetNotice("info", "通用设置已保存 / General settings saved")
			})
			ui.Button(func() string { return a.T("settings.importElectron") }).OnClick(func() {
				a.ImportFromElectron()
			})
		})
	})
}

func (a *AppState) settingsModelTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(4)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
			ui.For(a.Profiles, func(p store.ModelProfile) string { return p.ID }, func(p store.ModelProfile) {
				pid := p.ID
				active := ui.NewMemo(func() bool { return a.SelectedProfID.Get() == pid })
				ui.Button(p.Name).Style(
					s.When(active, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
				).OnClick(func() { a.SelectProfile(pid) })
			})
			ui.Button(func() string { return a.T("settings.newProfile") }).OnClick(func() { a.NewProfile() })
		})

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.profileName") }).Style(s.Width(130))
			ui.TextInput(a.ProfName).Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.format") }).Style(s.Width(130))
			ui.SelectNamed(a.ProfFormat, []string{string(core.FormatOpenAI), string(core.FormatAnthropic)}, func(v string) string {
				if v == string(core.FormatAnthropic) {
					return "Anthropic"
				}
				return "OpenAI Compatible"
			})
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.baseUrl") }).Style(s.Width(130))
			ui.TextInput(a.ProfBaseURL).Placeholder("https://api.deepseek.com/v1").Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.model") }).Style(s.Width(130))
			ui.TextInput(a.ProfModel).Placeholder("deepseek-chat").Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text("API Key").Style(s.Width(130))
			ui.TextInput(a.ProfAPIKey).Password(true).Placeholder(func() string {
				if a.ProfHasKey.Get() {
					return a.T("settings.apiKeySet")
				}
				return a.T("settings.apiKey")
			}).Style(s.Grow(1))
		})

		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.PrimaryButton(func() string { return a.T("settings.saveProfile") }).OnClick(func() { a.SaveCurrentProfileForm() })
			ui.Button(func() string { return a.T("settings.testConn") }).OnClick(func() { a.TestCurrentProfile() })
			ui.Button(func() string { return a.T("settings.deleteProfile") }).OnClick(func() { a.DeleteSelectedProfile() })
			ui.Text(a.ProfTestMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (a *AppState) settingsPromptsTab() {
	ui.Row().Style(s.Width(s.Fill), s.Height(370), s.Gap(10)).Children(func() {
		ui.ScrollView().Style(s.Width(180), s.Height(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6), s.Padding(6)).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.For(a.StyleItems, func(it store.StyleItem) string { return it.ID }, func(it store.StyleItem) {
					id := it.ID
					sel := ui.NewMemo(func() bool { return a.SelectedStyleID.Get() == id })
					ui.Box().Style(
						s.Width(s.Fill),
						s.PaddingX(8),
						s.PaddingY(6),
						s.Radius(5),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						s.When(sel, s.Background(s.Palette.Selection)),
					).OnClick(func() { a.loadSelectedStyleForm(id) }).Children(func() {
						ui.Text(it.Name).Style(s.FontSize(12.5))
					})
				})
			})
		})

		ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Gap(8)).Children(func() {
			isLocked := ui.NewMemo(func() bool { return a.SelectedStyleID.Get() == "protocol" })
			ui.TextArea(a.StyleEditText).ReadOnly(isLocked).Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.Padding(10),
				s.Background(func() s.Color { return TokensFor(a.DarkMode.Get()).EditorBg }),
			)
			ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button(func() string { return a.T("settings.promptReset") }).Disabled(isLocked).OnClick(func() { a.ResetSelectedStyle() })
				ui.PrimaryButton(func() string { return a.T("settings.promptSave") }).Disabled(isLocked).OnClick(func() { a.SaveSelectedStyleEdit() })
			})
		})
	})
}

func (a *AppState) settingsSpeechTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(4)).Children(func() {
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
					s.When(active, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
				).OnClick(func() { a.ApplySpeechPreset(presetID) })
			}
		})

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.baseUrl") }).Style(s.Width(130))
			ui.TextInput(a.SpeechBaseURL).Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.model") }).Style(s.Width(130))
			ui.TextInput(a.SpeechModel).Style(s.Grow(1))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechApiType") }).Style(s.Width(130))
			ui.SelectNamed(a.SpeechAPIType, []string{"transcriptions", "chat-audio"}, func(v string) string {
				if v == "chat-audio" {
					return "Chat Audio (/chat/completions)"
				}
				return "Transcriptions (/audio/transcriptions)"
			})
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T("settings.speechLang") }).Style(s.Width(130))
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
			ui.Text(func() string { return a.T("settings.speechKey") }).Style(s.Width(130))
			ui.TextInput(a.SpeechAPIKey).Password(true).Placeholder(func() string {
				if a.SpeechHasKey.Get() {
					return a.T("settings.apiKeySet")
				}
				return a.T("settings.apiKey")
			}).Style(s.Grow(1))
		})

		ui.Row().Style(s.Justify(s.End)).Children(func() {
			ui.PrimaryButton(func() string { return a.T("settings.saveSpeech") }).OnClick(func() { a.SaveSpeechForm() })
		})
	})
}

func (a *AppState) settingsHistoryTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			ui.Button(func() string { return a.T("settings.historyClear") }).OnClick(func() {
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
			).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
					ui.Text(sn.Preview).Style(s.FontSize(12.5), s.SingleLine(true), s.Ellipsis("…"))
					ui.Text(fmt.Sprintf("%s · %d files · %d corpora", ts, len(draftCopy.Files), len(draftCopy.Corpora))).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
				ui.Button(func() string { return a.T("settings.historyRestore") }).OnClick(func() {
					a.loadDraftIntoSignals(draftCopy)
					a.ShowSettings.Set(false)
					a.PersistDraft()
				})
			})
		})
	})
}

func (a *AppState) settingsAboutTab() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(8)).Children(func() {
		ui.Text("序 · Preface Go  v0.5.0").Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.Text(func() string { return a.T("settings.aboutDesc") }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Text("Data directory: " + a.Store.Dir()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Text("Engine: Go + MyGo Native UI (Zero WebView · Zero CGO · GPU Rendered)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}
