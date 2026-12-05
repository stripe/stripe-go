---
title: Store Go service API keys privately and deprecate direct Key assignment
semver_level: major
---

Pass the key to `stripe.NewClient` or to the service package's `NewClient` constructor. The deprecated `Key` field remains available as a nonempty override.
