package i18n

import "strings"

// Catalog stores bilingual UI strings (zh default, en switchable).
var catalog = map[string][2]string{
	// App & TopBar
	"app.title":          {"序 · Preface", "Preface"},
	"top.model":          {"模型", "Model"},
	"top.target":         {"目标", "Target"},
	"top.target.local":   {"本地 Agent", "Local Agent"},
	"top.target.web":     {"网页聊天/Work", "Web Chat / Work"},
	"top.mode":           {"模式", "Mode"},
	"top.mode.auto":      {"自动", "Auto"},
	"top.mode.simple":    {"简单", "Simple"},
	"top.mode.markdown":  {"Markdown", "Markdown"},
	"top.style":          {"风格", "Style"},
	"top.reply":          {"回复", "Reply"},
	"top.reply.none":     {"不指定", "Any"},
	"top.reply.markdown": {"Markdown", "Markdown"},
	"top.reply.plain":    {"纯文本", "Plain"},
	"top.promptLib":      {"Prompt 库", "Prompts"},
	"top.settings":       {"设置", "Settings"},
	"top.pin":            {"置顶", "Pin"},
	"top.clear":          {"清空", "Clear"},
	"top.undoClear":      {"撤销清空", "Undo Clear"},
	"top.undoClearSec":   {"撤销 ({sec}s)", "Undo ({sec}s)"},
	"top.noModel":        {"未配置", "Not configured"},

	// Resource Bar
	"res.addFile":        {"上传文件", "Add Files"},
	"res.addCorpus":      {"粘贴语料", "Paste Corpus"},
	"res.emptyHint":      {"拖入文件（窗口任意位置或编辑框内）或粘贴语料，在原文中输入 @ 引用资料", "Drop files anywhere (including inside the editor) or paste corpus, then type @ to reference"},
	"res.untitledCorpus": {"未命名语料", "Untitled corpus"},
	"res.readonly":       {"只读", "RO"},
	"res.editable":       {"可改", "RW"},
	"res.transcribe":     {"转录音频", "Transcribe Audio"},
	"res.insertRef":      {"插入引用", "Insert @ref"},

	// Editor Tabs & Placeholders
	"tab.intent":            {"原文", "Original"},
	"tab.result":            {"优化结果", "Result"},
	"tab.preview":           {"预览", "Preview"},
	"editor.placeholder":    {"写下你想交给 AI Agent 的需求… 输入 @ 可随时引用资料，也可直接拖入文件", "Describe what you want the AI Agent to do… Type @ anywhere to cite resources, or drop files here"},
	"result.placeholder":    {"点击下方「优化提示词」生成结果，也可直接编辑", "Click Optimize below to generate a prompt, or edit directly"},
	"result.stale":          {"原文或资料已变化，当前结果可能已过期", "Original text or resources changed; result may be stale"},
	"result.editRaw":        {"编辑源码", "Edit"},
	"result.previewMd":      {"预览排版", "Preview"},
	"result.switchSimple":   {"改用简单模式", "Switch to Simple"},
	"result.switchMarkdown": {"改用 Markdown", "Switch to Markdown"},
	"result.revert":         {"放弃结果", "Discard"},
	"editor.translateTo":    {"翻译成{lang}", "Translate to {lang}"},

	// Bottom Bar Actions
	"action.optimize":   {"优化提示词", "Optimize"},
	"action.tidy":       {"整理碎碎念", "Tidy"},
	"action.expression": {"优化表达", "Polish"},
	"action.translate":  {"翻译", "Translate"},
	"action.copy":       {"复制提示词", "Copy Prompt"},
	"action.copied":     {"已复制", "Copied"},
	"action.cancel":     {"取消", "Cancel"},
	"action.mic":        {"语音", "Voice"},
	"action.micStop":    {"停止", "Stop"},
	"action.recording":  {"录音中…", "Recording…"},
	"action.working":    {"处理中…", "Working…"},
	"action.analyzing":  {"正在分析需求…", "Analyzing…"},
	"action.streaming":  {"正在生成结果…", "Generating…"},

	// Clarify Panel
	"clarify.title":          {"需要确认几个细节", "A few quick clarifications"},
	"clarify.intent":         {"理解的意图：", "Understood intent: "},
	"clarify.correctBtn":     {"更正意图", "Correct Intent"},
	"clarify.correction":     {"写下你真正的意图…", "Describe your actual intent…"},
	"clarify.delegate":       {"交给 AI 判断", "Let AI decide"},
	"clarify.custom":         {"写下自己的答案", "Write my own answer"},
	"clarify.customPh":       {"输入你的回答…", "Type your answer…"},
	"clarify.submit":         {"继续生成", "Continue"},
	"clarify.skip":           {"跳过，直接优化", "Skip & Optimize"},
	"clarify.close":          {"取消", "Cancel"},
	"clarify.unansweredHint": {"未作答的问题会忽略", "Unanswered items are ignored"},

	// Prompt Library & Context Bar
	"plib.title":         {"我的 Prompt 库", "My Prompt Library"},
	"plib.new":           {"新建 Prompt", "New Prompt"},
	"plib.search":        {"搜索标题或正文…", "Search title or content…"},
	"plib.name":          {"标题", "Title"},
	"plib.content":       {"提示词正文", "Prompt Content"},
	"plib.aiTitle":       {"AI 起标题", "AI Title"},
	"plib.useRef":        {"本轮参考", "Use as Reference"},
	"plib.useTemplate":   {"套用模板", "Use as Template"},
	"plib.save":          {"保存", "Save"},
	"plib.delete":        {"删除", "Delete"},
	"plib.close":         {"关闭", "Close"},
	"plib.modeRef":       {"参考结构和表达", "Reference"},
	"plib.modeTemplate":  {"完整模板套用", "Full Template"},
	"plib.clearSelected": {"取消选用", "Clear"},
	"plib.empty":         {"还没有保存的 Prompt，点击「新建 Prompt」添加一条", "No saved prompts yet. Click New Prompt to add one."},

	// Corpus Dialog
	"corpus.addTitle":  {"粘贴语料", "Paste Corpus"},
	"corpus.editTitle": {"编辑语料", "Edit Corpus"},
	"corpus.title":     {"标题（可留空，优化时自动起名）", "Title (optional; auto-named during optimize)"},
	"corpus.content":   {"语料正文", "Corpus Content"},
	"corpus.aiTitle":   {"AI 起标题", "AI Title"},
	"corpus.save":      {"保存", "Save"},
	"corpus.cancel":    {"取消", "Cancel"},
	"corpus.delete":    {"删除语料", "Delete"},

	// File Edit Dialog
	"file.editTitle":  {"文件资料详情", "File Resource Details"},
	"file.path":       {"路径", "Path"},
	"file.note":       {"用途备注", "Usage Note"},
	"file.permission": {"权限", "Permission"},
	"file.editable":   {"可修改", "Editable"},
	"file.readonly":   {"只读", "Read-only"},
	"file.openFolder": {"打开所在文件夹", "Reveal in Folder"},
	"file.transcribe": {"转录此音频", "Transcribe Audio"},

	// Audio Transcribe Dialog
	"audio.title":        {"音频文件转录", "Transcribe Audio File"},
	"audio.start":        {"开始转录", "Start Transcription"},
	"audio.asCorpus":     {"存为语料", "Save as Corpus"},
	"audio.append":       {"追加到原文", "Append to Original"},
	"audio.transcribing": {"正在转录音频…", "Transcribing audio…"},

	// Copy Issues & Protected Replace & Uploads
	"copy.issuesTitle":       {"复制前检查", "Pre-copy Check"},
	"copy.includeAll":        {"全部附带并复制", "Include All & Copy"},
	"copy.skipUnref":         {"跳过未引用并复制", "Skip Unreferenced & Copy"},
	"copy.copyAnyway":        {"仍然复制", "Copy Anyway"},
	"protected.title":        {"检测到保护词变化", "Protected Tokens Changed"},
	"protected.desc":         {"改写结果中的 /命令 或 @引用 与原文不一致，是否仍要替换原文？", "Some /commands or @refs differ from the original text. Replace anyway?"},
	"protected.apply":        {"仍然替换", "Replace Anyway"},
	"protected.keepOriginal": {"保留原文", "Keep Original"},
	"uploads.title":          {"网页端需手动上传的文件", "Files to Upload to Web Agent"},
	"uploads.hint":           {"提示词已复制到剪贴板。你可以直接把下方文件条目拖进浏览器聊天窗口：", "Prompt copied. Drag the files below directly into your browser chat window:"},

	// Settings Dialog
	"settings.title":                {"设置", "Settings"},
	"settings.tab.general":          {"通用", "General"},
	"settings.tab.model":            {"文字模型", "Text Models"},
	"settings.tab.speech":           {"语音模型", "Speech Models"},
	"settings.tab.prompts":          {"提示词与风格", "Prompts & Styles"},
	"settings.tab.history":          {"草稿历史", "History"},
	"settings.tab.about":            {"关于", "About"},
	"settings.language":             {"界面语言", "UI Language"},
	"settings.theme":                {"外观主题", "Appearance"},
	"settings.theme.system":         {"跟随系统", "System"},
	"settings.theme.light":          {"浅色", "Light"},
	"settings.theme.dark":           {"深色", "Dark"},
	"settings.zoom":                 {"界面缩放", "UI Zoom"},
	"settings.font":                 {"界面与编辑字体", "Font Family"},
	"settings.fontSystem":           {"系统默认", "System Default"},
	"settings.fontSize":             {"字号大小", "Font Size"},
	"settings.shortcut":             {"全局快捷键", "Global Shortcut"},
	"settings.shortcutRecording":    {"请按下组合键…（Esc 取消）", "Press key combo… (Esc cancels)"},
	"settings.shortcutRecordHint":   {"点击后直接按下键盘组合键，Esc 取消，Backspace 清除", "Click and press keys directly; Esc cancels, Backspace clears"},
	"settings.shortcutEmpty":        {"未设置（点击录入）", "Not set (click to record)"},
	"settings.autoLaunch":           {"开机自启", "Launch at Login"},
	"settings.alwaysOnTop":          {"窗口置顶", "Always on Top"},
	"settings.transTarget":          {"翻译目标语言", "Translation Target"},
	"settings.transCustom":          {"自定义语言", "Custom language"},
	"settings.transCustomPh":        {"输入目标语言，如 俄语 / Russian", "Enter language, e.g. Russian"},
	"settings.resetDefault":         {"重置成默认", "Reset to default"},
	"settings.modelPreset":          {"服务商预设", "Provider Preset"},
	"settings.maxQuestions":   {"最多提问数", "Max Clarify Questions"},
	"settings.corpusInfo":     {"优化时发送的语料信息", "Corpus Info Sent to Optimizer"},
	"settings.showTokens":     {"显示 Token 用量", "Show Token Usage"},
	"settings.importElectron": {"从旧版 Electron Preface 导入配置", "Import from Electron Preface"},
	"settings.importedOk":     {"已从 Electron Preface 导入配置、草稿与 Prompt 库（API Key 需重新填写一次）", "Imported settings, drafts & Prompt Library from Electron Preface (re-enter API Key once)"},
	"settings.noElectronData": {"未找到旧版 Electron Preface 数据目录", "No Electron Preface data directory found"},
	"settings.profileName":    {"配置名称", "Profile Name"},
	"settings.format":         {"接口格式", "API Format"},
	"settings.baseUrl":        {"Base URL", "Base URL"},
	"settings.model":          {"模型名", "Model"},
	"settings.apiKey":         {"API Key（加密保存在系统凭据库）", "API Key (encrypted in OS keychain)"},
	"settings.apiKeySet":      {"已保存 API Key（留空保持不变）", "API Key saved (leave blank to keep)"},
	"settings.testConn":       {"测试连接", "Test Connection"},
	"settings.saveProfile":    {"保存配置", "Save"},
	"settings.newProfile":     {"新增配置", "Add Profile"},
	"settings.deleteProfile":  {"删除配置", "Delete"},
	"settings.speechPreset":   {"服务商预设", "Provider Preset"},
	"settings.speechApiType":  {"接口类型", "API Type"},
	"settings.speechLang":     {"识别语言", "Language"},
	"settings.speechKey":      {"语音 API Key", "Speech API Key"},
	"settings.saveSpeech":     {"保存语音配置", "Save"},
	"settings.historyEmpty":   {"暂无历史草稿快照", "No draft snapshots yet"},
	"settings.historyRestore": {"恢复", "Restore"},
	"settings.historyClear":   {"清空历史", "Clear History"},
	"settings.autoSaved":      {"已自动保存", "Auto-saved"},
	"settings.styleNew":       {"新建风格", "New Style"},
	"settings.styleDuplicate": {"复制为风格", "Duplicate Style"},
	"settings.styleName":      {"风格名称", "Style Name"},
	"settings.styleSamples":   {"风格样本（每段用单独一行 --- 分隔）", "Style Samples (separate with --- on its own line)"},
	"settings.styleCustomTag": {"自定义", "Custom"},
	"settings.styleLockedTag": {"锁定", "Locked"},
	"settings.styleNewName":   {"自定义风格", "Custom Style"},
	"settings.styleCopySuffix": {"副本", "Copy"},
	"settings.promptReset":    {"恢复默认", "Reset Default"},
	"settings.promptSave":     {"保存修改", "Save Changes"},
	"settings.aboutDesc":      {"序 · Preface Go —— 纯 Go 原生 GPU 界面重构版，低占用、零 WebView、兼容 Windows / macOS / Linux。", "Preface Go — Pure Go GPU-rendered Native UI rewrite: low footprint, zero WebView, Windows / macOS / Linux."},
	"settings.needModel":      {"请先在「设置 → 模型」中配置模型与 API Key", "Please configure a model and API Key in Settings → Models first"},
	"settings.needSpeech":     {"请先在「设置 → 语音」中配置语音服务与 API Key", "Please configure Speech settings and API Key in Settings → Speech first"},
}

// T translates key for lang ("zh" or "en") and replaces {k} placeholders.
func T(lang, key string, params ...string) string {
	pair, ok := catalog[key]
	if !ok {
		return key
	}
	out := pair[0]
	if lang == "en" {
		out = pair[1]
	}
	for i := 0; i+1 < len(params); i += 2 {
		out = strings.ReplaceAll(out, "{"+params[i]+"}", params[i+1])
	}
	return out
}
