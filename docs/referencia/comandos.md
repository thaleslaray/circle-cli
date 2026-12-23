# Comandos

### access-groups

Manage access groups

- **`circle-cli access-groups create`** - Create Access Group
- **`circle-cli access-groups delete`** - Archive Access Group
- **`circle-cli access-groups list`** - List Access Groups
- **`circle-cli access-groups update`** - Update Access Group

### advanced-search

Manage advanced search

- **`circle-cli advanced-search`** - Advanced Search

### chat-preferences

Manage chat preferences

- **`circle-cli chat-preferences`** - Update Chat Preferences

### comments

Manage comments

- **`circle-cli comments create`** - Create Comment
- **`circle-cli comments delete`** - Destroy Comment
- **`circle-cli comments get`** - Show Comment
- **`circle-cli comments list`** - List Comments

### community

Manage community

- **`circle-cli community list`** - Get community details
- **`circle-cli community update`** - Update Community

### community-member-spaces

Manage community member spaces

- **`circle-cli community-member-spaces`** - List Community Member Spaces

### community-members

Manage community members

- **`circle-cli community-members create`** - Creates a community member with the given email. Avatar requires using the direct_upload flow first (upload to presigned URL, then use signed_id and url).
- **`circle-cli community-members delete`** - Deactivate a community member
- **`circle-cli community-members get`** - Show a community member
- **`circle-cli community-members list`** - List Community Members
- **`circle-cli community-members list-communitymembers`** - Search a community member
- **`circle-cli community-members update`** - Update a community member

### community-segments

Manage community segments

- **`circle-cli community-segments create`** - Creates a community segment
- **`circle-cli community-segments delete`** - Delete a community segment
- **`circle-cli community-segments list`** - List Community Segments
- **`circle-cli community-segments update`** - Updates an existing community segment

### course-lesson-progress

Manage course lesson progress

- **`circle-cli course-lesson-progress`** - Update Course Lesson Progress

### course-lessons

Manage course lessons

- **`circle-cli course-lessons create`** - Creates a lesson in a course section. section_id is required. Use rich_text_body instead of body_html for rich text content.
- **`circle-cli course-lessons delete`** - Delete a course lesson
- **`circle-cli course-lessons get`** - Show a course lesson
- **`circle-cli course-lessons list`** - List course lessons
- **`circle-cli course-lessons update`** - Updates a course lesson. Use rich_text_body instead of body_html for rich text content.

### course-sections

Manage course sections

- **`circle-cli course-sections create`** - Create a course section
- **`circle-cli course-sections delete`** - Delete a course section
- **`circle-cli course-sections get`** - Show a course section
- **`circle-cli course-sections list`** - List Course Sections
- **`circle-cli course-sections update`** - Update a course section

### direct-uploads

Manage direct uploads

- **`circle-cli direct-uploads`** - Creates a presigned URL for file upload. Upload the file via PUT to the returned direct_upload.url with the provided headers. The checksum is a base64-encoded MD5 hash of the file content.

### embeds

Manage embeds

- **`circle-cli embeds create`** - Creates an embed from a URL and returns the embed data with an sgid
- **`circle-cli embeds get`** - Retrieves an embed by its sgid

### event-attendees

Manage event attendees

- **`circle-cli event-attendees create`** - Create Event Attendee
- **`circle-cli event-attendees delete`** - Delete Event Attendee
- **`circle-cli event-attendees list`** - List Event Attendees

### events

Manage events

- **`circle-cli events create`** - Creates an event in an event-type space. space_id must be provided both at the top level and inside the event object.
- **`circle-cli events delete`** - Delete Event
- **`circle-cli events get`** - Get Event
- **`circle-cli events list`** - List Events
- **`circle-cli events update`** - Update Event

### flagged-contents

Manage flagged contents

- **`circle-cli flagged-contents create`** - Report Flagged Content
- **`circle-cli flagged-contents list`** - List Flagged Contents

### forms

Manage forms

- **`circle-cli forms delete`** - Deletes a form
- **`circle-cli forms get`** - Returns form details
- **`circle-cli forms list`** - List Forms
- **`circle-cli forms update`** - Updates a form with the provided parameters

### gamification

Manage gamification

- **`circle-cli gamification`** - Show Leaderboard

### invitation-links

Manage invitation links

- **`circle-cli invitation-links delete`** - Delete an invitation link by setting its status to deleted
- **`circle-cli invitation-links list`** - List Invitation Links

### live

Manage live

- **`circle-cli live get`** - Returns the raw VTT transcripts for a given live room. Transcripts are sourced from the recording blob's media transcript via a polymorphic association.
- **`circle-cli live list`** - Returns a paginated list of live rooms for the community.

### member-tags

Manage member tags

- **`circle-cli member-tags create`** - Creates a new member tag
- **`circle-cli member-tags delete`** - Deletes a member tag
- **`circle-cli member-tags get`** - Shows a member tag's details
- **`circle-cli member-tags list`** - Member Tags List
- **`circle-cli member-tags update`** - Updates a member tag

### messages

Manage messages

- **`circle-cli messages`** - Create Message

### page-profile-fields

Manage page profile fields

- **`circle-cli page-profile-fields`** - Get Page Profile Fields

### posts

Manage posts

- **`circle-cli posts create`** - Creates a basic post in a basic-type space. Use tiptap_body instead of body_html for rich text content.
- **`circle-cli posts delete`** - Delete Basic Post
- **`circle-cli posts get`** - Show Basic Post
- **`circle-cli posts list`** - List Basic Posts
- **`circle-cli posts update`** - Update Basic Post

### profile-fields

Manage profile fields

- **`circle-cli profile-fields`** - Profile Fields List

### space-group-member

Manage space group member

- **`circle-cli space-group-member`** - Show Space Group Member

### space-group-members

Manage space group members

- **`circle-cli space-group-members create`** - Create Space Group Member
- **`circle-cli space-group-members delete`** - Destroy Space Group Member
- **`circle-cli space-group-members list`** - List Space Group Members

### space-groups

Manage space groups

- **`circle-cli space-groups create`** - Create Space Group
- **`circle-cli space-groups delete`** - Delete Space Group
- **`circle-cli space-groups get`** - Show Space Group
- **`circle-cli space-groups list`** - List Space Groups
- **`circle-cli space-groups update`** - Update Space Group

### space-member

Manage space member

- **`circle-cli space-member`** - Show Space Member

### space-members

Manage space members

- **`circle-cli space-members create`** - Add Space Member
- **`circle-cli space-members delete`** - Remove Space Member
- **`circle-cli space-members list`** - List Space Members

### spaces

Manage spaces

- **`circle-cli spaces create`** - Creates a space. space_type defaults to "basic" if not provided. Use course_setting for course-type spaces. Access levels are controlled via is_private and is_hidden_from_non_members.
- **`circle-cli spaces delete`** - Delete a space
- **`circle-cli spaces get`** - Show a space
- **`circle-cli spaces list`** - List Spaces
- **`circle-cli spaces update`** - Update Space

### tagged-members

Manage tagged members

- **`circle-cli tagged-members create`** - Create Tagged Member
- **`circle-cli tagged-members delete`** - Delete Tagged Member
- **`circle-cli tagged-members get`** - Get Tagged Member
- **`circle-cli tagged-members list`** - List Tagged Members

### topics

Manage topics

- **`circle-cli topics create`** - Creates a topic
- **`circle-cli topics delete`** - Deletes a topic
- **`circle-cli topics get`** - Show topic details
- **`circle-cli topics list`** - Lists topics
- **`circle-cli topics update`** - Updates a topic

## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
circle-cli access-groups list

# JSON for scripting and agents
circle-cli access-groups list --json

# Filter to specific fields
circle-cli access-groups list --json --select id,name,status

# Dry run — show the request without sending
circle-cli access-groups list --dry-run

# Agent mode — JSON + compact + no prompts in one flag
circle-cli access-groups list --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries and `--ignore-missing` to delete retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Runtime Endpoint

This CLI resolves endpoint placeholders at runtime, so one installed binary can target different tenants or API versions without regeneration.

Endpoint environment variables:
- `CIRCLE_DEFAULT_HOST` resolves `{defaultHost}`

Base URL: `https://{defaultHost}/api/admin/v2`
