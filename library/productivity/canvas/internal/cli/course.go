// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

func newCourseCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "course", Short: "Course operations (list, get, create, update, delete)"}
	cmd.AddCommand(newCourseListCmd(flags))
	cmd.AddCommand(newCourseGetCmd(flags))
	cmd.AddCommand(newCourseCreateCmd(flags))
	cmd.AddCommand(newCourseUpdateCmd(flags))
	cmd.AddCommand(newCourseDeleteCmd(flags))
	cmd.AddCommand(newCourseStudentsCmd(flags))
	return cmd
}

func newCourseListCmd(flags *rootFlags) *cobra.Command {
	var account string
	var perPage, max int
	var enrollmentState, state, search string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List courses for the authenticated user, or for an account with --account",
		Long: `List courses.

Default: GET /api/v1/courses (the authenticated user's courses).
With --account: GET /api/v1/accounts/<id>/courses (admin scope).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := "/courses"
			if account != "" {
				path = "/accounts/" + url.PathEscape(account) + "/courses"
			}
			q := url.Values{}
			if perPage > 0 {
				q.Set("per_page", fmt.Sprintf("%d", perPage))
			}
			if enrollmentState != "" {
				q.Set("enrollment_state", enrollmentState)
			}
			if state != "" {
				q.Add("state[]", state)
			}
			if search != "" {
				q.Set("search_term", search)
			}
			raw, err := c.PaginatedGet(cmd.Context(), path, q, max)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&account, "account", "", "Account ID for admin scope (default: caller's own courses)")
	cmd.Flags().IntVar(&perPage, "per-page", 100, "Page size requested from Canvas (max 100)")
	cmd.Flags().IntVar(&max, "max", 0, "Stop after this many courses across pages (0 = no cap)")
	cmd.Flags().StringVar(&enrollmentState, "enrollment-state", "", "Filter by enrollment state (active, invited_or_pending, completed)")
	cmd.Flags().StringVar(&state, "state", "", "Course workflow state (unpublished, available, completed, deleted)")
	cmd.Flags().StringVar(&search, "search", "", "Search term applied to course name")
	return cmd
}

func newCourseGetCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <course-id>",
		Short: "Get a single course by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			raw, err := c.Do(cmd.Context(), "GET", "/courses/"+url.PathEscape(args[0]), nil, nil)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	return cmd
}

func newCourseCreateCmd(flags *rootFlags) *cobra.Command {
	var account, name, courseCode, startAt, endAt, license string
	var publish bool
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a course in an account",
		Long: `Create a course.

POST /api/v1/accounts/<account-id>/courses

Required: --account and --name.
With --publish, the course is created in the 'available' workflow state.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if account == "" {
				return usageErr(fmt.Errorf("--account is required"))
			}
			if name == "" {
				return usageErr(fmt.Errorf("--name is required"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			course := map[string]any{"name": name}
			setIfSet(course, "course_code", courseCode)
			setIfSet(course, "start_at", startAt)
			setIfSet(course, "end_at", endAt)
			setIfSet(course, "license", license)
			body := map[string]any{"course": course}
			if publish {
				body["offer"] = true
			}
			raw, err := c.Do(cmd.Context(), "POST", "/accounts/"+url.PathEscape(account)+"/courses", nil, body)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&account, "account", "", "Account ID under which to create the course (required)")
	cmd.Flags().StringVar(&name, "name", "", "Course name (required)")
	cmd.Flags().StringVar(&courseCode, "course-code", "", "Short course code (e.g. BIO-101)")
	cmd.Flags().StringVar(&startAt, "start-at", "", "ISO-8601 start datetime")
	cmd.Flags().StringVar(&endAt, "end-at", "", "ISO-8601 end datetime")
	cmd.Flags().StringVar(&license, "license", "", "Content license (e.g. private, cc_by, public_domain)")
	cmd.Flags().BoolVar(&publish, "publish", false, "Publish the course immediately (sets offer=true)")
	return cmd
}

func newCourseUpdateCmd(flags *rootFlags) *cobra.Command {
	var name, courseCode, startAt, endAt, eventStr string
	cmd := &cobra.Command{
		Use:   "update <course-id>",
		Short: "Update a course's mutable fields",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			course := map[string]any{}
			setIfSet(course, "name", name)
			setIfSet(course, "course_code", courseCode)
			setIfSet(course, "start_at", startAt)
			setIfSet(course, "end_at", endAt)
			setIfSet(course, "event", eventStr)
			if len(course) == 0 {
				return usageErr(fmt.Errorf("provide at least one field to update"))
			}
			body := map[string]any{"course": course}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			raw, err := c.Do(cmd.Context(), "PUT", "/courses/"+url.PathEscape(args[0]), nil, body)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "New course name")
	cmd.Flags().StringVar(&courseCode, "course-code", "", "New course code")
	cmd.Flags().StringVar(&startAt, "start-at", "", "New start datetime (ISO-8601)")
	cmd.Flags().StringVar(&endAt, "end-at", "", "New end datetime (ISO-8601)")
	cmd.Flags().StringVar(&eventStr, "event", "", "Lifecycle event: claim, offer, conclude, delete, undelete")
	return cmd
}

func newCourseDeleteCmd(flags *rootFlags) *cobra.Command {
	var conclude bool
	cmd := &cobra.Command{
		Use:   "delete <course-id>",
		Short: "Delete or conclude a course",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !flags.yes {
				return usageErr(fmt.Errorf("refusing to delete course %s without --yes", args[0]))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			q := url.Values{}
			if conclude {
				q.Set("event", "conclude")
			} else {
				q.Set("event", "delete")
			}
			raw, err := c.Do(cmd.Context(), "DELETE", "/courses/"+url.PathEscape(args[0]), q, nil)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().BoolVar(&conclude, "conclude", false, "Conclude (soft) instead of delete (hard)")
	return cmd
}

func newCourseStudentsCmd(flags *rootFlags) *cobra.Command {
	var perPage, max int
	cmd := &cobra.Command{
		Use:   "students <course-id>",
		Short: "List students enrolled in a course",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			q := url.Values{}
			if perPage > 0 {
				q.Set("per_page", fmt.Sprintf("%d", perPage))
			}
			raw, err := c.PaginatedGet(cmd.Context(), "/courses/"+url.PathEscape(args[0])+"/students", q, max)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().IntVar(&perPage, "per-page", 100, "Page size requested from Canvas")
	cmd.Flags().IntVar(&max, "max", 0, "Stop after this many students (0 = no cap)")
	return cmd
}
