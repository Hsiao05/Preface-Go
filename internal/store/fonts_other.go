//go:build !windows

package store

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// ListSystemFonts returns deduplicated, sorted font family names installed on macOS/Linux (zero CGO).
func ListSystemFonts() []string {
	seen := make(map[string]struct{}, 128)
	if out, err := exec.Command("fc-list", ":", "family").Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			for _, part := range strings.Split(line, ",") {
				fam := strings.TrimSpace(part)
				if fam != "" && !strings.HasPrefix(fam, ".") {
					seen[fam] = struct{}{}
				}
			}
		}
	}
	if len(seen) == 0 {
		home, _ := os.UserHomeDir()
		dirs := []string{
			"/System/Library/Fonts",
			"/Library/Fonts",
			filepath.Join(home, "Library", "Fonts"),
			"/usr/share/fonts",
			filepath.Join(home, ".local", "share", "fonts"),
		}
		for _, d := range dirs {
			entries, err := os.ReadDir(d)
			if err != nil {
				continue
			}
			for _, ent := range entries {
				if ent.IsDir() {
					continue
				}
				ext := strings.ToLower(filepath.Ext(ent.Name()))
				if ext == ".ttf" || ext == ".otf" || ext == ".ttc" {
					base := strings.TrimSuffix(ent.Name(), filepath.Ext(ent.Name()))
					base = strings.TrimSpace(strings.Split(base, "-")[0])
					if base != "" && !strings.HasPrefix(base, ".") {
						seen[base] = struct{}{}
					}
				}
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
