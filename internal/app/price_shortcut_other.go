//go:build !darwin

package app

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (*AppService) watchMacPriceShortcut(context.Context)   {}
func macPointerScreen(*application.App) *application.Screen { return nil }
