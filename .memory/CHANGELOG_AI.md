# go-plugin-build-sdk — AI Changelog

Not git history — the *reasoning* behind changes. Newest on top.
Format per entry: date, **Changed**, **Why**, **Affected**.

---
## 2026-10-28 — Plugin REST access mode

- **Changed:** `RegisterRESTAPI` writes `_apito.version=1` and `_apito.access=protected` when the route schema has no explicit access. `WithAccess` sets that field.
- **Verified:** SDK tests cover default, explicit public, and declared-access preservation paths.
- **Why:** The host must not infer a public route from `project_id`. Missing access stays protected.
- **Affected:** `sdk.go`, `helpers.go`. Not tagged. EPS does not depend on this helper yet.

## 2026-10-18 — Go plugin SDK license

- **Changed:** README opening and a full Apache-2.0 LICENSE.
- **Why:** The public plugin SDK had no license file.
- **Affected:** `README.md`, `LICENSE`. No tag.

## 2026-09-03 — README install vs activate

- **Changed:** README points at system install + capabilities + project
  activation docs.
- **Why:** Align SDK with engine plugin model.
- **Affected:** `README.md`.

---
## 2026-07-06
- **Changed:** Bootstrapped knowledge system for this repo.
- **Why:** Cross-LLM durable knowledge + working memory.
- **Affected:** this repo only.

Last Updated: 2026-07-06
