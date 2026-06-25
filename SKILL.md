---
name: pp-circle
description: "Every Circle Admin API operation, plus a local cache that makes member audits, bulk ops, and analytics free of API quota. Trigger phrases: `list my circle members`, `sync my circle community`, `find inactive members in circle`, `audit circle members missing profile fields`, `move circle members to a space`, `export my circle community`, `use circle`, `run circle`."
author: "thaleslaray"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - circle-cli
    install:
      - kind: go
        bins: [circle-cli]
        module: github.com/mvanhorn/printing-press-library/library/social-and-messaging/circle/cmd/circle-cli
---

# Circle — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `circle-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer. It defaults binaries to `$HOME/.local/bin` on macOS/Linux and `%LOCALAPPDATA%\Programs\PrintingPress\bin` on Windows:
   ```bash
   npx -y @mvanhorn/printing-press-library install circle --cli-only
   ```
2. Verify: `circle-cli --version`
3. Ensure the reported install directory is on `$PATH` for the agent/runtime that will invoke this skill.

If the `npx` install fails (no Node, offline, etc.), fall back to a direct Go install (requires Go 1.26.4 or newer). This installs into `$GOPATH/bin` (default `$HOME/go/bin`), so add that directory to `$PATH` instead:

```bash
go install github.com/mvanhorn/printing-press-library/library/social-and-messaging/circle/cmd/circle-cli@latest
```

If `--version` reports "command not found" after install, the runtime cannot see the binary directory on `$PATH`. Do not proceed with skill commands until verification succeeds.

circle-cli mirrors the full Circle Admin V2 surface and adds what the thin Circle ecosystem never had: a local SQLite cache with offline full-text search, quota-aware preflight, dry-run bulk member ops, and CLI-native analytics and export. Because Circle bills failed and repeated reads against your monthly quota, answering questions from the local cache is a money-saver, not just a speed-up.

## When to Use This CLI

Use this CLI to operate a Circle community you administer: bulk member lifecycle (invite, tag, move, ban), moderation, posting, and analytics. It is strongest when you sync once and then run repeated audits, searches, and reports offline, which avoids burning Circle's monthly API quota. Reach for it whenever an agent needs structured, scriptable access to Circle community data.

## Anti-triggers

Do not use this CLI for:
- Do not use this CLI for member-facing app features that act on behalf of an individual logged-in member — that is Circle's Headless Member API, not the Admin API.
- Do not use it to manage Circle webhooks or automation workflows — those are UI-only and not exposed by the API.
- Do not rely on cached data for real-time moderation freshness — query the live flagged-contents endpoint for that.

## Unique Capabilities

These capabilities aren't available in any other tool for this API.

### Quota-saving local intelligence
- **`resolve`** — Turn a fuzzy name, email, or slug into the exact typed ID you need for any write, instantly and with zero API calls.

  _Reach for this before any write that needs an ID — it never burns quota and never 429s._

  ```bash
  circle-cli resolve "vip lounge" --type space --json
  ```
- **`quota`** — Validate your token, check your rate limit, and estimate what a bulk op will cost before you run it.

  _Use before any bulk operation to avoid blind-burning paid quota or hitting a silent 403._

  ```bash
  circle-cli quota --plan "bulk --add-to-space VIP" --json
  ```

### Member audits
- **`audit members`** — Find members missing required profile fields or not assigned to any space, so onboarding gaps are visible at a glance.

  _Run after sync to surface incomplete or stranded members the API can't query for._

  ```bash
  circle-cli audit members --missing bio --not-in-any-space --json
  ```
- **`audit duplicates`** — Surface duplicate members (same email or name) and orphaned memberships pointing at deleted spaces.

  _Use for community hygiene before a migration or billing reconciliation._

  ```bash
  circle-cli audit duplicates --by email --json
  ```
- **`inactive`** — Find members who haven't posted or commented in N days, for re-engagement or pruning.

  _Use to build re-engagement or cleanup lists without paging the whole community live._

  ```bash
  circle-cli inactive --days 90 --select id,email,last_activity --json
  ```

### Bulk operator ops
- **`bulk`** — Preview exactly which members change space, tag, or role before committing, then apply only the real deltas.

  _Use for any mass membership change — the dry-run diff makes paid writes safe and minimal._

  ```bash
  circle-cli bulk --filter "tag:trial" --add-to-space "VIP Lounge" --dry-run
  ```

### Analytics & export
- **`digest`** — One screen of what changed in your community since a time window: new members, new posts, top threads.

  _Use as a daily standup for your community without N live calls._

  ```bash
  circle-cli digest --since 24h --json
  ```
- **`analytics engagement`** — Per-space and per-member engagement, posting cadence, and a true leaderboard built from your own data.

  _Use for content/community health reporting the Circle dashboard doesn't expose via CLI._

  ```bash
  circle-cli analytics engagement --by space --top 20 --json
  ```
- **`export-all`** — Dump members, spaces, posts, and comments to CSV or JSON for backup, BI, or compliance in one command.

  _Use for periodic backups or feeding a warehouse without burning live quota._

  ```bash
  circle-cli export-all --format csv --out ./backup
  ```

### Course authoring
- **`lesson add`** — Add a course lesson to a section by name, with the body inline or from a markdown file, previewed before it posts.

  _Use to publish lessons from your editor or repo without clicking through the Circle UI._

  ```bash
  circle-cli lesson add --course "Onboarding" --section "Week 1" --title "Intro" --file intro.md --dry-run
  ```

## Command Reference

**access-groups** — Manage access groups

- `circle-cli access-groups create` — Create Access Group
- `circle-cli access-groups delete` — Archive Access Group
- `circle-cli access-groups list` — List Access Groups
- `circle-cli access-groups update` — Update Access Group

**advanced-search** — Manage advanced search

- `circle-cli advanced-search` — Advanced Search

**chat-preferences** — Manage chat preferences

- `circle-cli chat-preferences` — Update Chat Preferences

**comments** — Manage comments

- `circle-cli comments create` — Create Comment
- `circle-cli comments delete` — Destroy Comment
- `circle-cli comments get` — Show Comment
- `circle-cli comments list` — List Comments

**community** — Manage community

- `circle-cli community list` — Get community details
- `circle-cli community update` — Update Community

**community-member-spaces** — Manage community member spaces

- `circle-cli community-member-spaces` — List Community Member Spaces

**community-members** — Manage community members

- `circle-cli community-members create` — Creates a community member with the given email.
- `circle-cli community-members delete` — Deactivate a community member
- `circle-cli community-members get` — Show a community member
- `circle-cli community-members list` — List Community Members
- `circle-cli community-members list-communitymembers` — Search a community member
- `circle-cli community-members update` — Update a community member

**community-segments** — Manage community segments

- `circle-cli community-segments create` — Creates a community segment
- `circle-cli community-segments delete` — Delete a community segment
- `circle-cli community-segments list` — List Community Segments
- `circle-cli community-segments update` — Updates an existing community segment

**course-lesson-progress** — Manage course lesson progress

- `circle-cli course-lesson-progress` — Update Course Lesson Progress

**course-lessons** — Manage course lessons

- `circle-cli course-lessons create` — Creates a lesson in a course section. section_id is required.
- `circle-cli course-lessons delete` — Delete a course lesson
- `circle-cli course-lessons get` — Show a course lesson
- `circle-cli course-lessons list` — List course lessons
- `circle-cli course-lessons update` — Updates a course lesson. Use rich_text_body instead of body_html for rich text content.

**course-sections** — Manage course sections

- `circle-cli course-sections create` — Create a course section
- `circle-cli course-sections delete` — Delete a course section
- `circle-cli course-sections get` — Show a course section
- `circle-cli course-sections list` — List Course Sections
- `circle-cli course-sections update` — Update a course section

**direct-uploads** — Manage direct uploads

- `circle-cli direct-uploads` — Creates a presigned URL for file upload. Upload the file via PUT to the returned direct_upload.

**embeds** — Manage embeds

- `circle-cli embeds create` — Creates an embed from a URL and returns the embed data with an sgid
- `circle-cli embeds get` — Retrieves an embed by its sgid

**event-attendees** — Manage event attendees

- `circle-cli event-attendees create` — Create Event Attendee
- `circle-cli event-attendees delete` — Delete Event Attendee
- `circle-cli event-attendees list` — List Event Attendees

**events** — Manage events

- `circle-cli events create` — Creates an event in an event-type space. space_id must be provided both at the top level and inside the event object.
- `circle-cli events delete` — Delete Event
- `circle-cli events get` — Get Event
- `circle-cli events list` — List Events
- `circle-cli events update` — Update Event

**flagged-contents** — Manage flagged contents

- `circle-cli flagged-contents create` — Report Flagged Content
- `circle-cli flagged-contents list` — List Flagged Contents

**forms** — Manage forms

- `circle-cli forms delete` — Deletes a form
- `circle-cli forms get` — Returns form details
- `circle-cli forms list` — List Forms
- `circle-cli forms update` — Updates a form with the provided parameters

**gamification** — Manage gamification

- `circle-cli gamification` — Show Leaderboard

**invitation-links** — Manage invitation links

- `circle-cli invitation-links delete` — Delete an invitation link by setting its status to deleted
- `circle-cli invitation-links list` — List Invitation Links

**live** — Manage live

- `circle-cli live get` — Returns the raw VTT transcripts for a given live room.
- `circle-cli live list` — Returns a paginated list of live rooms for the community.

**member-tags** — Manage member tags

- `circle-cli member-tags create` — Creates a new member tag
- `circle-cli member-tags delete` — Deletes a member tag
- `circle-cli member-tags get` — Shows a member tag's details
- `circle-cli member-tags list` — Member Tags List
- `circle-cli member-tags update` — Updates a member tag

**messages** — Manage messages

- `circle-cli messages` — Create Message

**page-profile-fields** — Manage page profile fields

- `circle-cli page-profile-fields` — Get Page Profile Fields

**posts** — Manage posts

- `circle-cli posts create` — Creates a basic post in a basic-type space. Use tiptap_body instead of body_html for rich text content.
- `circle-cli posts delete` — Delete Basic Post
- `circle-cli posts get` — Show Basic Post
- `circle-cli posts list` — List Basic Posts
- `circle-cli posts update` — Update Basic Post

**profile-fields** — Manage profile fields

- `circle-cli profile-fields` — Profile Fields List

**space-group-member** — Manage space group member

- `circle-cli space-group-member` — Show Space Group Member

**space-group-members** — Manage space group members

- `circle-cli space-group-members create` — Create Space Group Member
- `circle-cli space-group-members delete` — Destroy Space Group Member
- `circle-cli space-group-members list` — List Space Group Members

**space-groups** — Manage space groups

- `circle-cli space-groups create` — Create Space Group
- `circle-cli space-groups delete` — Delete Space Group
- `circle-cli space-groups get` — Show Space Group
- `circle-cli space-groups list` — List Space Groups
- `circle-cli space-groups update` — Update Space Group

**space-member** — Manage space member

- `circle-cli space-member` — Show Space Member

**space-members** — Manage space members

- `circle-cli space-members create` — Add Space Member
- `circle-cli space-members delete` — Remove Space Member
- `circle-cli space-members list` — List Space Members

**spaces** — Manage spaces

- `circle-cli spaces create` — Creates a space. space_type defaults to 'basic' if not provided. Use course_setting for course-type spaces.
- `circle-cli spaces delete` — Delete a space
- `circle-cli spaces get` — Show a space
- `circle-cli spaces list` — List Spaces
- `circle-cli spaces update` — Update Space

**tagged-members** — Manage tagged members

- `circle-cli tagged-members create` — Create Tagged Member
- `circle-cli tagged-members delete` — Delete Tagged Member
- `circle-cli tagged-members get` — Get Tagged Member
- `circle-cli tagged-members list` — List Tagged Members

**topics** — Manage topics

- `circle-cli topics create` — Creates a topic
- `circle-cli topics delete` — Deletes a topic
- `circle-cli topics get` — Show topic details
- `circle-cli topics list` — Lists topics
- `circle-cli topics update` — Updates a topic


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
circle-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Recipes

### Daily community standup

```bash
circle-cli digest --since 24h --json
```

New members, posts, and top threads since yesterday, computed from the local cache.

### Find and re-engage lapsed members

```bash
circle-cli inactive --days 60 --select id,email,last_activity --json
```

Lists members with no post or comment in the window, ready to pipe into a tag or DM step.

### Safe bulk space move

```bash
circle-cli bulk --filter "tag:trial" --add-to-space "VIP Lounge" --dry-run
```

Shows the exact membership diff before any paid write is made.

### Narrow a large member list for an agent

```bash
circle-cli community-members list --agent --select records.id,records.email,records.name
```

Returns only the fields an agent needs from Circle's verbose member payload using dotted --select paths.

### Full backup before a migration

```bash
circle-cli export-all --format csv --out ./backup
```

Dumps members, spaces, posts, and comments locally with zero additional API calls.

## Auth Setup

Create an Admin API V2 token in your community under Settings > Developers > Tokens, then set CIRCLE_API_TOKEN. The token is sent as `Authorization: Bearer <token>`. Requires a Circle Business plan or above.

Run `circle-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  circle-cli access-groups list --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success, and `--ignore-missing` only when a missing delete target should count as success

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal AND no machine-format flag (`--json`, `--csv`, `--compact`, `--quiet`, `--plain`, `--select`) is set — piped/agent consumers and explicit-format runs get pure JSON on stdout.

## Paths and state

Agents should treat the CLI's path resolver as part of the runtime contract:

- Use `--home <dir>` for one invocation, or set `CIRCLE_HOME=<dir>` to relocate all four path kinds under one root.
- Use per-kind env vars only when a specific kind must diverge: `CIRCLE_CONFIG_DIR`, `CIRCLE_DATA_DIR`, `CIRCLE_STATE_DIR`, `CIRCLE_CACHE_DIR`.
- Resolution order is per-kind env var, `--home`, `CIRCLE_HOME`, XDG (`XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`), then platform defaults.
- `config` contains settings like `config.toml` and profiles. `data` contains `credentials.toml`, `data.db`, cookies, and auth sidecars. `state` contains persisted queries, jobs, and `teach.log`. `cache` contains regenerable HTTP/cache files.
- Stored secrets live in `credentials.toml` under the data dir. Existing legacy `config.toml` secrets are read for compatibility and leave `config.toml` on the first auth write.
- Run `circle-cli doctor --fail-on warn` to surface path and credential-location warnings. `agent-context` exposes a schema v4 `paths` block for agents that need the resolved dirs.
- For MCP, pass relocation through the MCP host config. The MCP binary does not inherit CLI flags:

  ```json
  {
    "mcpServers": {
      "circle": {
        "command": "circle-cli-mcp",
        "env": {
          "CIRCLE_HOME": "/srv/circle"
        }
      }
    }
  }
  ```

Fleet precedence: an inherited per-kind env var overrides an explicit `--home` for that kind. Use `CIRCLE_HOME` or per-kind vars as durable fleet levers, and use `--home` only for a single invocation. Relocation is not reversible by unsetting env vars; move files manually before clearing `CIRCLE_HOME`, or `doctor` will not find credentials left under the former root.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
circle-cli feedback "the --since flag is inclusive but docs say exclusive"
circle-cli feedback --stdin < notes.txt
circle-cli feedback list --json --limit 10
```

Entries are stored locally as `feedback.jsonl` under the resolved data dir. They are never POSTed unless `CIRCLE_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `CIRCLE_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
circle-cli profile save briefing --json
circle-cli --profile briefing access-groups list
circle-cli profile list --json
circle-cli profile show briefing
circle-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `circle-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

1. Install the MCP server:
   ```bash
   go install github.com/mvanhorn/printing-press-library/library/social-and-messaging/circle/cmd/circle-cli-mcp@latest
   ```
2. Register with Claude Code:
   ```bash
   claude mcp add circle-cli-mcp -- circle-cli-mcp
   ```
3. Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which circle-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   circle-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `circle-cli <command> --help`.
