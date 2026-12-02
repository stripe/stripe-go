---
title: "`FetchEvent` and `FetchRelatedObject` on an event notification without a `Context` no longer send the client's default `StripeContext`"
semver_level: patch
---

`EventNotificationHandler` callbacks now receive a client scoped to the event's context even when the handler's client was not built with `NewBackendsWithConfig`, such as one with mocked backends, instead of returning an error.
