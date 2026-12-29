package main

import (
	"embed"

	"eldamo-app/internal/app"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	application := app.NewApp()

	appMenu := menu.NewMenu()
	subAppMenu := appMenu.AddSubmenu("Mithlond Reader")
	subAppMenu.AddText("About Mithlond Reader", nil, func(_ *menu.CallbackData) {
		application.NotifyOpenAbout()
	})
	subAppMenu.AddSeparator()
	subAppMenu.AddText("Preferences…", keys.CmdOrCtrl(","), func(_ *menu.CallbackData) {
		application.NotifyOpenConfig()
	})
	subAppMenu.AddText("Activity & Error Log", keys.Combo("l", keys.CmdOrCtrlKey, keys.ShiftKey), func(_ *menu.CallbackData) {
		application.NotifyOpenNotifications()
	})
	subAppMenu.AddSeparator()
	subAppMenu.AddText("Quit Mithlond Reader", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
		application.Quit()
	})

	appMenu.Append(menu.EditMenu())
	appMenu.Append(menu.WindowMenu())

	err := wails.Run(&options.App{
		Title:    "Mithlond Reader for Eldamo",
		Width:    1200,
		Height:   800,
		Menu:     appMenu,
		Logger:   application.WailsLogger(),
		LogLevel: logger.INFO,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 24, G: 24, B: 27, A: 255},
		OnStartup:        application.Startup,
		OnShutdown:       application.Shutdown,
		Bind: []any{
			application,
		},
		Mac: &mac.Options{
			TitleBar:             mac.TitleBarDefault(),
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
