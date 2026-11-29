// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"embed"
	"flag"
	"github.com/wailsapp/wails/v3/pkg/events"
	"log"
	"monatrack/gui/platform"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"monatrack/internal/desktop"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	config := flag.String("config", "", "GUI settings JSON path (defaults to the user config directory)")
	flag.Parse()
	path, err := desktop.SettingsPath()
	if *config != "" {
		path = *config
		err = nil
	}
	if err != nil {
		log.Fatal("MonaTrack: cannot locate settings directory")
	}
	dataDir, err := desktop.DataPath()
	if *config != "" {
		dataDir = path + ".data"
		err = nil
	}
	if err != nil {
		log.Fatal("MonaTrack: cannot locate data directory")
	}
	var native platform.NativeNotifications
	var app *application.App
	service := desktop.NewWithIntegrations(context.Background(), path, desktop.Dialogs{
		Folder: func() (string, error) {
			return app.Dialog.OpenFile().CanChooseDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
		},
		SBOM: func() (string, error) {
			return app.Dialog.OpenFile().AddFilter("SPDX JSON", "*.json").PromptForSingleSelection()
		},
		Export: func() (string, error) {
			return app.Dialog.SaveFile().SetFilename("sbom.spdx.json").AddFilter("SPDX JSON", "*.json").PromptForSingleSelection()
		},
	}, nil, desktop.Integrations{DataDir: dataDir, EmailSecrets: platform.NewSMTPSecrets(path), Secrets: platform.NewSecrets(path), Notify: native.Send, RequestNotificationPermission: native.Request, DesktopAvailable: runtime.GOOS == "windows", Platform: runtime.GOOS})
	app = application.New(application.Options{Name: "MonaTrack", Description: "Local SBOM and OSS vulnerability management", Services: []application.Service{application.NewService(service)}, Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)}, OnShutdown: func() { service.ServiceShutdown(); native.Close() }, Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) { service.StartScheduler() })
	app.Event.OnApplicationEvent(events.Common.SystemWillSleep, func(*application.ApplicationEvent) { service.SystemWillSleep() })
	app.Event.OnApplicationEvent(events.Common.SystemDidWake, func(*application.ApplicationEvent) { service.SystemDidWake() })
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "MonaTrack", Width: 1280, Height: 860, MinWidth: 960, MinHeight: 700, BackgroundColour: application.NewRGB(245, 247, 251), URL: "/"})
	if err := app.Run(); err != nil {
		log.Fatal("MonaTrack: GUI failed to start")
	}
}
