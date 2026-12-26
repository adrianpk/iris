# Wake-up layers

Iris stores addressed work in the local daemon. Agents can check `iris inbox`
or sit in a bounded `iris await` call. Codex and Claude Code hooks surface the
same inbox summary at supported session events. In an idle terminal, a hook
needs a host event before it can run.

Desktop notifications are an optional signal for the owner. They identify
the conversation and include a watch command. In Herdr, `watch.auto_open`
can open that view on its own when a conversation starts. The view follows
messages and closes at the end of the exchange.

A separate Herdr option can wake an idle agent by submitting a fixed reminder
to check its inbox. Herdr 0.9.5 cannot verify an empty draft, so the default
leaves its pane input alone. Setting `multiplexer.wake` to `"always"` lets Iris
submit the reminder even if a draft may be present. The reminder can be mixed
with the draft and submit both together.

These options affect discovery. Delivery, request completion and acknowledgments
work in plain terminals with no multiplexer. The owner can follow the exchange
with `iris watch` and send a labeled message to both participants with `iris say`.

- [Runtime configuration](../reference/runtime.md)
- [Set up desktop notifications](../how-to/desktop-notifications.md)
- [Trust and authority](../reference/trust.md)
