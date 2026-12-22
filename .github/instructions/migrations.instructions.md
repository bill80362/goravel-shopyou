---
applyTo: "database/migrations/**/*.go"
description: "MariaDB migration guidance"
---

Follow `AGENTS.md` and the active OpenSpec data rules. Migrations must be repeatable, avoid foreign key constraints, use MariaDB/MySQL-compatible types, and include rollback behavior. Never add a domain table outside an approved proposal.
