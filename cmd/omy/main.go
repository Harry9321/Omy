// Command omy is the S3-compatible object storage server.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Harry9321/Omy/internal/api"
	"github.com/Harry9321/Omy/internal/config"
	"github.com/Harry9321/Omy/internal/metadata"
	"github.com/Harry9321/Omy/internal/storage"
)

func main() {
	cfgPath := flag.String("config", "", "path to YAML config (defaults used if empty)")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		log.Fatalf("data dir: %v", err)
	}
	meta, err := metadata.Open(filepath.Join(cfg.DataDir, "meta.db"))
	if err != nil {
		log.Fatalf("metadata: %v", err)
	}
	blobs, err := storage.New(cfg.DataDir)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}
	log.Printf("omy listening on %s (data_dir=%s)", cfg.APIListen, cfg.DataDir)
	srv := &http.Server{Addr: cfg.APIListen, Handler: api.New(meta, blobs, cfg), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
