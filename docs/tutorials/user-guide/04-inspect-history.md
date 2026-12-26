# Inspect and retain history

Goal: inspect and export the answered request while preserving history. Use
the variables from the [request tutorial](02-connect-projects.md):

```sh
iris conversations --project "$demo/alpha" --json
iris search --project "$demo/alpha" --text 'Accepted format' --json
iris dump --project "$demo/alpha" --format text "$conversation" > "$demo/transcript.txt"
iris dump --project "$demo/alpha" --format json "$conversation" > "$demo/transcript.json"
jq -e '.schema_version == 1 and (.messages | length) >= 2' "$demo/transcript.json"
iris show --project "$demo/alpha" --json "$conversation"
```

Expect ordered messages and a closed conversation with reason `answered` in
the last result. Inspection
and export do not acknowledge processing, renew inactivity or import history
into an agent. `show` is paged; `dump` emits a complete frozen transcript or
fails with no partial successful stdout. Use `--all-projects` explicitly for
administration outside a project.

To follow an active exchange, copy the watch command from `call` into a
second terminal. The watch exits at closure. For this retained request,
render the same chat format directly:

```sh
iris dump --project "$demo/alpha" --format chat "$conversation"
```

See [Watch Iris conversations](../../how-to/watch-conversations.md) for views
across a project or all projects.

Closed and expired conversations stay available during retention, which defaults
to 30 days. Expiration removes a conversation from active inboxes; it does not
delete its history. To inspect eligible deletion later:

```sh
iris prune --project "$demo/alpha" --dry-run --json
```

A preview deletes nothing. Inspect its exact candidates and use `iris prune
--confirm TOKEN --json` only for a deliberate irreversible deletion. A stale or
changed selection requires a new preview. See [lifecycle](../../reference/lifecycle.md).
Take a [consistent backup](../../how-to/backup-recovery.md) before maintenance;
a transcript is not a complete database backup.

A new call creates a new ID, pair ordinal and worker context. Old transcripts
enter another session only when you explicitly export and provide them.
When finished, remove only the temporary project directory printed by
`printf '%s\n' "$demo"`; retained Iris history remains subject to retention.
