package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaults(t *testing.T) {
	c, err := Load("")
	if err != nil || c.SmallFileMax != 262144 || c.Region != "us-east-1" {
		t.Fatalf("unexpected defaults: %+v, %v", c, err)
	}
}

func TestLoadOverrides(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(p, []byte("api_listen: \"127.0.0.1:9000\"\nsmall_file_max: 65536\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(p)
	if err != nil || c.APIListen != "127.0.0.1:9000" || c.SmallFileMax != 65536 || c.DataDir != "./data" {
		t.Fatalf("unexpected config: %+v, %v", c, err)
	}
}

func TestValidate(t *testing.T) {
	c := Default()
	c.DataDir = ""
	if c.Validate() == nil {
		t.Fatal("expected error for empty data_dir")
	}
}
