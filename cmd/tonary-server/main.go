// Command tonary-server serves the Tonary API and the built web client.
package main

import (
	"flag"
	"log"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/tonary-dev/tonary/internal/serverinfo"
)

func main() {
	// Loopback by default: there is no authentication yet.
	listen := flag.String("listen", "localhost:8080", "address to listen on")
	webDir := flag.String("web", "web/dist", "directory holding the built web client")
	flag.Parse()

	version := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		version = info.Main.Version
	}

	mux := http.NewServeMux()
	mux.Handle(serverinfo.NewHandler(version))
	mux.Handle("/", http.FileServer(http.Dir(*webDir)))

	server := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("tonary-server %s listening on %s", version, *listen)
	log.Fatal(server.ListenAndServe())
}
