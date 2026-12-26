package core

import (
	"regexp"
	"strconv"
	"strings"
)

// ParsedReply is the structured output parsed from Preface's line protocol.
type ParsedReply struct {
	Intent    string
	Mode      ResolvedMode
	Titles    map[string]string
	Result    string
	HasResult bool
	Questions []ClarifyQuestion
	FellBack  bool
}

var (
	infoTagRegexp     = regexp.MustCompile(`^\s*【(意图|模式|标题|结果|提问)】\s*(.*)$`)
	titleLineRegexp   = regexp.MustCompile(`^\s*(C\d+)\s*[=＝]\s*(.+?)\s*$`)
	questionRegexp    = regexp.MustCompile(`^\s*(\d+)\s*[.、．]\s*(.+)$`)
	codeFenceRegexp   = regexp.MustCompile("(?s)^```[a-zA-Z]*\\n(.*?)\\n?```$")
	outerFenceRegexp  = regexp.MustCompile("(?s)^```[^\\n]*\\n(.*?)\\n```$")
	tableSepRegexp    = regexp.MustCompile(`^\s*\|?[\s:|-]*-[\s:|-]*\|?\s*$`)
	headingRegexp     = regexp.MustCompile(`^\s{0,3}#{1,6}\s+`)
	bulletRegexp      = regexp.MustCompile(`^(\s*)[-*+]\s+`)
	boldRegexp        = regexp.MustCompile(`\*\*(.+?)\*\*`)
	preambleStartRe   = regexp.MustCompile(`^(以下是|下面是|这是|根据你的要求|已按|按照你的要求)`)
)

func infoTagOf(line string) (tag, rest string, ok bool) {
	m := infoTagRegexp.FindStringSubmatch(line)
	if len(m) != 3 {
		return "", "", false
	}
	return m[1], m[2], true
}

func parseModeText(text string) ResolvedMode {
	t := strings.ToLower(strings.TrimSpace(text))
	if strings.Contains(t, "markdown") {
		return ResolvedMarkdown
	}
	if strings.Contains(t, "简单") || strings.Contains(t, "simple") {
		return ResolvedSimple
	}
	return ""
}

func parseQuestionLine(line string) (ClarifyQuestion, bool) {
	m := questionRegexp.FindStringSubmatch(line)
	if len(m) != 3 {
		return ClarifyQuestion{}, false
	}
	no, err := strconv.Atoi(m[1])
	if err != nil {
		return ClarifyQuestion{}, false
	}
	parts := strings.Split(m[2], "|")
	q := strings.TrimSpace(parts[0])
	var opts []string
	for _, p := range parts[1:] {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			opts = append(opts, trimmed)
		}
	}
	if len(opts) < 2 {
		return ClarifyQuestion{}, false
	}
	return ClarifyQuestion{No: no, Question: q, Options: opts}, true
}

func stripCodeFence(text string) string {
	m := codeFenceRegexp.FindStringSubmatch(text)
	if len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	return text
}

// ParseReply parses Preface's line protocol with tolerant fallback.
func ParseReply(raw string) ParsedReply {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(raw, "\n")

	out := ParsedReply{
		Titles: make(map[string]string),
	}

	resultIdx := -1
	questionIdx := -1
	for i, line := range lines {
		tag, _, ok := infoTagOf(line)
		if !ok {
			continue
		}
		if tag == "结果" && resultIdx == -1 {
			resultIdx = i
			break
		}
		if tag == "提问" && questionIdx == -1 {
			questionIdx = i
			break
		}
	}

	boundary := len(lines)
	if resultIdx >= 0 {
		boundary = resultIdx
	} else if questionIdx >= 0 {
		boundary = questionIdx
	}

	for i := 0; i < boundary; i++ {
		tag, rest, ok := infoTagOf(lines[i])
		if !ok {
			continue
		}
		switch tag {
		case "意图":
			if v := strings.TrimSpace(rest); v != "" {
				out.Intent = v
			}
		case "模式":
			out.Mode = parseModeText(rest)
		case "标题":
			if m := titleLineRegexp.FindStringSubmatch(rest); len(m) == 3 {
				out.Titles[m[1]] = m[2]
			}
		}
	}

	if resultIdx >= 0 {
		_, firstLine, _ := infoTagOf(lines[resultIdx])
		bodyLines := append([]string{firstLine}, lines[resultIdx+1:]...)
		body := strings.TrimSpace(strings.Join(bodyLines, "\n"))
		out.Result = stripCodeFence(body)
		out.HasResult = true
		return out
	}

	if questionIdx >= 0 {
		_, firstLine, _ := infoTagOf(lines[questionIdx])
		restLines := append([]string{firstLine}, lines[questionIdx+1:]...)
		for _, l := range restLines {
			if strings.TrimSpace(l) == "" {
				continue
			}
			if q, ok := parseQuestionLine(l); ok {
				out.Questions = append(out.Questions, q)
			}
		}
		if len(out.Questions) == 0 {
			out.FellBack = true
		}
		return out
	}

	// Fallback: neither 【结果】 nor 【提问】 appeared.
	var remaining []string
	for _, line := range lines {
		if _, _, ok := infoTagOf(line); !ok {
			remaining = append(remaining, line)
		}
	}
	joined := strings.TrimSpace(strings.Join(remaining, "\n"))
	out.FellBack = true
	if joined != "" {
		out.Result = stripCodeFence(joined)
		out.HasResult = true
	}
	return out
}

// DetectStreamPhase returns "analyzing", "result", or "questions" for live streaming UI.
func DetectStreamPhase(accumulated string) string {
	for _, line := range strings.Split(strings.ReplaceAll(accumulated, "\r\n", "\n"), "\n") {
		tag, _, ok := infoTagOf(line)
		if !ok {
			continue
		}
		if tag == "结果" {
			return "result"
		}
		if tag == "提问" {
			return "questions"
		}
	}
	return "analyzing"
}

// ExtractStreamResult returns the streaming body after 【结果】.
func ExtractStreamResult(accumulated string) string {
	lines := strings.Split(strings.ReplaceAll(accumulated, "\r\n", "\n"), "\n")
	for i, line := range lines {
		tag, firstLine, ok := infoTagOf(line)
		if ok && tag == "结果" {
			bodyLines := append([]string{firstLine}, lines[i+1:]...)
			return strings.TrimLeft(strings.Join(bodyLines, "\n"), "\n")
		}
	}
	return ""
}

// StripMarkdown removes residual Markdown symbols for simple mode fallback.
func StripMarkdown(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if tableSepRegexp.MatchString(line) && strings.Contains(line, "-") && strings.Contains(line, "|") {
			continue
		}
		r := headingRegexp.ReplaceAllString(line, "")
		r = bulletRegexp.ReplaceAllString(r, "$1")
		r = boldRegexp.ReplaceAllString(r, "$1")
		out = append(out, r)
	}
	return strings.Join(out, "\n")
}

// StripOuterCodeFence unwraps a single outer ``` fence while keeping internal Markdown intact.
func StripOuterCodeFence(text string) string {
	trimmed := strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if m := outerFenceRegexp.FindStringSubmatch(trimmed); len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	return trimmed
}

// StripPreamble removes outer code fence and common Chinese preamble first lines.
func StripPreamble(text string) string {
	res := strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	res = stripCodeFence(res)
	lines := strings.Split(res, "\n")
	if len(lines) > 1 {
		first := strings.TrimSpace(lines[0])
		if preambleStartRe.MatchString(first) && len([]rune(first)) < 40 && strings.HasSuffix(first, "：") {
			lines = lines[1:]
			for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
				lines = lines[1:]
			}
			res = strings.Join(lines, "\n")
		}
	}
	return strings.TrimSpace(res)
}

// CleanResultText applies Preface's unified cleanup: preserves Markdown & text verbatim in template mode.
func CleanResultText(text string, mode ResolvedMode, isTemplate bool) string {
	if isTemplate {
		return strings.TrimSpace(text)
	}
	body := StripPreamble(text)
	if mode == ResolvedSimple {
		return StripMarkdown(body)
	}
	return body
}
