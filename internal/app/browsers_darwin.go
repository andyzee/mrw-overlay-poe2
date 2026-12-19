package app

import (
	"os"
	"path/filepath"
)

func (s *AppService) ChromiumBrowsers() []ChromiumBrowser {
	browsers := []ChromiumBrowser{}
	home, _ := os.UserHomeDir()
	for _, spec := range []struct{ id, name, bundle, exe, page string }{
		{"chrome", "Google Chrome", "Google Chrome", "Google Chrome", "chrome://extensions"},
		{"edge", "Microsoft Edge", "Microsoft Edge", "Microsoft Edge", "edge://extensions"},
		{"brave", "Brave", "Brave Browser", "Brave Browser", "brave://extensions"},
		{"vivaldi", "Vivaldi", "Vivaldi", "Vivaldi", "vivaldi://extensions"},
	} {
		for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
			exe := filepath.Join(dir, spec.bundle+".app", "Contents", "MacOS", spec.exe)
			if info, err := os.Stat(exe); err == nil && info.Mode().IsRegular() {
				browsers = append(browsers, ChromiumBrowser{ID: spec.id, Name: spec.name, Page: spec.page, exe: exe})
				break
			}
		}
	}
	return browsers
}
