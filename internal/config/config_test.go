package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoad_Default(t *testing.T) {
	writeConfigDir(t, "default.toml", `
[server]
http_addr = ":9090"
read_timeout = "5s"
[database]
dsn = "root:pass@tcp(localhost:3306)/visa?parseTime=true"
`)
	old := os.Getenv("APP_ENV")
	os.Setenv("APP_ENV", "")
	t.Cleanup(func() { os.Setenv("APP_ENV", old) })

	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.HTTPAddr != ":9090" {
		t.Fatalf("http_addr = %q", cfg.Server.HTTPAddr)
	}
	if cfg.Server.ReadTimeout != 5*time.Second {
		t.Fatalf("read_timeout = %v", cfg.Server.ReadTimeout)
	}
	if cfg.Database.DSN == "" {
		t.Fatal("expected dsn")
	}
}

func TestLoad_MergesDevOverlay(t *testing.T) {
	writeConfigDir(t,
		"default.toml", `
[log]
level = "info"
[database]
dsn = "root:@tcp(localhost:3306)/visa"
`,
		"dev.toml", `
[log]
level = "debug"
development = true
`,
	)
	cfg, err := Load("dev")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Log.Level != "debug" || !cfg.Log.Development {
		t.Fatalf("log = %+v", cfg.Log)
	}
}

func TestValidate_MissingDSN(t *testing.T) {
	cfg := &Config{}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func writeConfigDir(t *testing.T, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	for i := 0; i < len(files); i += 2 {
		if err := os.WriteFile(filepath.Join(dir, files[i]), []byte(files[i+1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := os.Getenv("CONFIG_PATH")
	os.Setenv("CONFIG_PATH", dir)
	t.Cleanup(func() { os.Setenv("CONFIG_PATH", old) })
	return dir
}
