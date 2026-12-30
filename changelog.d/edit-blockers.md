---
section: Added
---

- An issue's page on the board can add a blocker by its key (such as `ENG-12`)
  and remove one, with the same rules as `lll issue block` and
  `lll issue unblock`. Both now change only the named blocker, so two people
  editing the blockers of one issue at the same time keep each other's changes.
- `lll issue block` now refuses a cycle of any length. It used to miss one
  longer than about nine issues.
