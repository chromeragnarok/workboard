# File Protocol

## Canonical Files

- `project.yaml`
- `agents/*.yaml`
- `tickets/*/ticket.md`
- `tickets/*/spec.md`
- `tickets/*/plan.md`
- `tickets/*/result.md`
- `tickets/*/claims/*.yaml`
- `tickets/*/events/*.yaml`

## Derived Files

- `indexes/*.json`
- `queues/*.txt`

Derived files are safe to delete and regenerate. Do not treat them as the source of truth.

## Ticket Shape

```text
tickets/T-0001/
  ticket.md
  spec.md
  plan.md
  result.md
  claims/
  events/
```

## Ticket Field Expectations

- `ticket.md` frontmatter fields: `id`, `title`, `status`, `priority`, `created_at`, `updated_at`, `requester`, `owner`, `labels`, `dependencies`, `blocked_by`, `parent`, `children`, `spec`, `plan`, `result`
- `parent` is canonical on the child ticket and should point to one existing parent ticket or be null
- `children` is a synchronized mirror on the parent ticket and should match the set of child tickets whose canonical `parent` points at that parent
- `spec.md`, `plan.md`, and `result.md` frontmatter fields: `ticket_id`, `title`
- machine-readable timestamps should be UTC RFC3339
- `spec`, `plan`, and `result` should stay inside the ticket directory and usually point to `spec.md`, `plan.md`, and `result.md`

## Claim Shape

```yaml
version: 1
claim_id: claim_01HR1111111111111111111111
ticket_id: T-0001
actor_id: codex-019cf268
actor_type: agent
acquired_at: 2026-03-12T18:21:00Z
expires_at: 2026-03-12T19:06:00Z
intent:
  - implement
status: active
```

## Event Shape

```yaml
version: 1
event_id: evt_01HQ1111111111111111111111
ticket_id: T-0001
timestamp: 2026-03-12T18:20:44Z
actor:
  id: codex-019cf268
  type: agent
kind: worklog
summary: Implemented backend token generation and login endpoint
payload:
  outcome: partial
```

## Conflict And Recovery Rules

- Prefer creating new event files for shared activity.
- Resolved actor ids are canonical once written, whether they came from `--actor`, `WORKBOARD_ACTOR_ID`, or a Codex thread default.
- One active implementation claim should win.
- If claims conflict, earliest unexpired claim wins; tie-break by lexical `actor_id`.
- Keep both claims visible; never silently discard contested data.
- File watching is optional optimization, not a correctness dependency.

## Manual Edit Checklist

- Change only the canonical files that are necessary.
- Keep `ticket.md` short and easy to scan.
- Treat the child ticket's `parent` field as the source of truth if you are repairing parent-child relationships manually.
- If you edit a canonical `parent` value manually, update the parent's `children` mirror in the same repair and keep it sorted.
- Use explicit, safe writes when replacing single-owner files.
- When in doubt, append a new event file instead of rewriting shared history.
- Run `workboard validate [path]` after manual edits when the CLI is available.
