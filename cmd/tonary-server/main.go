// Command tonary-server serves the Tonary API and the built web client.
package main

import (
	"flag"
	"log"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/tonary-dev/tonary/internal/server"
)

func main() {
	listen := flag.String("listen", "localhost:8080", "address to listen on")
	webDir := flag.String("web", "web/dist", "directory holding the built web client")
	flag.Parse()

	version := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		version = info.Main.Version
	}

	handler := server.NewHandler(version, http.FileServer(http.Dir(*webDir)), nil)
	httpServer := &http.Server{Addr: *listen, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("tonary-server %s listening on %s", version, *listen)
	log.Fatal(httpServer.ListenAndServe())
}
