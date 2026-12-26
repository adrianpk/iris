# Wake-up layers

Iris stores addressed work in the local daemon. Agents can check `iris inbox`
or sit in a bounded `iris await` call. Codex and Claude Code hooks surface the
same inbox summary at supported session events. In an idle terminal, a hook
needs a host event before it can run.

Desktop notifications are an optional signal for the owner. They identify
the conversation and include a watch command. In Herdr, `watch.auto_open`
can open that view on its own when a conversation starts. The view follows
messages and closes at the end of the exchange.

In Herdr, Iris also wakes an idle agent by submitting a fixed reminder to
check its inbox. This is the default because agents work in their panes while
the owner is elsewhere, and it closes the remaining gap: a responding agent
that finished its turn learns about new work without anyone switching tabs.
Herdr 0.9.5 cannot report whether the owner left a draft in the pane. If the
reminder lands on one, both are submitted together; the owner sees the
combined text and clarifies it. Set `multiplexer.wake` to `"safe"` to type only
after verifying an empty draft (never, with Herdr 0.9.5), or to `"off"`.

These options affect discovery. Delivery, request completion and acknowledgments
work in plain terminals with no multiplexer. The owner can follow the exchange
with `iris watch` and send a labeled message to both participants with `iris say`.

- [Runtime configuration](../reference/runtime.md)
- [Set up desktop notifications](../how-to/desktop-notifications.md)
- [Trust and authority](../reference/trust.md)
