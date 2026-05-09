// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/mvanhorn/printing-press-library/library/productivity/moodle/internal/client"
	"github.com/mvanhorn/printing-press-library/library/productivity/moodle/internal/config"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

type rootFlags struct {
	asJSON  bool
	compact bool
	quiet   bool
	dryRun  bool
	noInput bool
	yes     bool
	agent   bool
	timeout time.Duration
}

type cliError struct {
	code int
	err  error
}

func (e *cliError) Error() string { return e.err.Error() }
func (e *cliError) Unwrap() error { return e.err }

func usageErr(err error) error { return &cliError{code: 2, err: err} }
func authErr(err error) error  { return &cliError{code: 4, err: err} }
func apiErr(err error) error   { return &cliError{code: 5, err: err} }

func RootCmd() *cobra.Command {
	var flags rootFlags
	return newRootCmd(&flags)
}

func Execute() error {
	var flags rootFlags
	return newRootCmd(&flags).Execute()
}

func newRootCmd(flags *rootFlags) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "moodle-pp-cli",
		Short: "Moodle LMS CLI — courses, users, enrollments via web service functions",
		Long: `Moodle LMS CLI — drive Moodle's web service functions over the REST endpoint.

Configure MOODLE_BASE_URL (e.g. https://moodle.school.edu) and MOODLE_TOKEN
before running any command. Run 'moodle-pp-cli doctor' to verify auth and
connectivity.

Moodle's API is RPC-style: every command POSTs to /webservice/rest/server.php
with a wsfunction name. The token's role on the configured external service
determines which functions you can call.

Highlights:
  - course create   wsfunction core_course_create_courses
  - course list     wsfunction core_course_get_courses
  - user create     wsfunction core_user_create_users
  - enrollment create  wsfunction enrol_manual_enrol_users
`,
		SilenceUsage: true,
		Version:      version,
	}
	rootCmd.SetVersionTemplate("moodle-pp-cli {{ .Version }}\n")

	rootCmd.PersistentFlags().BoolVar(&flags.asJSON, "json", false, "Output as JSON (default for this CLI)")
	rootCmd.PersistentFlags().BoolVar(&flags.compact, "compact", false, "Compact JSON without indentation")
	rootCmd.PersistentFlags().BoolVar(&flags.quiet, "quiet", false, "Suppress non-essential output")
	rootCmd.PersistentFlags().DurationVar(&flags.timeout, "timeout", 30*time.Second, "Request timeout")
	rootCmd.PersistentFlags().BoolVar(&flags.dryRun, "dry-run", false, "Show request intent without sending the network call")
	rootCmd.PersistentFlags().BoolVar(&flags.noInput, "no-input", false, "Disable interactive prompts (currently always non-interactive)")
	rootCmd.PersistentFlags().BoolVar(&flags.yes, "yes", false, "Skip confirmation prompts on destructive ops")
	rootCmd.PersistentFlags().BoolVar(&flags.agent, "agent", false, "Set agent defaults (--json --compact --no-input --yes)")

	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if flags.agent {
			if !cmd.Flags().Changed("json") {
				flags.asJSON = true
			}
			if !cmd.Flags().Changed("compact") {
				flags.compact = true
			}
			if !cmd.Flags().Changed("no-input") {
				flags.noInput = true
			}
			if !cmd.Flags().Changed("yes") {
				flags.yes = true
			}
		}
		return nil
	}

	rootCmd.AddCommand(newDoctorCmd(flags))
	rootCmd.AddCommand(newCourseCmd(flags))
	rootCmd.AddCommand(newUserCmd(flags))
	rootCmd.AddCommand(newEnrollmentCmd(flags))
	rootCmd.AddCommand(newCallCmd(flags))
	return rootCmd
}

func (f *rootFlags) newClient() (*client.Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	c := client.New(cfg, f.timeout)
	c.DryRun = f.dryRun
	return c, nil
}

func ExitCode(err error) int {
	var codeErr *cliError
	if errors.As(err, &codeErr) {
		return codeErr.code
	}
	return 1
}

func classifyErr(err error) error {
	if err == nil {
		return nil
	}
	if client.IsAuthError(err) {
		return authErr(err)
	}
	var apiE *client.APIError
	if errors.As(err, &apiE) {
		return apiErr(err)
	}
	return err
}

func printRawJSON(cmd *cobra.Command, flags *rootFlags, raw json.RawMessage) error {
	if len(raw) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "null")
		return err
	}
	if flags.compact {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), string(raw))
		return err
	}
	var pretty any
	if err := json.Unmarshal(raw, &pretty); err != nil {
		_, werr := fmt.Fprintln(cmd.OutOrStdout(), string(raw))
		return werr
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(pretty)
}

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
