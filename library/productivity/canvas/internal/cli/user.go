// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

func newUserCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "user", Short: "User operations (list, get, create)"}
	cmd.AddCommand(newUserListCmd(flags))
	cmd.AddCommand(newUserGetCmd(flags))
	cmd.AddCommand(newUserCreateCmd(flags))
	return cmd
}

func newUserListCmd(flags *rootFlags) *cobra.Command {
	var account, search string
	var perPage, max int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List users in an account",
		Long:  "GET /api/v1/accounts/<account-id>/users — admin scope only.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if account == "" {
				return usageErr(fmt.Errorf("--account is required for user list"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			q := url.Values{}
			if perPage > 0 {
				q.Set("per_page", fmt.Sprintf("%d", perPage))
			}
			if search != "" {
				q.Set("search_term", search)
			}
			raw, err := c.PaginatedGet(cmd.Context(), "/accounts/"+url.PathEscape(account)+"/users", q, max)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&account, "account", "", "Account ID (required)")
	cmd.Flags().StringVar(&search, "search", "", "Search term applied to user name, email, SIS ID, or login ID")
	cmd.Flags().IntVar(&perPage, "per-page", 100, "Page size requested from Canvas")
	cmd.Flags().IntVar(&max, "max", 0, "Stop after this many users (0 = no cap)")
	return cmd
}

func newUserGetCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <user-id>",
		Short: "Get a user by ID, or 'self' for the authenticated user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			raw, err := c.Do(cmd.Context(), "GET", "/users/"+url.PathEscape(args[0]), nil, nil)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	return cmd
}

func newUserCreateCmd(flags *rootFlags) *cobra.Command {
	var account, name, shortName, email, loginID, password string
	var sendConfirmation bool
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a user in an account",
		Long: `POST /api/v1/accounts/<account-id>/users.

Required: --account, --name, --login-id (Canvas's unique-per-account login).
--email is optional; if --send-confirmation is set, Canvas emails the user.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if account == "" {
				return usageErr(fmt.Errorf("--account is required"))
			}
			if name == "" {
				return usageErr(fmt.Errorf("--name is required"))
			}
			if loginID == "" {
				return usageErr(fmt.Errorf("--login-id is required"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			user := map[string]any{"name": name}
			setIfSet(user, "short_name", shortName)
			pseudonym := map[string]any{"unique_id": loginID}
			setIfSet(pseudonym, "password", password)
			body := map[string]any{
				"user":              user,
				"pseudonym":         pseudonym,
				"force_validations": true,
			}
			if email != "" {
				body["communication_channel"] = map[string]any{
					"type":         "email",
					"address":      email,
					"skip_confirmation": !sendConfirmation,
				}
			}
			raw, err := c.Do(cmd.Context(), "POST", "/accounts/"+url.PathEscape(account)+"/users", nil, body)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&account, "account", "", "Account ID (required)")
	cmd.Flags().StringVar(&name, "name", "", "Full name (required)")
	cmd.Flags().StringVar(&shortName, "short-name", "", "Display short name")
	cmd.Flags().StringVar(&email, "email", "", "Email address (creates a communication channel)")
	cmd.Flags().StringVar(&loginID, "login-id", "", "Unique login ID within the account (required)")
	cmd.Flags().StringVar(&password, "password", "", "Initial password (omit to require email confirmation)")
	cmd.Flags().BoolVar(&sendConfirmation, "send-confirmation", false, "Send Canvas's email confirmation to the user")
	return cmd
}
