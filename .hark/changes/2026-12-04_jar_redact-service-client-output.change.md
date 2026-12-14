---
title: Keep API keys out of formatted Go service clients and JSON output
semver_level: patch
---

JSON omits the API key on modern and legacy service clients. Formatting a service with `fmt`, `log`, or `slog` text output displays its type without the field values. A struct that embeds a service inherits its formatter.
