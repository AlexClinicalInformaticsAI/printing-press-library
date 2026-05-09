// Copyright 2026 alex-clinical-informatics-ai. Licensed under Apache-2.0.

package cli

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/mvanhorn/printing-press-library/library/productivity/moodle/internal/client"
	"github.com/spf13/cobra"
)

func newCourseCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "course", Short: "Course operations (list, get, create, update, delete)"}
	cmd.AddCommand(newCourseListCmd(flags))
	cmd.AddCommand(newCourseGetCmd(flags))
	cmd.AddCommand(newCourseCreateCmd(flags))
	cmd.AddCommand(newCourseUpdateCmd(flags))
	cmd.AddCommand(newCourseDeleteCmd(flags))
	return cmd
}

func newCourseListCmd(flags *rootFlags) *cobra.Command {
	var ids []string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List courses (wsfunction core_course_get_courses)",
		Long:  "Without --id, returns every course visible to the token. With one or more --id flags, returns only those courses.",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			for i, id := range ids {
				if _, err := strconv.Atoi(id); err != nil {
					return usageErr(fmt.Errorf("--id must be numeric, got %q", id))
				}
				p.Set(fmt.Sprintf("options[ids][%d]", i), id)
			}
			raw, err := c.Call(cmd.Context(), "core_course_get_courses", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringSliceVar(&ids, "id", nil, "Restrict to these course IDs (repeatable)")
	return cmd
}

func newCourseGetCmd(flags *rootFlags) *cobra.Command {
	var field, value string
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get a course by field (wsfunction core_course_get_courses_by_field)",
		Long: `Get a course by a single field/value pair.

--field one of: id, ids, shortname, idnumber, category.

Examples:
  moodle-pp-cli course get --field id --value 42
  moodle-pp-cli course get --field shortname --value bio101`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if field == "" || value == "" {
				return usageErr(fmt.Errorf("--field and --value are required"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			p.Set("field", field)
			p.Set("value", value)
			raw, err := c.Call(cmd.Context(), "core_course_get_courses_by_field", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&field, "field", "id", "Field to match (id, ids, shortname, idnumber, category)")
	cmd.Flags().StringVar(&value, "value", "", "Value to match (required)")
	return cmd
}

func newCourseCreateCmd(flags *rootFlags) *cobra.Command {
	var fullname, shortname, idnumber, format, summary string
	var category int
	var visible bool
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a course (wsfunction core_course_create_courses)",
		Long: `Create a single course.

Required: --fullname, --shortname, --category.
The shortname must be unique site-wide. Category is the parent course
category ID (use 1 for the default site category).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if fullname == "" {
				return usageErr(fmt.Errorf("--fullname is required"))
			}
			if shortname == "" {
				return usageErr(fmt.Errorf("--shortname is required"))
			}
			if category <= 0 {
				return usageErr(fmt.Errorf("--category is required (use 1 for the default category)"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			client.SetIndexed(p, "courses", 0, "fullname", fullname)
			client.SetIndexed(p, "courses", 0, "shortname", shortname)
			client.SetIndexedInt(p, "courses", 0, "categoryid", category)
			client.SetIndexed(p, "courses", 0, "idnumber", idnumber)
			client.SetIndexed(p, "courses", 0, "format", format)
			client.SetIndexed(p, "courses", 0, "summary", summary)
			if cmd.Flags().Changed("visible") {
				if visible {
					p.Set("courses[0][visible]", "1")
				} else {
					p.Set("courses[0][visible]", "0")
				}
			}
			raw, err := c.Call(cmd.Context(), "core_course_create_courses", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&fullname, "fullname", "", "Course full name (required)")
	cmd.Flags().StringVar(&shortname, "shortname", "", "Course short name (unique; required)")
	cmd.Flags().IntVar(&category, "category", 0, "Parent category ID (required; use 1 for default)")
	cmd.Flags().StringVar(&idnumber, "idnumber", "", "External ID number (sis-style identifier)")
	cmd.Flags().StringVar(&format, "format", "", "Course format (topics, weeks, social, singleactivity)")
	cmd.Flags().StringVar(&summary, "summary", "", "Course summary (HTML)")
	cmd.Flags().BoolVar(&visible, "visible", true, "Whether the course is visible to students")
	return cmd
}

func newCourseUpdateCmd(flags *rootFlags) *cobra.Command {
	var fullname, shortname, idnumber, format, summary string
	var category int
	var visible bool
	cmd := &cobra.Command{
		Use:   "update <course-id>",
		Short: "Update a course (wsfunction core_course_update_courses)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cid, err := strconv.Atoi(args[0])
			if err != nil {
				return usageErr(fmt.Errorf("course id must be a number, got %q", args[0]))
			}
			p := url.Values{}
			client.SetIndexedInt(p, "courses", 0, "id", cid)
			client.SetIndexed(p, "courses", 0, "fullname", fullname)
			client.SetIndexed(p, "courses", 0, "shortname", shortname)
			client.SetIndexed(p, "courses", 0, "idnumber", idnumber)
			client.SetIndexed(p, "courses", 0, "format", format)
			client.SetIndexed(p, "courses", 0, "summary", summary)
			if category > 0 {
				client.SetIndexedInt(p, "courses", 0, "categoryid", category)
			}
			if cmd.Flags().Changed("visible") {
				if visible {
					p.Set("courses[0][visible]", "1")
				} else {
					p.Set("courses[0][visible]", "0")
				}
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			raw, err := c.Call(cmd.Context(), "core_course_update_courses", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	cmd.Flags().StringVar(&fullname, "fullname", "", "New full name")
	cmd.Flags().StringVar(&shortname, "shortname", "", "New short name")
	cmd.Flags().IntVar(&category, "category", 0, "New parent category ID")
	cmd.Flags().StringVar(&idnumber, "idnumber", "", "New external ID number")
	cmd.Flags().StringVar(&format, "format", "", "New course format")
	cmd.Flags().StringVar(&summary, "summary", "", "New summary (HTML)")
	cmd.Flags().BoolVar(&visible, "visible", true, "Whether the course is visible to students")
	return cmd
}

func newCourseDeleteCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <course-id>",
		Short: "Delete a course (wsfunction core_course_delete_courses)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !flags.yes {
				return usageErr(fmt.Errorf("refusing to delete course %s without --yes", args[0]))
			}
			cid, err := strconv.Atoi(args[0])
			if err != nil {
				return usageErr(fmt.Errorf("course id must be a number, got %q", args[0]))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			p := url.Values{}
			p.Set("courseids[0]", strconv.Itoa(cid))
			raw, err := c.Call(cmd.Context(), "core_course_delete_courses", p)
			if err != nil {
				return classifyErr(err)
			}
			return printRawJSON(cmd, flags, raw)
		},
	}
	return cmd
}
