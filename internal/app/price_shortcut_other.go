//go:build !darwin

package app

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (*AppService) watchMacGameShortcuts(context.Context)   {}
func macPointerScreen(*application.App) *application.Screen { return nil }

func (s *AppService) withInteractivePage(pg *page, show func()) { s.pages.with(pg, show) }
