package core

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var slashCandidateRegexp = regexp.MustCompile(`(^|[\s(\[\x60"'（「“‘])/(\p{L}[\p{L}\p{N}_:-]*)`)

// FindSlashCommands finds unique /commands (e.g. /review, /plugin:skill) in order of appearance,
// excluding URLs, dates, Unix paths, HTML closing tags, Markdown links, filenames, and fractions.
func FindSlashCommands(text string) []string {
	matches := slashCandidateRegexp.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))

	for _, m := range matches {
		prefixStart, prefixEnd := m[2], m[3]
		nameStart, nameEnd := m[4], m[5]
		prefix := text[prefixStart:prefixEnd]
		name := text[nameStart:nameEnd]
		slashIdx := prefixEnd

		// Markdown link: [text](/path)
		if prefix == "(" && prefixStart > 0 && text[prefixStart-1] == ']' {
			continue
		}

		after, afterSize := utf8.DecodeRuneInString(text[nameEnd:])
		next, _ := utf8.DecodeRuneInString(text[nameEnd+afterSize:])

		// Unix path segment: /usr/bin
		if after == '/' {
			continue
		}
		// Filename: /review.md
		if after == '.' && unicode.IsLetter(next) {
			continue
		}
		// Protocol-like: /review://
		if after == ':' && next == '/' {
			continue
		}
		_ = slashIdx

		cmd := "/" + name
		if _, ok := seen[cmd]; !ok {
			seen[cmd] = struct{}{}
			out = append(out, cmd)
		}
	}
	return out
}

// MissingCommands returns commands present in source that disappeared from result.
func MissingCommands(source, result string) []string {
	inRes := make(map[string]struct{})
	for _, c := range FindSlashCommands(result) {
		inRes[c] = struct{}{}
	}
	var out []string
	for _, c := range FindSlashCommands(source) {
		if _, ok := inRes[c]; !ok {
			out = append(out, c)
		}
	}
	return out
}

// ExtraCommands returns commands present in result that were not in source.
func ExtraCommands(source, result string) []string {
	inSrc := make(map[string]struct{})
	for _, c := range FindSlashCommands(source) {
		inSrc[c] = struct{}{}
	}
	var out []string
	for _, c := range FindSlashCommands(result) {
		if _, ok := inSrc[c]; !ok {
			out = append(out, c)
		}
	}
	return out
}

// BuildCommandWarning returns a localized notice when /commands differ, or "".
func BuildCommandWarning(source, result, lang string) string {
	missing := MissingCommands(source, result)
	extra := ExtraCommands(source, result)
	if len(missing) == 0 && len(extra) == 0 {
		return ""
	}
	sep := "、"
	if lang == "en" {
		sep = ", "
	}
	var parts []string
	if len(missing) > 0 {
		if lang == "en" {
			parts = append(parts, "Missing /commands from original: "+strings.Join(missing, sep))
		} else {
			parts = append(parts, "结果里漏掉了原文的命令："+strings.Join(missing, sep))
		}
	}
	if len(extra) > 0 {
		if lang == "en" {
			parts = append(parts, "Unexpected /commands added: "+strings.Join(extra, sep))
		} else {
			parts = append(parts, "结果里多出了原文没有的命令："+strings.Join(extra, sep))
		}
	}
	return strings.Join(parts, " ")
}

// ProtectedTokenIssue describes a mismatch in /commands or @refs after tidy/expression/translate.
type ProtectedTokenIssue struct {
	Kind   string // missing-command | extra-command | missing-ref | extra-ref
	Tokens []string
}

// FindProtectedTokenIssues compares /commands and @refs between source and result.
func FindProtectedTokenIssues(source, result string) []ProtectedTokenIssue {
	var issues []ProtectedTokenIssue
	if missing := MissingCommands(source, result); len(missing) > 0 {
		issues = append(issues, ProtectedTokenIssue{Kind: "missing-command", Tokens: missing})
	}
	if extra := ExtraCommands(source, result); len(extra) > 0 {
		issues = append(issues, ProtectedTokenIssue{Kind: "extra-command", Tokens: extra})
	}

	srcRefs := FindRefs(source)
	resRefs := FindRefs(result)
	srcSet := make(map[string]struct{}, len(srcRefs))
	resSet := make(map[string]struct{}, len(resRefs))
	for _, r := range srcRefs {
		srcSet[r] = struct{}{}
	}
	for _, r := range resRefs {
		resSet[r] = struct{}{}
	}

	var missingRefs []string
	for _, r := range srcRefs {
		if _, ok := resSet[r]; !ok {
			missingRefs = append(missingRefs, r)
		}
	}
	if len(missingRefs) > 0 {
		issues = append(issues, ProtectedTokenIssue{Kind: "missing-ref", Tokens: missingRefs})
	}

	var extraRefs []string
	for _, r := range resRefs {
		if _, ok := srcSet[r]; !ok {
			extraRefs = append(extraRefs, r)
		}
	}
	if len(extraRefs) > 0 {
		issues = append(issues, ProtectedTokenIssue{Kind: "extra-ref", Tokens: extraRefs})
	}

	return issues
}
