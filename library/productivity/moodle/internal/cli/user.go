// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"fmt"
	"net/url"

	"github.com/mvanhorn/printing-press-library/library/productivity/moodle/internal/client"
	"github.com/spf13/cobra"
)

func newUserCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "user", Short: "User operations (get, create)"}
	cmd.AddCommand(newUserGetCmd(flags))
	cmd.AddCommand(newUserCreateCmd(flags))
	return cmd
}

func newUserGetCmd(flags *rootFlags) *cobra.Command {
	var field string
	var values []string
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get users by field (wsfunction core_user_get_users_by_field)",
		Long: `Find users matching a single field across many values.

--field one of: id, idnumber, username, email, auth.
--value can be repeated to match multiple values in one call.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if field == "" {
				return usageErr(fmt.Errorf("--field is required"))
			}
			if len(values) == 0 {
				return usageErr(fmt.Errorf("provide at least one --value"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			p.Set("field", field)
			for i, v := range values {
				p.Set(fmt.Sprintf("values[%d]", i), v)
			}
			raw, err := c.Call(cmd.Context(), "core_user_get_users_by_field", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&field, "field", "username", "Field to match (id, idnumber, username, email, auth)")
	cmd.Flags().StringArrayVar(&values, "value", nil, "Value to match (repeatable)")
	return cmd
}

func newUserCreateCmd(flags *rootFlags) *cobra.Command {
	var username, password, firstname, lastname, email, auth, idnumber, lang string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a user (wsfunction core_user_create_users)",
		Long: `Create a single user.

Required: --username, --password, --firstname, --lastname, --email.
--auth defaults to "manual".`,
		RunE: func(cmd *cobra.Command, args []string) error {
			missing := []string{}
			if username == "" {
				missing = append(missing, "--username")
			}
			if password == "" {
				missing = append(missing, "--password")
			}
			if firstname == "" {
				missing = append(missing, "--firstname")
			}
			if lastname == "" {
				missing = append(missing, "--lastname")
			}
			if email == "" {
				missing = append(missing, "--email")
			}
			if len(missing) > 0 {
				return usageErr(fmt.Errorf("required: %s", joinStrings(missing, " ")))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			client.SetIndexed(p, "users", 0, "username", username)
			client.SetIndexed(p, "users", 0, "password", password)
			client.SetIndexed(p, "users", 0, "firstname", firstname)
			client.SetIndexed(p, "users", 0, "lastname", lastname)
			client.SetIndexed(p, "users", 0, "email", email)
			client.SetIndexed(p, "users", 0, "auth", auth)
			client.SetIndexed(p, "users", 0, "idnumber", idnumber)
			client.SetIndexed(p, "users", 0, "lang", lang)
			raw, err := c.Call(cmd.Context(), "core_user_create_users", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&username, "username", "", "Username (required)")
	cmd.Flags().StringVar(&password, "password", "", "Initial password (required)")
	cmd.Flags().StringVar(&firstname, "firstname", "", "First name (required)")
	cmd.Flags().StringVar(&lastname, "lastname", "", "Last name (required)")
	cmd.Flags().StringVar(&email, "email", "", "Email (required)")
	cmd.Flags().StringVar(&auth, "auth", "manual", "Authentication plugin (default manual)")
	cmd.Flags().StringVar(&idnumber, "idnumber", "", "External ID (sis-style)")
	cmd.Flags().StringVar(&lang, "lang", "", "Preferred UI language (e.g. en)")
	return cmd
}

func joinStrings(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}
