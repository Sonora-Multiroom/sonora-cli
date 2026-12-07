# Show the hub's failure reasons for play, transfer and routes

**Status:** Proposed, not started. Written 2026-12-06.

**Origin:** HUB-042 (API 0.1.36) and HUB-044 (API 0.1.37). Replaces the hub item `clients-adopt-play-failure-reason.md`.

**Depends on:** nothing. sonora-mcp takes the fix through the `hub` package after a tag of this repository.

**Effort:** Small.

## Problem

The hub tells a client what to do next (API 0.1.37):

- **422 with a `reason` on a link that could not be resolved** (HUB-042, extended by HUB-044): `INVALID_INPUT`
  (a YouTube link with no video id), `UNSUPPORTED_RESOURCE` (a playlist, channel, profile or page, or an unknown
  SoundCloud track), `PRIVATE_RESOURCE`, `BLOCKED_RESOURCE` (including a SoundCloud track the region may only
  preview), `UPSTREAM_AUTH_FAILED`, `UPSTREAM_UNAVAILABLE`, `UPSTREAM_PROTOCOL_ERROR`. The first four mean correct or
  drop the link; the last three mean try later.
- **409 on a refused request** (HUB-044): `OUTPUT_UNREACHABLE` (a configuration change and a restart clear it),
  `ROUTE_ENDED`, `ROUTE_NOT_LIVE` (retry once the route is live) and `STOPPED_BY_COMMAND` (a command stopped or
  replaced the request). A transfer of a route that no longer exists is 404.

The rule for a 409: a client retries none automatically, except `ROUTE_CHANGING_OUTPUTS`. Not `ROUTE_NOT_LIVE`
either: its caller retries once the route is live. Any other reason, `OUTPUT_UNREACHABLE` and `STOPPED_BY_COMMAND`
included, and an unknown one, is shown to the person, because a retry can undo a newer command or fail for good.

`sonora play`, `sonora transfer` and the route commands print the HTTP status and `detail` at most. The `reason`
is not read, so a person cannot tell a link to correct from a hub to wait for, and the `hub` package gives
sonora-mcp no typed reason to build on.

## Proposal

- Re-fetch `api/openapi.json` (published as `api.Spec`) at API 0.1.37 and note the version it was fetched at.
- In the `hub` package, put `reason` on the problem-details error and add constants for the values above; an
  unknown reason is kept as a plain string.
- Show `reason` and `detail` for a 409 and a 422 from `play`, `transfer` and route creation. Never retry a 409
  inside the client, except `ROUTE_CHANGING_OUTPUTS`.
- Tag a release, then bump sonora-mcp (`go get github.com/Sonora-Multiroom/sonora-cli@vX.Y.Z`).

## Open questions

- Should `STOPPED_BY_COMMAND` (a newer command won) be shown as an error at all, or only at a verbose level?
