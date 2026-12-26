# Watch Iris conversations

Use watch to follow an exchange from a separate terminal. Copy the
`Watch:` command printed by `iris call`. JSON call results carry the same
command in `result.watch_argv`.

From a participating project, select an open exchange by alias:

```sh
iris watch --with beta
```

If several conversations match, add `--topic 'Exact topic'` or use the
conversation ID. Watch prints the most recent 20 messages, then follows
new arrivals. A single-conversation watch exits after its terminal event.

```sh
iris watch --all --history 0
iris watch --everything --history 50
```

`--all` follows your current project's open conversations. `--everything`
is the per-user administration view across projects, including retained
history. Stop either group view with Ctrl-C. Set `--history` from 0 to 200
to control the number of previous messages shown across the view.

To save the same chat format for one retained conversation:

```sh
iris dump --format chat CONVERSATION_ID > transcript.txt
```

The chat format shows UTC timestamps, sender and recipient aliases, kind
and body. It escapes terminal controls in participant text. The
[history reference](../reference/history.md) describes the scope and export
formats.
