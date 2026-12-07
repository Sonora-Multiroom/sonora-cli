# Sonora Multiroom CLI

A fast, scriptable command-line client for the [Multiroom Audio Hub API](api/openapi.json) —
control real-time audio routing, volume, and mute across your speakers from the terminal.

```
sonora get outputs
```

## Installation

### Scoop (Windows)

```
scoop bucket add sonora https://github.com/Sonora-Multiroom/scoop-bucket
scoop install sonora
```

### Building from source

```
make build
```

Produces `sonora.exe` (or `sonora` on Unix), with the version injected from `git describe`.

No Go toolchain installed? Use `make docker-build` to build the Linux binary inside a
`golang:1.27-alpine` container instead.

## Commands

Usage: `sonora <verb> <resource>[/<id>] [flags]`

Run `sonora help` (or `-h`/`--help`, or `sonora` with no arguments) to print this command
table, common flags, and examples from the terminal.

| Verb | Resources | Aliases |
| --- | --- | --- |
| `get <resource>[/<id>]` | `inputs`, `outputs`, `groups`, `routes` | `in`, `out`, `gr`, `rt` |
| `list <resource>` | same four, collection form only | same |
| `create inputs/<id> <uri>` | `inputs` only | `in` |
| `rename inputs/<id> <name>\|--reset` | `inputs` only | `in` |
| `keep inputs/<id>` | `inputs` only | `in` |
| `delete <resource>/<id>` | `routes`, `inputs` | `rt`, `in` |
| `stop routes[/<id>]` | bare = stop all; `/<id>` = alias of `delete routes/<id>` | `rt` |
| `stop <resource>/<id>` | `outputs`, `groups` — stop every route in scope | `out`, `gr` |
| `pause routes/<id>` | `routes` only | `rt` |
| `resume routes/<id>` | `routes` only | `rt` |
| `enable <resource>/<id>` | `inputs`, `outputs`, `groups` | `in`, `out`, `gr` |
| `disable <resource>/<id>` | `inputs`, `outputs`, `groups` | `in`, `out`, `gr` |
| `mute <resource>/<id>` | `outputs`, `groups` | `out`, `gr` |
| `unmute <resource>/<id>` | `outputs`, `groups` | `out`, `gr` |
| `get info` | which hub is running and since when (hub 0.1.33+) | — |
| `list chimes`, `get chimes[/<id>]` | the chimes the hub can play before a route (hub 0.1.34+) | — |
| `get master-mute` | system-wide singleton, no id | — |
| `mute all` / `unmute all` | system-wide singleton, no id | — |
| `set <resource>/<id> volume <0-100>` | `outputs`, `groups`, `routes` | `out`, `gr`, `rt` |
| `speak <text\|-> <resource>/<id>` | `outputs`, `groups` (hub TTS extension) | `out`, `gr` |
| `get tts-cache` | TTS audio-cache statistics (hub TTS extension) | — |
| `clear tts-cache [--provider]` | clear TTS audio-cache entries (hub TTS extension) | — |
| `list tts-voices --provider <name>` | a TTS provider's voices (hub TTS extension) | — |
| `warm tts-cache <text\|->` | synthesize a phrase into the TTS cache, playing nothing (hub 0.1.33+, TTS extension) | — |
| `search radio-stations [name]` | search the radio catalogue (hub radio extension 0.2.0+) | — |
| `get radio-stations/<uuid>` | one radio station | — |
| `list radio-countries`, `radio-languages`, `radio-tags` | browse the catalogue (`get` works too) | — |

`get <resource>` (no id) and `list <resource>` return the collection; `get <resource>/<id>`
returns a single item by id. `list` is an exact synonym of `get` for the collection form —
`list <resource>/<id>` is a usage error, since `list` never takes an id. Aliases are
interchangeable with full resource names everywhere a resource path appears, e.g.
`sonora get out/office-speaker` is identical to `sonora get outputs/office-speaker`.

`create inputs/<input-id> <uri> --display-name <name> [--auto-remove] [--persistent] [--disabled]` registers
a new ephemeral input and prints the created input record. `--display-name` is required;
`--auto-remove` removes the input once its route stops, and `--disabled` creates it disabled
(enabled by default). `--default-join-mode MODE` sets the [join mode](#join-modes) for routes from
this input that name none; without it, the input declares none and its routes use `REPLACE`.
`--persistent` (hub 0.1.35 or later) makes the hub keep the input across restarts (origin `STORED`);
it cannot be combined with `--auto-remove`. Only `inputs` supports creation today.

```
sonora create inputs/doorbell <uri> --display-name Doorbell --default-join-mode duck_others
```

`keep inputs/<input-id>` promotes a runtime input, such as one made by `play`, to a kept one: it
stops auto-removing and survives a hub restart, and a route playing it is not touched. An input
that is already kept is returned unchanged; one from the hub's configuration cannot be promoted
(400). Requires hub 0.1.35 or later. Input records show `origin` (`CONFIGURATION`, `STORED` or
`RUNTIME`), `playable` and, when it is false, `unplayableReason` (for example a kept input whose
extension is not running); a route from an unplayable kept input is refused with 409. A full store
(`INPUT_STORE_FULL`) and a taken id (`INPUT_ID_TAKEN`) are 409s too, and a store that cannot be
written is a 500 whose message names the cause.

`rename inputs/<input-id> <name>` changes an input's display name without interrupting its
playback and prints the input record; `rename inputs/<input-id> --reset` restores the original
name. Quote a name that contains spaces. The hub trims the name and allows at most 64
characters. A rename lasts until the hub restarts for a configured input, and until removal for
a runtime input. Requires hub 0.1.27 or later.

`delete routes/<id>` stops playback and removes the route; `stop routes/<id>` is an exact
alias. `delete inputs/<id>` removes a previously created ephemeral input (static,
YAML-configured inputs cannot be deleted). `routes` and `inputs` support deletion today.

`stop routes` (no id) stops every active route system-wide; `stop outputs/<id>` stops every
route for that output, including a group route it belongs to (a single output can't be
detached from a live group route); `stop groups/<id>` stops every route for that group,
including routes addressed directly to its member outputs. All three are idempotent — nothing
in scope still succeeds and reports zero routes stopped — and print a `stoppedCount`/
`stoppedRoutes` confirmation. `stop outputs/<id>`/`stop groups/<id>` 404 on an unknown id;
`stop routes` never does. `stop inputs/<id>` is not supported.

`pause routes/<id>` and `resume routes/<id>` pause or resume an active route's playback and
print the updated `routeId`/`paused`/`status` confirmation. Both are idempotent — pausing an
already-paused route (or resuming an already-active one) still succeeds. Only `routes`
supports pause/resume today.

`enable <resource>/<id>` and `disable <resource>/<id>` set the input's, output's, or group's
enabled state, and change playback that is already running:

- disabling an input stops every route playing it, including paused routes and routes sharing its
  hardware input, and removes an input registered with auto-remove;
- disabling a group stops the routes addressed to it, while routes addressed to a member keep
  playing;
- disabling an output takes it out of every route playing on it: a route addressed to it stops, and
  a group route keeps playing on its other members;
- enabling an output puts it back into the live group routes of its enabled groups, under the same
  route ID, and a route stopped by the disable does not come back;
- enabling an input or a group starts nothing.

`inputs`, `outputs`, and `groups` support enable/disable today.

`mute <resource>/<id>` and `unmute <resource>/<id>` set the output's or group's muted state.
Only `outputs` and `groups` support mute/unmute today.

`get master-mute` fetches the system-wide master-mute state; `mute all` and `unmute all` set
it. All three print a bare `{muted: bool}` record. `master-mute` and `all` are singleton
keywords, not `<resource>/<id>` paths — `master-mute` never takes an id and has no `list` form.
Master mute is a layer above each output's own mute: `mute all` silences every output, and
`unmute all` restores each output's own mute, so an output muted on its own stays muted.

`get info` shows which hub the CLI is talking to: `product` (always `multiroom`), `version`,
`apiVersion`, and, when the hub sends them, `startedAt` (an RFC 3339 time that changes only when the
hub restarts) and `uptimeSeconds`. `version` and `apiVersion` can be `unknown`; do not assume
semantic versions. It takes no arguments and has no `list` form. A hub older than 0.1.33 answers
`this hub does not offer hub info (needs hub 0.1.33 or later)` and exits 3; every other command
keeps working with such a hub.

```yaml
product: "multiroom"
version: "0.1.33"
apiVersion: "0.1.33"
startedAt: "2026-11-06T10:06:59.512Z"
uptimeSeconds: 16981
```

`set outputs/<id> volume <0-100>` and `set groups/<id> volume <0-100>` set the output's or
group's volume level and print the applied `outputId`/`groupId`/`volume`/`updatedAt`
confirmation. `set routes/<id> volume <0-100>` sets one route's own volume (hub 0.1.29 and
later): the route plays at it on every output it plays on, no output's volume changes, and the
command prints the route. A route volume cannot be removed once set, only changed. Only `volume`
can be set today.

`transfer routes/<route-id> <outputs|groups>/<target-id>` seamlessly moves an active route's
playback to a new output or group without interruption. The route keeps its `routeId` (hub
0.1.22 and later), so stored references stay valid. Right after an output is enabled, the hub
may briefly refuse a transfer while the route is still adding that output; the refusal clears by
itself, and `transfer` retries it for a moment before giving up.

`route inputs/<input-id> <outputs|groups>/<target-id>` starts a route from an existing input to an
output or group and prints the route. `--join-mode MODE` sets how it joins what already plays on
the target; without it, the hub uses the input's default join mode, else `REPLACE`. `--chime ID|none`
starts it with a [chime](#chimes).

```
sonora route inputs/doorbell groups/downstairs --join-mode mix
sonora route inputs/doorbell groups/downstairs --chime ding
```

`play` wraps a single hub operation: instant playback of an audio URI to an output or output
group, creating the ephemeral input and route in one call —
`sonora play <uri> <outputs|groups>/<id>`. It returns as soon as the hub accepts the request
(no polling for the route to become active). The target's type is given directly by the
`outputs/`/`groups/` path prefix. `--output-volume N` (0-100) sets the target's volume before
playback starts, and it stays after playback ends. `--route-volume N` (0-100) plays this playback
alone at that volume, whatever the target's volume, and the room's volume control does not reach
it: meant for announcements and alerts, not music. `--ducking-level DB` (-60 to 0, decimals
allowed) says how far a `--join-mode DUCK_OTHERS` playback lowers what else plays; with any other
join mode it is a usage error. The three flags need hub 0.1.29 or later. The optional
`--display-name NAME` sets the ephemeral input's display name, and the hub keeps a name you give
as it is; without it, the hub names a SoundCloud or YouTube link "Title — Uploader" and anything
else with a generated name. The output shows that name as `displayName` when the hub reports it
(hub 0.1.28 and later). `--join-mode MODE` sets how the playback joins what already plays on the
target; without it, `REPLACE`. `--chime ID|none` starts it with a [chime](#chimes).

```
sonora play <uri> outputs/kitchen --join-mode duck_others
sonora play <uri> outputs/kitchen --chime none
sonora play <uri> groups/downstairs --join-mode duck_others --route-volume 80 --ducking-level -25
```

`speak <text|-> <outputs|groups>/<id> [--provider] [--voice] [--language] [--timeout]
[--playback-mode] [--route-volume] [--ducking-level] [--style-prompt]` requests
a TTS announcement via the hub's optional TTS extension and returns as soon as the hub accepts
it (no waiting for playback), printing `announcementId`/`cacheHit`/`queueDepth`. `<text>` may be
`-` to read from standard input. Responses are bounded at 15s by default; `--timeout <duration>`
overrides that bound for a hub whose TTS provider takes longer. `--playback-mode duck-others|mix`
sets how the announcement plays over other audio, `--route-volume N` (0–100) plays it at its own
volume without changing any output's, and `--ducking-level DB` (−60 to 0) sets how far
`duck-others` lowers the rest; each omitted one takes the TTS extension's configured default, and
the hub refuses a ducking level with `mix`. `--style-prompt TEXT` (`google-gemini` providers only)
says how the announcement is delivered; `--style-prompt ""` turns the provider's configured prompt
off, and the hub refuses the flag for any other provider type. `get tts-cache` prints TTS
audio-cache statistics
(`totalEntries`/`totalSizeBytes`/`maxSizeBytes`/`entriesByProvider`), and `clear tts-cache
[--provider <name>]` clears all cache entries, or one provider's, printing `cleared` (`all` or
`provider`, idempotent — clearing an empty cache still succeeds). `list tts-voices --provider
<name> [--language <code>] [--engine <name>]` lists the voices a `google-cloud` or `google-gemini`
provider offers (`shortName`/`fullName`/`engine`/`language`/`gender`, with an absent field as
`null`: a Gemini voice has no `language`). Pass a voice's `fullName` to `speak --voice`. All four
need the hub's TTS extension to be installed and active; if it isn't, the CLI diagnoses why and
exits 13.

`warm tts-cache <text|-> [--provider] [--voice] [--language] [--style-prompt] [--timeout]` has the
hub synthesize a phrase into its audio cache without playing it, so a later `speak` with the same
text, `--provider`, `--voice`, `--language` and `--style-prompt` starts at once. It prints
`cacheHit: false` when the phrase was just synthesized and stored, or `cacheHit: true` when it was
already there (`--json` gives `{"cacheHit":false}`). `<text>` may be `-` to read standard input, and the flags work as
for `speak`. A 503 from the hub (for example `CACHE_WRITE_FAILED`) ends with `; nothing was
stored, repeating the request is safe` and exits 10. An unknown provider exits 5, a rejected
request 6, and a missing TTS extension is diagnosed and exits 13, as for `speak`. It needs hub
0.1.33 or later.

Every command supports `--json` (strict JSON instead of the default YAML), `--hub-url`
(override the hub base URL), and `--verbose` (print underlying error detail on failure).
These are per-command flags, so write them **after** the resource path — `sonora get outputs
--json`, not `sonora --json get outputs`. Only `--version`/`-v` and `--help`/`-h` are
accepted bare, with no verb.

`get`/`list` additionally support `--include-disabled` for inputs/outputs/groups;
`get`/`list routes` also supports `--input-id`, `--target-id`, and `--status` filters
(`--status` takes one of `STARTING`, `ACTIVE`, `STOPPING`, `STOPPED`, `FAILED`, matched
case-insensitively). Run `sonora get <resource> --help` or `sonora list <resource> --help`
for the full flag reference of any command.

`get outputs/<id> --include-routes` prints the output's record followed by a `routes` list: every
route playing on the output, including group routes, in the order they joined it, each with its
`joinMode`, its `duckState` there (`LOWERED` under a ducking route, else `FULL`) and whether it is
the output's `main` route. The YAML shows nine fields per route; `--json` shows all of them. It
needs hub 0.1.21 or later: an older hub exits 3 with a message saying so. The flag applies only to
`get outputs/<id>`; anywhere else it is a usage error (exit 2).

`get routes/<id>` also shows the route's `joinMode` and the `outputs` it plays on right now (hub
0.1.21 or later; each is left out when an older hub does not send it). A group route may list fewer
outputs than its group has members. `get inputs/<id>`, and the input record that `create`, `rename`
and `enable|disable inputs/<id>` print, end with the input's `defaultJoinMode`, or `null` when it
declares none.

```
sonora get outputs --include-disabled
sonora get routes --status active
sonora get groups/<id> --json
sonora get outputs/kitchen --include-routes
sonora play "https://stream.example.com/live.mp3" outputs/office-speaker --output-volume 40
sonora set routes/<route-id> volume 25
sonora transfer routes/<route-id> outputs/bedroom-speaker
sonora stop routes
sonora stop outputs/<id>
sonora stop groups/<id>
sonora speak "Dinner is ready" outputs/kitchen
sonora get info
sonora list chimes
sonora get chimes/cabin
sonora get tts-cache
sonora clear tts-cache --provider openai
sonora warm tts-cache "Dinner is ready" --provider piper-local
sonora list tts-voices --provider google --language uk-UA
sonora search radio-stations "kiss fm" --country UA
sonora get radio-stations/9617a958-0601-11e8-ae97-52543be04c81
sonora list radio-tags --name jazz
```

### Radio

The hub's radio extension (0.2.0 or later) can search the radio-browser.info catalogue, so you can find a
station without leaving the terminal. Every command makes one request, is read-only, and prints every
field, as YAML by default or JSON with `--json`.

```sh
sonora search radio-stations "kiss fm" --country UA   # find it; the output has each station's uuid and uri
sonora play radiobrowser://9617a958-0601-11e8-ae97-52543be04c81 outputs/office
```

- `search radio-stations [name]` takes the part of the name to match (any letter case) and the filters
  `--tag`, `--country` (ISO 3166-1 alpha-2 code), `--language`, `--codec` and `--min-bitrate`. `tag` and
  `language` match a whole value, so take them from `list radio-tags` and `list radio-languages`.
  `--order name|votes|clickCount|bitrate` with `--asc` or `--desc` sorts. With no filters the hub returns its 20
  most-voted stations. A filter you leave out is not sent, so the hub's default applies.
- Results come in pages: `--limit` (1-100, default 20) and `--offset` (0-10000). The output ends with
  `nextOffset`, the offset of the next page, or `null` on the last one; pass it as `--offset` for more.
- `get radio-stations/<uuid>` shows one station, even one the catalogue marks broken (`lastCheckOk: false`).
  A bare `get radio-stations` is a usage error: use `search`.
- `list radio-countries` and `list radio-languages` list the whole catalogue, largest first. `list radio-tags`
  takes `--name TEXT`, `--limit` and `--offset`, and ends with `nextOffset` like a search.
- Station names, tags and addresses are community text. They are printed escaped, so they cannot change your
  terminal.
- Failures: the hub's message for a refused request (exit 6), `radio station not found` (exit 5), an unusable
  catalogue answer (exit 9), the catalogue being unavailable with the delay to wait (exit 10), and, when the
  hub does not serve radio, the reason (exit 15): the extension is not installed, is disabled, failed to load,
  is inactive, or is older than 0.2.0.

### Chimes

A chime is a short sound played before a route's audio (hub 0.1.34+).

- `sonora list chimes` lists the hub's chimes (`id`, `durationMillis`); `get chimes/<id>` shows one.
- `--chime ID` on `play` and `route` picks one; `--chime none` turns it off. Without the flag, the
  input's default chime applies, then the target's.
- The hub skips the chime when every target output is already playing, and answers an unknown id with
  400 (`Unknown chime: <id>`).
- `get outputs`, `groups` and `inputs` show `chime` / `defaultChime` only when set.

### Join modes

A route's join mode says what happens to the routes already playing on its target:

- `REPLACE` stops them, except ducking routes;
- `MIX` plays alongside them;
- `DUCK_OTHERS` plays alongside them and lowers the rest while it plays, for an announcement over
  music.

`--join-mode` and `--default-join-mode` accept the value in any case (`duck_others` works) and send
it upper-cased; any other value is a usage error (exit 2) and sends nothing. Join modes need hub
0.1.21 or later.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | success |
| 2 | usage error (bad arguments, missing/invalid flags) |
| 3 | hub returned an unexpected or malformed response |
| 4 | network error — hub unreachable, timed out, or (for TTS and radio commands) not serving this API |
| 5 | resource not found (including TTS `PROVIDER_NOT_FOUND` and an unknown radio station UUID) |
| 6 | validation error (rejected request, including TTS `INVALID_REQUEST` and a radio request the hub rejects) |
| 8 | route operation failed (422); for a link that could not be resolved the message ends with what to do: correct the link, it cannot be played, or try again later (HUB-042) |
| 9 | audio source unreachable (502); for radio, the catalogue gave an unusable answer |
| 10 | service temporarily unavailable (503, including TTS provider timeout/rate-limit/error); for radio, the catalogue is unavailable, with the delay to wait |
| 11 | input not found (route commands) |
| 12 | target not found (route commands, including TTS `TARGET_NOT_FOUND`) |
| 13 | TTS not available — the hub's TTS extension isn't installed, active, or hub-version-compatible |
| 14 | the hub refused for its current state (409), e.g. a disabled input, output or group, a route limit, or an input already on the output — change that state and retry; a refusal because a route is still adding an output clears by itself, and `transfer` retries it for a moment. For an unreachable output, an ended route, a route that is not live yet, or a request stopped by another command, the message ends with what to do; do not retry these blindly (HUB-044) |
| 15 | radio is not available — the hub's radio extension isn't installed, active, or new enough to search |

## Configuration

The hub base URL is resolved in order of precedence:

1. `--hub-url` flag
2. `MULTIROOM_URL` environment variable
3. `hubUrl` field in `~/.config/sonora/config.json`
4. default (`http://localhost:8080`)

## Using the hub client from Go

The Multiroom Audio Hub API client that powers this CLI is a public Go package,
importable by other Sonora Go projects:

```
go get github.com/Sonora-Multiroom/sonora-cli@v0.1.0
```

```go
import "github.com/Sonora-Multiroom/sonora-cli/hub"

client := hub.NewClient()
outputs, err := hub.ListOutputs(ctx, client, "http://localhost:8080", false)
if err != nil {
    class, msg := hub.ClassifyError(err)
    // class is a coarse ErrorClass (network, not-found, validation, ...); msg is a
    // short, user-facing description.
}
```

`hub` is protocol-only (request/response types, HTTP calls, error classification) and
depends only on the standard library. Run `go doc github.com/Sonora-Multiroom/sonora-cli/hub`
for the full client API, or see [contracts/public-packages.md](.specify/archive/010-public-hub-package/contracts/public-packages.md).

## Status

Actively developed and usable day to day, covering inputs, outputs, groups, routes, playback,
and TTS. Still pre-1.0, so command output and flags may change between releases. The project
follows a spec-first workflow: features are specified, planned, and implemented one at a time
— see [`specs/`](specs/) for the history and what's in progress.

## Design principles

- **Instant startup** — no perceptible lag between launch and the first request.
- **API-contract fidelity** — every request/response is validated against `api/openapi.json`.
- **Resilient HTTP client** — explicit timeouts, no hangs, clear errors on failure.
- **Consistent UX** — YAML output by default, `--json` for scripting, predictable exit codes.

Full rationale lives in the [project constitution](.specify/memory/constitution.md).

## License

[GNU Affero General Public License v3.0](LICENSE)
