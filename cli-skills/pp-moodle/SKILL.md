---
name: pp-moodle
description: "Printing Press CLI for Moodle LMS — manage courses, users, and enrollments via Moodle web service functions. Hand-built scaffold focused on cross-LMS course creation; defers full wsfunction catalog to upstream cli-printing-press."
author: "Alex Clinical Informatics AI"
license: "Apache-2.0"
argument-hint: "<command> [args]"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - moodle-pp-cli
    install:
      - kind: go
        bins: [moodle-pp-cli]
        module: github.com/mvanhorn/printing-press-library/library/productivity/moodle/cmd/moodle-pp-cli
---

# Moodle LMS — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `moodle-pp-cli` binary. **Verify it is installed before invoking any command.**

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install moodle --cli-only
   ```
2. Verify: `moodle-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If `npx` is unavailable, use a direct Go install (Go 1.24 or newer):

```bash
go install github.com/mvanhorn/printing-press-library/library/productivity/moodle/cmd/moodle-pp-cli@latest
```

## Configuration

Moodle is self-hosted — every instance has its own wwwroot. Two env vars are required:

```bash
export MOODLE_BASE_URL="https://moodle.school.edu"   # the wwwroot, no trailing slash
export MOODLE_TOKEN="..."                             # web service token
```

Generate a token in **Site administration → Server → Web services → Manage tokens**, bound to the user that should perform the operations and to an external service that exposes the wsfunctions you need (`core_course_create_courses`, `core_user_create_users`, etc.).

Verify with:

```bash
moodle-pp-cli doctor
```

## Common workflows

### Create a course

```bash
moodle-pp-cli course create --fullname "Intro to Biology" --shortname bio101 --category 1
```

`--category` is the parent course category ID. `1` is the default site category. The shortname must be unique site-wide.

### List courses

```bash
moodle-pp-cli course list
moodle-pp-cli course list --id 42 --id 73
moodle-pp-cli course get --field shortname --value bio101
```

### Create a user

```bash
moodle-pp-cli user create \
  --username adalovelace \
  --password 'TempPass!2026' \
  --firstname Ada --lastname Lovelace \
  --email ada@example.edu
```

### Enroll a user in a course

```bash
moodle-pp-cli enrollment create --course 42 --user 7 --role-id 5
```

Default Moodle role IDs:

| Role ID | Name             |
|---------|------------------|
| 1       | manager          |
| 2       | coursecreator    |
| 3       | editingteacher   |
| 4       | teacher          |
| 5       | student          |
| 6       | guest            |
| 7       | user             |

Confirm with your admin if your site has customized them.

### Generic wsfunction call (escape hatch)

```bash
moodle-pp-cli call \
  --function core_course_create_categories \
  --param 'categories[0][name]=Biology' \
  --param 'categories[0][parent]=0'
```

### Delete or unenroll

Mutations require `--yes`:

```bash
moodle-pp-cli course delete 42 --yes
moodle-pp-cli enrollment unenroll --course 42 --user 7 --yes
```

## Command Reference

- `moodle-pp-cli doctor` — verify base URL, token, and `core_webservice_get_site_info`
- `moodle-pp-cli course list` — list courses (`--id` repeatable)
- `moodle-pp-cli course get` — get courses by `--field`/`--value`
- `moodle-pp-cli course create` — create a course (`--fullname`, `--shortname`, `--category`)
- `moodle-pp-cli course update <course-id>` — update a course's mutable fields
- `moodle-pp-cli course delete <course-id>` — delete a course (requires `--yes`)
- `moodle-pp-cli user get` — get users matching `--field`/`--value` (repeatable values)
- `moodle-pp-cli user create` — create a user
- `moodle-pp-cli enrollment list --course <id>` — list enrolled users
- `moodle-pp-cli enrollment create` — enroll a user (`--course`, `--user`, `--role-id`)
- `moodle-pp-cli enrollment unenroll` — unenroll (requires `--yes`)
- `moodle-pp-cli call --function <wsfunction>` — call any wsfunction with raw `--param key=value` (repeatable)

## Conventions

- All commands print JSON; pass `--compact` for one-line output and `--agent` for agent-friendly defaults.
- `--dry-run` echoes the wsfunction, URL, and form params without calling Moodle.
- Mutations that destroy data (`course delete`, `enrollment unenroll`) refuse to run without `--yes`.
- Errors from Moodle return HTTP 200 with a JSON envelope (`exception`, `errorcode`, `message`); the client decodes and surfaces these as failures, not silent successes.

## Source boundaries

Only the official Moodle developer docs are authoritative for wsfunction shape, parameters, and behavior:

- API overview: https://moodledev.io/docs/5.0/apis
- Web services overview: https://docs.moodle.org/en/Using_web_services
- Function descriptions: each Moodle instance exposes them at `<wwwroot>/admin/webservice/documentation.php`

This is a hand-built scaffold; assignments, grades, modules, files, categories, cohorts, groups, and badges are out of scope until the surface is regenerated by `cli-printing-press`. Use `moodle-pp-cli call` as the escape hatch in the meantime.

## Cross-LMS course creation

Pair with `canvas-pp-cli` to provision the same course across both LMSes:

```bash
canvas-pp-cli course create --account 1 --name "Intro to Biology" --course-code BIO-101 --publish
moodle-pp-cli course create --fullname "Intro to Biology" --shortname BIO-101 --category 1
```
