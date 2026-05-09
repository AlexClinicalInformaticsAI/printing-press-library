// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"encoding/json"

	"github.com/spf13/cobra"
)

func printJSONValue(cmd *cobra.Command, flags *rootFlags, v any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	if !flags.compact {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}

func jsonMessage(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return string(raw)
	}
	return v
}

