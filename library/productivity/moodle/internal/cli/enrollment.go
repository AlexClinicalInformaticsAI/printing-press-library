// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/mvanhorn/printing-press-library/library/productivity/moodle/internal/client"
	"github.com/spf13/cobra"
)

// Default Moodle role IDs (site-default; admins can rename them).
//   1 manager, 2 coursecreator, 3 editingteacher, 4 teacher,
//   5 student, 6 guest, 7 user, 8 frontpage
// We accept --role-id directly to avoid baking assumptions; the SKILL.md
// documents the defaults.

func newEnrollmentCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "enrollment", Short: "Enrollment operations (list, create, unenroll)"}
	cmd.AddCommand(newEnrollmentListCmd(flags))
	cmd.AddCommand(newEnrollmentCreateCmd(flags))
	cmd.AddCommand(newEnrollmentUnenrollCmd(flags))
	return cmd
}

func newEnrollmentListCmd(flags *rootFlags) *cobra.Command {
	var course int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List users enrolled in a course (wsfunction core_enrol_get_enrolled_users)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if course <= 0 {
				return usageErr(fmt.Errorf("--course is required"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			p.Set("courseid", strconv.Itoa(course))
			raw, err := c.Call(cmd.Context(), "core_enrol_get_enrolled_users", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().IntVar(&course, "course", 0, "Course ID (required)")
	return cmd
}

func newEnrollmentCreateCmd(flags *rootFlags) *cobra.Command {
	var course, user, role int
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Enroll a user in a course (wsfunction enrol_manual_enrol_users)",
		Long: `Enroll a single user in a course via the manual enrolment plugin.

Required: --course, --user, --role-id. Default Moodle role IDs:
  3=editingteacher, 4=teacher, 5=student. Confirm with your admin if
your site has customized role IDs.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if course <= 0 {
				return usageErr(fmt.Errorf("--course is required"))
			}
			if user <= 0 {
				return usageErr(fmt.Errorf("--user is required"))
			}
			if role <= 0 {
				return usageErr(fmt.Errorf("--role-id is required (default Moodle: 5=student, 4=teacher, 3=editingteacher)"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			client.SetIndexedInt(p, "enrolments", 0, "courseid", course)
			client.SetIndexedInt(p, "enrolments", 0, "userid", user)
			client.SetIndexedInt(p, "enrolments", 0, "roleid", role)
			raw, err := c.Call(cmd.Context(), "enrol_manual_enrol_users", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().IntVar(&course, "course", 0, "Course ID (required)")
	cmd.Flags().IntVar(&user, "user", 0, "User ID (required)")
	cmd.Flags().IntVar(&role, "role-id", 0, "Role ID (required; default site: 5=student, 4=teacher, 3=editingteacher)")
	return cmd
}

func newEnrollmentUnenrollCmd(flags *rootFlags) *cobra.Command {
	var course, user, role int
	cmd := &cobra.Command{
		Use:   "unenroll",
		Short: "Unenroll a user from a course (wsfunction enrol_manual_unenrol_users)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if course <= 0 || user <= 0 {
				return usageErr(fmt.Errorf("--course and --user are required"))
			}
			if !flags.yes {
				return usageErr(fmt.Errorf("refusing to unenroll user %d from course %d without --yes", user, course))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			client.SetIndexedInt(p, "enrolments", 0, "courseid", course)
			client.SetIndexedInt(p, "enrolments", 0, "userid", user)
			if role > 0 {
				client.SetIndexedInt(p, "enrolments", 0, "roleid", role)
			}
			raw, err := c.Call(cmd.Context(), "enrol_manual_unenrol_users", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().IntVar(&course, "course", 0, "Course ID (required)")
	cmd.Flags().IntVar(&user, "user", 0, "User ID (required)")
	cmd.Flags().IntVar(&role, "role-id", 0, "Role ID to remove (optional; omit to remove all manual enrolments)")
	return cmd
}
