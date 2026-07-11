# cr-cli command reference

Complete reference for all 29 commands. Conventions used below:

- `<TAG>` — a Clash Royale tag. **Always quote it** (`"#ABC123"`) or omit the `#`; the CLI normalizes case and prepends `#`.
- `[P]` — supports pagination flags: `--limit <int>` (max items), `--after <cursor>`, `--before <cursor>` (mutually exclusive). Cursors come from `.paging.cursors.after` / `.before` in the JSON response.
- **JSON shape** — the structure printed with `--json`. Two patterns exist, and mixing them up is the most common jq mistake:
  - `{items: [...], paging: {...}}` — an object wrapping the list (use `.items[]`)
  - **bare array** — the response itself is `[...]` (use `.[]`). Marked ⚠️ below.
- **Field presence**: all response fields are present in the JSON, zero values included (`"crowns": 0`). `null` marks not-applicable values (e.g. `elixirCost` for Mirror) — filter with `select(.field != null)` before sorting on such fields.
- Error messages from the CLI are in Japanese (see the table in SKILL.md); exit code is 1 on any failure.
- Fields shown are the commonly useful ones, not exhaustive. Run the command with `--json` once if you need the full shape.

## player

### `player get <TAG>`
Player profile. JSON: single object.
Key fields: `.name`, `.tag`, `.expLevel`, `.trophies`, `.bestTrophies`, `.wins`, `.losses`, `.battleCount`, `.threeCrownWins`, `.clan.tag`, `.clan.name`, `.arena.name`, `.currentDeck[] {name, level, elixirCost}`, `.cards[]`, `.badges[]`, `.achievements[]`, `.currentPathOfLegendSeasonResult.leagueNumber`.

### `player chests <TAG>`
Upcoming chest cycle. JSON: `{items: [...]}`.
Key fields: `.items[] {index, name}` — `index` is "battles from now" (0 = next chest).

### `player battles <TAG>` ⚠️ bare array
Recent battle log (~25 battles, newest first). JSON: `[...]`.
Key fields: `.[] {battleTime, type, gameMode.name, arena.name, team[] {tag, name, crowns, trophyChange, cards[]}, opponent[] {…same…}}`.
Win/loss is not a field — compare `.team[0].crowns` vs `.opponent[0].crowns` (both always present, 0 included).
`battleTime` format: `20260712T031500.000Z` (no dashes/colons).
Tip: for a quick win/loss answer without jq, the non-JSON table output already computes a `RESULT` column (e.g. `WIN (3-0)`).

## clan

### `clan get <TAG>`
Clan profile. JSON: single object.
Key fields: `.name`, `.tag`, `.type` (`open`/`inviteOnly`/`closed`), `.clanScore`, `.clanWarTrophies`, `.members` (count), `.requiredTrophies`, `.donationsPerWeek`, `.location.name`, `.description`, `.memberList[] {tag, name, role, trophies, donations, lastSeen}`.

### `clan members <TAG>` [P]
Member list only (same data as `.memberList` but pageable). JSON: `{items: [...], paging}`.
Key fields: `.items[] {clanRank, previousClanRank, tag, name, role, expLevel, trophies, donations, donationsReceived, lastSeen}`.
Roles: `leader`, `coLeader`, `admin` (= elder), `member`.

### `clan search` [P]
Search clans. **At least one criterion is required** (CLI rejects a bare call). JSON: `{items: [...], paging}`.
Flags: `--name <string>` (min 3 chars per API), `--location-id <int>`, `--min-members <int>`, `--max-members <int>`, `--min-score <int>`.
Key fields: `.items[] {tag, name, type, clanScore, members, requiredTrophies, location.name}`.
A name search can match hundreds of clans. For aggregate questions (highest score, count, ...), fetch the FULL set: omit --limit and follow `.paging.cursors.after` until absent — a max over one page can be wrong.

### `clan warlog <TAG>` [P] ⚠️ bare array
Legacy clan-war log. Always prints JSON (no table mode). JSON: `[...]`.
Key fields: `.[] {createdDate, participants[], standings[] {clan.tag, clan.name, clan.wins, trophyChange}}`.

### `clan current-war <TAG>`
Legacy current war. Always prints JSON. JSON: single object.
Key fields: `.state` (`notInWar`/`collectionDay`/`warDay`), `.clan`, `.participants[]`, `.clans[]`, `.warEndTime`.

### `clan riverrace <TAG>`
Current river race (the modern clan-war mode). Always prints JSON. JSON: single object.
Key fields: `.state`, `.periodIndex`, `.periodType` (`training`/`warDay`), `.clan {tag, name, fame, periodPoints, participants[] {tag, name, fame, decksUsed, decksUsedToday}}`, `.clans[]` (all competing clans).

### `clan riverrace-log <TAG>` [P]
Past river-race seasons. Always prints JSON. JSON: `{items: [...], paging}`.
Key fields: `.items[] {seasonId, sectionIndex, createdDate, standings[] {rank, trophyChange, clan {tag, name, fame, participants[]}}}`.

## cards

### `cards list` [P]
Every card in the game (one call, no tag needed). JSON: `{items: [...], supportItems: [...]}`.
Key fields: `.items[] {id, name, rarity, elixirCost, maxLevel, maxEvolutionLevel}`.
Rarity values: `COMMON`, `RARE`, `EPIC`, `LEGENDARY`, `CHAMPION` (upper-case). `supportItems` are tower troops.
`elixirCost` is `null` for variable-cost cards (Mirror) — exclude with `select(.elixirCost != null)` before sorting by cost.

## tournament

### `tournament get <TAG>`
One tournament by tag. JSON: single object.
Key fields: `.name`, `.tag`, `.status` (`IN_PREPARATION`/`IN_PROGRESS`/`ENDED`), `.type` (`OPEN`/`PASSWORD_PROTECTED`), `.capacity`, `.maxCapacity`, `.levelCap`, `.createdTime`, `.membersList[]`.

### `tournament search --name <NAME>` [P]
Search open tournaments by name. `--name` is required. JSON: `{items: [...], paging}`.
Key fields: `.items[] {tag, name, status, type, capacity, maxCapacity, levelCap, createdTime}`.

### `tournament global-list`
Currently scheduled global tournaments (often empty outside event windows). JSON: `{items: [...]}`.
Key fields: `.items[] {tag, title, startTime, endTime, maxLosses, gameMode.name, milestoneRewards[]}`.

### `tournament global-ranking <TAG>` [P] ⚠️ bare array
Ranking of a global tournament. JSON: `[...]`.
Key fields: `.[] {rank, previousRank, tag, name, wins, losses, clan.name}`.

## location

### `location list` [P]
All locations (countries + regions + `global`). JSON: `{items: [...], paging}`.
Key fields: `.items[] {id, name, isCountry, countryCode}`.
To resolve a country to its ID: `cr-cli location list --json | jq '.items[] | select(.name == "Japan") | .id'` (fetch without `--limit`; the full list is ~260 entries and paginating with select can miss the match).

### `location get <ID>`
One location. `<ID>` must be an integer or the literal `global`. JSON: single object with the same fields as above.

## ranking

All four take a `<LOCATION_ID>` (integer or `global`) and return `{items: [...], paging}`.

### `ranking clans <LOCATION_ID>` [P]
`.items[] {rank, previousRank, tag, name, clanScore, members, location.name}`.

### `ranking players <LOCATION_ID>` [P]
Trophy-road player ranking. `.items[] {rank, previousRank, tag, name, expLevel, trophies, clan.name}`.

### `ranking clan-wars <LOCATION_ID>` [P]
Clan-war ranking. Same shape as `ranking clans` (score field is `clanScore`).

### `ranking path-of-legend <LOCATION_ID>` [P]
Path of Legend (ranked mode). `.items[] {rank, tag, name, eloRating, clan.name}`.

## season

### `season list` / `season list-v2`
Past top-player league seasons. JSON: `{items: [...]}` where each item is just `{id}` (e.g. `"2026-06"`). `list-v2` is the newer API variant; shapes are identical here.

### `season get <SEASON_ID>`
Single season. JSON: `{id}` only — not much data; mainly useful to validate an ID.

### `season rankings <SEASON_ID>` [P]
Final trophy-road ranking of that season. JSON: `{items: [...], paging}`, same fields as `ranking players`.

### `season pol-rankings <SEASON_ID>` [P]
Final Path of Legend ranking of that season. Same fields as `ranking path-of-legend` (`eloRating`).

## leaderboard

### `leaderboard list`
Available leaderboards (game-mode specific). JSON: `{items: [...]}`, `.items[] {id, name}`.

### `leaderboard get <ID>` [P]
Entries of one leaderboard. `<ID>` must be an integer (from `leaderboard list`). JSON: `{items: [...], paging}`.
Note: the API returns only `{id, name}`-shaped entries here as well; the table view shows a row number as RANK.

## event

### `event list` ⚠️ bare array
Current trail events. JSON: `[...]`.
Key fields: `.[] {eventTag, title, description}`.
