# TinySpec: Adopt the play failure reason (HUB-042, API 0.1.36)

**Branch**: feat/play-failure-reason-hub-042
**Date**: 2026-12-06
**Status**: done (not released)
**Complexity**: small

## What

Since API 0.1.36 the hub answers 422 to `play` and to a route start with a `reason` when a link cannot
be resolved. The CLI shows only `detail` and gives the person no next step. Show what to do (correct
the link, not playable, try later) and bring `api/openapi.json` up to the hub's 0.1.36 document.
Origin: hub backlog `clients-adopt-play-failure-reason.md`; contract
`sonora-multiroom/specs/042-resolve-before-register/contracts/rest-errors.md`.

## Context

| File | Role |
|------|------|
| `api/openapi.json` | Modified: re-fetch from the hub (0.1.36); check the diff is only HUB-042's |
| `hub/errors.go` | Modified: seven reason constants, friendly 422 text by reason |
| `hub/play.go`, `hub/routes.go` | Context: both already decode `reason` into `APIError` on 422 |
| `internal/cli/exitcode/exitcode.go` | Context: 422 stays `ClassRouteFailed`, exit 8 |
| `tests/contract/` | New test for play and route 422 with each reason |
| `tests/unit/` | New table test for `ClassifyError` |
| `README.md`, `.specify/memory/changelog.md` | Modified: note the new messages |

## Requirements

1. A 422 from `play` or `route` whose `reason` is `INVALID_INPUT` or `UNSUPPORTED_RESOURCE` prints the
   hub's `detail` and "correct the link"; `PRIVATE_RESOURCE` or `BLOCKED_RESOURCE` prints it and "this
   link cannot be played"; `UPSTREAM_AUTH_FAILED`, `UPSTREAM_UNAVAILABLE` or `UPSTREAM_PROTOCOL_ERROR`
   prints it and "try again later".
2. An unknown `reason`, a missing one (give-way 422), or an empty `detail` behaves as today: the
   general message, class `ClassRouteFailed`, exit 8. No new exit code.
3. `--json` output and the 409 handling are unchanged.
4. `api/openapi.json` reports API 0.1.36, and `api.Spec` still embeds it.
5. The hub's `detail` is printed as received; the CLI adds only the hint line.

## Plan

1. Write the failing tests first (constitution VI): contract tests with a mock hub for `play` and
   `route` with each of the seven reasons, an unknown one, and none; unit table for `ClassifyError`.
2. Re-fetch `api/openapi.json` from `http://multiroom.lan:8080/api-docs` (read-only GET) and review
   the diff.
3. Add exported reason constants to `hub/errors.go` with godoc (public package, VII) and the 422
   branch of `ClassifyError`.
4. Run `gofmt -l .`, `go vet ./...`, `go test ./...`.
5. README; the changelog entry comes with tinyspec-archive; then the release tag and the `sonora-mcp` bump follow separately.

## Tasks

- [x] Contract and unit tests for the 422 reasons (red first)
- [x] Re-fetch and review `api/openapi.json` (0.1.36)
- [x] Reason constants and 422 messages in `hub/errors.go`
- [x] README (the changelog entry comes with tinyspec-archive)
- [x] `gofmt`, `go vet`, `go test ./...` clean

## Done When

- [x] All tasks checked off
- [x] Tests pass, no lint errors
- [x] Live check on 2026-12-06 (hub 0.1.36, `office` output, read-only: no route or input created): a link that failed to resolve showed "; try again later"; a 422 with no reason (`not-a-link`) kept the general message;
      never a request that plays audio

## Open questions

- Does the hub's `detail` already say what to do? If so the hint line is redundant; decide when the
  tests show real `detail` text.
- Exit 8 for every reason is kept; a split by reason is not worth a new code.
