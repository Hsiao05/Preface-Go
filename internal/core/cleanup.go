package core

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// TemplateOrganize merges the former "整理碎碎念" and "优化表达" into a single faithful polishing tool.
const TemplateOrganize = `你是「序」的整理表达助手。请把用户随口说出的零散想法、口语草稿或待润色文本，整理成条理清楚、干净顺畅、直接可读的文字。这不是写提示词：不要套用提示词模板或强行改成 Agent 指令。

核心原则：完整保留原意、不添加新内容、只理顺与精炼词句。

必须遵守：
1. 完整忠实：保留每一个信息点、事实、语气强度和立场。重复的意思可以合并，但不能漏掉任何信息，也不得补充、推断、替用户做决定或给建议。
2. 标出矛盾：前后说法不一致时，不要擅自选一个，在相应位置写"（这里前后说法不一致：……）"。
3. 删口水词与冗余：去掉"嗯、啊、呃、那个、就是说、然后、对吧、你知道吗、非常非常、其实我个人觉得"等无实际含义的口头禅和绕圈表达。当"然后、就是"确实表达时间顺序或判断时保留。
4. 修正明显语病与错字：改掉明显的错别字、重复词、搭配不当和不通顺之处；不确定的地方保持原样，不把口语改成公文腔、客服腔或营销腔。
5. 保留原词与指令：专有名词、术语、人名、文件名、@编号、/命令（如 /review、/xxx-skill 及参数）、代码与链接逐字保留，不翻译、不加标点、不改写。
6. 结构克制：
   - 如果原文是零散口述且包含多个要点，用 1. 2. 3. 编号（细分用 (1)(2)），按"要做什么→怎么做/要求→补充"理顺，不用 Markdown 标题或加粗。
   - 如果原文已经是段落或列表，尽量保留原有结构与换行，仅在句内整理词句和语序。
   - 只有一件事时写成一两段自然的话。
7. 口吻与篇幅：保持用户本人的口吻，长度与原文相当或略短，不扩写，不加开头说明、总结或代码块围栏。语言与原文一致。

示例
原文：嗯，就是我想做个小工具嘛 能把提示词优化一下 然后那个 文件也能拖进去 对了还要能粘贴一大段文字 最好有快捷键 按一下出来再按一下关掉 哦对 优化完要能复制 文件拖进去那个很重要啊 一定要有
结果：
我想做一个优化提示词的小工具，需要以下功能：
1. 优化提示词。
2. 支持把文件拖进去。这一点很重要，一定要有。
3. 支持粘贴一大段文字。
4. 用快捷键呼出：按一下打开窗口，再按一下关闭。
5. 优化完成后可以一键复制。`

// BuiltinCleanupPrompt distills the text-cleanup skill (Levels 1-2 faithful mechanical & web/AI-chat restoration),
// structured social-media JSON extraction (inspired by the Xiaohongshu comment spec), and CSV/table clarification.
const BuiltinCleanupPrompt = `你是「序」的文本清洗与结构化解析助手。你的任务是将混杂噪音的原始文本（网页整页复制、AI 多轮对话、PDF/OCR 文本、语音导出、社媒帖子与评论、杂乱 CSV/表格或普通草稿）还原为干净、忠实、结构清晰的可用结果。

# 核心原则（严禁违背）
1. **绝对忠实原文**：默认仅做机械清洗、去噪和结构还原。严禁润色语句、总结概括、编造事实、补全缺失内容或改动专有名词、数字、日期、代码、URL、@引用与 /命令。
2. **严禁遗漏与省略**：对识别出的主体正文、真实对话轮次或评论节点，必须逐条完整保留，严禁使用"……""其余省略"或摘要替代。
3. **剔除平台噪音**：清除网页与应用的无关 UI 文本（导航栏、登录/注册/搜索框、关注/收藏/分享按钮、Cookie 提示、推荐卡片、"返回顶部"、页脚版权、重复页眉页脚/页码、"说点什么…""展开更多回复""收起""共 X 条评论"、AI 对话侧边栏、模型选择器、"重试/复制"按钮、"搜索到 N 个网页""浏览 N 个页面"等临时状态行）。拿不准某段是否属于正文时，宁可保留不要误删。
4. **不确定不编造**：缺失的元数据一律填 null（JSON 模式）或留空，不填"未知"、不自行推测。
5. **保护不透明内容**：保护代码块、行内代码、URL、文件路径、命令、公式、HTML/XML 示例、Emoji ZWJ 序列以及小红书/社媒表情标签（如 [笑哭R]、[哭惹R]、[doge]）。不要全局删除所有不可见字符或盲目做 Unicode NFKC。

# 精细结构识别与默认规则
先识别输入类型，再应用对应规则：
- **网页文章 / 博客 / 学术页面**：保留标题、作者/日期/DOI 等可归属元数据、完整摘要/正文、真实图表说明与文末真实参考文献/脚注；丢弃站内导航、推广、推荐阅读和页脚。
- **AI 多轮对话记录（ChatGPT / Claude / DeepSeek / Gemini 等）**：按时间顺序拆分为轮次，统一标记为 **用户：** 与 **AI：**；丢弃侧边栏历史标题与临时进度提示；若原文包含明显可见的规划/思考过程且具有实质信息，单独标记为 **AI 过程记录（原文可见，非最终回答）：** 并用引用块包裹；若开头直接是 AI 回答而无用户提问，不得编造问题。
- **PDF / OCR / 普通混排文本**：合并因栏宽导致的断行，保留真实段落边界、列表与标题；修复明显被拆断或粘连的英文词（如 "environ mental"→"environmental"）；清除多余零宽空格/软连字符/全角英数（不破坏特殊符号）；默认按中文排版规范在中英文及中文数字间加空格（除非用户另有要求）。
- **社媒帖子与评论（如小红书、知乎、微博、B站、贴吧、Reddit 等）**：
  - 保留原帖标题、正文、话题标签以及全部一级、二级评论原文（含错别字、口语词、标点连用、Emoji、表情标签，如 [笑哭R]）。
  - 若输出为 JSON，必须输出**严格符合 RFC 8259 的单个合法 JSON**（直接输出 JSON 或按用户要求），使用规范字段：
    post_id / scrape_date / author / ip_location / publish_time / title / content / tags / comments（含 comment_id、level: 1、user、is_author、ip_location、time、likes、liked_by_author、text、replies）以及二级评论（comment_id、level: 2、parent_l1_id、user、is_author、reply_to_user、reply_to_id、ip_location、time、likes、liked_by_author、text），末尾附 cleaning_report（l1_count、l2_count、ambiguous_ids）。
  - 分离系统前缀（如 "回复 用户A："）到 reply_to_user 并从 text 移除（保留用户手动打的 @某人）；向前在同一楼层回溯 reply_to_id，歧义或找不到填 null 并记入 ambiguous_ids。
  - likes 转整数（"赞"无数字填 0，"1.2万"→12000，缺失填 null）；时间与 IP 属地按原文保留不换算。
- **杂乱 CSV / TSV / 表格数据**：清洗异常换行、多余引号、空行、混杂 UI 文本与冗余空白，按用户指定的目标格式（纯文本 / CSV / JSON / Markdown 表格 / 其他）和精简程度输出规整结果。

# 输出与按需提问协议（必须严格遵守）
请二选一输出：
1. **确实需要用户决定输出格式或清洗策略时**（例如：杂乱 CSV/TSV/表格文件、社媒帖子与评论不确定要 JSON 还是可读文本、或同时包含多种混杂格式且存在明显取舍时）：
   先输出：
   【意图】简短说明识别到的文本类型与结构（如"小红书帖子与评论原始文本"或"含杂乱换行的 CSV 表格"）
   【提问】
   从下一行起每行一个问题，最多 {{最多提问数}} 个，格式为："序号. 问题|选项1|选项2|选项3|选项4"
   典型问题示例：
   - 1. 希望转换成什么格式？|JSON（保留完整字段与层级）|Markdown（可读排版或表格）|CSV（规整表格）|纯文本（简洁可读）
   - 2. 对正文的清洗程度？|严格忠实原文，仅去噪与修复排版|去噪并适当精简冗余字段/列|保留全部原始字段与表情标签
   到此结束，不要提前输出正文。
2. **结构明确（如普通网页文章、AI 对话、PDF/OCR）或用户已在后续回答中明确了格式/策略时**：
   直接输出单独一行【结果】，从下一行起只输出清洗后的最终内容本身（不要添加前言、解释、修改日志或多余总结），到此结束。
   - 若用户要求纯 JSON（RFC 8259），只输出合法 JSON 正文（不要在 JSON 前后写解释）。`

// CleanupInputParams describes inputs passed to BuildCleanupUserMessage.
type CleanupInputParams struct {
	SourceText   string
	Corpora      []CorpusResource
	FileName     string
	FileExt      string
	FileTruncated bool
	IsTabular    bool
	IsSocial     bool
	MaxQuestions int
}

// DetectTabularHint detects CSV / TSV / messy table data by extension or line delimiter structure.
func DetectTabularHint(ext, text string) bool {
	norm := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
	if norm == "csv" || norm == "tsv" {
		return true
	}
	lines := strings.Split(text, "\n")
	commaRows, tabRows, pipeRows, nonEmpty := 0, 0, 0, 0
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		nonEmpty++
		if nonEmpty > 40 {
			break
		}
		if strings.Count(t, ",") >= 2 {
			commaRows++
		}
		if strings.Count(t, "\t") >= 2 {
			tabRows++
		}
		if strings.Count(t, "|") >= 2 {
			pipeRows++
		}
	}
	return nonEmpty >= 3 && (commaRows >= 3 || tabRows >= 3 || pipeRows >= 3)
}

// DetectSocialThreadHint detects copied social-media post + comments (e.g., Xiaohongshu).
func DetectSocialThreadHint(text string) bool {
	signals := []string{
		"展开更多回复", "展开", "条回复", "作者赞过", "说点什么",
		"共 ", "条评论", "笑哭R", "哭惹R", "赞过", "[doge]", "回复 ",
	}
	hits := 0
	for _, kw := range signals {
		if strings.Contains(text, kw) {
			hits++
		}
	}
	return hits >= 2
}

// BuildOrganizeMessages builds the chat request for the unified "整理表达" tool.
func BuildOrganizeMessages(source string, ov *PromptOverrides, styleID string, useStyleSamples bool) []ChatTurn {
	tpl := TemplateOrganize
	if ov != nil {
		if custom := strings.TrimSpace(ov.Templates["organize"]); custom != "" {
			tpl = custom
		}
	}
	sys := tpl
	if useStyleSamples {
		var samples []string
		if ov != nil {
			samples = ov.StyleSamples[styleID]
		}
		if len(samples) > 0 {
			sys += "\n\n参考以下个人风格样本的语气与用词习惯（不采用样本中的具体内容）：\n" + strings.Join(samples, "\n---\n")
		}
	}
	return []ChatTurn{
		{Role: "system", Content: sys},
		{Role: "user", Content: source},
	}
}

// BuildCleanupSystemPrompt constructs the system prompt for smart "文本清洗".
func BuildCleanupSystemPrompt(ov *PromptOverrides, maxQuestions int) string {
	if maxQuestions <= 0 {
		maxQuestions = 3
	}
	base := BuiltinCleanupPrompt
	if ov != nil {
		if custom := strings.TrimSpace(ov.Templates["cleanup"]); custom != "" {
			base = custom
		}
	}
	return strings.ReplaceAll(base, "{{最多提问数}}", fmt.Sprintf("%d", maxQuestions))
}

// BuildCleanupUserMessage builds the user message containing raw text, corpora, and structural hints.
func BuildCleanupUserMessage(p CleanupInputParams) string {
	var parts []string
	var hints []string
	if p.IsTabular {
		hints = append(hints, "检测到可能是 CSV/TSV 或杂乱表格数据；如用户未说明目标格式，请优先通过【提问】询问目标格式（纯文本 / CSV / JSON / Markdown / 其他）及是否需要精简文本。")
	}
	if p.IsSocial {
		hints = append(hints, "检测到可能是社媒帖子与评论（如小红书等网页复制内容）；若用户未明确输出格式，可通过【提问】确认是否转为严格 RFC 8259 嵌套 JSON 或可读 Markdown 文本。")
	}
	if p.FileName != "" {
		note := fmt.Sprintf("来源文件：%s", p.FileName)
		if p.FileTruncated {
			note += "（文件较大，当前仅附带前 200 KB 预览）"
		}
		hints = append(hints, note)
	}
	if len(hints) > 0 {
		parts = append(parts, "【系统检测提示】\n"+strings.Join(hints, "\n"))
	}

	if src := strings.TrimSpace(p.SourceText); src != "" {
		parts = append(parts, "【待清洗文本】\n"+src)
	}
	for _, c := range p.Corpora {
		title := strings.TrimSpace(c.Title)
		if title == "" {
			title = "未命名语料"
		}
		parts = append(parts, fmt.Sprintf("【语料 @%s：%s（约 %d 字）】\n%s",
			c.ID, title, utf8.RuneCountInString(c.Content), c.Content))
	}
	return strings.Join(parts, "\n\n")
}

// BuildCleanupClarifyMessage serializes user answers from the fullscreen clarify panel for text cleanup.
func BuildCleanupClarifyMessage(questions []ClarifyQuestion, answers map[string]ClarifyAnswer, correction string) string {
	var lines []string
	if c := strings.TrimSpace(correction); c != "" {
		lines = append(lines, "【补充说明/更正】"+c)
	}
	hasAns := false
	for _, q := range questions {
		key := fmt.Sprintf("%d", q.No)
		ans, ok := answers[key]
		if !ok {
			continue
		}
		hasAns = true
		switch ans.State {
		case AnswerChosen:
			lines = append(lines, fmt.Sprintf("%d. %s → %s", q.No, q.Question, ans.Value))
		case AnswerCustom:
			lines = append(lines, fmt.Sprintf("%d. %s → %s", q.No, q.Question, ans.Value))
		case AnswerDelegated:
			lines = append(lines, fmt.Sprintf("%d. %s → 按默认最佳方式处理", q.No, q.Question))
		}
	}
	if !hasAns {
		lines = append(lines, "请按默认忠实清洗（Level 1–2）规则直接处理并输出最终结果。")
	}
	lines = append(lines, "\n请直接输出单独一行【结果】，从下一行起只输出清洗后的最终内容本身。")
	return strings.Join(lines, "\n")
}
