# TinySpec: Show what to do about the hub's new 409 refusals (HUB-044, API 0.1.37)

**Branch**: feat/refusal-reasons-hub-044
**Date**: 2026-12-07
**Status**: done (not released)
**Complexity**: small

## What

API 0.1.37 adds four 409 reasons. The CLI already decodes `reason` and prints the hub's `detail`, but
gives no next step, `hub` has no constants for them, and the exit-14 text ("change that state and
retry") is wrong for some. Add constants and a hint per reason, as HUB-042 did for 422.
Origin: backlog `play-failure-reason.md`; contract `sonora-multiroom/docs/api/error-contract.md`.

## Context

| File | Role |
|------|------|
| `hub/errors.go` | Modified: four constants, hint in the 409 branch, `APIError.Reason` godoc |
| `api/openapi.json` | Modified: re-fetch at 0.1.37 (on 2026-12-07 only descriptions and version differ) |
| `tests/contract/refusal_reasons_test.go` | New: each reason on play, route and transfer |
| `internal/cli/route/transfer.go` | Context: retries only `IsTransientConflict`; no change |
| `README.md` | Modified: exit code 14 |

## Requirements

1. A 409 from `play`, `route` or `transfer` prints the hub's `detail`. For `ROUTE_ENDED` and
   `ROUTE_NOT_LIVE` it adds `; ` and the hint. For the other two the hub's `detail` already says what to
   do, so the hint is used only when there is no `detail`:
   - `OUTPUT_UNREACHABLE`: "retrying will not help until the hub's configuration changes and it restarts"
   - `ROUTE_ENDED`: "start it again if still wanted"
   - `ROUTE_NOT_LIVE`: "retry once the route is live"
   - `STOPPED_BY_COMMAND`: "a newer command stopped or replaced it; retrying could undo that command"
2. With an empty `detail` and `title`, one of these reasons prints "the hub refused the request" and the
   hint, not the general "change that state and retry" text.
3. All four exit 14 and are never retried: `IsTransientConflict` is false and `transfer` sends one request.
4. `hub` exports `ReasonOutputUnreachable`, `ReasonRouteEnded`, `ReasonRouteNotLive` and
   `ReasonStoppedByCommand` with self-contained godoc.
5. Every other 409 (unknown reason included), the 422 hints and `--json` output are unchanged.
6. `api/openapi.json` reports 0.1.37 and `api.Spec` still embeds it.

This amends FR-137 ("the hub's `detail` alone") for these four reasons.

## Plan

1. Write the failing tests first (constitution VI) against a mock hub.
2. Re-fetch `api/openapi.json` from `http://multiroom.lan:8080/api-docs` (read-only GET); review the diff.
3. Add the constants and a `refusalHint` function beside `resolutionHint` in `hub/errors.go`.
4. Update the README, then run `gofmt -l .`, `go vet ./...`, `go test ./...`.
5. After merge, separately: tag a release, bump `sonora-mcp`, delete the backlog item and its index row.

## Tasks

- [x] Contract tests for the four reasons, with and without `detail` (red first)
- [x] Test that `transfer` sends one request for each of them
- [x] Re-fetch and review `api/openapi.json`
- [x] Constants, hints and godoc in `hub/errors.go`
- [x] README exit codes
- [x] `gofmt`, `go vet`, `go test ./...` clean

## Done When

- [x] All tasks checked off
- [x] Tests pass, no lint errors
- [x] No live request that plays audio or changes a speaker without the owner's permission

## Live verification (2026-12-07, hub 0.1.37)

Run with the owner's permission, `office` and `kitchen` at volume 10; volumes and `bathroom`'s disabled
state restored, no routes or open playback devices left.

- `OUTPUT_UNREACHABLE` (`play` to `bathroom`, enabled for the test) and `STOPPED_BY_COMMAND` (a newer
  `play` on `office`): exit 14. The first build appended the hint to a `detail` that already said it
  (`...retry.; retrying...`); requirement 1 was changed for this.
- `ROUTE_NOT_LIVE` (`transfer` of a starting route) and `ROUTE_ENDED` (`transfer` of a short
  `piper-local` announcement): exit 14, `detail` and hint.
- All four were re-run the same day on the changed build (`9e56c1b`): exit 14, the first two printed the
  hub's `detail` alone and the other two `detail` and hint.

## Open questions

- The backlog says to show `reason` and `detail`. This spec shows a hint instead of the raw code,
  matching the 422 behaviour; `--verbose` is not changed.
- `STOPPED_BY_COMMAND` stays an error (exit 14): the request did not take effect.
