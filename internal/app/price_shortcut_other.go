//go:build !darwin

package app

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"

	"poe2filter/internal/overlay"
)

func (*AppService) startMacGameTools(context.Context)       {}
func macPointerScreen(*application.App) *application.Screen { return nil }

func (s *AppService) withInteractivePage(pg *page, show func()) { s.pages.with(pg, show) }

func speedrunGameRunning() bool { _, ok := overlay.GameClient(); return ok }

func validateMacBindings(old, next overlay.Settings) error { return nil }

func (*AppService) beginMacPlacement(string) string { return PlaceNoGame }
func (*AppService) finishMacPlacement(string, bool) {}

func macInputReady() bool                   { return false }
func (*AppService) postMacChat(string) bool { return false }
