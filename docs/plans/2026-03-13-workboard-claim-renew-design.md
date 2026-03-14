# workboard claim renewal Design

## Goal

Add an explicit `workboard renew` command that extends a live claim without rewriting its acquisition history or changing implementation-claim winner ordering.

## Command Shape

The command surface becomes:

```bash
workboard renew [path] <ticket-id> --actor <actor-id> [--ttl-minutes <minutes>]
```

Behavior notes:

- `--actor` is required.
- `--ttl-minutes` is optional and defaults to `project.yaml.claim_policy.default_ttl_minutes`.
- The command exits with `0` on success, `1` on domain failures, and `2` on invalid CLI usage.

## Canonical Behavior

- `renew` resolves the board root the same way the other commands do, including `.workboard` redirects.
- It loads the caller's existing claim from `tickets/<id>/claims/<actor>.yaml`.
- Renewal requires the claim to be present, `status: active`, and unexpired relative to the current time.
- Renewal preserves:
  - `claim_id`
  - `ticket_id`
  - `actor_id`
  - `actor_type`
  - `acquired_at`
  - `intent`
- Renewal updates only `expires_at`.
- Renewal must never shorten a live claim. The replacement value should be the later of:
  - the current `expires_at`
  - `now + ttl`

## Winner Rules

- Implementation-claim ordering continues to be determined by `acquired_at`, then `actor_id`.
- Because `renew` does not rewrite `acquired_at`, renewing a winning implementation claim keeps the same winner.
- If the caller has an active implementation claim but no longer wins, `renew` fails and leaves canonical files unchanged.
- Non-implementation claims may renew as long as they are active and unexpired.
- Expired claims cannot renew; the actor must acquire a new claim instead.

## Event Behavior

- Successful renewal appends a `claim-renewed` event under `tickets/<id>/events/`.
- The event payload includes:
  - `claim_id`
  - `previous_expires_at`
  - `new_expires_at`
- Renewal does not mutate or remove prior claim events.

## Testing

Add CLI- and app-level coverage for:

- parsing `renew` usage, including required `--actor` and optional `--ttl-minutes`
- successful renewal with default TTL
- successful renewal with a TTL override
- preservation of `claim_id`, `acquired_at`, `actor_type`, and `intent`
- failure when the actor has no active claim
- failure when the claim is expired
- failure when the claim is released
- failure when an implementation claim is no longer the winning one
- `.workboard` redirected roots
- append-only `claim-renewed` event creation

## Documentation

Update the README command reference and examples to include `renew`, describe when to use it instead of `claim`, and call out that it preserves priority by keeping `acquired_at` unchanged.
