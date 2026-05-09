// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
)

// newCallCmd is a generic escape hatch that calls any wsfunction with
// raw key=value params. Useful for endpoints not yet wrapped by a
// dedicated subcommand.
func newCallCmd(flags *rootFlags) *cobra.Command {
	var function string
	var params []string
	cmd := &cobra.Command{
		Use:   "call",
		Short: "Call any Moodle wsfunction with raw key=value params",
		Long: `Escape hatch for endpoints without a dedicated subcommand.

Moodle uses bracket-encoded keys for nested arguments. Pass them verbatim:

  moodle-pp-cli call \
    --function core_course_create_categories \
    --param 'categories[0][name]=Biology' \
    --param 'categories[0][parent]=0'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if function == "" {
				return usageErr(fmt.Errorf("--function is required"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			for _, kv := range params {
				idx := strings.Index(kv, "=")
				if idx < 0 {
					return usageErr(fmt.Errorf("--param value must be key=value, got %q", kv))
				}
				p.Set(kv[:idx], kv[idx+1:])
			}
			raw, err := c.Call(cmd.Context(), function, p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&function, "function", "", "Moodle wsfunction name (required)")
	cmd.Flags().StringArrayVar(&params, "param", nil, "key=value parameter; repeatable")
	return cmd
}
