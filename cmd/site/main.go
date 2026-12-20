// Command site is the stevedylan.dev web server and static site builder.
//
//	./site -mode build   render static routes + assets to dist/
//	./site -mode serve   serve embedded static routes + SSR handlers
//	./site -mode dev     serve from disk with SSE live reload
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"go.stevedylan.dev/assets"
	"go.stevedylan.dev/content"
	"go.stevedylan.dev/internal/config"
	"go.stevedylan.dev/internal/routes"
	"go.stevedylan.dev/internal/server"
	"go.stevedylan.dev/internal/site"
	"go.stevedylan.dev/internal/webmention"
)

func main() {
	mode := flag.String("mode", "serve", "build | serve | dev")
	outDir := flag.String("out", "dist", "output directory (-mode build)")
	flag.Parse()

	wmStore, err := webmention.Open(config.WebMentionsDB())
	if err != nil {
		log.Fatalf("open webmentions db: %v", err)
	}
	defer wmStore.Close()
	webmentions := &webmention.Handler{Store: wmStore, AllowedHost: config.AllowedHost()}
	services := config.LoadServices()

	switch *mode {
	case "build":
		store, err := site.LoadStore(os.DirFS("content"))
		if err != nil {
			log.Fatalf("load content: %v", err)
		}
		n, err := routes.Build(*outDir, assets.Static(), store)
		if err != nil {
			log.Fatalf("build: %v", err)
		}
		fmt.Printf("built %d pages (%d posts) into %s\n", n, len(store.Posts), *outDir)

	case "dev":
		srv, err := server.New(server.Options{
			Dev:         true,
			Static:      os.DirFS("assets/static"),
			Content:     os.DirFS("content"),
			Services:    services,
			Webmentions: webmentions,
		})
		if err != nil {
			log.Fatalf("load content: %v", err)
		}
		if err := srv.Watch("assets/static", "content"); err != nil {
			log.Printf("dev: watcher unavailable: %v", err)
		}
		addr := config.Addr()
		log.Printf("dev server on http://localhost%s\n", addr)
		log.Fatal(http.ListenAndServe(addr, srv))

	case "serve":
		srv, err := server.New(server.Options{
			Dev:         false,
			Static:      assets.Static(),
			Content:     content.Embedded(),
			Services:    services,
			Webmentions: webmentions,
		})
		if err != nil {
			log.Fatalf("load content: %v", err)
		}
		addr := config.Addr()
		httpSrv := &http.Server{
			Addr:              addr,
			Handler:           srv,
			ReadHeaderTimeout: 5 * time.Second,
		}
		log.Printf("serving on %s\n", addr)
		log.Fatal(httpSrv.ListenAndServe())

	default:
		log.Fatalf("unknown mode %q (want build, serve, or dev)", *mode)
	}
}
