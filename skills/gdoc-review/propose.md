# Proposing a change

Read this before the first `propose` or `withdraw` of a session. It is
SKILL.md's Step 7 in full, and the steps it names are SKILL.md's steps.

There are two kinds of proposal, and one file holds both. The words kind
changes words inside one paragraph. The block kind writes whole new paragraphs,
after a paragraph you quote or in place of a run of paragraphs. Both carry the
reason in reader language, both go out as Google suggestions, and both are read
back three ways.

The words kind first. Each entry is the exact words to replace, the replacement,
and the reason:

```bash
cat > /tmp/proposals.json <<'EOF'
[
  {
    "quoted": "reviewed annually",
    "replacement": "reviewed every six months",
    "why": "The CBC letter of 12 August asks for a six month cycle."
  }
]
EOF
$GDOC propose <url> \
  --from /tmp/proposals.json \
  --md <paired note>
```

`quoted` must appear exactly once in the document. The command refuses none and
refuses more than one, and the fix is to quote more of the sentence. Never work
out a character index by hand: the command finds the words in a fresh read.

Where there is no more of the sentence to quote, add `near`. A table cell, a
short heading and a bold term are the usual cases: the same words stand in
another cell or another line. `near` is words that stand in the document
exactly once, beside the quote: in the same paragraph, or in another cell of
the same table row. Only `quoted` changes.

```
{
  "quoted": "USDT Exchange Service Provider",
  "near": "Holds the crypto relationship with the user",
  "replacement": "Exchange Service Provider",
  "why": "The role is now called Exchange Service Provider."
}
```

Never tell the person to change a cell by hand because its words repeat. Use
`near`. It works the same under `--edit`. A block's anchors and `annotate` do
not take it.

The quote must also not run across a footnote mark, a picture, an equation or a
page break. `read` prints those as `[^1]`, `[image]` and so on, and a quote built
by dropping the marker out of a sentence is exactly the shape that crosses one.
The command refuses it and says so: quote a shorter run of words on one side.
Words that stop right before the marker are fine, and so are words that start
right after it. The count is against the whole document, so a quote that reads
once as plain text and once across a marker is refused as ambiguous too.

A link is the other way round: its words are the document's own, but the markup
around them is not. `read` prints text that points somewhere as
`[words](target)`, and `propose` searches the document's text runs, which hold
`words` and nothing else. So a quote copied with the brackets and the address
still on it comes back as not found. Take the markup off and quote the words:
`[the policy](https://example.com/p) is reviewed` is quoted as
`the policy is reviewed`. Words that run from before a link into it, or out of
it, are fine, because the document's text does not break where the brackets do.

Quote the body only. `read` prints each footnote's own text under the rule at
the end, as `[^1]: ...`, and a proposal cannot be placed there: `propose` looks
in the body, so those words come back as not found even though they are on
screen. To change a footnote, say so in a reply instead.

Neither `quoted` nor `replacement` may carry a line break, and `replacement` may
not be empty. A proposal replaces words with words inside one paragraph: there
is no deletion-only shape, none that adds a paragraph, and none that removes
one. A paragraph's text ends with its own break, so a quote copied out of `read`
with the trailing newline still on it would take the paragraph mark with it and
merge two paragraphs. Quote the words, not the line.

`why` becomes the body of a comment anchored on the new words, opening with
gdoc's mark. gdoc adds it, so never write a mark into the reason: one that
already opens with 🤖, ⁘ or ∴ is refused, because the comment would arrive
signed twice and every read-back would still pass. A reply is the same: gdoc
adds the mark there too. A leading space or newline in front of the mark does
not get around the refusal, and neither does the mark with no space after it:
all three land the same doubled mark. A reason that is only whitespace is refused too, because the comment would
be a bare signature. The reason
is what the reader sees, so write it for the reader, in plain text. Markdown is
refused before anything is sent, because a Docs thread renders asterisks and
backticks as typed.

When the comment that asked for the change was written by somebody other than
the signed-in account, `why` names them the same way the receipt does: `Asked by
William Mejia. The CBC letter of 12 August asks for a six month cycle.` The rule
and its one exception are in Step 6.

Every proposal in the file is checked before the first one is written, so a bad
entry stops the run with nothing sent. Once writing starts the run stops at the
first proposal it cannot place, and the report still carries one entry per
proposal in the file: read `sent` on each.

`sent: false` means gdoc got no answer saying the proposal landed. A guard
refusal and a 4xx never changed the document. A transport failure or a 5xx is
the third case, and gdoc cannot tell it apart: the request was written and may
have been applied. The envelope's `error` names which one it was, so read it
beside the flag, and read the document before proposing the same words again.

`outcome: "unknown"` on an entry is that third case named: the batch was written
and its answer was lost, so the change may or may not be in the document. The
run stops there and nothing after it is sent. Read `suggestions` before
proposing anything again, and never send the same proposal twice on a guess.
The same holds after a Bash timeout cut a propose run short.

After each proposal the run reads the document back. When it could not confirm
that a proposal landed as a suggestion, the envelope is `ok: false`, that
proposal is the last one with `sent: true`, and the error says gdoc could not
confirm it. Tell the person in those words, ask them to look at it in the
browser, and propose nothing more in this session until they have. Never call
it a direct edit: a block that came back split reads the same way.

`--md` is the paired note. It records which suggestions are gdoc's own, and that
record is the only permission to withdraw one later. Pass it whenever the
document is paired. Without it the suggestion still lands and gdoc forgets it
wrote it.

## A block of whole paragraphs

When the answer is a new section, or a section rewritten rather than a phrase
changed, propose a block. Its `content` is markdown, and it becomes whole new
paragraphs in the document: headings, body text and lists. A block names where
it goes in one of two ways, and never both:

```bash
cat > /tmp/proposals.json <<'EOF'
[
  {
    "kind": "block",
    "after": "the last words of the paragraph it goes behind",
    "content": "## 3.6 Limits\n\nThe limit is 50,000 EUR a month.\n\n- paid in\n- paid out\n",
    "why": "The CBC letter of 12 August asks for the limits in a section of their own."
  },
  {
    "kind": "block",
    "replace_from": "words in the first paragraph of the run",
    "replace_to": "words in the last paragraph of the run",
    "content": "The section, rewritten as whole paragraphs.\n",
    "why": "The old wording says annual, and the letter asks for six months."
  }
]
EOF
```

`kind` is what makes an entry a block. An entry with no `kind` is the words
kind, so a file written before blocks existed still runs, and one file can hold
both kinds: they go out in file order, each from its own fresh read. A block
carries no `quoted` and no `replacement`. Those belong to the words kind, and an
entry carrying fields from both is refused before anything is sent.

`after` is a quote in the paragraph the block goes behind. The new paragraphs
land at the start of the paragraph that follows it, so an accept cannot merge
them into a neighbour. `replace_from` and `replace_to` are quotes in the first
and the last paragraph of a run, and the block stands in for that whole run,
paragraph marks included. Every quote is found the way `quoted` is: exactly
once, in the body, without the markup around a link, and never across a footnote
mark, a picture, an equation or a page break.

### What `content` may hold

Paragraphs, headings `#` to `######`, bulleted and numbered lists one level
deep, and bold, italic and links inside a line. A wrapped line is one paragraph,
because what makes two paragraphs is the empty line between them.

Everything else is refused by name, before anything is sent: a table, a nested
list, a picture, a code block, a block quote, raw HTML, a page break (`---`),
and content that is empty. A numbered list always starts at `1.`: a suggested list
is numbered from 1, so a list written from `3.` is refused rather than
renumbered where nobody would see it. There is also a size limit, so a whole document is not a
block, and the refusal names it. When the answer needs one of those, say so in a
reply and leave the shape to the person.

### A task list in a block

`content` may hold one task list, one level deep, and the document gets boxes a
reader ticks. A line is `- [ ] words`, and at the end of it, after the words,
one owner and one due date become chips: `@anna@example.com` and `2026-11-20`,
in either order.

```json
{
  "kind": "block",
  "after": "the operations team reviews it",
  "content": "- [ ] Confirm the limit with the bank @anna@example.com 2026-11-20\n- [ ] Write the two tiers down 2026-12-01\n",
  "why": "the section promises two numbers and names nobody to get them"
}
```

Write the whole address. From chat there is no domain to finish a bare `@anna`
with, and a bare one is refused in a sentence saying so: the card the person
reads is the words of the call, and an address gdoc finished from a setting
would not be on it. So never write a name you were not given in full, and never
guess a colleague's address from their first name.

The document shows the name chip before the date chip whichever order the line
wrote the two tokens in, because both land at the end of the words. Say the
words of the task rather than the order of its chips.

`[x]` is refused, because a block carries no strike to give a done task.
Two owners, two dates, a date that is not a calendar day, a nested task, a task
in a numbered list and a task that is nothing but its tokens are each refused
by name before anything is sent.

A chip names a person and does nothing to them: the proposal emails nobody,
shares nothing and assigns nothing. The boxes and the chips carry the block's
one suggestion id, so `withdraw` takes them back with the rest of it.

### Before a replace, read what is in the run

A replace deletes the paragraphs it stands in for, and that is the one proposal
that takes somebody's words out. Before writing the entry, read what is in the
run:

```bash
$GDOC suggestions <url>
$GDOC comments <url>
```

Say what falls inside the paragraphs you would replace, by id and by first
words, and propose only once the person has answered. gdoc refuses a replace
over a pending suggestion anyway, and names every suggestion id it found. A
comment in the run does not refuse: the replace lands as a suggestion and the
result lists those threads as `over_comments`. Tell the person, for each id,
whose comment it is and its first words, and that accepting the suggestion
deletes the words that thread stands on. Never send the person to delete the
paragraphs by hand because a comment is there. gdoc names what it found, but a refusal at the terminal is a
message to the operator and the person whose work it is never hears it.

### Where a block cannot go

Each of these is refused by name, before anything is sent:

- a quote that is not in the document exactly once;
- `replace_to` in front of `replace_from`;
- an anchor, or a run, inside a table;
- a document with more than one tab;
- a run that ends in the document's last paragraph, because Docs refuses to
  delete a document's final newline: leave that paragraph out of the run, or
  change its words with a words proposal;
- an `after` whose next element is a table, the contents list or a section
  break, because there is no paragraph start to put the text at;
- an `after` on the document's own last paragraph when the block does not end
  with a plain paragraph, or when that last paragraph is a list item or a
  heading;
- a replace over a paragraph holding a picture, a footnote mark, an equation, a
  break or a chip, or one a picture or a drawing floats beside, because the
  deletion would take it and no read-back can see it.

Every one of those says what would work instead. Read it and do that, rather
than reshaping the quote until something lands.

### What a block comes back with

One suggestion id. The insert, the styles, the bullets and a replace's deletion
all carry the same one, so `withdraw` takes the whole block back in one call.
A block that comes back with more than one id is `verified: false`: every id is
in `suggestion_ids`, and the warning says `withdraw` takes back only the first,
which is the one the note records. Say that in the terminal, because the rest
are then the person's to reject in the document.

The note records where the block went, the `after` quote or the first quote of a
replace, beside the suggestion id and the comment id.

Read `verified` and `checks` per proposal:

- `suggestions_inline`: the new words are in the document as a suggestion.
- `preview_without_suggestions`: the old words are still what a reader sees, so
  it is a suggestion and not an edit.
- `docx_anchored`: gdoc's comment is attached to the new words.

For a block those three read the same document three ways: every new paragraph
carries the insertion id, and a replace's old paragraphs carry a deletion id;
the anchor paragraph, or the replaced run, still reads to a reader as it did,
and the block's first new line is nowhere in that reading; and gdoc's comment is
attached to the first new paragraph. For a replace the first new line is the
first one the replaced paragraphs did not already carry, so a section rewritten
under its own heading verifies. A block whose every line is already in the words
it stands on, a list conversion or a reorder, leaves that question nothing to
ask, and the preview check answers "no answer": say so rather than calling it a
suggestion.

`verified: true` is all three checks and a write that answered
`commentUpdateState: ALL_SAVED`. Anything less means the write happened and
something could not confirm it. Say in the terminal what did not hold for which
proposal: the route whose check is false, or, when all three are true, the
warning saying Docs took the batch and its answer could not be read. Never
report a proposal as landed because the command exited 0.

## The same file in edit mode

`$GDOC propose <url> --from changes.json --edit` reads this file and writes
each words entry directly, painted yellow, with no comment. A block entry
with `after` is written directly too: its new paragraphs go in behind the
quoted one, in the house look, all yellow. `SKILL.md`, "Edit mode", says
when. `why` is still required: it is what your receipt says.

The envelope has `mode: "edit"` and one entry under `edits` per entry in the
file, with `sent`, `verified` and three checks: `words` (the new words stand
where the quote stood, and nothing is pending), `painted` (they carry the
yellow) and `look` (they kept the style of the words they replaced; for a
block, each new paragraph has its style, its list marker and the gap below it
as written). The run stops at the first entry it cannot send or cannot confirm.

A block in edit mode is `{"kind": "block", "after": "<words of the paragraph
it follows>", "content": "<markdown>", "why": "..."}`. A new item in the
middle of a list is a block after the item above it. One block holds at most
1000 characters with its paragraph ends, so a longer section goes in as 2
blocks, the 2nd after the last paragraph of the 1st. `checks.look` false on a
block means the gaps or the list marker did not come back as written: say so.
A block with `replace_from`, a block after the document's last paragraph and a
task list are refused in edit mode and go as suggestions.

An edit cannot be withdrawn, because there is no suggestion. To undo one, send
a new edit that quotes the new words and puts the old ones back. A block
written directly has no undo in gdoc: say so, and the person removes it in the
document.

## Withdrawing a proposal

When a proposal was wrong, and it is still pending:

```bash
$GDOC withdraw <url> <suggestion_id> --md <paired note>
```

It works only on suggestions the note records as gdoc's own. Then reply in the
thread of gdoc's comment saying the proposal was withdrawn and why. The comment stays
where it is: gdoc does not delete comments.

Never accept, reject or delete a suggestion anyone else wrote, and never accept
one of gdoc's own. Accepting is yours.
