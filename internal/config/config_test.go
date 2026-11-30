package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
)

func write(t *testing.T, body string) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	return p
}

func TestLoad(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATASET_URL", "")

	cfg, err := Load(
		write(
			t,
			`{"DATABASE_URL_TRANSACTION":"postgres://x","DISCORD_WEBHOOK":" https://discord/x "}`,
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Port != "8080" || cfg.DatasetURL != catalog.DefaultURL ||
		cfg.DiscordWebhook != "https://discord/x" {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestLoadErrors(t *testing.T) {
	t.Setenv("DATASET_URL", "")

	for name, body := range map[string]string{
		"no database": `{}`,
		"bad webhook": `{"DATABASE_URL_TRANSACTION":"postgres://x","DISCORD_WEBHOOK":"http://x"}`,
		"not JSON":    `{`,
	} {
		if _, err := Load(write(t, body)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}

	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("a missing file: no error")
	}

	t.Setenv("DATASET_URL", "ftp://x")

	if _, err := Load(write(t, `{"DATABASE_URL_TRANSACTION":"postgres://x"}`)); err == nil {
		t.Error("a bad dataset URL: no error")
	}
}
