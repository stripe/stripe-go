---
title: "Codegen-related changes"
pr_url: https://github.com/stripe/stripe-go/pull/1277
released_in_version: 72.43.0
is_stripe_api_change: true
---

- Add missing `Object` field to several structs.
- Set `path` in `usagerecordsummary.List` only once, not once per iteration.
