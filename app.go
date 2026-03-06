package main

import (
	"bagu-assistant/backend/config"
	"bagu-assistant/backend/handlers"
	"bagu-assistant/backend/models"
	"bagu-assistant/backend/routes"
	"bagu-assistant/backend/updater"
	"context"
	"log"
	"net"
	"net/http"
	"runtime"
	"time"
)

const (
	AppVersion = "1.0.0"
	GithubRepo = "ZIS-SUN/bagu-assistant"
)

type App struct {
	ctx        context.Context
	httpServer *http.Server
	serverPort int
}

func NewApp() *App {
	return &App{}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.startEmbeddedServer()
}

func (a *App) Shutdown(ctx context.Context) {
	if a.httpServer != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = a.httpServer.Shutdown(shutdownCtx)
	}
}

func (a *App) GetServerPort() int {
	return a.serverPort
}

func (a *App) startEmbeddedServer() {
	if err := config.Load(); err != nil {
		log.Printf("Config load info: %v (using defaults for desktop mode)", err)
	}

	models.SeedAchievementsFunc = handlers.SeedAchievements
	models.InitDB()

	r := routes.Setup()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal("Failed to find available port:", err)
	}
	a.serverPort = listener.Addr().(*net.TCPAddr).Port

	a.httpServer = &http.Server{Handler: r}

	go func() {
		log.Printf("Embedded server starting on 127.0.0.1:%d", a.serverPort)
		if err := a.httpServer.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Printf("Embedded server error: %v", err)
		}
	}()
}

func (a *App) GetAppInfo() map[string]string {
	return map[string]string{
		"version": AppVersion,
		"go":      runtime.Version(),
		"os":      runtime.GOOS,
		"arch":    runtime.GOARCH,
		"db_type": config.AppConfig.DBType,
	}
}

func (a *App) CheckForUpdate() *updater.UpdateResult {
	result, err := updater.CheckUpdate(GithubRepo, AppVersion)
	if err != nil {
		log.Printf("Update check failed: %v", err)
		return &updater.UpdateResult{
			Available:      false,
			CurrentVersion: AppVersion,
		}
	}
	return result
}
