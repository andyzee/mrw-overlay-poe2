package filter

import (
	"os"
	"path/filepath"
)

// The game can reveal its filter directory from its own settings. Remember
// the directory the player selects instead of guessing its Steam install path.
func SelectedDirectory(dataDir string) string {
	raw, err := os.ReadFile(filepath.Join(dataDir, "filter-directory"))
	if err != nil {
		return ""
	}
	dir := string(raw)
	if !filepath.IsAbs(dir) {
		return ""
	}
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir
	}
	return ""
}
