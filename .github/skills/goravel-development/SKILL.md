---
name: goravel-development
description: Develop and verify ShopYou Goravel changes with the repository's Docker-only workflow.
---

# Goravel Development

1. Read `AGENTS.md`, `README.md`, and the active OpenSpec change.
2. Write a focused test and observe the expected failure.
3. Implement the smallest change under Goravel's existing facades, services, routes, and database contracts.
4. Run `make fmt`, `make test`, and `make lint`.
5. Re-check database isolation, no-foreign-key policy, Redis exclusion, secret handling, and Cloud SQL activation boundaries.
6. Report verified commands and stop before human-only actions.
