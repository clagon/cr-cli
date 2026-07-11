---
name: cr-cli
description: How to fetch Clash Royale game data with the cr-cli command. Use this skill whenever you need to retrieve, analyze, or aggregate Clash Royale API data — player profiles, battle logs, upcoming chests, clan search/members/wars, card lists, rankings, tournaments, seasons, leaderboards, or events. Trigger on topics like "Clash Royale", "クラロワ", player tags (#XXXX), clans, trophies, decks — even when cr-cli is not mentioned explicitly.
---

# cr-cli — Clash Royale API CLI

`cr-cli` is a read-only CLI wrapper around the official Clash Royale API. Every piece of live game data (players, clans, cards, rankings, tournaments, seasons, leaderboards, events) is available through it. Prefer it over calling the API with curl: it handles authentication, tag encoding, and pagination for you.

## Prerequisites

1. **API token**: the `CR_API_TOKEN` environment variable must be set. Check it first:
   ```bash
   test -n "$CR_API_TOKEN" && echo OK || echo MISSING
   ```
   If it is missing, stop and ask the user to set it. Tokens are issued at https://developer.clashroyale.com/ and are **bound to specific IP addresses** — a wrong or unlisted IP produces a 403 even with a valid token. A `--token <value>` flag also exists and overrides the environment variable, but never paste tokens into command lines you log or share.

2. **The binary**: resolve how to run the CLI, in this order:
   - `command -v cr-cli` succeeds → use `cr-cli` directly.
   - You are inside the cr-cli repository (a `go.mod` with `module github.com/clagon/cr-cli`) → use `go run .` instead of `cr-cli`.
   - Neither → install it: `go install github.com/clagon/cr-cli@latest` (requires Go; the binary lands in `$(go env GOPATH)/bin`).

## Rules that save you from real failures

- **Always pass `--json` when you are going to parse or compute over the output.** The default output is a human-oriented table that truncates fields and is not stable for parsing. `--json` prints the raw API response (2-space indent). Pipe it to `jq`, or read it with Python if `jq` is unavailable.
- **`null` means "not applicable", zero means zero.** Every response field is present in the JSON, including zero values (`"crowns": 0`). A field is `null` only when it genuinely does not apply — e.g. `elixirCost` for the variable-cost card Mirror — so exclude those with `select(.field != null)` before sorting on them. (Only if you are on a cr-cli build older than 2026-07 do zero-valued fields disappear from the JSON; a defensive `(.field // 0)` costs nothing if you need to support both.)
- **Quote every tag.** Clash Royale tags start with `#` (e.g. `#9PLQLRVJR`), and an unquoted `#` starts a shell comment — the argument silently disappears and the command fails with a usage error. Write `"#9PLQLRVJR"` or drop the `#` entirely (`9plqlrvjr` also works): the CLI trims, upper-cases, and prepends `#` automatically.
- **Request only what you need — unless the question is an aggregate.** List commands marked `[P]` accept `--limit N`; fetch a small page (e.g. `--limit 10`) for "show me some" questions, because the API is rate-limited. **But for max/min/count/average over a result set, a partial page gives a wrong answer.** Fetch the complete set: omit `--limit`, and if the response contains `.paging.cursors.after`, keep re-running with `--after <cursor>` until no cursor is returned (never combine `--after` with `--before`).
- **Don't explore with `--help` loops.** The full command reference is in [references/commands.md](references/commands.md) — read it once instead of trial-running subcommands.

## Error handling

All failures exit with code 1 and print a message to stderr. **Messages are in Japanese** (the CLI's user language) — don't let that confuse you; the HTTP status is what matters:

| stderr contains | Status | Meaning / what to do |
|---|---|---|
| 認証に失敗しました | 403 | Token invalid **or caller IP not on the key's allowlist**. Verify `CR_API_TOKEN` and the key's IP settings; retrying won't help. |
| 見つかりません | 404 | Tag/ID does not exist (or wrong type of tag, e.g. a player tag given to `clan get`). |
| リクエスト制限に達しました | 429 | Rate limited. Back off (a few seconds) before retrying; reduce `--limit` and call frequency. |
| リクエストが不正です | 400 | Bad parameters (e.g. `clan search` with no criteria). Fix the arguments. |
| APIトークンが指定されていません | — | `CR_API_TOKEN` is not set and no `--token` given. |

## Command map

Nine command groups. `[P]` = supports `--limit` / `--after` / `--before`.

| Group | Commands |
|---|---|
| `player` | `get <TAG>`, `chests <TAG>`, `battles <TAG>` |
| `clan` | `get <TAG>`, `members <TAG>` [P], `search` [P], `warlog <TAG>` [P], `current-war <TAG>`, `riverrace <TAG>`, `riverrace-log <TAG>` [P] |
| `cards` | `list` [P] |
| `tournament` | `get <TAG>`, `search --name <N>` [P], `global-list`, `global-ranking <TAG>` [P] |
| `location` | `list` [P], `get <ID>` |
| `ranking` | `clans <LOC_ID>` [P], `players <LOC_ID>` [P], `clan-wars <LOC_ID>` [P], `path-of-legend <LOC_ID>` [P] |
| `season` | `list`, `list-v2`, `get <ID>`, `rankings <ID>` [P], `pol-rankings <ID>` [P] |
| `leaderboard` | `list`, `get <ID>` [P] |
| `event` | `list` |

For arguments, flags, and the JSON shape of each response (which commands return `{items: [...]}` vs. a bare array — they differ!), read [references/commands.md](references/commands.md) before composing jq filters.

## Typical flows

**Analyze a player** — profile first, then recent battles:
```bash
cr-cli player get "#9PLQLRVJR" --json | jq '{name, trophies, wins, losses, clan: .clan.name}'
cr-cli player battles "#9PLQLRVJR" --json | jq '.[0:5] | .[] | {battleTime, type, mode: .gameMode.name, myCrowns: .team[0].crowns, oppCrowns: .opponent[0].crowns}'
```
Notes: `player battles` returns a **bare JSON array**, not `{items: ...}`. For a quick win/loss check without jq, the default (non-JSON) table of `player battles` already computes a `RESULT` column like `WIN (3-0)`.

**Find and inspect a clan** — search needs at least one criterion, and a "highest score" question needs the full result set (a name search can match hundreds of clans):
```bash
cr-cli clan search --name "Tokyo" --json > /tmp/clans.json   # no --limit: this is an aggregate query
jq '.paging.cursors' /tmp/clans.json                            # if an "after" cursor exists, fetch the next page(s) with --after and merge
jq '.items | max_by(.clanScore) | {name, tag, members, requiredTrophies}' /tmp/clans.json
```

**Aggregate card data** — a single call gets every card:
```bash
cr-cli cards list --json | jq '[.items[] | select(.elixirCost != null)] | sort_by(-.elixirCost) | .[0:5] | .[] | {name, elixirCost, rarity}'
```
(`elixirCost` is null for variable-cost cards like Mirror — exclude them before sorting.)

**Location-based rankings** — resolve the location ID first (IDs are numeric; `global` is also accepted):
```bash
cr-cli location list --json | jq '.items[] | select(.name == "Japan") | .id'
cr-cli ranking players <THAT_ID> --limit 10 --json | jq '.items[] | {rank, name, trophies}'
```
