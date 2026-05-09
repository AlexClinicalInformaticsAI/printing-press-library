// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

func newEnrollmentCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "enrollment", Short: "Enrollment operations (list, create, conclude)"}
	cmd.AddCommand(newEnrollmentListCmd(flags))
	cmd.AddCommand(newEnrollmentCreateCmd(flags))
	cmd.AddCommand(newEnrollmentConcludeCmd(flags))
	return cmd
}

func newEnrollmentListCmd(flags *rootFlags) *cobra.Command {
	var course, user, role, state string
	var perPage, max int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List enrollments by course (--course) or by user (--user)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if course == "" && user == "" {
				return usageErr(fmt.Errorf("provide --course or --user"))
			}
			if course != "" && user != "" {
				return usageErr(fmt.Errorf("--course and --user are mutually exclusive"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := ""
			if course != "" {
				path = "/courses/" + url.PathEscape(course) + "/enrollments"
			} else {
				path = "/users/" + url.PathEscape(user) + "/enrollments"
			}
			q := url.Values{}
			if perPage > 0 {
				q.Set("per_page", fmt.Sprintf("%d", perPage))
			}
			if role != "" {
				q.Add("role[]", role)
			}
			if state != "" {
				q.Add("state[]", state)
			}
			raw, err := c.PaginatedGet(cmd.Context(), path, q, max)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&course, "course", "", "Course ID")
	cmd.Flags().StringVar(&user, "user", "", "User ID")
	cmd.Flags().StringVar(&role, "role", "", "Filter by Canvas enrollment role (e.g. StudentEnrollment, TeacherEnrollment)")
	cmd.Flags().StringVar(&state, "state", "", "Filter by enrollment state (active, invited, completed, deleted)")
	cmd.Flags().IntVar(&perPage, "per-page", 100, "Page size requested from Canvas")
	cmd.Flags().IntVar(&max, "max", 0, "Stop after this many enrollments (0 = no cap)")
	return cmd
}

func newEnrollmentCreateCmd(flags *rootFlags) *cobra.Command {
	var course, user, role, enrollmentState string
	var notify bool
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an enrollment (enroll a user in a course)",
		Long: `POST /api/v1/courses/<course-id>/enrollments.

Required: --course, --user, --role (StudentEnrollment, TeacherEnrollment,
TaEnrollment, ObserverEnrollment, DesignerEnrollment).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if course == "" {
				return usageErr(fmt.Errorf("--course is required"))
			}
			if user == "" {
				return usageErr(fmt.Errorf("--user is required"))
			}
			if role == "" {
				return usageErr(fmt.Errorf("--role is required"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			enrollment := map[string]any{
				"user_id": user,
				"type":    role,
				"notify":  notify,
			}
			if enrollmentState != "" {
				enrollment["enrollment_state"] = enrollmentState
			}
			body := map[string]any{"enrollment": enrollment}
			raw, err := c.Do(cmd.Context(), "POST", "/courses/"+url.PathEscape(course)+"/enrollments", nil, body)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&course, "course", "", "Course ID (required)")
	cmd.Flags().StringVar(&user, "user", "", "User ID to enroll (required)")
	cmd.Flags().StringVar(&role, "role", "", "Enrollment type (required): StudentEnrollment, TeacherEnrollment, TaEnrollment, ObserverEnrollment, DesignerEnrollment")
	cmd.Flags().StringVar(&enrollmentState, "state", "active", "Enrollment state (active, invited, inactive)")
	cmd.Flags().BoolVar(&notify, "notify", false, "Email the enrolled user")
	return cmd
}

func newEnrollmentConcludeCmd(flags *rootFlags) *cobra.Command {
	var course, task string
	cmd := &cobra.Command{
		Use:   "conclude <enrollment-id>",
		Short: "Conclude, deactivate, or delete an enrollment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if course == "" {
				return usageErr(fmt.Errorf("--course is required"))
			}
			if !flags.yes {
				return usageErr(fmt.Errorf("refusing to %s enrollment %s without --yes", task, args[0]))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			q := url.Values{}
			q.Set("task", task)
			raw, err := c.Do(cmd.Context(), "DELETE", "/courses/"+url.PathEscape(course)+"/enrollments/"+url.PathEscape(args[0]), q, nil)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&course, "course", "", "Course ID (required)")
	cmd.Flags().StringVar(&task, "task", "conclude", "conclude, delete, deactivate, or inactivate")
	return cmd
}
