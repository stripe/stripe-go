---
title: Remove the public Key field from services on stripe.Client
semver_level: major
---

Pass the key to `stripe.NewClient` or to the service package's `NewClient` constructor. The deprecated `Key` field remains available for legacy service clients.
