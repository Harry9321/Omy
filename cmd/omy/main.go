// Command omy is the S3-compatible object storage server.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/Harry9321/Omy/internal/api"
	"github.com/Harry9321/Omy/internal/config"
)

func main() {
	cfgPath := flag.String("config", "", "path to YAML config (defaults used if empty)")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	log.Printf("omy listening on %s (data_dir=%s)", cfg.APIListen, cfg.DataDir)
	log.Fatal(http.ListenAndServe(cfg.APIListen, api.NewHandler()))
}
