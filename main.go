package main

import (
	"embed"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--server" {
		runServerMode()
		return
	}

	app := NewApp()

	if err := wails.Run(&options.App{
		Title:     "八股背诵学习助手",
		Width:     1280,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: newAPIProxy(app),
		},
		OnStartup:  app.Startup,
		OnShutdown: app.Shutdown,
		Bind: []interface{}{
			app,
		},
	}); err != nil {
		log.Fatal("Failed to start application:", err)
	}
}

func runServerMode() {
	app := NewApp()
	app.startEmbeddedServer()
	log.Printf("Running in server mode on port %d", app.serverPort)
	log.Printf("Press Ctrl+C to stop")
	select {}
}

// newAPIProxy returns an HTTP handler that proxies /api/* requests
// to the embedded Gin server, letting the Wails asset server handle
// everything else (static frontend files).
func newAPIProxy(app *App) http.Handler {
	var proxy *httputil.ReverseProxy
	var proxyOnce sync.Once

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) >= 4 && r.URL.Path[:4] == "/api" {
			proxyOnce.Do(func() {
				target, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", app.serverPort))
				proxy = httputil.NewSingleHostReverseProxy(target)
			})
			proxy.ServeHTTP(w, r)
			return
		}
	})
}

