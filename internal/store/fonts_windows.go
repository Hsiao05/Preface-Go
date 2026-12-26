//go:build windows

package store

import (
	"regexp"
	"sort"
	"strings"

	"golang.org/x/sys/windows/registry"
)

var winFontSuffixRe = regexp.MustCompile(`\s*\((TrueType|OpenType|All res|VGA res|Plotter|Type 1)\)\s*$`)

// ListSystemFonts returns deduplicated, sorted font family names installed on Windows (zero CGO).
func ListSystemFonts() []string {
	seen := make(map[string]struct{}, 128)
	roots := []struct {
		key  registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`},
		{registry.CURRENT_USER, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`},
	}
	for _, r := range roots {
		k, err := registry.OpenKey(r.key, r.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		names, err := k.ReadValueNames(-1)
		_ = k.Close()
		if err != nil {
			continue
		}
		for _, raw := range names {
			cleaned := strings.TrimSpace(winFontSuffixRe.ReplaceAllString(raw, ""))
			// Handle TTC collections like "Microsoft YaHei & Microsoft YaHei UI"
			for _, part := range strings.Split(cleaned, "&") {
				fam := strings.TrimSpace(part)
				if fam == "" || strings.HasPrefix(fam, "@") {
					continue
				}
				seen[fam] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for fam := range seen {
		out = append(out, fam)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})
	return out
}
