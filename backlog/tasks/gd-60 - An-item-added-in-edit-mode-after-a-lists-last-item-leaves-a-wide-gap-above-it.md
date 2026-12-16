---
id: GD-60
title: An item added in edit mode after a list's last item leaves a wide gap above it
status: To Do
assignee: []
created_date: '2026-12-16T14:51:00Z'
labels: []
dependencies: []
ordinal: 60000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found while building GD-59, 2026-12-16. A block written directly styles nothing outside its own insertion, which the guard holds. The author's last list item carries the body gap below it, 12pt, and after a new item is written behind it that old item is no longer the last but keeps its 12pt. So the new item stands 12pt below the list where the items stand 3pt apart. A new item in the middle of a list is right, GD-59 fixed that.

Putting it right means restating the space below one paragraph the block did not insert, the one it follows. That widens the block grammar by one request over one granted paragraph, which is Nail's decision, and the trust guardian reads it first. A block suggestion has the same gap today, and there it would be a second suggestion id.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Nail has said yes or no to an edit-mode block restating the gap below the list item it follows
- [ ] #2 An item added in edit mode behind a list's last item stands as far from it as the other items do
<!-- AC:END -->
