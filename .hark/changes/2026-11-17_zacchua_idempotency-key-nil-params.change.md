---
title: Send an `Idempotency-Key` on write requests made without params
pr_url: https://github.com/stripe/stripe-go/pull/2494
semver_level: patch
jira_tickets_closed:
- RUN_DEVSDK-3666
released_in_version: 87.2.0
---

- `RawRequest` and the deprecated resource packages (e.g. `account.New(nil)`) now generate an `Idempotency-Key` for `POST`, `PUT`, `PATCH`, and `DELETE` requests when params is `nil`, and reuse it on retries. Previously these requests were sent and retried without a key.
