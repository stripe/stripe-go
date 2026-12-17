---
title: Keep webhook signing secrets out of formatted event notification handlers
semver_level: patch
released_in_version: 87.3.0
---

Formatting an `EventNotificationHandler` with `fmt`, `log`, or `slog`’s text handler now displays `stripe.EventNotificationHandler{...}`. A struct that embeds the handler inherits its formatter.
