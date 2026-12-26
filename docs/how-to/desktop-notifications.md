# Enable Iris desktop notifications

Iris can announce local deliveries and terminal events through your desktop's
notification service. Install `notify-send` and make it available on the Iris
daemon's `PATH`. The user session bus must have a desktop notification service.

Add this fragment to your Iris configuration, preserving other settings:

```json
{
  "notifications": {
    "desktop": true
  }
}
```

Use `${XDG_CONFIG_HOME:-$HOME/.config}/iris/config.json`. Restart the service
to apply the change:

```sh
systemctl --user restart iris.service
```

For manual operation, restart `iris serve` from the desktop session. The
daemon uses its own process environment to reach the user bus.

Have a peer send a message. The notification identifies the conversation
and includes a watch command. Iris shows at most one notification per
conversation in a 10-second window. For live detail, use
[Watch Iris conversations](watch-conversations.md).

If notifications do not appear, inspect the daemon log:

```sh
journalctl --user -u iris.service -n 30
```

A missing notifier or unavailable desktop bus is logged once per daemon
process. Delivery continues while desktop notifications are unavailable.
Set `desktop` to `false` and restart to disable this feature.
