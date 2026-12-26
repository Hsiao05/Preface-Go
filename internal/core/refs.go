package core

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	refRegexp      = regexp.MustCompile(`@[FC]\d+`)
	validRefRegexp = regexp.MustCompile(`^@[FC]\d+$`)
)

// RefSpan marks an @F1/@C1 reference in rune offsets (directly usable by MyGo ui.TextRange).
type RefSpan struct {
	Start int
	End   int
	Ref   string // includes leading '@'
	ID    string // without '@'
}

// FindRefs returns unique @F/@C references in order of first appearance.
func FindRefs(text string) []string {
	matches := refRegexp.FindAllString(text, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if _, ok := seen[m]; !ok {
			seen[m] = struct{}{}
			out = append(out, m)
		}
	}
	return out
}

// CountRef counts occurrences of an exact @F1/@C1 reference (so @F1 never matches @F12).
func CountRef(text, id string) int {
	if id == "" {
		return 0
	}
	count := 0
	idx := 0
	for {
		pos := strings.Index(text[idx:], id)
		if pos < 0 {
			break
		}
		end := idx + pos + len(id)
		if end >= len(text) || text[end] < '0' || text[end] > '9' {
			count++
		}
		idx = idx + pos + len(id)
	}
	return count
}

// IsValidRef checks whether id matches ^@[FC]\d+$.
func IsValidRef(id string) bool {
	return validRefRegexp.MatchString(id)
}

// FindRefRuneRanges returns every @F/@C reference with rune Start/End offsets for ui.TextRange.
func FindRefRuneRanges(text string) []RefSpan {
	locs := refRegexp.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return nil
	}
	out := make([]RefSpan, 0, len(locs))
	bytePos := 0
	runePos := 0
	for _, loc := range locs {
		runePos += utf8.RuneCountInString(text[bytePos:loc[0]])
		start := runePos
		ref := text[loc[0]:loc[1]]
		runeLen := utf8.RuneCountInString(ref)
		runePos += runeLen
		bytePos = loc[1]
		out = append(out, RefSpan{
			Start: start,
			End:   start + runeLen,
			Ref:   ref,
			ID:    strings.TrimPrefix(ref, "@"),
		})
	}
	return out
}

// AllocationInput provides existing resources and intent text for ID allocation.
type AllocationInput struct {
	Files        []FileResource
	Corpora      []CorpusResource
	IntentText   string
	NextFileNo   int
	NextCorpusNo int
}

// Allocation holds newly allocated IDs and updated sequence counters.
type Allocation struct {
	FileIDs      []string
	CorpusIDs    []string
	NextFileNo   int
	NextCorpusNo int
}

func findFreeNumber(prefix byte, used, referenced map[string]struct{}, floor int) int {
	if floor < 1 {
		floor = 1
	}
	limit := floor + 10000
	for n := 1; n <= limit; n++ {
		cand := fmt.Sprintf("%c%d", prefix, n)
		if _, ok := used[cand]; ok {
			continue
		}
		if _, ok := referenced[cand]; ok {
			continue
		}
		return n
	}
	return floor
}

// AllocateIDs allocates count IDs of kind ("file" or "corpus"), reusing any ID that is
// neither present in the resource list nor referenced in IntentText.
func AllocateIDs(input AllocationInput, kind string, count int) Allocation {
	usedFiles := make(map[string]struct{}, len(input.Files)+count)
	for _, f := range input.Files {
		usedFiles[f.ID] = struct{}{}
	}
	usedCorpora := make(map[string]struct{}, len(input.Corpora)+count)
	for _, c := range input.Corpora {
		usedCorpora[c.ID] = struct{}{}
	}
	referenced := make(map[string]struct{})
	for _, r := range FindRefs(input.IntentText) {
		referenced[strings.TrimPrefix(r, "@")] = struct{}{}
	}

	var fileIDs []string
	var corpusIDs []string

	if kind == "file" {
		fileIDs = make([]string, 0, count)
		for i := 0; i < count; i++ {
			n := findFreeNumber('F', usedFiles, referenced, input.NextFileNo)
			id := fmt.Sprintf("F%d", n)
			fileIDs = append(fileIDs, id)
			usedFiles[id] = struct{}{}
		}
	} else {
		corpusIDs = make([]string, 0, count)
		for i := 0; i < count; i++ {
			n := findFreeNumber('C', usedCorpora, referenced, input.NextCorpusNo)
			id := fmt.Sprintf("C%d", n)
			corpusIDs = append(corpusIDs, id)
			usedCorpora[id] = struct{}{}
		}
	}

	maxFile := 0
	for id := range usedFiles {
		if n := parseNum(id, 'F'); n > maxFile {
			maxFile = n
		}
	}
	for id := range referenced {
		if n := parseNum(id, 'F'); n > maxFile {
			maxFile = n
		}
	}
	maxCorpus := 0
	for id := range usedCorpora {
		if n := parseNum(id, 'C'); n > maxCorpus {
			maxCorpus = n
		}
	}
	for id := range referenced {
		if n := parseNum(id, 'C'); n > maxCorpus {
			maxCorpus = n
		}
	}

	nextFile := maxFile + 1
	if input.NextFileNo > nextFile {
		nextFile = input.NextFileNo
	}
	nextCorpus := maxCorpus + 1
	if input.NextCorpusNo > nextCorpus {
		nextCorpus = input.NextCorpusNo
	}

	return Allocation{
		FileIDs:      fileIDs,
		CorpusIDs:    corpusIDs,
		NextFileNo:   nextFile,
		NextCorpusNo: nextCorpus,
	}
}

// AllocateOneID allocates a single file or corpus ID.
func AllocateOneID(input AllocationInput, kind string) (id string, nextFileNo int, nextCorpusNo int) {
	alloc := AllocateIDs(input, kind, 1)
	if kind == "file" {
		return alloc.FileIDs[0], alloc.NextFileNo, alloc.NextCorpusNo
	}
	return alloc.CorpusIDs[0], alloc.NextFileNo, alloc.NextCorpusNo
}

func parseNum(id string, prefix byte) int {
	if len(id) < 2 || id[0] != prefix {
		return 0
	}
	n, err := strconv.Atoi(id[1:])
	if err != nil {
		return 0
	}
	return n
}

// RefCheckResult reports missing and unknown @refs after optimization.
type RefCheckResult struct {
	OK            bool
	Missing       []string
	Unknown       []string
	RemedyMessage string
}

// ValidateRefs checks that every source @ref is preserved and no unknown @ref was fabricated.
func ValidateRefs(source, result string, files []FileResource, corpora []CorpusResource) RefCheckResult {
	known := make(map[string]struct{}, len(files)+len(corpora))
	for _, f := range files {
		known[f.ID] = struct{}{}
	}
	for _, c := range corpora {
		known[c.ID] = struct{}{}
	}

	sourceRefs := FindRefs(source)
	resultRefs := FindRefs(result)
	resultSet := make(map[string]struct{}, len(resultRefs))
	for _, r := range resultRefs {
		resultSet[r] = struct{}{}
	}

	var missing []string
	for _, r := range sourceRefs {
		if _, ok := resultSet[r]; !ok {
			missing = append(missing, r)
		}
	}
	var unknown []string
	for _, r := range resultRefs {
		if _, ok := known[strings.TrimPrefix(r, "@")]; !ok {
			unknown = append(unknown, r)
		}
	}

	if len(missing) == 0 && len(unknown) == 0 {
		return RefCheckResult{OK: true}
	}

	var parts []string
	if len(missing) > 0 {
		parts = append(parts, "结果中缺少 "+strings.Join(missing, "、"))
	}
	if len(unknown) > 0 {
		parts = append(parts, "结果中出现了不存在的 "+strings.Join(unknown, "、"))
	}
	return RefCheckResult{
		OK:            false,
		Missing:       missing,
		Unknown:       unknown,
		RemedyMessage: strings.Join(parts, "，") + "。请修正后重新输出【结果】。",
	}
}
