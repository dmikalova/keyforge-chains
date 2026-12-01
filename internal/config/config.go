// Package config loads keyforge-chains' runtime settings.
//
// Cloud Run delivers every secret as one JSON object mounted at
// /secrets/config.json by the cloud-run-app module. Nothing sensitive arrives
// through the environment.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
)

// DefaultSecretsPath is where the cloud-run-app module mounts the config secret.
const DefaultSecretsPath = "/secrets/config.json"

// Config is the fully resolved runtime configuration.
type Config struct {
	DatabaseURL string
	// DiscordWebhook is the webhook of the feedback form. Empty turns the
	// form off.
	DiscordWebhook string
	// PregenAccount is the email of the scheduler service account that may
	// call the pregen route. Empty turns the route off.
	PregenAccount string
	// DatasetURL is the pointer file of the card dataset. DATASET_URL in the
	// environment sets it.
	DatasetURL string
	Port       string
}

// secrets mirrors the JSON written by the cloud-run-app module's secrets map.
// DATABASE_URL_SESSION is also in there; CI uses it to apply db/schema.hcl.
type secrets struct {
	DatabaseURLTransaction string `json:"DATABASE_URL_TRANSACTION"`
	DiscordWebhook         string `json:"DISCORD_WEBHOOK"`
	PregenServiceAccount   string `json:"PREGEN_SERVICE_ACCOUNT"`
}

// Load reads the mounted secret and the environment, then validates both.
func Load(path string) (Config, error) {
	if path == "" {
		path = DefaultSecretsPath
	}

	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return Config{}, fmt.Errorf("open the secrets directory of %s: %w", path, err)
	}
	defer func() { _ = root.Close() }()

	raw, err := root.ReadFile(filepath.Base(path))
	if err != nil {
		return Config{}, fmt.Errorf("read the secrets file %s: %w", path, err)
	}

	var s secrets
	if err := json.Unmarshal(raw, &s); err != nil {
		return Config{}, fmt.Errorf("parse the secrets file %s: %w", path, err)
	}

	cfg := Config{
		DatabaseURL:    s.DatabaseURLTransaction,
		DiscordWebhook: strings.TrimSpace(s.DiscordWebhook),
		PregenAccount:  strings.TrimSpace(s.PregenServiceAccount),
		DatasetURL:     os.Getenv("DATASET_URL"),
		Port:           os.Getenv("PORT"),
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	if cfg.DatasetURL == "" {
		cfg.DatasetURL = catalog.DefaultURL
	}

	return cfg, cfg.validate()
}

func (c Config) validate() error {
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return errors.New("DATABASE_URL_TRANSACTION is empty")
	}

	if c.DiscordWebhook != "" && !strings.HasPrefix(c.DiscordWebhook, "https://") {
		return errors.New("DISCORD_WEBHOOK is not an https URL")
	}

	if !strings.HasPrefix(c.DatasetURL, "https://") && !strings.HasPrefix(c.DatasetURL, "http://") {
		return errors.New("DATASET_URL is not an http URL")
	}

	return nil
}
