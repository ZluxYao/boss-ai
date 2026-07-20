package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"time"

	"boss-ai/internal/analyzer"
	"boss-ai/internal/config"
	"boss-ai/internal/desktop"
	"boss-ai/internal/repository/sqlite"
	"boss-ai/internal/transport/httpapi"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// 只嵌入前端生产资源，避免把 node_modules 和源码打进可执行文件。
//
//go:embed all:frontend/dist
var embeddedFrontend embed.FS

func main() {
	appConfig, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	store, err := sqlite.Open(appConfig.DataDir)
	if err != nil {
		log.Fatal(err)
	}

	assets, err := fs.Sub(embeddedFrontend, "frontend/dist")
	if err != nil {
		store.Close()
		log.Fatal("缺少 frontend/dist，请先执行 npm run build")
	}
	var api *httpapi.Server
	var startErr error
	for _, address := range config.AddressCandidates(appConfig.Address) {
		candidate := httpapi.New(address, store, analyzer.New(), appConfig.CollectorToken, assets)
		if startErr = candidate.Start(); startErr == nil {
			api = candidate
			if address != appConfig.Address {
				log.Printf("端口 %s 不可用，本次改用 %s", appConfig.Address, address)
				appConfig.Address = address
			}
			break
		}
	}
	if api == nil {
		store.Close()
		log.Fatal(startErr)
	}

	app := application.New(application.Options{
		Name:        "Boss AI",
		Description: "本地岗位采集与 AI 筛选工具",
		Icon:        desktop.Icon(),
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Flags: map[string]any{"apiBaseURL": "http://" + appConfig.Address},
		OnShutdown: func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = api.Shutdown(ctx)
			_ = store.Close()
		},
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:              "Boss AI",
		Width:              1360,
		Height:             860,
		MinWidth:           1080,
		MinHeight:          680,
		BackgroundColour:   application.NewRGB(247, 248, 250),
		URL:                "/",
		ZoomControlEnabled: false,
	})
	desktop.Configure(app, window)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
