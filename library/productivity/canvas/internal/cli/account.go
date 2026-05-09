// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

func newAccountCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "account", Short: "Account operations (list, get)"}
	cmd.AddCommand(newAccountListCmd(flags))
	cmd.AddCommand(newAccountGetCmd(flags))
	return cmd
}

func newAccountListCmd(flags *rootFlags) *cobra.Command {
	var perPage, max int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List accounts the authenticated user can administer",
		Long:  "GET /api/v1/accounts.",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			q := url.Values{}
			if perPage > 0 {
				q.Set("per_page", fmt.Sprintf("%d", perPage))
			}
			raw, err := c.PaginatedGet(cmd.Context(), "/accounts", q, max)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().IntVar(&perPage, "per-page", 100, "Page size")
	cmd.Flags().IntVar(&max, "max", 0, "Stop after this many accounts (0 = no cap)")
	return cmd
}

func newAccountGetCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <account-id>",
		Short: "Get a single account by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			raw, err := c.Do(cmd.Context(), "GET", "/accounts/"+url.PathEscape(args[0]), nil, nil)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	return cmd
}
