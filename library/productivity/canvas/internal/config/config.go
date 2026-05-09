// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	EnvToken   = "CANVAS_TOKEN"
	EnvBaseURL = "CANVAS_BASE_URL"
)

// Config holds Canvas auth and tenant base URL. Canvas is multi-tenant
// (every institution runs its own host), so BaseURL is mandatory.
type Config struct {
	BaseURL    string
	Token      string
	AuthSource string
}

func Load() (*Config, error) {
	cfg := &Config{
		BaseURL: strings.TrimRight(os.Getenv(EnvBaseURL), "/"),
		Token:   os.Getenv(EnvToken),
	}
	if cfg.Token != "" {
		cfg.AuthSource = "env:" + EnvToken
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	missing := []string{}
	if c.BaseURL == "" {
		missing = append(missing, EnvBaseURL)
	}
	if c.Token == "" {
		missing = append(missing, EnvToken)
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing Canvas configuration: %s — set them in your environment", strings.Join(missing, ", "))
	}
	return nil
}
