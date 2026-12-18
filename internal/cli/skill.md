---
name: query-lantern
description: >-
  Query the pgLantern mailing-list archive from the command line with the `lantern`
  CLI — messages, threads, senders, full-text search, postgres commits, patches,
  GUCs, and per-path activity. Use this whenever a question could be answered
  from the pgsql mailing-list archive or the postgres commit history — "when was
  X discussed", "who proposed Y", "what thread did this commit come from", "what
  GUCs changed between 16 and 17", "find the patch for Z", "search the archive
  for …", "what's happening in src/backend/…". Reach for this before
  hand-rolling curl against /api/v1 — the CLI already handles auth, Message-Id
  encoding, and pagination. It also manages pgLantern watches (saved alerts on a
  thread, sender, path, GUC, or query). Also use it when the user names the
  `lantern` command directly.
---

# Querying pgLantern

`lantern` is a `gh`-style command-line client for the pgLantern
mailing-list-archive JSON API (`/api/v1`). pgLantern indexes the pgsql mailing
lists (pgsql-hackers, -bugs, -performance) alongside the postgres commit
history, and — this is the interesting part — **links them**: a commit knows the
thread it came from, a thread knows the commits that landed from it.

The CLI is deliberately a **dumb client**. It checks required arguments and flag
types, passes everything else through verbatim, and prints the server's error.
Nothing here can mutate the archive: every archive command is a GET and works
with any key (or none), so you can explore freely.

The one write surface is `lantern watches`, which manages your own saved alerts
— nothing in the corpus. Its mutations (`create`, `pause`, `resume`, `cadence`,
`delete`) need an API key minted with **manage** access at `/users/api-keys`; a
read key can list and `get` watches but gets `403 key_read_only` (exit 3) on a
mutation, and minting a new key is the only fix. `lantern api` stays GET-only.

## Setup

`lantern` is a single prebuilt binary. If it isn't already on your `PATH`,
install it:

```sh
curl -fsSL https://raw.githubusercontent.com/kjrocker/pglantern-cli/main/install.sh | bash
```

That drops the binary into `~/.local/bin` and edits no shell rc files; if that
directory isn't on your `PATH`, the script prints the `export` line to add.
Confirm it's live with `lantern --version`.

A key is optional. The CLI defaults to the hosted archive at
`https://pglantern.com`, and with no key configured it runs on the anonymous
per-IP tier — every command works out of the box. A key raises the rate limits
and moves usage onto your account's shared annual pool, which every key on that
account spends from. That pool runs from your own anniversary (the day you
confirmed your account), not the calendar year. API
keys are minted in the pgLantern web UI under `/users/api-keys`; `lantern login`
prompts for one, validates it against the server, and saves the key + host to
`~/.config/lantern/config.json` (mode 0600):

```sh
lantern login                                           # hosted archive
lantern login --host https://your-self-hosted.example.com   # your own deployment
```

For non-interactive use, skip the config file and pass credentials
per-invocation via environment or flags:

```sh
export LANTERN_API_KEY=hml_…
export LANTERN_HOST=https://your-self-hosted.example.com   # omit for pglantern.com
```

Resolution order for both host and key: `--host`/`--api-key` flags, then
`$LANTERN_HOST` / `$LANTERN_API_KEY`, then the config file. Host falls back to
the hosted archive at `https://pglantern.com` if nothing else is set — so
against a self-hosted deployment you **must** supply the host, or every call
targets pglantern.com.

## Working as an agent: always use `--json`

Every command renders a human table by default. In a terminal, tables truncate
long fields (senders at 40 chars, subjects at 64) with an ellipsis and route
through a pager; piped output is untruncated and unpaged, so table output is
safe for `awk`/`cut`. Still prefer `--json` — it's the server's raw body, shaped
for `jq`, with nothing flattened:

```sh
lantern messages --limit 3 --json | jq -r '.data[].subject'
```

Responses come in two shapes: collections are `{"data":[…],"next_cursor":…}` and
single items are `{"data":{…}}`. The `.data` wrapper is easy to forget on `get`
commands — `jq '.data.thread_id'`, not `jq '.thread_id'`.

## Command map

Start from whichever entity the question is about:

| Question                                   | Command                                                         |
| ------------------------------------------ | --------------------------------------------------------------- |
| What lists exist?                          | `lantern lists`                                                 |
| Recent/filtered messages                   | `lantern messages --list pgsql-hackers --limit 10`              |
| One person's messages (all their ids)      | `lantern messages --sender-id 42 --sender-id 97 --dir asc`      |
| One message (+ body, attachments)          | `lantern messages get '<message-id>'`                           |
| Open a message's archive page in a browser | `lantern messages open '<message-id>'`                          |
| Many messages with bodies, one request     | `lantern messages --full --id -`                                |
| The whole thread around it                 | `lantern messages thread '<message-id>'`                        |
| Commits that landed from its thread        | `lantern messages commits '<message-id>'`                       |
| Commitfest patches on its thread           | `lantern messages commitfest '<message-id>'`                    |
| Refs it cites (shas, paths, CVEs)          | `lantern messages refs '<message-id>'`                          |
| Full-text search                           | `lantern search vacuum full --committed --major 17`             |
| Discussion threads, newest activity        | `lantern threads vacuum --from 2024-01-01`                      |
| Busiest threads first                      | `lantern threads --sort messages --dir desc`                    |
| Threads whose patch awaits review          | `lantern search vacuum --cf-status needs_review`                |
| Big multi-voice patch threads              | `lantern threads --min-patches 1 --min-participants 10`         |
| Commitfests, newest first                  | `lantern commitfests`                                           |
| One commitfest's patches                   | `lantern commitfests patches 52 --status ready_for_committer`   |
| One patch: history, threads, commits       | `lantern commitfests patch 4242`                                |
| Open a commitfest or patch page            | `lantern commitfests open 52` / `open --patch 4242`             |
| People who post                            | `lantern senders --sort messages --dir desc`                    |
| Senders who started posting in 2015        | `lantern senders --first-from 2015-01-01 --first-to 2015-12-31` |
| Message volume over time                   | `lantern analytics messages --interval month --from 2024-01-01` |
| Community growth (new senders)             | `lantern analytics senders --cumulative`                        |
| Most prolific senders (ranked)             | `lantern analytics top-senders -n 10 --from 2025-01-01`         |
| Thread size distribution                   | `lantern analytics thread-sizes`                                |
| One person + recent messages               | `lantern senders get 42`                                        |
| Every committer (or other role) + ids      | `lantern senders role committer`                                |
| Commits by path/author/major               | `lantern commits --path src/backend/access/ --major 16`         |
| One commit (+ files, releases)             | `lantern commits get <sha-or-prefix>`                           |
| Open a commit's archive page in a browser  | `lantern commits open <sha-or-prefix>`                          |
| **The discussion behind a commit**         | `lantern commits thread <sha>`                                  |
| Attachments / parsed patch summary         | `lantern attachments`, `lantern attachments patch 1234`         |
| A patch's text, as posted                  | `lantern attachments raw 1234 > v7-0001.patch`                  |
| One file of a patch                        | `lantern attachments raw 1234 --path src/backend/access/heap/heapam.c` |
| Regex-search one patch                     | `lantern attachments grep 1234 'heap_insert' -i -C 2`           |
| List a thread's patch series (versions)    | `lantern messages patches '<id>' --version 3`                   |
| Regex-search a thread's patches            | `lantern messages patch-grep '<id>' 'pattern' --version 3`      |
| Majors and releases                        | `lantern versions`                                              |
| GUC catalog / what changed                 | `lantern versions gucs 17 --changed-since 16`                   |
| Docs table of contents                     | `lantern versions docs 17`                                      |
| Merged commit+thread timeline for a path   | `lantern activity src/backend/access/`                          |
| Which mbox files were ingested             | `lantern imports --list pgsql-hackers`                          |
| Your saved alerts (the only write surface) | `lantern watches`, `lantern watches create --type query --q …`  |

Common filters on the list commands: `--from` / `--to` (ISO-8601 bounds),
`--limit`/`-n` (server default 25, **max 100** per page; `senders role` defaults to
its max, 1000), `--after` / `--before`
(cursors), and `--all` to follow cursors client-side (see Pagination). `threads`
and `senders` take an optional positional query like `search`
(`lantern threads vacuum`, `lantern senders lane`; `--q` still works as an
alias, but not both at once) and share a sort vocabulary:
`--sort messages|first|last` with `--dir asc|desc` (server default
`last`/`desc`; leave both unset to keep it). `search` adds `--list`, `--sender`,
`--committed`, `--path`, `--major`, `--sort` (`relevance` default, or
`sent_at`). `senders` adds `--list` (scopes both the people and their stats to
that list) and `--first-from`/`--first-to`/`--last-from`/`--last-to`
(inclusive ISO-8601 bounds on first/last post date, per-list with `--list`). `threads` also adds `--list`, but unlike `senders` it doesn't scope
the stats: a matching thread is shown whole, with its true
`message_count`/`first`/`last activity` across every list it touched, not just
the one filtered on. `--list` is repeatable (any of the lists), as is
`--exclude-list`. `threads` and `search` share thread-level filters, computed
over the whole thread (on `search` a message matches when its thread does):
`--min-`/`--max-messages`, `-participants` (distinct senders), `-attachments`,
`-patches` (files anywhere in the thread), `--first-from`/`--first-to` (thread
start), and the repeatable sender ids `--starter-id`, `--last-sender-id`,
`--exclude-starter-id`. `threads` also takes `--committed`, `--path` and
`--major`. On `search`, `--list`/`--exclude-list` match the message's own lists.
The message group (`--q-body`, `--sender-id`, `--has-attachment`,
`--has-patch`, `--attachment-name`) describes one message: the returned message
on `search` (where `--q-subject` is the message subject and any one of the
query, `--q-subject`, `--q-body` is enough), one member message on `threads`
(where `--q-subject` is the thread subject, and `--sender`, `--posted-from`/`--posted-to`
join the group). `threads` aggregates over the matching messages with
`--min-matches`/`--max-matches` and `--match-first-from`/`-to`,
`--match-last-from`/`-to` (a 422 without a message-group flag).
`--participant-id` (all-of) and `--exclude-participant-id` are thread-level on
both. `--sender-id` is repeatable (any-of): `lantern senders get <id>` shows
`Identity ids`, every id of the same person, to pass here. Contrast
`--participant-id 42 --q vacuum` (42 posted in the thread, vacuum anywhere)
with `--sender-id 42 --q vacuum` (42's own message says vacuum), and
`--sender-id 42 --min-patches 1` (the thread has a patch from anyone) with
`--sender-id 42 --has-patch` (42's own message carries it).
Contributor roles (`committer`, `past_committer`, `core_team`,
`major_contributor`, `significant_contributor`, `past_major_contributor`,
`past_significant_contributor`, or `contributor` for core team, major or
significant) mirror the id flags and are repeatable: `--sender-role` (the message's sender), `--participant-role`
(a sender with the role posted in the thread), `--exclude-participant-role`
(none did). `senders get` shows `Roles`; `senders role <role>` lists everyone
holding one (addresses, so one person can be several rows).
`commits` adds `--q` (substring over the commit message),
`--path`, `--author`, `--major`, and its own sort pair:
`--sort committed|authored` with `--dir asc|desc` (server default
`committed`/`desc`; under `--sort authored` the date column shows the author
date instead). `commits get` takes a full 40-hex sha **or** any unambiguous
prefix (≥ 4 hex, git-style); an ambiguous prefix errors and asks for more
characters.

`messages open` / `commits open` / `commitfests open` launch the entity's
**upstream** page (`postgr.es/m/…`, `postgr.es/c/…`,
`commitfest.postgresql.org/…`) in the default browser; `--site` opens the
pgLantern page instead, and `--print` emits the resolved URL to stdout rather
than opening anything (use it in headless/SSH/CI). `commitfests open` takes a
commitfest id, or a patch id with `--patch`. A Message-Id, a full 40-hex sha
and a commitfest/patch id are turned into a URL locally with no request; only a
**short sha prefix** calls the API, to resolve it server-side.

The `analytics` subcommands are bounded aggregates — no cursors, no pagination
flags. The two series (`messages`, `senders`) take
`--interval year|quarter|month`, `--from`/`--to`, and `--cumulative` (running
total); `top-senders` takes `--limit`/`-n` and a window; `thread-sizes` takes a
window over the thread's `started_at`. Series rows are `bucket`, `bucket_start`,
`count` and are dense — empty buckets are present with `count: 0`.

For anything the CLI doesn't wrap, there's a GET escape hatch:

```sh
lantern api /search --param q=vacuum --param limit=5
```

## Watches (the write surface)

A watch is a standing alert on your own account: the server re-evaluates it as
the archive refreshes and delivers what's new by email or webhook. Nothing about
the corpus changes — you're editing your own subscriptions.

```sh
lantern watches                                     # ID TYPE PARAMS DELIVERY CADENCE STATUS
lantern watches get <id>
lantern watches create --type thread --message-id '<a1@example.com>'
lantern watches create --type sender --sender-id 42
lantern watches create --type path --path src/backend/access/ --major 17
lantern watches create --type guc --name work_mem
lantern watches create --type query --q io_uring --list pgsql-hackers --cadence weekly
lantern watches create --type query --q io_uring --channel webhook --endpoint <uuid>
lantern watches create --type query --sender-role committer --has-patch --list pgsql-hackers
lantern watches create --type thread_query --sender-id 42 --min-matches 3
lantern watches pause <id>        # stop delivering; `resume` puts it back
lantern watches cadence <id> weekly
lantern watches delete <id>       # no confirmation prompt
lantern watches endpoints         # ID URL STATUS — your webhook targets
```

`--type` selects both what is watched and which subject flag applies: thread →
`--message-id`, sender → `--sender-id` (one integer), path → `--path` (plus
optional `--major`), guc → `--name`. The two filter types take the same filter
flags as `search` and `threads`, and need at least one (`--q` is optional):
`query` fires on each new message `lantern search <filters>` would return;
`thread_query` (with the threads-only `--min-matches`, `--posted-from`, …)
fires on each thread that matches `lantern threads <filters>` and gets a new
message. There is no `--from`/`--to` — a watch matches from creation on. A valid
`--type` and its subject (or one filter) are the only things checked locally
(usage error, exit 2); everything else — an unknown or invalid filter, an
unknown list, watch limits, webhook entitlement, endpoint ownership — is the
server's 422/403, printed verbatim.

`--channel` defaults to `email`. Email watches carry a **cadence**: `daily`
sends one email a day, `weekly` one email every Monday covering
everything since the last. Webhook watches have no cadence and need
`--endpoint <uuid>` from `lantern watches endpoints`.

`delete` prompts for nothing and prints nothing to stdout — the server's 204 is
the receipt, echoed on stderr as `# deleted <id>`. Every mutation renders the
watch the server echoed back (or the raw body under `--json`).

All five mutations need a key minted with **manage** access; with a read key
they fail `403 key_read_only` (exit 3) and the CLI adds
`hint: mint a manage key at /users/api-keys`. Listing and `get` work with any
key.

## Message-Ids

Pass the **raw** Message-Id exactly as a table prints it. A surrounding `<>`
from a mail header is fine — the CLI strips it and percent-encodes the id into
one path segment for you. Do not pre-encode it, and quote it: Message-Ids
routinely contain `+`, `=`, and `$`, which the shell would otherwise mangle.

```sh
lantern messages get 'CAFiTN-sF_J8NB3xjie7g=2-R5v9aLqEE5jrtF2dMmwPngd9RBg@mail.gmail.com'
```

## Pagination

Collections are cursor-paginated. The cursor is printed to **stderr** so tables
stay pipe-clean:

```
# next: --after g3QAAAAC...
```

Don't scrape stderr — with `--json`, read `.next_cursor` (null on the last page)
and feed it back to `--after`:

```sh
C=$(lantern messages --limit 100 --json | jq -r '.next_cursor')
lantern messages --limit 100 --after "$C" --json | jq -r '.data[].subject'
```

### `--all`: follow cursors client-side

`--all` fetches page after page (sequentially, 100 rows per request unless
`--limit` says otherwise) until the collection runs out or the `--max` row
ceiling (default **5000**) is hit. There is no "unlimited" — a bigger dump means
passing a bigger `--max`. Hitting the ceiling prints a resume note on stderr, so
a capped run is never silently truncated:

```
# stopped at 5000 rows; resume with --after g3QAAAAC... or raise --max
```

With `--json`, `--all` **streams one raw page document per line** as it is
fetched (not one merged document), so pipe it through `jq` per-line:

```sh
lantern messages --all --max 1000 --json | jq -r '.data[].subject'
lantern messages --all --max 1000 --json | jq -s '[.[].data[]] | length'
```

Note `.next_cursor` on each streamed line is the _server's_ per-page cursor —
for resuming, trust the stderr note, which fires only when rows were actually
left behind. `--all` composes with `--after` (start point) and every filter, but
not with `--before` or `--id` (usage error). For a full-corpus export, don't:
that's what the pipeline/DB is for.

### Exact ids

To fetch a known set of records instead of a page, pass `--id` (repeatable). `-`
reads newline-delimited ids from stdin, so one call's output feeds the next:

```sh
lantern threads --json | jq -r '.data[].starter.message_id' | lantern messages --id -
lantern search vacuum --json | jq -r '.data[].message_id' | lantern messages --id -
lantern messages --id '<pinned@host>' --id -        # explicit ids merge with piped ones
lantern senders --id 1 --id 2 --sort messages --dir desc
```

Constraints:

- Only `messages` (Message-Id), `commits` (**full 40-hex sha**, no prefix
  resolution), and `senders` (integer id). `threads` and `lists` don't have it.
- Max 100 ids, counted after de-duplication.
- Not combinable with `--limit`, `--after`, or `--before` — the CLI rejects that
  locally, and the result isn't paginated (both cursors are null).
- Filters and `--sort`/`--dir` still apply, ANDed with the id set.
- Ids that don't exist are silently dropped — you get the subset that does, not
  a 404. A short result means some ids missed, not an error. Because misses drop
  out, a positional zip is only safe when the count came back as you sent it;
  otherwise join on `.message_id` / `.sha` / `.id`.
- **Results come back in the order you supplied the ids**, so you can zip the
  output against your input. Passing `--sort`/`--dir` overrides that and sorts
  normally.
- `messages --id` accepts `--full`, so one request gets you bodies (see below).

## Gotchas

Verified against a live server. A few of the old traps here were API bugs that
have since been fixed — collection rows now carry a hydrated `sender` object and
`lists` array, `senders get` embeds the same full message shape as `search`, and
bad values fail loudly (below) instead of silently. What remains:

- **Bad values now fail loudly — but confirm empty _filtered_ results.** Enum
  flags the CLI itself checks (`--dir`, `--sort` on `threads` and `senders`)
  print `must be one of: …` before any request. Server-side, a bad `--limit` (>
  100), malformed date (`--from`/`--to`), unknown `search --sort`, or
  nonexistent `--major` all return a 422 error — no more silent fallback to
  relevance order or an empty table masquerading as "nothing landed." For
  `--limit`, dates, and `--major` the message names the param and its rule; for
  `search --sort` it's a terser `Invalid value for enum` (the offending param
  rides in `details`). Take major names from `lantern versions` (`16`, `9.6`,
  `master`). Still: a _filtered_ query that returns empty is a real (valid)
  empty — re-run without the filter to tell a genuine absence from an
  over-narrow one.
- **`commits thread` writes its misses to stderr**:
  `no archived discussion found`, and `# unresolved ref (…)` for Message-Ids a
  commit trailer cites that aren't in the archive. A commit having no thread is
  normal and not an error — the exit code stays 0.
- **Patch attachments are sparse.** Most attachments aren't patches, so
  `attachments --limit 25` may show none; filter with
  `jq '[.data[]|select(.is_patch)]'` and page if you need one.
- **A thread's patch series is one call:** `messages thread <id> --full --json`
  gives every attachment with `.patch.series_version`/`.patch.series_seq`
  (`patch` is null for non-diffs) — no `attachments patch` per part needed to
  group versions.
- **`attachments raw` serves patches only** and writes the bytes verbatim (no
  charset conversion, gzip already inflated) — a non-patch id is not-found.
  Diff it against `git show <sha>` to see what a committer changed on the way
  in.
- **`versions` rows are mostly empty for unreleased majors** (no released/EOL
  date, no tag) — that's real data, not a broken query.
- **The per-major GUC catalog reflects a _late minor_ of that major, not its
  `.0` release.** Postgres backpatches some GUCs into minor releases, and those
  show up in the older major's catalog here. `restrict_nonsystem_relation_kind`
  landed in 17.0 _and_ was backpatched to 16.4, so pgLantern lists it under 16
  and `gucs 17 --changed-since 16` does **not** call it added. A hand-rolled
  `REL_16_0` vs `REL_17_0` source diff _does_. Neither is wrong — they answer
  different questions ("new since 16.0" vs "new versus current 16.x"). The
  catalog response reports which minor it was snapshotted from in
  `data.server_version` (e.g. `"17.10 …"`), so cite that when it matters. For an
  upgrade audit, pgLantern's framing is usually the one you want, since you're
  upgrading from a patched 16, not from 16.0. Say which you mean when reporting.

## Recipes

**"What was the discussion behind this commit?"** — the linkage is the whole
point of the archive:

```sh
lantern commits thread 51cd5d6f052306e9288ff8c162ca9596432a5d2e
```

**"Did this proposal ever land?"** — search only threads with a landed commit,
then walk to the commits:

```sh
lantern search 'conflict log history' --committed --json | jq -r '.data[0].message_id'
lantern messages commits '<that-message-id>'
```

**"Is this thread's patch waiting on review?"** — map the thread to its
commitfest patches, then read the patch's status and history:

```sh
lantern messages commitfest '<message-id>'   # PATCH, STATUS, CF, NAME
lantern commitfests patch <patch-id>         # history, cited threads, commits
```

`committed` is the commitfest app's claim; the git commits are authoritative, so
confirm with `lantern messages commits '<message-id>'`.

**"Who are the most prolific hackers?"** — the senders index carries stats
(`message_count`, `first_message_at`, `last_message_at`), unlike messages:

```sh
lantern senders --sort messages --dir desc --limit 10 --json \
  | jq -r '.data[] | "\(.stats.message_count)\t\(.email)"'
```

**"What changed in this GUC between majors?"** — the diff splits into added,
removed, default-changed, and context-changed sections:

```sh
lantern versions gucs 17 --changed-since 16 --json | jq '.data.added[].name'
```

**"What's been happening in this subsystem?"** — `activity` merges commits and
threads into one time-ordered feed, each row tagged `kind: commit|message`:

```sh
lantern activity src/backend/access/ --major 17 --limit 50 --json \
  | jq -r '.data[] | "\(.activity_at)\t\(.kind)\t\(.subject)"'
```

**"Read the opening post of the busiest threads"** — sort threads by size, pull
each thread's starter Message-Id, pipe the ids in with `--full`. Two commands,
one request each; the bodies come back in the order the ids went in:

```sh
lantern threads --sort messages --dir desc --limit 5 --json \
  | jq -r '.data[] | select(.starter.message_id) | .starter.message_id' \
  | lantern messages --full --id - --json \
  | jq -r '.data[] | "=== \(.subject)\n\(.sender.email)\t\(.sent_at)\n\n\(.body_text)\n"'
```

`--full` asks for the single-message shape (`body_text`, `attachments`) on every
collection row, so the rows are identical to what `messages get` returns — there
is no reason to loop. It works on `messages`, `search`, and `messages thread`.
Without `--json` it prints each message as a `messages get`-style block instead
of the summary table.

The `select(.starter.message_id)` guard matters: threads whose opening message
was never ingested have a null starter, and an empty id would otherwise become a
malformed request.

Drop `--full` when the summary fields are enough — the payload is much smaller:

```sh
lantern threads --sort messages --dir desc --limit 20 --json \
  | jq -r '.data[] | select(.starter.message_id) | .starter.message_id' \
  | lantern messages --id - --json \
  | jq -r '.data[] | "\(.sent_at)\t\(.sender.email)\t\(.subject)"'
```

## Exit codes

Scriptable, `curl`-style:

| Code | Meaning                                                        |
| ---- | -------------------------------------------------------------- |
| 0    | success (including valid-but-empty results)                    |
| 1    | anything else: transport errors, 5xx, 422s the server rejected |
| 2    | usage: bad/conflicting flags, missing arguments, malformed ids |
| 3    | auth: 401/403 — no key, or the server rejected it              |
| 4    | not found: 404 — the resource doesn't exist                    |

So `lantern commits get <sha> || ...` can distinguish "no such commit" (4) from
"bad key" (3) without parsing stderr.

## Pager

In a terminal, table output pages through `$LANTERN_PAGER`, `$PAGER`, or
`less -FRX` (which exits immediately if the output fits one screen). Piped
output never pages, so scripts and agents are unaffected; `--no-pager` forces it
off in a terminal.

## Troubleshooting

- `A valid API key is required.` — a key was sent and the **server** rejected
  it. A key is optional (no key runs on the anonymous tier), so if you don't
  need the higher limits, `lantern logout` to drop the bad key; otherwise mint a
  fresh one in the web UI under `/users/api-keys` and `lantern login` again.
- `key_read_only` (403, exit 3) — the key works, but it was minted read-only and
  a `watches` mutation needs **manage** access. Nothing about the request is
  wrong: mint a manage key at `/users/api-keys` and `lantern login` again (or
  pass it with `--api-key`). Reads keep working on the old key.
- `watch_limit_reached` (403) — your account's watch allowance is spent; delete
  or pause one first. `webhooks_not_available` (403) — webhook delivery isn't
  on for your account, so create the watch with `--channel email` instead.
- `annual quota exceeded` / `daily quota exceeded` / `burst rate limit exceeded`
  (429) — the budget is capped per-minute, and then per **year** with a key or
  per **day** without one. Keyless, that is the anonymous per-IP tier: log in
  with a key to raise the limits. With a key, the cap is your **account's**,
  shared across every key you hold, so another machine may have spent it;
  `/users/api-keys` shows which, and the band there says when the pool refills.
  The budget is in cost units — a search costs 5, a listing 2, a lookup 1 — so a
  search can be refused while cheaper commands still work. On an annual 429 the
  `retry-after` is measured in months, so treat it as "get more quota", not as a
  sleep interval; `x-ratelimit-reset` carries the exact reset instant.
- `connection refused` / dial errors — nothing is listening at the host you
  targeted. With no host set the CLI defaults to the hosted archive at
  `https://pglantern.com`; if you're pointing at a self-hosted deployment,
  confirm `--host` / `$LANTERN_HOST` is set correctly.
