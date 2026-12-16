---
id: GD-59
title: >-
  Edit mode cannot add a paragraph or a list, so a session writes it around gdoc
  and the spacing is wrong
status: In Progress
assignee: []
created_date: '2026-12-16T14:26:00Z'
updated_date: '2026-12-16T14:46:00Z'
labels: []
dependencies: []
ordinal: 59000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Nail, 2026-12-16, in chat, on document 1IA7Z7K-oxY5atobeF9NYBUzR6k2k8ekOAB6ckFOxjGM: the bullet list added in edit mode in chapter 4 has a different gap between items than the list in chapter 3, and he expects the same gap as in normal text.

Measured the same day on the raw Docs read. Chapter 3, written by publish: each list item has 3pt below, the last one 12pt. Chapter 4: every item has 0pt above and 12pt below.

gdoc did not write chapter 4. The presence record shows no gdoc write on this document after the 10:47Z propose. The session's transcript shows the request 'add this in edit mode, not suggestion mode, and paint it yellow' was carried out with the Google Docs connector (insertText plus updateTextStyle, at 14:08Z, 14:12Z and 14:20Z). The new paragraphs were inserted after the last item of chapter 3, so each one inherited that item's 12pt.

Why the session went around gdoc: propose --edit takes words inside one paragraph only. A block is refused there, and a replacement may not hold a line break. So a new list item, a new list and a new chapter have no route in edit mode. No gdoc skill's description names an edit-mode request without a marked comment, so the google-workspace skill took it, even for the 2 word edits gdoc could have made.

The fix is to let edit mode write a block directly: the same paragraphs a block suggestion writes, with the house look restyle.BlockLook gives (3pt between items, 12pt after the last), painted the edit yellow. This widens the GrantEdit door by a grammar, which CLAUDE.md names as Nail's decision. It needs his yes, the trust guardian before the plan, a DECISIONS.md entry and the SPEC change before code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Nail has said yes or no to edit mode writing whole paragraphs directly
- [x] #2 With --edit a block entry is written directly, painted yellow, and its list items carry the house gaps: the item gap between items and the body gap after the last
- [x] #3 The guard carries a block edit only for the granted place and revision, and refuses any other insert or delete
- [x] #4 gdoc seen takes the yellow off a block edit and changes no word
- [x] #5 A gdoc skill's description names an edit-mode request on a Google Doc link, so the request reaches gdoc
- [ ] #6 Nail has seen a list added in edit mode with the same gaps as a published list
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Nail said yes on 2026-12-16. The trust guardian signed the block grammar with 2 amendments, both in the guard: the bullets come off the whole insertion before any are given, and the text is whole paragraphs. Measured live the same day, MEASURED.md. Not yet seen in a document: a list Nail adds in edit mode with the same gaps as a published list. Open with Nail: whether to deny the Google Docs connector's write in his Claude settings, so no session can go around gdoc.
<!-- SECTION:NOTES:END -->
