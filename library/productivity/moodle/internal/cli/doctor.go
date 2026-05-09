// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"fmt"
	"net/url"

	"github.com/mvanhorn/printing-press-library/library/productivity/moodle/internal/config"
	"github.com/spf13/cobra"
)

func newDoctorCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check Moodle auth and connectivity (calls core_webservice_get_site_info)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			out := map[string]any{
				"base_url_set": cfg.BaseURL != "",
				"token_set":    cfg.Token != "",
				"auth_source":  cfg.AuthSource,
			}
			if cfg.BaseURL == "" || cfg.Token == "" {
				out["status"] = "missing_config"
				out["hint"] = fmt.Sprintf("set %s and %s in your environment", config.EnvBaseURL, config.EnvToken)
				return printJSONValue(cmd, flags, out)
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			raw, err := c.Call(cmd.Context(), "core_webservice_get_site_info", url.Values{})
			if err != nil {
				out["status"] = "auth_failed"
				out["error"] = err.Error()
				return printJSONValue(cmd, flags, out)
			}
			out["status"] = "ok"
			out["site_info"] = jsonMessage(raw)
			return printJSONValue(cmd, flags, out)
		},
	}
}
