---
title: Replace the public service Key field with client constructors
semver_level: major
---

Pass the key to `stripe.NewClient` or, if you construct a service client directly, to its package's `NewClient` constructor.
