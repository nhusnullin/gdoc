# gdoc v2 decisions

Dated, replaceable. Each names the principle it serves, or says it is a domain
choice with none above it. Same convention as [PRINCIPLES.md](../../PRINCIPLES.md).

v2 is a rewrite in Go. The three principles carry over unchanged. What changes is
which decisions implement them. This file holds their whole register and the
entries dated 2026-10-16 and later; earlier entries are frozen in
[DECISIONS-archive.md](DECISIONS-archive.md).

## The register

Every decision in this file, in date order, with its status stated rather than
inferred. Status is one of `holds`, `rejected`, `superseded YYYY-MM-DD (what
replaced it)`, or `measured`. Nothing else.

| Date | Decision | Status | Entry |
|---|---|---|---|
| 2026-08-13 | The markdown is the source, the Google Doc is a rendering | superseded 2026-09-19 (no side is the source by rule; the person decides per run) | DECISIONS-archive.md |
| 2026-08-14 | Skills are symlinked into `~/.claude/skills/`, never copied | holds | DECISIONS-archive.md |
| 2026-08-15 | The client reaches only the files it was given | holds | DECISIONS-archive.md |
| 2026-08-18 | The OAuth client is shipped in git, and the client stays Internal | superseded 2026-09-16 (the secret is injected at build time; the client stays Internal) | DECISIONS-archive.md |
| 2026-08-18 | Nothing runs git, and the agent never commits | holds | DECISIONS-archive.md |
| 2026-08-29 | The next version of gdoc is written in Go | holds | DECISIONS-archive.md |
| 2026-08-29 | gdoc never replaces the body of a document that already exists | holds | DECISIONS-archive.md |
| 2026-08-29 | Never trust a success. Verify with a second, independent probe | holds | DECISIONS-archive.md |
| 2026-08-29 | gdoc marks its own changes by colour, never by highlight | superseded 2026-08-29 (the colour scheme is retired) | DECISIONS-archive.md |
| 2026-08-29 | A comment is a prompt. `align` is a separate question | holds | DECISIONS-archive.md |
| 2026-08-29 | The marker is the trigger. Always | holds | DECISIONS-archive.md |
| 2026-08-29 | gdoc judges whether to ask, rather than always asking | holds | DECISIONS-archive.md |
| 2026-08-29 | There is no `release` command, and gdoc does not export PDFs | holds | DECISIONS-archive.md |
| 2026-08-29 | Anchors are not banked | rejected | DECISIONS-archive.md |
| 2026-08-29 | The Developer Preview arrived, and a third of this file retires | holds | DECISIONS-archive.md |
| 2026-08-29 | gdoc proposes. It never accepts and never rejects. Amended 2026-11-28 (it may also edit directly under `propose --edit`; it still never accepts or rejects) | holds | DECISIONS-archive.md |
| 2026-08-29 | MCP does not replace the REST client | holds | DECISIONS-archive.md |
| 2026-08-29 | Tabs are out of scope, and gdoc defends against them | superseded 2026-09-19 (the reader half only: `export` writes one file per tab; every writer still refuses a document with more than one) | DECISIONS-archive.md |
| 2026-08-29 | Amendments from reading the documentation | holds | DECISIONS-archive.md |
| 2026-08-29 | gdoc can retract its own proposal, and must check that it landed | holds | DECISIONS-archive.md |
| 2026-08-29 | The house style is a config file. The .docx becomes provenance | holds | DECISIONS-archive.md |
| 2026-08-29 | The finishing checklist is for `restyle` only | superseded 2026-09-09 (what an in-place restyle changes: the list is reported, not written) | DECISIONS-archive.md |
| 2026-08-29 | `publish` builds a file. `restyle` has two modes | superseded 2026-09-11 (`restyle --new` is not built) | DECISIONS-archive.md |
| 2026-08-29 | A comment is answered with the hub open | holds | DECISIONS-archive.md |
| 2026-08-29 | Emoji reactions: still no API, preview or not | holds | DECISIONS-archive.md |
| 2026-08-29 | The colour scheme is retired, not forgotten. Its "no named ranges" bullet is superseded 2026-09-10 (the house template reaches a document as a suggestion), which gives gdoc one named range as its own marker | holds | DECISIONS-archive.md |
| 2026-08-29 | Alignment runs both ways, and it is not a command | holds | DECISIONS-archive.md |
| 2026-08-29 | The product is three things, and it matters which does what | holds | DECISIONS-archive.md |
| 2026-08-29 | Everything gdoc writes opens with 🤖 | superseded 2026-10-04 (the mark is a setting, ⁘ by default and possibly empty, and 🤖 stays a known mark; why a marker is needed holds) | DECISIONS-archive.md |
| 2026-08-29 | gdoc reads back what it proposed, before saying it worked | holds | DECISIONS-archive.md |
| 2026-08-29 | The preview may vanish, and the risk is accepted. Loudly | superseded 2026-10-02 (suggestions are generally available; a silent edit is still loud, through the read-back and the stop) | DECISIONS-archive.md |
| 2026-08-29 | The guard owns the transport, and every id carries a write level. Widened 2026-09-09 (M7 splits) by a third level, `LevelInPlace`, and 2026-10-17 by a third door, one asset that is not a document, and 2026-11-28 by a fourth level, `LevelEdit` | holds | DECISIONS-archive.md |
| 2026-08-29 | Publish runs once. Everything after travels as suggestions | superseded 2026-09-19 (a note may be published more than once, and each publish is a new document) | DECISIONS-archive.md |
| 2026-08-29 | Live review is a session, not a service | holds | DECISIONS-archive.md |
| 2026-09-07 | A replace proposal cannot be fully withdrawn by a delete | holds | DECISIONS-archive.md |
| 2026-09-08 | v1's `gdoc: <id>` stays refused. Publish is the only writer of the block | superseded 2026-09-19 (the one-writer clause only: `export` writes the block too, and the block is a list of documents; the v1 refusal holds) | DECISIONS-archive.md |
| 2026-09-09 | Which styling requests land in place | measured | MEASURED-archive.md |
| 2026-09-09 | The guard carries `files.copy`, for one source | holds | DECISIONS-archive.md |
| 2026-09-09 | Seven paragraph elements were dropped at decode | holds | DECISIONS-archive.md |
| 2026-09-09 | M7 splits. The survey ships without the write | holds | DECISIONS-archive.md |
| 2026-09-09 | What an in-place restyle changes, and what it deliberately does not write | holds | DECISIONS-archive.md |
| 2026-09-10 | In-place styling preserves anchors and pending suggestions | measured | MEASURED-archive.md |
| 2026-09-10 | The house template reaches a document as a suggestion | holds | DECISIONS-archive.md |
| 2026-09-10 | A named range over a suggested insertion | measured | MEASURED-archive.md |
| 2026-09-10 | A table takes one index of its own at the end | measured | MEASURED-archive.md |
| 2026-09-11 | `restyle --new` is not built | holds | DECISIONS-archive.md |
| 2026-09-16 | Help is an answer, completion is a written file, and two skills learn the tool from the tool | superseded 2026-10-03 (its "what was rejected: an MCP server inside the binary" paragraph only; everything else in the entry holds) | DECISIONS-archive.md |
| 2026-09-16 | M8 is deferred to the backlog, and the release goes next | holds | DECISIONS-archive.md |
| 2026-09-16 | The release: `x.y.z` with a nightly, an updater on demand with one read-only guard door, skills as a Claude Code plugin | superseded 2026-09-18 (the "no check, no stamp file" clause only: `help` checks once a day) and 2026-10-17 (the assessment that the Altery logo is public: the tree carries none from then on); everything else in the entry holds | DECISIONS-archive.md |
| 2026-09-16 | The source repository is public, and the client secret is injected at build time | holds | DECISIONS-archive.md |
| 2026-09-16 | What the update door actually reaches: two asset hosts, one bigger page, and a version that is only ever a tag | holds | DECISIONS-archive.md |
| 2026-09-17 | There is no rc. The nightly is the pre-release channel | holds | DECISIONS-archive.md |
| 2026-09-17 | The plugin is named `altery`, and the marketplace stays `gdoc` | holds | DECISIONS-archive.md |
| 2026-09-18 | The wait polls every two seconds | superseded 2026-11-03 (every second; the constant, the first poll at once and the loop being the skill's hold) | DECISIONS-archive.md |
| 2026-09-18 | The binary notices a release by itself, once a day from `help`, and the plugin carries the stable number | superseded 2026-10-03 (the one-command clause only: `gdoc mcp` asks unasked too, under the same grant, stamp and ceiling; everything else in the entry holds) | DECISIONS-archive.md |
| 2026-09-18 | annotate: a comment on quoted words, and nothing else | holds | DECISIONS-archive.md |
| 2026-09-18 | Five backlog items closed, and what each decided | superseded 2026-09-27 (the bookmark on every heading only: a heading carries one when a link names it; everything else in the entry holds) | DECISIONS-archive.md |
| 2026-09-19 | Export, and the `gdoc:` block as a list of documents | holds | DECISIONS-archive.md |
| 2026-09-19 | A heading link is goldmark's id. A file name is gdoc's own slug | holds | DECISIONS-archive.md |
| 2026-09-19 | The projection is measured against goldmark: a sub-list's indent and a heading's anchor | holds | DECISIONS-archive.md |
| 2026-09-27 | The skills keep to the Agent Skills specification: `needs` under `metadata`, a compatibility line, and a body budget | holds | DECISIONS-archive.md |
| 2026-09-27 | A heading carries a bookmark only when a link names it, and a link to another note is its words | superseded 2026-10-16 (the bookmark half only; a relative link is its words holds) | DECISIONS-archive.md |
| 2026-09-27 | `publish` marks its own cover, and a restyle never styles a marked span | holds | DECISIONS-archive.md |
| 2026-09-28 | `propose` gains a second kind, a block of whole paragraphs | holds | DECISIONS-archive.md |
| 2026-09-28 | A block refuses a renumbered list and a paragraph an object floats beside | holds | DECISIONS-archive.md |
| 2026-10-02 | propose without the probe, and no company domain in the repository | holds | DECISIONS-archive.md |
| 2026-10-03 | `gdoc mcp`: gdoc in Claude Desktop chat, as measured | superseded 2026-10-03 in two paragraphs and one clause only (the link hold and the trusted email domains, both dropped after the first run in Claude Desktop; and "No CLI command gains it" of `AllowAccountRead`, since `auth status` is the grant's second caller); and on 2026-10-04 the `robot_not_ours` fact, removed | DECISIONS-archive.md |
| 2026-10-03 | What the first run in Claude Desktop changed: no link hold, no trusted domains, a hold is not an error, an absent author domain, and no voice mode | holds | DECISIONS-archive.md |
| 2026-10-03 | A change the person approved is not a payload that landed | holds | DECISIONS-archive.md |
| 2026-10-03 | On a terminal, a help screen is for the person: Panels on stderr and nothing on stdout, and `--json` always prints the object | holds | DECISIONS-archive.md |
| 2026-10-04 | Settings and the mark in effect | superseded 2026-10-13 (the list of what a mark may not be, and what counts as a text opening with one, only; everything else in the entry holds) | DECISIONS-archive.md |
| 2026-10-04 | The token in the macOS Keychain, and releases signed on Nail's Mac (built in M17) | holds | DECISIONS-archive.md |
| 2026-10-13 | A blank mark is refused, and a word-like mark is read as a word | holds | DECISIONS-archive.md |
| 2026-10-14 | The body breathes: 12pt under a paragraph and under a list, 5pt around a cell | holds | DECISIONS-archive.md |
| 2026-10-14 | A footnote is carried on every route | holds | DECISIONS-archive.md |
| 2026-10-14 | The marks: Obsidian's six colours and one grey | superseded 2026-10-16 (the pencil's spelling, the span refusals and the "an HTML span for pencil" clause only; everything else in the entry holds) | DECISIONS-archive.md |
| 2026-10-15 | What the M18 review closed: a label defined twice, a heading no line scan sees, a mark inside a footnote, and the two questions the parse answers rather than the line | superseded 2026-10-16 (the span paragraphs only: the attribute counted against the spans the parse formed, and the words a span cannot hold; everything else in the entry holds) | DECISIONS-archive.md |
| 2026-10-16 | `---` is a page break | holds | DECISIONS.md |
| 2026-10-16 | Pencil is a comment: `<!-- words -->` or `%% words %%`, and the span goes | holds | DECISIONS.md |
| 2026-10-16 | What the M20 review closed: a comment with words after it on one line, two comments on one line, a comment the editor wrapped, the line a pencil's refusal names, an empty comment in a quote, and the four comments that are gdoc's own | holds | DECISIONS.md |
| 2026-10-16 | Every heading carries one hidden bookmark, because Drive's import makes it the heading id | holds | DECISIONS.md |
| 2026-10-17 | What the second M20 review closed: a comment the editor wrapped in Obsidian's spelling, a comment the note never closes, and the old span on the way home | holds | DECISIONS.md |
| 2026-10-17 | What the third M20 review closed: an opener with no closer inside a sentence, and the refusal that blamed an export the author never made | holds | DECISIONS.md |
| 2026-10-17 | What the fourth M20 review closed: an escaped opener refused as a comment the line never closes | holds | DECISIONS.md |
| 2026-10-17 | The logo lives in Drive, not in the tree | superseded 2026-10-26 (the pin on exact pixels only: a logo of any size fits by width; the Drive id, the cache and the refusals hold) | DECISIONS.md |
| 2026-10-17 | The presence: gdoc appends one fact line per run to a file it never reads, and a separate menu bar app reads it | holds | DECISIONS.md |
| 2026-10-17 | The panel: the presence as the screens draw it, the app runs six argv lists, a hold dies with the sign-in it was held under | holds | DECISIONS.md |
| 2026-10-18 | The app opens itself: gdoc opens the installed app when it is not running, and launch at login is the person's switch | holds | DECISIONS.md |
| 2026-10-18 | The second morning: the account in the header, the middle scrolls, DOCUMENTS by what was just made and by use, pins, a bright mark, the session a run came from | holds | DECISIONS.md |
| 2026-10-18 | The third look: nothing scrolls, DOCUMENTS is the pinned and the last five, the note is found and not configured, the update glyph has three states | holds | DECISIONS.md |
| 2026-10-26 | The fixes: a cover line and the footer keep their own look, a logo of any size fits by width, six points after the two top headings, Russian heading ids keep their letters, the guard refuses an empty leaf in a style mask, export keeps code and repeated headings apart | holds | DECISIONS.md |
| 2026-10-26 | The fourth look: every document on the panel opens on a click, a mark only for a failed run, names that survive, buttons that say what happened, a panel that stays open, a bounded hub | holds | DECISIONS.md |
| 2026-10-27 | Week one of whole jobs: a watch that wakes a session only for marked work, a short help, live review in its own session, and a stopwatch on every comment | holds | DECISIONS.md |
| 2026-10-28 | Four small fixes: the panel drops the published number, a cancelled update leaves the terminal wrapping, a backslash escape publishes as the character, and Tab completion follows the installed gdoc | holds | DECISIONS.md |
| 2026-10-28 | The logo at its old size: the mark is drawn 3.9 cm wide where the firm's template put it, and the three other logo items stay as they are | superseded 2026-10-29 (the place only: the mark ends in line with the text; the width, 3.9 cm, and the three items that stay hold) | DECISIONS.md |
| 2026-10-28 | The skills say when they are older than gdoc, and the plugin route turns on its updates | holds | DECISIONS.md |
| 2026-10-28 | The fifth look: a card on a rested pointer, the row opens the document and the Google Docs icon goes, a wider panel, and the firm's mark at the foot as its own later milestone | superseded 2026-10-29 (the mark's place only: it goes beside the DOCUMENTS label, not at the foot; the card, the row press, the width and the blank column hold) | DECISIONS.md |
| 2026-10-29 | The stuck card loses its open icon: a click on the card already opens the document, so the icon was a second control for one action | holds | DECISIONS.md |
| 2026-10-29 | The logo inside the column: the mark ends in line with the text, and the label sits level with it | superseded 2026-10-30 (the offset only: it stays the master's -5.15 pt; the place and the label's six points hold) | DECISIONS.md |
| 2026-10-29 | The firm's mark beside DOCUMENTS: 14 pt tall on the label's right edge in the label's own ink, read from the one file `help --json` names, and nothing drawn where there is none | superseded 2026-10-30 (the press only: the mark opens its page in Drive; the place, the size, the ink, the one file and the empty first run hold) | DECISIONS.md |
| 2026-10-30 | The mark six points down: Docs measures a picture's offset from the top of its paragraph's space before, so the offset returns to -5.15 pt and the label's six points carry the mark with it | holds | DECISIONS.md |
| 2026-10-30 | The mark, sharp and a press: drawn from a bitmap made at its own pixel size, and a click opens the picture's page in Drive, at the address bare `help --json` names beside the path | holds | DECISIONS.md |
| 2026-10-30 | The reopen count: after an update the notice row counts five seconds down and the app reopens itself at zero; "Quit and reopen" is kept for the one case the reopen did not happen | holds | DECISIONS.md |
| 2026-11-03 | A sign within seconds: a live session acknowledges every marked thread a window hands over before it reads the window, and the poll is every second | superseded 2026-11-05 (the sentence "the session posts it, not the binary" only: under `--follow` the watch posts the sign itself from the words the call carries; the sign first, the two-message rule, the one-shot rule and the poll hold) | DECISIONS.md |
| 2026-11-05 | The watch posts the sign itself within seconds, and a reply sent from a draft is news when it is sent | holds | DECISIONS.md |
| 2026-11-05 | A task in a note is a checklist item in the document, with a name chip and a date chip | holds | DECISIONS.md |
| 2026-11-07 | Body text is 12pt whatever gdoc is doing: a block's new paragraphs take the house look restyle writes, and a block is at most five kilobytes | holds | DECISIONS.md |
| 2026-11-22 | A skill offers to install gdoc when the machine has none, and signs in after | holds | DECISIONS.md |
| 2026-11-28 | Work runs the way Etude's does: Backlog.md, one task in one branch in one PR, the Compound Engineering loop, and no ralphex, revmux or umputun plugins | holds | DECISIONS.md |
| 2026-11-28 | Edit mode: on the person's word, `propose --edit` writes words directly and paints them yellow, and `seen` takes the yellow off | holds | DECISIONS.md |
| 2026-11-28 | A quote that stands more than once is placed by the words near it: a words entry may carry `near` | holds | DECISIONS.md |
| 2026-11-28 | An edit keeps the look of the words it replaces: the insert goes at the span's end, in front of the delete | holds | DECISIONS.md |
| 2026-11-28 | A replace block over a colleague's comment is proposed, and names the comment | holds | DECISIONS.md |
| 2026-11-28 | One edit replaces and writes at most 1000 units, where the ceiling was 300 | holds | DECISIONS.md |
| 2026-12-16 | Edit mode writes a block directly: whole new paragraphs behind a quoted one, in the house look, painted yellow | holds | DECISIONS.md |

**An entry is never edited after this, except its status line.** A decision that
changes is a new entry, dated today, with a new row here, and the old entry's
status says what replaced it. That is what makes a status worth reading: it says
the entry below was looked at, rather than that nobody has been back to it.

The `Entry` column names the file that holds the entry. A row whose status is
`measured` has its text in the measured file that column names, under a heading
of the same name, because a measurement is what Google does, not a choice gdoc
made. [MEASURED.md](MEASURED.md) holds the index over both measured files.

## 2026-10-16. `---` is a page break.

Nail's decision, taken in chat on the date above after the alternatives were
put to him. A line of three hyphens on its own in a note's body is a page
break, on every route. Serves principle 1, two renderings of one text, because
a break the author wrote is in the document and comes home on export as the
line it left as; and principle 4, every word costs a reader's attention,
because a page holding nothing is a page the reader turns for nothing.

Until now the body walker turned a thematic break into a horizontal rule, a
paragraph with a grey bottom border, and nothing an author could write in a
note broke a page. The house file breaks the page in three places of its own,
after the cover, before the contents list and before the first body heading,
and the author could neither move one nor add one.

**The two alternatives, declined.** The HTML div,
`<div style="page-break-after: always;"></div>`, which Obsidian's own PDF
export honours: it reads as machinery in a note somebody else will edit.
Pandoc's `\newpage`, which Obsidian prints as text on the page, so the note
stops being readable where the break is. `---` is the line Obsidian, Pandoc
and CommonMark all already read as a thematic break, and it is the one line
`read` never printed as `---` in the first place, which is why giving it a
second meaning contradicts no standard.

**The count he was shown.** The hub holds 1,348 such lines across 206 notes
today, nearly all of them dividers written before a heading, and a note
carrying 216 dividers becomes a document of 216 pages. He chose `---` anyway.
The hub is his, and gdoc reports the number rather than arguing with it.

**Every spelling is the same break.** `---`, `***` and `___`, three or more,
with or without spaces between them. goldmark parses one node and the source
spelling is not read, so one meaning reaches the document however the author
typed it.

**The docx shape is the one the front matter already uses.** An empty
paragraph carrying `w:pageBreakBefore`, emitted through the same
`paraOpts{PageBreak: true}` path the house's own breaks go through. No run
break, no section break, no new XML, and Drive's import of that attribute has
been the way the front matter's three breaks reach a Doc since M13.

**The horizontal rule goes.** `rule()`, `ruleWidthPt`, `ruleColor` and the
`rule_grey` palette key leave with it, because nothing else reads them. No
other route into a document draws a line. A document that already holds a rule
is unaffected: `read` still prints it as `[rule]` and `export` keeps that
marker for somebody to resolve.

**A break before nothing is nothing.** A thematic break that is the last block
of the body, or that only footnote definitions follow, is left out, with no
warning. That second case is the line `read` and `export` both write before a
document's notes, so an exported note publishes again without a blank last
page. The author's intent is met either way, which is why there is nothing to
warn about.

**A break before a break is one break.** A thematic break standing directly
before the first body heading, while `first_heading_page_break` is on, is left
out, because that heading already opens a page. Two thematic breaks in a row
are one. Nothing else is collapsed: a break between two paragraphs is always
honoured, however many of them stand in the note.

**`Counts` gains `PageBreaks`**, the breaks the body carries after the two
drops above, and both envelopes print it as `page_breaks`. It is the breaks
the document got, not the lines the note held. The binary counts and judges
nothing; the publish skill says the number when it is above zero and goes on.

**`read` prints `[page break]` where the page turns, which it printed nothing
for since M13.** This sentence read "`read` is unchanged" until the Task 4
measurement, below, found that neither kind of break is a `pageBreak` element:
Drive's docx import states both as `pageBreakBefore` on the paragraph's own
style, which `internal/docs` did not decode. So the read decodes it, and a
paragraph the page breaks before prints `[page break]` on a line of its own in
front of it, through the same placeholder and with the same warning a native
break gets. A horizontal rule still prints `[rule]`, and the footnote
separator stays `---`.

`export` writes `---` for a page break that stands on its own, the flag's line
or a native element that is a body paragraph's only content, as a line of its
own between blank lines, and leaves out the break on the first body heading
because `build` puts that one back. A break inside a sentence keeps its
`[page break]` marker and its warning, because no line of markdown says a page
turns mid-sentence.

**Only a body paragraph's break is written as that line**, which this entry
said as "a paragraph's only content" until the review of the same day. A
native break that is all a heading, a list item or a table cell holds keeps the
placeholder and the warning instead, because the line would come back as
something else on the next build: `# ---` as a heading saying `---`, `1. ---`
as an item holding a break, and `---` in a cell as three hyphens of text, since
a pipe table's cell holds inline text and goldmark reads no thematic break in
one. The flag's line is written in front of the paragraph and carries no
prefix, so a heading and a list item take it; a cell does not, because nothing
inside a cell is a line of its own, and a cell paragraph carrying the flag
keeps the placeholder and the warning too. `internal/view`'s
`TestOnlyABodyParagraphsBreakIsWrittenAsTheCallersLine` and
`TestABreakFlaggedOnACellParagraphKeepsThePlaceholder` are the pins.

**No line is written beside a pending suggestion**, which the same review left
half done. The markers that say a span is pending are written around it, so the
line would go inside them or sit against them, and `---{++}[s:ID]` is read back
as prose rather than as a break. The refusal was on the break run alone, so a
paragraph holding a break and a newline somebody suggested still got the line
and lost the break with no warning. It is the whole paragraph now: a standalone
break is one where no run carries a suggestion id.
`TestABreakBesideASuggestionKeepsThePlaceholder` is the pin.

**What is not built here.** No syntax for a horizontal rule in a note. No
`insertPageBreak` in `propose`, in `annotate` or in `restyle`'s body pass, so
`propose --block` keeps refusing a thematic break in its content and its
refusal now says a page break. No page break inside a footnote definition or a
block quote: the walker warns and leaves it out the way it does a picture in a
footnote. A table cell needs no rule, because a pipe table's cell holds inline
text and goldmark builds no thematic break in one, which Task 3 measured after
the specification said the walker warns there. No house value, because the
break is the author's rather than the template's. No column break.

**What is measured.** The docx route needs no gate. What was not known is the
shape `read` gives the two kinds of break, so the milestone published a note
holding both and recorded in MEASURED.md what `read` printed, with the document
id. The export rule assumed a body break comes back as a paragraph holding one
`pageBreak` element and no text, and the gate said that if it came back as
anything else the export task stops and Nail decides the rule.

**It came back as anything else, and the gate did not hold.** Document
`1MmipMWaS96OmV3ONxFioNFmaKhBYHWb7w3jrrF90hic`, 2026-10-16: no `pageBreak`
element anywhere, and four paragraphs carrying `pageBreakBefore`. MEASURED.md
wrote down three ways out and Claude took the first of them, under Nail's
standing "do it for me" of the same day and in his absence, and said so: the
read decodes the flag. The other two, a docx run break and shipping without
the export half, are in MEASURED.md for Nail to reverse to.

**Tests.** `internal/body`'s `TestAThematicBreakIsAPageBreakParagraph`,
`TestEveryThematicBreakSpellingIsTheSameBreak`,
`TestAPageBreakBeforeNothingIsNothing`,
`TestTheFootnoteSeparatorIsNotAPageBreak`,
`TestABreakBeforeTheFirstHeadingIsTheHeadingsOwn`,
`TestTwoBreaksInARowAreOne`,
`TestABreakBetweenTwoParagraphsIsAlwaysHonoured`,
`TestABreakInsideAFootnoteOrAQuoteIsWarnedAndLeftOut` and
`TestThreeHyphensInACellAreNotABreak`;
`cmd/gdoc`'s `TestBuildAndPublishCarryThePageBreakCount`, the build and the
publish twin in one table;
`internal/docs`'s `TestAParagraphKeepsWhetherThePageBreaksBeforeIt` and
`TestTheStructurePrintCarriesThePageBreakFlag`; `internal/view`'s
`TestABreakBeforeAParagraphPrintsAsAPageBreakLine`,
`TestTheHousesFirstHeadingBreakPrintsBeforeTheHeading`,
`TestANativePageBreakElementStillPrintsWhereItStands` and
`TestACallerThatNamesALineForABreakGetsItAndNoWarning`;
`internal/export`'s `TestAPageBreakOfItsOwnExportsAsThreeHyphens`,
`TestTheFirstHeadingsBreakIsLeftOut`,
`TestAPageBreakInsideASentenceKeepsItsMarker` and
`TestAHorizontalRuleStillExportsAsItsMarker`; `internal/live`'s
`TestLivePageBreakShape` and `TestLiveRoundTrip`; and `go/boundary`'s
`TestThePublishingPageSaysAThematicBreakIsAPageBreak`.

## 2026-10-16. Pencil is a comment: `<!-- words -->` or `%% words %%`, and the span goes.

Nail's decision, taken in chat on the date above, two days after the marks
shipped in v2.12.0. The grey mark keeps everything it does and changes its
spelling. A pencil is written as a comment, HTML's `<!-- words -->` or
Obsidian's `%% words %%`, and Pandoc's bracketed span `[words]{.pencil}` is no
longer read. Supersedes the pencil half of the 2026-10-14 marks entry: the
spelling, the span refusals, and the clause declining "an HTML span for
pencil", which declined a span and not a comment. The colour, the character
style, the fate on the envelope and `read` are unchanged.

**Why.** In Obsidian the span renders as its own brackets and braces, and
most of what the M18 review closed was the bracket: a link inside a pencil,
`]{.pencil}` closing nothing, a highlight inside a span, a span the parse
never formed because a picture, a footnote mark or a link claimed the bracket
first. A comment has none of that. The only words a comment cannot hold are
its own closer. Obsidian dims a comment while the author edits and hides it
when anybody reads, Pandoc and CommonMark both parse the HTML spelling, and
gdoc's own two markers in a projection are already HTML comments.

**What this strains.** Principle 1, two renderings of one text, in one place:
the hub's reading view hides what the Doc shows grey. Nail accepted it, and it
changes what a pencil is. The 2026-10-14 entry called it prose that stays in
the document but is not the argument, visible in both renderings. It is now an
aside for the Doc's reader, which the note's reader skips entirely. The hub
was counted before he chose: two HTML comments in two notes, both asides of
exactly that shape, a `TODO(Nail)` and an `Add ideas below`, no `%%` and no
span. Both reach their documents grey from now on instead of being left out.

**Two spellings, one mark.** `<!-- words -->` and `%% words %%` are the same
pencil. house.yaml states both under the pencil's `syntax:`, HTML first, and
`gdoc help marks` prints both. `export` writes the first, because CommonMark
and Pandoc read it and Obsidian's is Obsidian's alone. The Obsidian spelling
is read and never written.

**Two shapes.** A comment inside a sentence is a grey run in that paragraph.
A comment on lines of its own is grey paragraphs of its own, one per
blank-line-separated stretch inside it, the lines within a stretch joined by
one space, which is how markdown reads prose.

**The words are literal.** Nothing inside a comment is markdown: `**x**`
reaches the Doc as asterisks, grey, and `==x==` as its equals signs. goldmark
hands a comment back as raw text, reading markdown inside it would be a second
parse to keep in step, and a pencil is an aside rather than typeset prose. So
a highlight inside a pencil is words and is not refused, and a pencil inside a
highlight is a mark inside a mark and is. `export` writes a grey run's words
and nothing else about it: a bold or a link somebody put on grey words in the
Doc is dropped, with the loss named the way a mark inside a mark is named
today, because the comment cannot carry it home.

**Empty is nothing.** `<!-- -->`, `<!---->` and `%%%%` carry no words and are
left out with no warning. The span's empty case was refused because its syntax
would have reached the document as words; a comment's syntax never does.

**A pencil goes where a mark goes.** Refused by line in a heading, in a
picture's alt text and inside another mark. Carried in a table cell, a list
item and a block quote. Inside a footnote it is carried out and comes home
plain with the loss named, as every mark does. Inside a code block or a code
span it is code. The one rule a highlight has that a pencil does not is the
colour emoji, which a comment never opens with.

**The one word a pencil cannot hold is its closer.** A grey run in the Doc
whose words hold `-->` comes home as the words alone with the loss named,
because the file has to build again. `%%` inside the words is fine, since the
HTML spelling is the one written.

**gdoc's own two comments are markers, not pencil.** `<!-- tab ` and
`<!-- image: ` join `markers.Pairs`, so `build` and `publish` refuse a note
holding one by line, the way they refuse `{+ +}` and `[[c: ]]`, and
`propose`, `reply` and `annotate` refuse one in their text. `export` keeps
writing the image comment for somebody to place the picture by hand. Today
that comment is a block of HTML left out with a warning; refusing it is what
"a marker travels out of a document and never back in" already said.

**The old span is refused by name.** `]{.pencil}` on a line is refused, naming
the comment, because the alternative is brackets and braces printed into a
document with the build saying ok. It is one regular expression. Nothing in
the hub holds one today, and the rule can go in a later entry.

**Other raw HTML is unchanged.** `<b>` inside a sentence is warned about by
line and left out, and a block of HTML that is not a comment is left out
whole, as since M13.

**The docx is unchanged.** The run carries the `Pencil` character style and
the exact hex #9A9A9A, no italic, under the 4.5:1 floor on purpose as the
2026-10-14 entry says. A grey paragraph of its own is a body paragraph whose
one run carries it. Drive's import of that hex was measured in M18 and nothing
new goes over the wire, so there is no gate. The in-place restyle still turns
a pencil black, `docs/backlog/restyle-keeps-pencil.md` holds the fix, and
only its wording changes.

**What goes.** The span parser, both halves, the `Span` node, `checkSpans`
and its six refusals, `spanWritten` and `spanClosed`, and the `.pencil`
constant. `internal/body` reads one inline extension of its own after this,
the highlight, and one of goldmark's, the comment.

**What is not built.** Markdown inside a pencil. A pencil on a heading. The
Obsidian spelling on the way home. A comment in `propose --block` content,
which stays raw HTML and stays refused. A comment in a thread, which
`plaintext` refuses as it refuses any markup. A meaning for pencil in the
binary.

**Tests.** `internal/body`'s `TestAnHTMLCommentIsAPencilRun`,
`TestAnObsidianCommentIsAPencilRun`,
`TestACommentOnLinesOfItsOwnIsGreyParagraphs`,
`TestTheWordsInsideAPencilAreLiteral`, `TestAnEmptyCommentIsLeftOut`,
`TestAPencilGoesWhereAMarkGoes`, `TestAHighlightInsideAPencilIsWords`,
`TestGdocsOwnCommentsAreMarkersAndNotPencil`,
`TestTheOldSpanIsRefusedByLineNamingTheComment`,
`TestOtherRawHTMLIsStillWarnedAndLeftOut` and the kept
`TestThePencilSyntaxIsTheHouseStyles`; `internal/markers`'s
`TestMarkersNamesEachOpener`, grown by two; `internal/export`'s
`TestAPencilRunComesHomeAsAnHTMLComment`,
`TestAGreyParagraphComesHomeAsACommentOfItsOwn`,
`TestAPencilWhoseWordsHoldTheCloserIsNamedAsALoss`,
`TestFormattingOnAPencilIsDroppedAndNamed` and
`TestTheObsidianSpellingIsNeverWritten`; `cmd/gdoc`'s
`TestHelpMarksPrintsBothPencilSpellings`; `internal/live`'s
`TestLiveRoundTrip`, whose pencil pair changes; and `go/boundary`'s
`TestThePublishingPageSaysAPencilIsAComment`.

*Status note, 2026-10-17.* The review widened `markers.Pairs` from two to
four: `read` prints four of gdoc's own comments (tab, `image:`, `drawing:`,
`object:`), where this entry and the spec say two. The rule is unchanged;
the count is.

## 2026-10-16. What the M20 review closed: a comment with words after it on one line, two comments on one line, a comment the editor wrapped, the line a pencil's refusal names, an empty comment in a quote, and the four comments that are gdoc's own.

Six corrections to the entry above, found by the external review of the
milestone the same day. Each is the rule that entry already states, applied
where it was not. Nothing here changes what a pencil is.

**A comment with the author's own words after it on one line is a pencil and
that prose.** CommonMark opens a block of HTML on any line beginning `<!--`
and gives the block the whole of the line holding the closer, so
`<!-- todo --> We ship in May.` was one block of HTML: named by line and left
out whole, with the sentence never reaching the document. Obsidian shows that
line as the sentence with the aside hidden, and `export` writes exactly this
shape whenever a paragraph opens with a grey run, so a document exported and
published again lost the paragraph. `internal/body` claims the line in front
of goldmark's own block parser and reads it as the paragraph it is: the
comment is the pencil, the rest is markdown. A comment alone on its line is
untouched and stays the second of the two shapes. The same line wrapped over
two, where the closer is inside a block of HTML, is still left out, and the
warning names it as a comment with words after its closer rather than as a
block of HTML.

**A pencil's line wraps the way any other paragraph's line wraps.** The claim
above opens a paragraph, and the first reading of it shut that paragraph on
every following line. goldmark treats an open paragraph as continuable, so it
skips the parser's Continue and offers the next line only to the parsers that
may interrupt a paragraph, and its own paragraph parser is not one of them:
nothing opened, the line was advanced past, and it reached no node at all.
`<!-- todo --> Revenue grew 10%.` with `Costs fell 5%.` under it published the
first line and lost the second without a word, which is worse than the loss it
was fixing, and a lazy line in a list item or a quote went the same way. The
line now continues the paragraph, which is also the reading Obsidian shows and
what lets a second comment the editor wrapped reach its closer.

**Two comments on one line are two pencils.** The words of an HTML comment end
at the first closer a reader meets, so a piece of text that opens with `<!--`,
ends with `-->` and holds another closer between them is never one comment.
Read as one, `<!-- first --> <!-- second -->` reached the document as the one
grey paragraph `first --> <!-- second`, with both delimiters printed as words,
and `<!-- a --> prose <!-- b -->` turned the author's black prose grey. The
reading refuses that shape, and the line itself is now two pencils and the
words between them, by the rule above. Obsidian's fence is not affected: it is
delimited by whole lines, so `%%` inside it is words.

**A comment the editor wrapped is one line in the document.** goldmark hands
an inline comment that spans two lines back with the newline inside it, and a
newline in a run is a hard line break in the published paragraph. The lines
are joined by one space, which is what the block form already does and what a
soft break in prose already means.

**A pencil's refusal names the pencil's own line.** A comment is the one
inline node that holds its characters as segments rather than as text
children, so a heading whose whole content is one carries no text at all and
the line lookup climbed past it to the first text in the note: `# <!-- tbd -->`
on line 5 sent the author to line 1. The span this spelling replaced had text
children and never showed it.

**An empty comment inside a block quote is nothing.** "Empty is nothing" is
checked where a paragraph is emitted, and a quote is the one path that emits
one without going through that check, so `> %%%%` left an indented blank line
the author never typed.

**gdoc's own comments are four, not two.** `<!-- tab ` and `<!-- image: ` were
named; the floating placeholder names the kind, so `<!-- drawing: ` and
`<!-- object: ` are written by the same line of code and are the same sort of
statement about a document. Left out of `markers.Pairs`, a drawing that floats
beside the text came home in the file and the next build published the grey
paragraph `drawing: floating, kix.p1` without a word. All four join the pairs,
and `internal/view`'s own test holds the two lists in step, because a label
this package does not know is a line the next build reads as the author's
aside.

**Two more on the way home, from the same reading.** A grey run whose words
would be written home as one of those markers comes home as its words with the
loss named, the way a mark that cannot carry its syntax already does. The
question is asked of the comment as it will be written, not of its opening:
`<!-- ` and the words `tab` give `<!-- tab`, which carries no marker, while
the line gdoc writes is `<!-- tab -->`, which carries one, and a marker in the
middle of the words is the same refused line. And the document's own `%%` is
named where the next build reads it as syntax: `export` writes HTML's spelling
and never Obsidian's, but the next build reads both, so `LIKE '%%abc%%'` came
home with no warning and published again with the words between the pairs grey
and the delimiters gone. Inside a pencil's own words it is not named, because
nothing inside a comment is markdown and the characters come home as
themselves. A footnote mark inside those words is still named: `build` refuses
a mark naming no note off the source line, and an aside in the middle of a
paragraph's line is on that line.

**Where they are pinned.** `internal/body`'s
`TestACommentWithProseAfterItIsAPencilAndThatProse`,
`TestTwoCommentsOnOneLineAreTwoPencils`,
`TestAWrappedCommentInsideASentenceIsOneLine`,
`TestAPencilsRefusalNamesItsOwnLine`,
`TestAnEmptyCommentInsideAQuoteIsLeftOut`,
`TestAPencilsLineWrapsLikeAnyOtherParagraph` and
`TestACommentsWordsCarryNoSpaceOnEitherEdge`; `internal/markers`'s
`TestMarkersNamesEachOpener`, `TestFindNamesTheFirstMarkerOnTheLine` and
`TestCommentReadsTheLineGdocIsAboutToWrite`;
`internal/view`'s `TestEveryFloatingPlaceholderIsAMarker`; and
`internal/export`'s `TestAPencilWhoseWordsWouldReadAsAMarkerComesHomeAsItsWords`,
`TestWordsHoldingTheObsidianSpellingAreNamed` and
`TestAGreyRunHoldingAFootnoteMarkIsStillNamed`.


## 2026-10-16. Every heading carries one hidden bookmark, because Drive's import makes it the heading id.

Found by Nail on 2026-10-16 in "Embedded retail card concept paper v0.9": after
a refresh of the contents list in Google Docs, every entry's hover card said
"Tab 1" and a click landed on the title page, not on the heading it names.
Every document gdoc has published has it, and the measurement is MEASURED.md,
2026-10-16, "Drive's import of a heading's bookmark". Serves principle 3,
because the publish read-back gains a check that catches this class of silent
failure, and principle 4, because a reader who clicks a contents entry should
land on the section and not on the cover.

**Every heading `render` writes carries one empty bookmark before its first
run, named `_h_<slug>`.** A contents entry is a link to a heading by its id,
and Drive's import mints that id for a heading paragraph only when the
paragraph carries a bookmark whose name opens with `_`. That is Google's own
docx export convention, and Word treats such a bookmark as hidden, so it shows
in no bookmark list there and no flag sits beside the heading in Docs. The
leading underscore is the whole trigger: the bookmark's range does not matter,
and the name is not kept, because Google mints its own `h.` id from it.
`bookmarkName` keeps its rule, letters, digits and underscores, at most 40
characters with a seven-digit hash past the ceiling, and opens with `_h_`. A
figure-only heading and a heading inside a footnote definition still carry
none, because neither emits a heading paragraph.

**A `#` link in the note anchors at that name**, so it comes back as a heading
link naming the heading's id rather than as a bookmark link, which
`internal/docs` already decodes and `internal/view` already prints as `#` and
the heading's words. The `h_` bookmark that wrapped a linked heading's runs
goes. The pre-walk still collects every heading id, so a dead `#` still warns
by line; the set of linked headings stops deciding anything and goes with it.

**`publish` counts what came back.** The read-back `publish` already makes
gains one fact, `headings_without_id`, and a warning when the count is not
zero. It is a fact and a warning rather than a failure, because the document is
there. That is the check that would have caught this a month ago.

**What this retires.** The first half of 2026-09-27, "a heading carries a
bookmark only when a link names it", including its reasoning that a note with
no internal link showed a flag on every heading for nothing: that held for a
visible bookmark, and a hidden one shows no flag. Its second half, a relative
link is its words, holds untouched. The 2026-09-18 entry, which the 2026-09-27
one superseded on this point, had a bookmark on every heading for a different
reason, that a note is edited after it is published; the reason here is the
heading id and nothing else.

**What was rejected.** Repairing a document already published: re-applying
`namedStyleType: HEADING_1` through `updateParagraphStyle` mints no id, the id
is minted at import and nowhere else, and the route for an existing document is
a fresh publish from its note. Nail's call of 2026-10-16 is that the documents
already out stay as they are. Refreshing the contents list from gdoc is not
rejected but blocked: the Docs API has no request that builds or refreshes one,
so the refresh stays a click in the UI, as the guide says.

Nail's gate, passed on 2026-10-16 on the variant f probe document
`118is97pMYpL14kgtolRM3JuBlFup5B8rTZD5Pr8Ah5s`: an entry names its heading and
opens it, no bookmark flag sits beside any heading, and the `#` jump lands.

Tests: `TestEveryHeadingCarriesAHiddenBookmark`,
`TestAnAnchorLinkIsAJumpAndNotARelationship`, `TestBookmarkNameIsWordSafe`,
`TestAFigureOnlyHeadingCarriesNoBookmark`,
`TestAHeadingInsideAFootnoteIsNoAnchor`,
`TestAPublishReportsHeadingsThatCameBackWithNoId`, and `internal/live`'s
`TestAPublishedHeadingCarriesAnIdAndAJumpIsAHeadingLink` under
`GDOC_LIVE_WRITE`. The plan is
`docs/plans/2026-10-16-gdoc-v2-m21-heading-ids.md`.

## 2026-10-17. What the second M20 review closed: a comment the editor wrapped in Obsidian's spelling, a comment the note never closes, and the old span on the way home.

Three corrections to the two entries above, found by the second review of the
milestone. Each is a rule those entries already state, applied where it was
not. Nothing here changes what a pencil is.

**A comment the author's editor wrapped is one pencil in both spellings.** The
entry above says a wrapped comment is one line in the document, and the HTML
spelling has always reached across the wrap because goldmark's own comment
parser walks forward to its closer. Obsidian's parser shut on the opening
line, so `%% an aside that` with `wraps over two lines %%` under it was
claimed by neither parser and published as the words the author typed,
delimiters and all, with the build saying ok. That is the one failure every
line check in `internal/body` exists to prevent, in the spelling Obsidian
hides while somebody reads the note, and "two parsers, one meaning" is the
premise it broke. The inline parser now walks forward the way goldmark's does,
over the lines of the paragraph in hand and no further, and puts the position
back where it found it when there is no closer to reach. A single delimiter
that closes nothing is still the character the author typed.

**A comment the note never closes is named as a comment in both spellings.**
The milestone named the unclosed fence and left the unclosed `<!--` as "a
block of HTML", which is the spelling the guide teaches and the one `export`
writes. An author told they wrote a block of HTML goes looking for a tag that
is not in the note. Both spellings run to the end of the note, so the warning
now names the comment and says the lines under it went with it. The same
reading found the other half: Obsidian's opener is also its closer, and the
block was read as closed whenever its last line happened to end in `%%`, so
`%%` with `note 50%%` under it swallowed every line after it as one grey aside
with nothing named. A fence shuts on a fence line and on nothing else, which is
what `unclosedComment` now asks.

**The old span is named on the way home.** `internal/body` refuses a line
carrying `[words]{.pencil}` by name, and the projection stopped naming that
shape when it took on the comment's opener. So a document whose own prose
shows the retired spelling, a page about gdoc among them, came home with no
warning and refused the next build by line, blaming the file rather than the
export. It is the third shape `gdocShapes` asks for, with its own sentence,
because the next build does not read those characters in place of the words:
it refuses the file for them. The shape goes the day that refusal goes.

**What was left.** A grey run's words are still written home through the
projection's own escaping, so a pencil holding `[[`, `{+` or a backslash
gains a character nobody typed. That is
`docs/backlog/build-never-unescapes-a-backslash.md` and it is Nail's to settle,
because unescaping inside a comment contradicts "nothing inside a comment is
markdown". The old span inside a pencil's own words is refused by `build` and
named by `export`, which is consistent but stricter than "nothing inside a
comment is markdown" would have it; loosening a refusal is a decision rather
than a review fix.

**Where they are pinned.** `internal/body`'s
`TestAWrappedObsidianCommentIsOnePencil`,
`TestAnObsidianDelimiterWithNoCloserIsWords`,
`TestAnUnclosedHTMLCommentIsNamedAsAComment`,
`TestAnUnclosedFenceEndingInTheDelimiterIsStillUnclosed` and
`TestABlockOfHTMLThatIsNoCommentIsStillNamedAsOne`; and `internal/export`'s
`TestWordsHoldingTheOldPencilSpanAreNamed`.

## 2026-10-17. What the third M20 review closed: an opener with no closer inside a sentence, and the refusal that blamed an export the author never made.

Two corrections to the entries above, found by the third review of the
milestone. Both are rules those entries already state, applied where they were
not. Nothing here changes what a pencil is.

**An opener with no closer inside a sentence is refused by line.** The entry
above says a comment the note never closes runs to the end of the note and is
named as the comment it is. That is true of an opener on a line of its own,
which opens a block of HTML. An opener in the middle of a sentence opens
nothing: goldmark reads raw HTML only once it has the closer, so
`Some prose <!-- an aside with no closer` stayed one paragraph of prose, the
aside reached the document black, and the typographer rewrote the two dashes
of the opener into an en dash on the way. The build said ok. That is the one
failure every line check in `internal/body` exists to prevent, and the words
are an aside the author wrote for nobody, so it is a refusal rather than the
warning the block gets. It is read off the lines every other line check is
read off, and it counts the openers goldmark did read before it refuses: a
comment the author's editor wrapped, an opener inside a comment's own words,
and an opener inside backticks or a code block all refuse nothing. Only the
HTML spelling is asked about, because a lone `%%` is two characters an author
may well have typed for themselves.

**A note refused for a comment of gdoc's own is told what to do about it.**
The entry above made four of the eight markers a comment opening with an
ordinary English word. The refusal they share was written when every marker
was syntax nobody types by hand, so it says the note was exported out of a
document and its suggestions have not been resolved. For
`Text with <!-- tab order matters --> inside` that sentence is false: the
author exported nothing, and it sends them looking for an export that never
happened and names no way out. The refusal now has two halves.
`internal/markers`' `IsComment` is which half a marker is in, there because
that package owns the list. The markup half keeps the sentence it had. The
comment half names the opener as gdoc's own and asks for the aside to be
reworded. The refusal itself does not move: a comment opening with those words
is read as gdoc's on every route back into a document, which is what makes it
a marker.

**What was left.** The two shapes the entry above left for Nail are still
Nail's: the backslash a grey run's words gain on the way home, and the old
span refused inside a pencil's own words. `internal/view` names a shape twice
when a pencil's mark cannot be carried and a non-commented shape stands in the
same run, and it says the next build "refuses the file for" the old span where
a whole grey paragraph comes home as a block of HTML and the next build does
not. Both are wording in a warning that is already raised, so neither puts a
character into a document and neither is worth a change this late in the
milestone.

**Where they are pinned.** `internal/body`'s
`TestAnUnclosedCommentInsideASentenceIsRefusedByLine`,
`TestAnOpenerGoldmarkReadIsNotRefused`,
`TestAnAsideOpeningLikeGdocsOwnCommentSaysSo` and
`TestAMarkupMarkerStillNamesTheExport`.

## 2026-10-17. What the fourth M20 review closed: an escaped opener refused as a comment the line never closes.

One correction to the entry above, found by the fourth review of the
milestone. It is a rule the entries above already state, applied where it was
not.

**An escaped opener refuses nothing.** The refusal the entry above added
counts the comment openers on a line and compares that count with the openers
goldmark read. It counted every `<!--` on the line, the escaped ones with the
rest. A backslash makes the one character after it the author's own, which is
the parity `internal/markers` holds for every route out of the hub and the
parity `read` writes an author's own opener home with, so `\<!--` is four
characters of prose: goldmark reads no raw HTML there, nothing is left
unclosed, and the characters reach the page as the ones that were typed. The
count said otherwise, so `An escaped opener \<!-- aside --> here.` was refused
with a sentence saying the line never closes, which it does, and the way out
it named was a closer the line already had.

What that cost is the door the marker refusal leaves open. The entry above
says an escaped marker is the author's own text and is left alone, so a note
written about the markers themselves still publishes. Four of the eight
markers are comments now, so for those four the marker refusal let the note
through and this refusal stopped it: a note explaining
`\<!-- image: picture.png -->`, which is the shape of `skills/gdoc-export/markers.md`,
could not be published at all.

Both counts are read through the parity now, the line's and the raw HTML's,
because an opener escaped inside a comment's own words is that comment's words
on both sides of the comparison. `internal/markers`' `escaped` is exported as
`Escaped` for it, rather than copied, because that package is where the parity
lives.

**Where it is pinned.** `internal/body`'s `TestAnEscapedOpenerIsNotRefused`,
`TestAnOpenerAfterAnEscapedBackslashIsStillRefused` and
`TestBuildLeavesAnEscapedMarkerAlone`, which now asks its question of a
comment marker as well as of the markup.
## 2026-10-17. The logo lives in Drive, not in the tree.

Nail's decision, taken on 2026-10-16 in a brainstorm that put the question to
three readers: a Google Workspace API researcher, a UK brand counsel, and
Codex for a fresh read of the code against the principles. The repository is
public since 2026-09-16, and the 2026-10-02 entry took the firm's domain out
of the tree. The firm's logo stayed: a base64 PNG in `house.yaml`, embedded in
every release, written into every document gdoc builds, including one built
by a stranger who installs the tool and never signs in. From this entry the
tree carries no logo. `house.yaml` names the firm's logo by the id of one file
in the firm's Shared Drive, and a run gets the bytes only when the account it
signed in as can read that file. Supersedes one assessment in the 2026-09-16
release entry, "what is public is the Altery logo", and nothing else in it.

**What was found first.** No Google API returns a Workspace organisation's
logo. The Admin console logo is upload-only, Directory `customers.get` returns
nine fields and none is a picture, Cloud Identity has no branding resource,
and the template gallery cannot be listed. The only two readable places are a
file in Drive by id, under the `drive` scope the token already carries, and
an inline image inside a Doc, whose `contentUri` lives thirty minutes on a
host the guard refuses. The OAuth client is User type Internal, so only an
account in the firm's Workspace can sign in at all: `publish` and `restyle`
were gated before this entry, and what was exposed is `build`, which writes a
branded docx with no sign-in, and the bytes themselves in `house.yaml`, three
test docx and every release. The legal risk of the public PNG is low, a logo
on the firm's website is already public; the concern is a stranger producing
a document that looks like the firm's.

**What was rejected.** An identity gate, reading the signed-in account through
`AllowAccountRead` and comparing its domain to a configured value: the logo
would stay public in the repository, and identity would become a gate, which
no invariant lets it be. The whole house file in Drive: the sizes and the
styles are the generator's own business, a firm that forks gdoc edits one
file in the tree, and it is the picture that is the firm's. The house file in
the hub: it ties the brand to one vault, and Nail wants the same file to serve
a colleague without one. A Drive folder found by listing or by name:
`files.list` stays refused, and anybody who shares a file of the right name
with a colleague would brand their documents. An id in `settings.yaml`
written by the installer: every install would depend on one line on the
wiki being right. A fetch from `login`, from the daily release check, from
the installer or from a command of its own: `login` is the token and nothing
else, the daily check carries no credential on purpose, the installer has no
token, and a command of its own is a line on the wiki somebody forgets.

**`house.yaml` stays, and names the logo by id.** `logo:` keeps `mime`, `px`,
the sizes and the anchor and carries exactly one of `drive`, a Drive file id,
and `base64`, the bytes. Both or neither is refused naming the key. The
embedded file carries `drive`. `base64` stays for a test house and for a firm
that prefers embedding, so `--house <file>` is the override and there is no
setting. `internal/house` still reaches nothing: it checks the id's shape, and
the PNG check moves to the room that has the bytes.

**One room, `internal/asset`, and one grant, `AllowAsset`.** The room reads
one Drive file by id as bytes, checks them against what the house says of
them, and caches them. It is handed a client and never builds one, and it
knows no logo as such, so test data kept in the same Drive later is the same
call with another id. The grant is the seventh of the shape the six before it
have: one id for one run, dying with the process, nowhere written down. It
admits `GET /drive/v3/files/{id}` with `alt=media` and `supportsAllDrives`,
both already in the guard's parameter list for `files.get`, and nothing else
on that id, no metadata read, no Docs read, no patch, no copy. It is a third
door into the reachable set, for one object that is not a document, and the
set cannot grow through it because a PNG carries no id.

**Fetched at render, through a cache, once a day.** `build` and `publish` are
the two commands that write a docx, and they are the two that read the logo.
Each looks in the config dir beside the token, at `assets/<id>` with a stamp
in `internal/lastcheck`'s shape; a stamp older than a day, missing or
unreadable makes one request, a fresh one makes none. Six moments were
weighed, and this one costs one five-kilobyte read a day across both
commands, keeps `build` as fast as it was on every other day, and is the same
mechanism the release check already uses, so nothing new is kept on disk
that gdoc does not already keep. `export`, `restyle` and `help marks` read the
house file for other reasons and never touch the room, so `read` still makes
no request. The invariant that two commands ask unasked is untouched: the
request here is asked, by the house file the run named.

**Not knowing never resolves to an unbranded document.** Offline, refused or
timed out, the cached bytes are used and the envelope says so, with their age
and the reason. No token and a cache is the same. No token and no cache
refuses, naming `gdoc auth login`: a stranger's `build` on the embedded house
refuses, which is the point, and a colleague has a token before the first
build because every skill asks for one. Bytes that come back and are not a
PNG of the stated size refuse the run even when a good cache exists, because
the firm's file is wrong and the refusal is the only message that reaches
whoever can fix it. A cache that cannot be written still builds the document
and says the cache was not saved. The envelope carries a `logo` block of
facts, `source` as `drive`, `cache` or `file`, with the id and the time or the
age and the reason, and judges none of them; in chat the person hears about
the logo only when it came from the cache.

**What this strains.** Principle 1. The logo no longer travels with the
binary. It travels with the firm's sign-in, is cached beside the token, and a
machine that has never signed in builds nothing in the firm's style. Nail
accepted that on 2026-10-16. History and the 28 tags before this entry are
not rewritten: every old binary carries the old logo, and the removal stops
gdoc shipping it from now on rather than recalling what is out. The README
says in one line that the firm's logo and marks are not licensed with the
code; the repository has no licence file, and adding one is a decision of its
own, not taken here.

**The tree carries no logo.** The three test docx, the drift master and the
two live probes, carry a neutral placeholder PNG of the same 195 by 97 pixels
in place of the firm's, and drift's seven logo items still measure because
they read geometry and never a pixel. A boundary test holds the real PNG's
SHA-256 the way the domain test holds the domain's, walks every tracked file
and inside every docx, and fails on a match.

**What is not built.** A folder of assets found by listing. A settings
override for the id. A metadata read for the file's revision. A rewrite of
history. Any second caller of the grant.

**Tests.** `internal/house`'s `TestALogoNamesExactlyOneOfDriveAndBase64`,
`TestADriveIdThatIsNotOneIsRefusedByName`, `TestADriveLogoCarriesNoBytes` and
`TestTheEmbeddedLogoIsADriveIdAndCarriesNoBytes`; `internal/guard`'s
`TestTheAssetGrantAdmitsOneMediaReadAndNothingElse`,
`TestWithoutTheAssetGrantTheReadIsRefused`, `TestTheAssetGrantAdmitsNoDocument`
and `TestTheAssetGrantDiesWithThePolicy`; `internal/asset`'s
`TestAStaleStampFetchesOnce`, `TestAFreshStampMakesNoRequest`,
`TestNoTokenAndACacheUsesTheCache`, `TestNoTokenAndNoCacheRefusesNamingTheLogin`,
`TestARefusedReadUsesTheCacheAndNamesTheReason`,
`TestABadFileRefusesEvenWithAGoodCache`, `TestACacheWriteFailureStillBuilds`
and `TestTheCacheIsWrittenAtomically`; `cmd/gdoc`'s
`TestBuildReportsTheLogoSourceFile`, `TestBuildReportsTheLogoSourceDrive`,
`TestBuildReportsTheLogoSourceCache`, `TestPublishReportsTheLogoSource` and
`TestBuildWithNoTokenAndNoCacheRefusesNamingTheLogin`; `go/boundary`'s
`TestTheLogoIsNotInTheTree`, `TestTheLogoScanFindsAPlantedPNG`,
`TestOnlyBuildAndPublishCallTheAssetRoom` and
`TestReadExportRestyleAndHelpNeverReachTheAssetRoom`; and `internal/live`'s
`TestPublishCarriesTheHouseLogo`, under `GDOC_LIVE_WRITE`. The specification
is
`docs/plans/completed/2026-10-17-gdoc-v2-m22-the-logo-lives-in-drive-spec.md`
and the task list is beside it.

## 2026-10-17. The presence: gdoc appends one fact line per run to a file it never reads, and a separate menu bar app reads it.

Nail's brief, given the night of 2026-10-17 and designed the same night by
four seats in parallel, with the project manager resolving their
disagreements and Nail not yet having reviewed the result
(`docs/design/2026-10-17-presence-mechanism.md` lists what he is most likely
to reverse). The brief, in meaning: gdoc must not change in kind; it may
report what it is doing in real time, and the engineers choose how. The
presence is a separate application whose changes never touch gdoc. `gdoc
update` updates it too. It is behind a settings flag an argument can set, so
only whoever sets it has it. Main gdoc stays backward compatible. Serves
principle 4: a live review is hours of silence in a chat, and one glance at
the menu bar now answers "is it alive" and "is it waiting on me". Strains
principle 2 and principle 1, and the specification's gate names both.

**The channel.** One append-only JSONL file per month,
`presence/<yyyy>-<mm>.jsonl` in the config directory, 0700 and 0600 like the
token. Each event is one open with `O_APPEND`, one write of one line, one
close. The binary writes it at `dispatch`, start and end of every command
that names a document plus `update` and `auth login`, and at the holds in
`gdoc mcp`: held, released, expired. It never reads it: the package exports
no reader, `O_APPEND` appears in no other room, and no hold rule, receipt or
cursor depends on a line in it, because the day a hold rule read the log, any
local process could append "gdoc wrote reply X" and a stranger's marked remark
would pass as gdoc's own. Rejected, each independently by more than one seat:
a unix socket (two-way at the OS level, loses every event while the app is
closed, a dial outside the guard), a named pipe (blocks or fails with no
reader, no history), stderr or terminal sequences (land in Claude Code
transcripts, never reach the app), distributed notifications (cgo, and the
build is CGO off), and a `gdoc status` command (turns the binary into a
reader of its own record).

**The event is a projection, never the envelope.** Product decision 7 of the
design pass said "append the same envelope"; that would write every document
body `read` prints and every comment word onto disk beside the token, and
all four seats refused it. The event is a fixed allowlisted struct, schema
version 1: the instant, the pid and the process start, a call counter, the
event kind, the command, terminal or chat, the document id, at the end the
title, `ok` and `verified`, and for a hold its id, its rule and when it runs
out. Never a document word but the title, never a quote, a hold's value or
text, an error sentence, a path, the account, the token, argv, the cursor,
the mark, or a judging word. A canary test holds the line. The title is the
one document word, capped at 200 runes, because without it the app would run
`gdoc read` to fill a row, which pulls a whole body into a second process.
The binary keeps this and last month's file and removes older ones when it
writes, which reverses product decision 8 of the design pass ("the app never
prunes"); a forever history of titles would become the most sensitive
readable thing in the config directory once the token moves to the Keychain.

**The flag.** `presence: true` in `settings.yaml` and `--presence true` on
the line, a third setting flag beside `--mark` and `--config`, the argument
over the file, a setting and never an identity check. It is in the table
marked experimental: no help screen line, no completion line, and `help
--json` carries it only when it is on, so the goldens stay byte for byte for a
colleague. Off is today's bytes: no directory is created, no envelope
changes, `gdoc update` is unchanged, and the app is never uninstalled.
Settings are decoded strictly, so a binary older than this key refuses a file
that carries it: the flag ships one release before anyone sets it, and the
guide says so.

**The delivery.** The app travels inside both darwin zips at
`presence/GdocPresence.app/`, one universal bundle under the one
`SHA256SUMS`, built by a second job in `release.yml` on a macOS image, which
the ubuntu job needs; the platforms file stays the one list. A broken Swift
build fails the release rather than shipping a split version. With the flag
on, `gdoc update` installs the bundle at `~/Applications/GdocPresence.app`
out of the verified zip, by a stage, a read-back and a rename swap after the
binary's own three renames, keeping the previous bundle; every app failure
is a warning and never undoes the binary, and rollback swaps both. gdoc
never launches the app: the first launch is the person, and after an update
the app sees its on-disk version differ and relaunches itself. The one
external program stays the one, pinned by a new test on its one caller.
Gatekeeper is not asked about a bundle Go wrote, because Go sets no
quarantine attribute; measured in part, and the plan carries the rest into
MEASURED.md with Nail confirming the method.

**The app.** Native Swift in its own package at `presence/`, an AppKit
status item and panel with SwiftUI content, macOS 14 minimum. It tails the
file, decodes strictly, treats every line as forgeable data, and runs
exactly one gdoc command, `auth status`, as a fixed argv at an absolute path.
No flag, variable or subcommand exists for the app alone, and gdoc never
behaves differently because the app is the caller. No channel runs from the
app into `gdoc mcp`: the hold card says "Open chat" and nothing else, and the
panel never says "Release", because in the binary that word means send. The
first milestone shows a ring, the mark, a pause glyph or nothing, with NOW
and TODAY; the panel the design files draw is the next milestone.

**What this reverses or defers.** "The wait writes no file of its own" in
`comments/doc.go` stays literally true, because the hook is in `dispatch`,
and gains a pointer. Product decisions 8, 31, 47 and 48 of the design pass
are reversed or deferred as the mechanism document says. `gdoc auth logout`
waits.

## 2026-10-17. The panel: the presence as the screens draw it, the app runs six argv lists, a hold dies with the sign-in it was held under.

Nail's instruction the morning after M23 shipped: the panel looks nothing
like the design discussed the evening before, run the next milestone now,
and make the app start by itself. The M23 scoping that deferred the drawn
panel was the project manager's, and this entry undoes it in one milestone
run as two halves, the Swift panel and what the binary adds for it. The
rules are in `docs/plans/completed/2026-10-17-gdoc-v2-m24-the-panel-spec.md`;
the visual source is `docs/design/2026-10-17-presence-screens-v3.html`, the
third version of the screens Nail reviewed. Serves principle 4, the screens
are the reader's own choice, and principle 3 in three places named below.
Strains 1 and 2 no further than the M23 entry; one M23 sentence is reversed
and said so here.

**The app launches six argv lists and nothing else.** The M23 rule "the app
launches no process" is reversed: the panel needs the account, the mark, the
version, a sign-in, a sign-out and an update, and each is one fixed argv for
the gdoc binary at an absolute path, `help --json`, `auth status`, `auth
login`, `auth logout`, `update` and `update --desktop`, under one runner
file with stdin the null device and four environment variables. No setting
flag, no flag only the app uses, no PATH lookup, one child per kind at a
time, and a source scan that enumerates the set. The app also signals one
kind of process: one SIGINT to a `comments --wait` it has proved is gdoc's,
alive, the user's and the one the record names, which is what the review
skill already reads as "you stopped it". gdoc itself still runs the one
program it ran, and never the app.

**The record gains fields, never words.** At schema version 1, because the
M23 app ignores unknown fields and skips unknown kinds: `made`, the document
a publish created; a `step` event for publish with a fixed name and index;
`stop`, a fixed code for why a run failed, with `line` where the cause has
one; `via: code` under Claude Code; `interrupted` on a wait; and `dropped`
as a hold's fourth ending. Refused, each by name: a path to the note, a Drive
folder name, an error sentence, a count from the document, a judgement on
thread state, the mark, the account. Open md needs no path: the app reads
the front matter of the hub the person chose, one read the M23 entry did not
grant and this one does.

**A hold dies with the sign-in it was held under.** Found this morning: a
release checked only that a token exists, so a held write would post under
whatever account signed in next, which is the fear product decision 48
named. `mcpHolds` keeps a hash of the refresh token beside the hold, in
memory, never in `internal/chat`; a release or a sweep that finds another
token or none drops the hold and says so; a token that cannot be read keeps
it and sends nothing. No email is compared, so identity is still no gate.
With that, a sign-out needs no channel from the app, and the panel's hold
card carries "Open chat" and an app-local "Dismiss", never "Release".

**`gdoc auth logout`** removes the token file and nothing else, reads the
absence back, refuses a symlink, a file that is not the token and a waiting
sign-in, is no chat tool, and is a visible seventeenth command.

**The app starts by itself.** Launch at login is on by default, registered
by the app on its first run ever and never re-registered over a person's
"off", which reverses product decision 32 at Nail's word. After `gdoc
update` replaces the bundle the app relaunches itself into its own path,
once per on-disk version, never while an update runs, quitting only after
the new instance is up; the swap under a running instance was measured on
2026-10-17 at 09:25 (MEASURED.md). gdoc registers nothing and launches
nothing.

**What yields to a principle.** The vote's "a failed read-back is red"
yields to principle 5 of the design: `verified: false` is a hollow check and
never stuck. The screens' "Release without writing" yields to the no-channel
rule. The screens' per-step counts and folder names yield to the allowlist.
Idle keeps the dim mark so the panel stays reachable, until Nail says
otherwise.

## 2026-10-18. The app opens itself: gdoc opens the installed app when it is not running, and launch at login is the person's switch.

Nail ran a publish from Claude Code the morning after v2.15.0 and the panel
was not there. The app had never been opened: the M24 rule registered it to
start at login on its first run, and the M23 rule said gdoc never launches
it, so between the two the first run was his and nobody had told him in the
moment. His expectation, in his words: if it is not open, the gdoc command
opens it; he can open it by hand; it starts at login when he has decided so
in a setting. This entry is those three. It reverses one sentence of the M23
entry ("gdoc never launches it") and one of the M24 entry ("launch at login
is on by default"). Serves principle 4: a person who turned the presence on
sees what gdoc is doing without remembering to open anything. Strains
principle 1 by one more thing the binary does on the machine, named below in
full.

**gdoc runs `open` for the app it installed.** Under the `presence` setting,
on macOS, after the record's start line and before the work, when
`~/Applications/GdocPresence.app` is there and the app does not hold its
lock, gdoc starts `/usr/bin/open -g <bundle>` and does not wait for it. `-g`
because the app has no window to bring forward and the person is in a
terminal or a chat. The exit status is never read, so a shell with no window
session runs the command exactly as before. Every recorded command but `gdoc
update`, which is the one command that moves the bundle: it runs the same
opener itself, once, after it places, replaces or rolls back the bundle, so an
install is a running app, the answer no longer tells the person to open it,
and no run starts the build it is about to rename away. The one
program gdoc runs is still `/usr/bin/open` at its full path, from the one
file, through the one seam; the seam now has two callers and two argument
lists, both pinned by the boundary tests, and no third. Off is today's bytes.

**Whether the app is running is one lock, and no byte is read.** The app, as
its first act, holds `flock(LOCK_EX)` on `presence/app.lock` in the config
directory for its whole life; the kernel releases it when the process dies,
however it dies. gdoc asks `LOCK_EX | LOCK_NB` on that file and lets go at
once; a file that is not there means an app that never ran. gdoc never
creates the lock file and reads nothing from it; the record stays the one
file gdoc appends to and never reads, and nothing gdoc decides depends on a
line in it. A second instance of the app that does not get the lock quits
without drawing a status item.

**Launch at login is off until the person turns it on.** Product decision 32
stands again: it is a setting. No run registers the login item by itself;
the HEALTH switch registers and unregisters, records the choice, and shows
what macOS says. The M24 sentence that registered on the first run is
withdrawn, because the open above does what that registration was for
without touching the person's login items.

**What was offered and refused.** Opening the app from the skills: the
skills are five files and the chat in Claude Desktop runs none of them, so
the binary is the one place every route goes through. Opening it on every
command without asking whether it runs: `open` on a running agent app is
harmless but is a process per command. A pid file the app writes: a pid is
reused, a lock is not. Reading the record to see whether the app is alive:
the record is written by gdoc and says nothing about the app.

The plan is `docs/plans/completed/2026-10-18-gdoc-v2-m25-the-app-opens-itself.md`.

## 2026-10-18. The second morning: the account in the header, the middle scrolls, DOCUMENTS by what was just made and by use, pins, a bright mark, and the session a run came from.

Nail used the panel for a morning and said six things. The scrolling was
wrong: everything under the header moved as one piece, so NOW and the bottom
group left the screen. The account and its sign-out belong at the top, where
the address already is. The group they leave is not HEALTH any more. Open
chat opened Claude and not the session the document came from. The menu bar
mark was too dim at rest. And DOCUMENTS should put what gdoc just made first,
then the most used, with a way to pin a document so it never drops off. This
entry is the six answers. Serves principle 4 and 3; strains 2 by one field,
the last paragraph.

**The edges stay and the middle scrolls.** The header, NOW and the bottom
group never move; DOCUMENTS, TODAY and Yesterday are the one scroll box,
with the thumb drawn only while the content moves. NOW alone, when it is
taller than half the body, scrolls inside itself so the bottom group is
never pushed off. Product decision 2's "each section scrolls inside itself"
is narrowed to this. Nail chose it over per-section scrolling and over no
cap.

**The account and the version are the header's.** The header carries the
account's glyph, the address and Sign out, and asks "Sign out?" in its own
line; after the name it carries the gdoc version and, when a newer release
is listed, the update action. The bottom group is SETTINGS: Hub, Launch at
login, Quit, and the Network and Claude Desktop rows when a fact carries
them. HEALTH as a word goes, and so does the Thread mark row: the mark is
already the first thing in the header, and a row that repeats it was, in
Nail's words, a pointless thing. The Hub row is the picker the guide's
`defaults write` stood in for: on 2026-10-18 the md icon was grey on every
row of Nail's panel because nothing had ever set the path.

**DOCUMENTS orders by what was just made, then by use.** Documents with an
action today come first, newest first; the rest of the fourteen days follow
by the count of finished actions, most first. The count is never printed:
it orders and says nothing. A pinned document comes before all of these, in
the order pinned, and never leaves the list; the pin keeps the id and the
last title so a document whose lines aged out of the record still has its
row and its open action. A document can also be hidden: it leaves the list
and its actions stop counting, TODAY still shows its runs because the log is
the log, and the next action gdoc does on it brings it back. Pins and hides
are the app's own preferences, reached from the row's own menu so the four
icons stay four; never a line in the record.

**The mark at rest is as bright as the mark at work.** The 45 percent idle
mark was the one choice principle 1 argued against and Nail has now
answered: he wants to see it.

**The record gains `session`, and Open chat opens that session.** Claude
Code hands its children `CLAUDE_CODE_SESSION_ID`; under `via: code` the
start line carries it, and nothing else does. The Claude Desktop bundle
carries `claude://code/continue?session=…`, so a document whose latest
Claude Code run has a session opens that link; whether the Code tab takes a
session id and not only `last` is measured by Nail watching the window, and
the link ships only if it does. A session id is an identifier of the
person's own session and no document word, which is why it is allowed into
a record that refuses paths, sentences and accounts; it is still one more
thing in the file beside the token, and principle 2 notes it.

The plan is `docs/plans/completed/2026-10-18-gdoc-v2-m26-the-second-morning.md`.

## 2026-10-18. The third look: nothing scrolls, DOCUMENTS is the pinned and the last five, the note is found and not configured, the update glyph has three states.

Nail opened v2.18.0 and sent a screenshot with three scroll thumbs on one
panel: the middle box, DOCUMENTS inside it and TODAY inside it. His words:
double scrolling is awful; no more than five documents and no activity log
for today and yesterday at all; why a hub, it differs by document and the
notes live in different folders; he did not see how to pin; the use
statistics are not needed; the last five plus the pinned, no duplicates, no
scroll, let the panel be as long as it comes out; check for a new version
periodically and give the update glyph states, so he can press it to check
and install before the timer has asked. This entry is those answers, and it
withdraws three sentences of the same day's "second morning" entry: the
middle scroll, the by-use order and the Hub row. Serves principles 4 and 1.

**Nothing scrolls.** The panel is as tall as its content. The 600 pt cap,
the middle box, the inner scrolls and Show more go. A panel taller than the
screen is cut at the screen's edge, which Nail chose over any scroll; the
height it happens at is measured and written down, and a later entry may
cap NOW if it ever bites.

**DOCUMENTS is the pinned and the last five.** Pinned documents first, in
the order pinned, then the last five documents by their latest action, one
row per document, hidden ones skipped, no count in the header. TODAY and
Yesterday are gone: the log is the record, and the panel shows what gdoc is
doing now and the documents it touched. The pin is the fifth icon of a row,
outline and filled, because a menu nobody finds is no affordance; Hide
stays in the menu.

**The note is found, not configured.** The hub folder was one setting for a
thing that differs by document. The app asks Spotlight for Markdown files
whose text holds the document id, reads the `gdoc:` front-matter block of
each candidate as it already did for a whole hub, and opens the one whose
block names the id; a file that mentions the id in its body is a candidate
the check rejects. Measured on Nail's machine: both notes found in 0.25 s,
727 Markdown files indexed under the vault. The Hub row goes; `hubPath`
stays as a `defaults write` override for a person whose notes are not
indexed. The app's reads are now the record, its own plist, and the front
matter of the files Spotlight names: narrower than a whole hub.

**The update glyph has three states.** Quiet in the caption grey, when
nothing newer is known: pressing it runs `gdoc update`, which asks GitHub
every run and installs or says this is current. Available, in the accent ink
with a dot and the newer version after the current one, when `help --json`
listed a newer stable: pressing it runs the same update. Running, the ring.
The app asks `help --json` on open and every six hours while it runs;
gdoc's own stamp keeps GitHub to once in 24 hours, and the person's press is
the way past it.

The plan is `docs/plans/completed/2026-10-18-gdoc-v2-m27-the-third-look.md`.

## 2026-10-26. The fixes: a cover line and the footer keep their own look, a logo of any size fits by width, six points after the two top headings, Russian heading ids keep their letters, the guard refuses an empty leaf in a style mask, export keeps code and repeated headings apart.

An outside review of commit `7be00df` named sixteen bugs, and the team checked
each one with a test against the code. Nail chose which to fix before this
day, and the lead's handoff of 2026-10-26 holds his choices: the render
fields, the Russian heading ids, the null leaf in the guard, the two export
heading bugs, and a logo that fits any size. He added one of his own that
day: after a heading he wants space before the text starts. The rest of the
report stays in `docs/backlog/small-defects-from-the-outside-bug-report.md`.
On the evening of 2026-10-26 the lead put five questions with a
recommendation on the night plan page, and Nail answered, in his words: "I'm
ok with night plan and proposed recommendations". Serves principles 1 and 2.

**A cover line and the footer keep their own look.** A cover line's `align`,
`italic`, `color` and `line_spacing` in `house.yaml` reach the docx, where the
render dropped them. The footer paragraph's alignment and its rule reach it
too, and so does a label's `keep_with_next`. A footer logo is refused by name,
the way a header logo in the wrong place is refused, because Nail does not
want one.

**A logo of any size fits by width.** This replaces one clause of
2026-10-17's "The logo lives in Drive". The exact-pixel pin goes, because a
bigger picture in Drive stopped every build until v2.20.0 pinned the new
size. The picture is drawn `width_pt` wide and its height follows its own
ratio. The mime type and the byte ceiling still refuse a wrong file, a side
over 4096 pixels is refused before the picture is decoded, so a small file
cannot claim a huge one, and the
Drive id, the cache and the refusal to build without a logo all hold.

**Six points after the two top headings.** `heading_1` and `heading_2` take
`space_after_pt: 6`, the value `heading_3` and `heading_4` already carry. The
master template said 0. That difference is named in the drift gate's known
list with this entry as its reason. A restyle applies the same value. Nail
chose 6 over Google's default of 10.

**Russian heading ids keep their letters.** A Markdown id keeps Cyrillic the
way GitHub does, so `## Цели проекта` is `#цели-проекта`, and a repeated
heading takes `-1`, `-2` after the first. An id that works today keeps
working. For most headings it is the same id. A heading with an accent or an
underscore gets GitHub's id, and its old id stays as an alias a `#` link still
resolves through. A heading with no letter at all keeps the id `heading`. The docx bookmark stays ASCII, `_h_` and a hash, because Word repairs
any other name. Measured the same evening in MEASURED.md, "Drive's import of a
Russian heading and a link to it": a link through such a bookmark lands on the
Russian heading, so the fallback Nail approved, plain ids, is not needed.

**The guard refuses an empty leaf in a style mask.** A styling request whose
`fields` names a field the style object holds as `null` is refused by name,
because an in-place restyle must not clear a value nobody stated.
`AllowFile` accepting any level stays as it is, by Nail's call.

**Export keeps code and repeated headings apart.** The strip of a heading's
number never runs on a line inside a fenced code block. A link to the second
of two headings with one name points at the second.

**Two runs in one night.** The team's rule is one milestone a day. Nail
approved two for this night: this one on codex, as the M29 pilot ran, and the
panel on Claude. Out of both: restyle applying the whole template,
suggestions in footnotes, the release pipeline rethink, a live review's
progress in the thread, the installer signing in, and the rest of the outside
report.

Trust guardian, 2026-10-26: signed. The guard only narrows, refusing a mask
path held as null, and `TestAMaskMayNameOnlyWhatTheRequestSets` and
`TestTheAssetGrantAdmitsNoDocument` hold unchanged. The logo keeps its mime
check, its 1 MiB byte ceiling and, in place of the pixel pin, a 4096-pixel side
ceiling judged on the header before any decode.

The plan is `docs/plans/completed/2026-10-26-gdoc-v2-m30-the-fixes.md`.

## 2026-10-26. The fourth look: every document on the panel opens on a click, a mark only for a failed run, names that survive, buttons that say what happened, a panel that stays open, a bounded hub.

Nail, 2026-10-26, on the panel of v2.20.0: every document the menu bar app
shows must open on a click, and the live row could not be opened. On the
DOCUMENTS list, a grey dot and a green check sat before rows and nothing said
why; he asked for the difference made clear to a person, or dropped. He also
said of the panel "feel free, tune it, adjust". The lead put five questions on
the night plan page, and Nail answered: "I'm ok with night plan and proposed
recommendations". Serves principles 4 and 1.

**Every document on the panel opens on a click.** A NOW row that names a
document opens it on a click of the row, the live row included, the way a
DOCUMENTS row's first icon opens its own. Stop stays its own control, as it
is today with no confirm, so a click on the row never stops a review. The
whole row is the target, not an extra icon: the lead's call. A DOCUMENTS row
keeps its icon and gains no row click.

**A mark only for a failed run.** The grey dot and the green check go,
because the row's second line already says what the last run was. A row
carries a mark only when the last run on its document failed, and a failed
run never looks like a stopped one: it says "reply failed Tue", not "stopped".
Every other glyph in the column goes too, the hold, live and running ones
included, because NOW already shows what is happening. The column stays, so
every title starts at one edge. Nail chose this over dropping the column.

**Names survive, and the buttons say what happened.** A verb in front of a
row keeps enough of the document's name to tell documents apart, and a
publish that stopped names its document. An update button that did nothing
says why on its row, in one fixed sentence with the time. A publish that
stopped in the render names its note through the cover title, which is the
one change to gdoc itself: `title` on the end line may now be that cover
title, and the record gains no field.

**The panel stays open, and the hub has a bound.** A held press opens the
system menu the right-click opens, so no second window takes the panel's
place. The folder picker that closed the panel went with the third look, so
its backlog item closes with no code. The walk of a `hubPath` override stops
at 20,000 entries and lets Spotlight answer, and a new walk stops the old
one. The flaky test of the override before Spotlight was a real race in the
app: Spotlight now waits for the override's walk.

The six argv lists, the one signal and the three things the app reads hold
unchanged. Out: an app run by an AI skill, the logo on the panel, the skills
and extension versions on the panel, and the app in the nightly zips.

Trust guardian, 2026-10-26: signed. `title` on a publish's end may be the
note's cover title, the same word its step lines already carry, from one
caller held by go/boundary; no field, reader, URL, argv or system call is
added, and the hub walk only narrows what the app reads.

The plan is `docs/plans/2026-10-26-gdoc-v2-m31-the-fourth-look.md`.

## 2026-10-27. Week one of whole jobs: a watch that wakes a session only for marked work, a short help, live review in its own session, and a stopwatch on every comment.

The research of 2026-10-27, `docs/v2/research/how-ai-skills-talk-to-gdoc.md`,
measured where a live review's time and tokens go. gdoc is about a quarter of
a live window and starts in 20 to 60 ms. The rest is model turns, and each turn
re-reads the whole session: 445k to 725k tokens in a hub session, 257k to 317k
in a session of its own. Of 120 waits, 43 came back on the first poll, often
with the session's own reply, and 26 ran the full nine minutes, and each of
those cost a full turn. Nail asked for a plan for the first step of the road
the research recommends: "Do Plan for week 1. Also keep somewhere out plans for
next week's." The lead put five questions with a recommendation: the five parts
only and no echo filter in `--wait`; a reply with no marker stays quiet and is
listed at the next real wake-up; the panel's live row exactly as today; the job
packet, a session per comment, unattended answers and Claude Desktop all out;
and the run tonight. Nail answered "ok". The later weeks are the table under
"What is next" in `docs/v2/PLAN.md`. Serves principles 1 and 4.

**A watch that keeps running, `comments --follow`.** It takes the same `--since`
cursor as `--wait`, polls the same listing every two seconds, and runs until
its duration, at most an hour, or a signal. It prints one line for each window
that holds work, and keeps running. A window holds work when it has a new
comment or reply whose own marker is `ai?`, `ai!` or `ai:` and which does not
open with gdoc's mark. Everything else in the window is held, not dropped:
gdoc's own replies, a reply with no marker, an edit. Held items ride in the next
line that is printed, so nothing is lost and nothing wakes the session alone.
That rule reads two facts gdoc already reports, the marker and `by_gdoc`, and
judges nothing. The line is short, so the tool that reads it never cuts it: the
window's own `since` and `cursor`, when gdoc noticed it, and for each new item
its id, thread, marker and created time, at most twenty with a count of the
rest. The session reads the window whole with the one-shot `comments --since`,
as it does today. The follow reads the document once, on its first poll, and
judges a window from the listing alone, so a held reply never costs a read. The last line is the
command's envelope, with `waited` as `--wait` writes it, so an interrupt is
still an answer.

**One object per line, for this one mode.** The output contract held one JSON
object per command, with `mcp`'s protocol lines and the help screen as the two
exceptions. `comments --follow` is the third: every line on stdout is one JSON
object, and the last is the envelope that says `ok`. The exit code follows that
last object. Every other command keeps exactly one object.

**The watch is still not a watcher.** It runs inside a call a session started,
it is bounded to an hour, and it dies with that session. "There is no watcher,
and the loop starts when Nail starts it" holds unchanged. A comment written
while no session is open still waits until one looks, and this week measures
how long.

**The panel sees it as a wait, and Stop reaches it.** The record writes a
follow's start with `wait: true`, the field it already has, so the panel shows
it live for as long as its process runs, joins a restart within three minutes
into one session, and ends it at once when it was stopped. Stop sends its one
SIGINT after the same process check as today: the record names `comments` with
a wait, the process is this user's gdoc, and it started when the record says.
The record gains no field, and the app gains no argv list and reads nothing new.

**A short help, and live review in its own session.** `help --brief` prints
the version, the mark in effect and the update notice, a few hundred bytes in
place of the whole table, and the five skills open with it. The review skill
runs a live review under Claude Code's Monitor tool when it has one: one
`--follow` of 29 minutes, restarted when it ends, and never restarted after a
stop. Without the Monitor tool, as in Claude Desktop or an older Claude Code, or
with a binary that refuses `--follow` or `--brief`, it keeps today's `--wait`
loop and today's `help --json`, so no session breaks before its binary updates. When the session already holds other work, the
skill asks the person to open a second session in the same hub folder for the
live review. `--wait` keeps returning every window, gdoc's own replies included.

**The stopwatch.** Three times for every marked comment: written, which is
Drive's time on the comment; noticed, which is the time on the `--follow` line;
and answered, which is Drive's time on gdoc's reply. For comments written while
no session watched, written and answered alone. The lead reads written and
answered at the end of the week from `comments` on the paired documents, read
only, and noticed from the live sessions' transcripts, where each line landed,
and puts the table in `docs/team/measure.md` beside the tokens per live hour.

Out: the job packet, a session per comment, answers with no session open, the
echo filter in `--wait`, and any change to Claude Desktop.

Trust guardian, 2026-10-27: signed. No URL, grant, scope, host or presence
field is added: the follow reads the one handed-in document through the same
`comments.Fetch` and `docs.Fetch` the wait uses, Stop reaches only a `comments`
start with `wait: true` that the unchanged `ProcessCheck.verdict` proves is this
user's gdoc, and the extra stdout lines come from `cmdComments` alone, held by
`TestOnlyFollowWritesLines` beside `TestOnlyJSONObjectRefusesAnythingAfterTheObject`
and `TestStdoutCarriesOnlyJSONRPC`. The hold reads the marker and the mark and
drops nothing, because a follow's cursor moves only when a line is printed.

The plan is `docs/plans/2026-10-27-gdoc-v2-m32-the-quiet-watch.md`.

## 2026-10-28. Four small fixes: the panel drops the published number, a cancelled update leaves the terminal wrapping, a backslash escape publishes as the character, and Tab completion follows the installed gdoc.

Nail looked at the panel after v2.22.0 and wrote: "feedback: no need to show
exact published version number, blue icon is enough". The lead put that beside
three backlog items marked worth fixing, as what he sees before and after, and
asked whether to do all of them. Nail answered "all 4". The lead first sent
the same questions in terms of flags, tests and rules, and Nail answered "даже
на русском ничего не понял" (even in Russian I understood nothing), which is
why `docs/team/lead.md` now has "How to write to Nail". Serves principles 1 and
4.

**The panel drops the published number.** When a newer release is published,
the header shows the update glyph in the accent ink with its dot, and nothing
under the header. The number stays in the glyph's tooltip. The line under the
header is kept for one thing: the answer to a press of the glyph that installed
nothing, such as a release that needs `gdoc update --major`, because that is
the answer to what the person just did. This replaces the "v2.19.0 is
published" line of the third look.

**A cancelled update leaves the terminal wrapping.** `gdoc update` turns the
terminal's line wrap off while its live list moves, and Ctrl-C used to kill it
with wrap still off. Each draw now turns wrap back on when it ends, so a
process killed between two draws leaves wrap on. No signal is trapped, so the
rule that only the comment wait traps a signal holds. Closes
`docs/backlog/ctrl-c-during-update-leaves-auto-wrap-off.md`.

**A backslash escape publishes as the character.** A note that says `\[`,
`\*` or `\{+` publishes as `[`, `*` or `{+`, the way CommonMark and pandoc read
it. One pass over a text run: a backslash before ASCII punctuation writes the
punctuation alone, an `&` starts an entity as before, and anything else is
itself. `\&amp;` is the literal `&amp;`. Code keeps its backslashes. This makes
true what `docs/guide/exporting.md` and `skills/gdoc-export/markers.md`
already say, and lets a link text `export` escaped round-trip. A note that held
a backslash on purpose before ASCII punctuation now needs two. Closes
`docs/backlog/build-never-unescapes-a-backslash.md`.

**Tab completion follows the installed gdoc.** The completion file the
installer writes beside the token becomes a loader of a few lines: at each new
shell it asks the `gdoc` on PATH to write its own completion into a second file
beside it, and sources that. The gdoc doing an update is the old one and cannot
know the new one's commands, so the refresh has to come from the new binary,
and a new shell is the first moment it can. It costs one start of gdoc per new
shell, about 20 to 60 ms, with no network. After this update, a shell that
loads the file starts the `gdoc` on PATH once per new terminal, which it did
not do before; `update` makes that change on a machine where nobody asked for
it, and the `completion` field in its result is where it says so.
`gdoc completion zsh --loader --out <path>` writes the loader. `gdoc update`
replaces the completion file beside the token with the loader when it is a
plain file that opens with the header gdoc writes, and leaves any other file
there alone, so
not knowing still never resolves to overwrite; the write goes through
`internal/atomicfile`. The checkout's `install.sh` and bash keep the static
script they write today. Closes
`docs/backlog/update-leaves-the-completion-stale.md`.

**Out.** Removing `propose`'s ignored `--folder` flag, because a caller may
still send it. A line break that `read` hides, because its fix needs a design
first. Both stay in `docs/backlog/`.

Trust guardian, 2026-10-28: signed. No URL, grant, scope, host, argv list or
presence field is added, and the app's three reads are unchanged: the panel
loses a line of text. The binary still runs no program: the loader is shell
text, the person's shell starts the `gdoc` on PATH, and no file under `go/`
starts zsh, held by `TestNothingRunsAnExternalProgram`, now also refusing
`os.StartProcess` and syscall's exec calls, and `TestOnlyDesktopRunsAProgram`.
`completion` stays offline and unrecorded, so a new shell is not a third command
that asks unasked: `TestCompletionNeverReachesTheCheck` and the reports table in
`TestOnlyTheReadBackWritersCarryVerified`. `update` replaces one file,
`completion.zsh` beside the token, only after a run that installed, only when it
is a regular file that opens with the header gdoc writes or the loader's own
line, through `internal/atomicfile`; anything else is left alone with a warning,
so not knowing still resolves to refusing: `TestAnUpdateLeavesAFileItDidNotWriteAlone`
and `TestAnUpdateLeavesASymlinkedCompletionAlone`. Wrap goes back on with no
signal trapped, so `TestOnlyTheWaitTrapsTheSignal` holds as it is.

## 2026-10-28. The logo at its old size: the mark is drawn 3.9 cm wide where the firm's template put it, and the three other logo items stay as they are.

Nail sent a screenshot of the header of a document published that morning,
"Request to PCI DSS auditors, corporate cards for the company's own use", and
asked: "team lead, did we fix logo width or not yet?". The wordmark was 5.2 cm
wide and the "y" was cut at the paper's edge. The answer was not yet. Then:
"i wanna ask you to plan fixing oversize logo issue, also you can plan all
related to logo things". The lead put five questions with a recommendation,
and Nail answered: "ok, run with the recommendation: 1 yes, 2 A, 3 you
republish both, 4 all three stay out, 5 today." Serves principles 3 and 4: a
document in the firm's name carries the firm's mark whole, and nothing is
built that nobody asked to see.

What happened. `width_pt` has been 146.25 since 2026-09-08, read off the
firm's Word template, where the picture was 195 by 97 px with transparent
padding: the mark itself filled 149 of the 195 columns, which is 111.75 pt or
3.9 cm, starting 17.25 pt into the frame. The picture the firm put in Drive on
2026-10-26, 509 by 185 px, has no padding, so the same frame draws a 5.2 cm
mark, and the frame's right side lands 6 pt past the paper's edge, where Docs
clips it. The 2026-10-26 fix removed the pin on exact pixels and never touched
the width. Measured in MEASURED.md, "The logo's frame and its ink".

**The mark is drawn 3.9 cm wide where it was.** `width_pt` becomes 111.75 and
`offset_x_pt` 421.5, the ink box of the old picture. The mark's right side
sits 1.4 cm past the text's right edge and 4 mm from the paper's edge, as on
every document published before 26 October. Nail chose that over a mark that
ends in line with the text (question 2, A). `offset_y_pt` stays at -5.15: the
old mark's ink began 3 pt below its frame, one millimetre, not worth a second
number. The height follows the picture's ratio, 40.6 pt. The drift gate's
known list names the width and the left offset against the master with this
entry as the reason, beside the height it already names.

**Three things stay as they are** (question 4). A new logo picture needs no
new gdoc: the firm replaces the picture inside the same Drive file, and every
machine picks it up within a day under the stamp. Pointing gdoc at another
file or folder stays in `docs/backlog/the-logo-drive-file-cannot-be-changed.md`.
The panel shows no logo, `docs/backlog/the-panel-does-not-show-the-logo.md`.
A restyled document gets no logo, because the Docs API writes no picture into
a header, which `internal/restyle`'s manual list already says.

**Where it lands** (questions 3 and 5). Every document built or published
after the release. The two real documents published between 26 and 28 October
with the big mark, "Embedded card: legal actions and Jira tickets" and the PCI
DSS request, are the lead's to publish again after the release. The run is
M32b, today, before Nail's hand checks and the week's stopwatch.

## 2026-10-28. The skills say when they are older than gdoc, and the plugin route turns on its updates.

Nail ran a live review and the chat sat on "Running a command 14m", the
foreground wait that M32 replaced. He asked: "i thought we did changes in how
live review works". The session had run `/altery:gdoc-review`, the plugin copy,
and the plugin on his Mac was v2.4.0 from 2026-09-21 beside a v2.23.0 binary.
Claude Code turns plugin auto-update on only for Anthropic's own marketplaces,
and nothing had turned it on for gdoc's. He asked "why its not update
automatically?", then: "Yes: make the install steps turn on plugin auto-update
for colleagues", and "Yes: make each skill notice when it is older than gdoc and
tell the person what to type to update it."

**The plugin route turns on its updates.** The README's first route says to
choose Enable auto-update for the gdoc marketplace in `/plugin`, the
administrator's route puts `"autoUpdate": true` on the marketplace entry, and
the release installer's closing note says the same:
`TestThePluginRouteTurnsOnItsUpdates`.

**Each skill carries the release it shipped in.** A `release` line under
`metadata`, beside `needs`, which `make tag` writes with plugin.json's version
and commits with it: `TestEverySkillCarriesTheReleaseItShippedIn` and
`TestMakeTagRefusesAVersionThatIsNotAMinor`. When the `version` that `help`
prints is a later major or minor, the skill says so once and gives one line to
type, by the folder it was loaded from: `claude plugin update altery@gdoc` for
the plugin, the `--skills` installer line for a copy. It is a remark and never a
gate, the session never runs the line, and no `release` line or no `version`
says nothing: `TestEverySkillSaysWhatToTypeWhenItIsOlderThanGdoc`.

What it cannot reach. A copy installed before this release has neither the line
nor the paragraph, so it says nothing. The first warning lands for a colleague
on the release after the one that ships this, and the README is what reaches
anyone older.

## 2026-10-28. The fifth look: a card on a rested pointer, the row opens the document and the Google Docs icon goes, a wider panel, and the firm's mark at the foot as its own later milestone.

Nail looked at the panel of v2.24.0 and wrote: "when i have mouse there
around document - i wanna see (how it names, screen?) with details, path,
date etc... think taht else might apear and be there / also then i click on
document i expect document to be openned / ask UX prodict owner to help you
formulate customer journey / also, ask UI designer, icon manager to think do
i need space (where prev was icon around dpcument) or we add smth stylish
there / also lets do presense app a little big wider". Then, with the empty
right side of the DOCUMENTS label marked in red: "what if somewhere around
red plaholder we will have brand logo ? speak with designers, visualize your
proposal for me". The seats answered the same day in
`docs/design/2026-10-28-presence-fifth-look.md`, with the screens in
`2026-10-28-presence-fifth-look.html`. The lead put five questions and a
recommendation, and Nail answered: "ok, run with the recommendation: 1 yes,
2 a, 3 360, 4 yes, 5 b after". Serves principles 4 and 1.

**The card.** When the pointer rests on a document row's title or second
line for the tooltip's half second, a card appears under the row, inside the
panel, and goes when the pointer leaves. It is the row uncut: the whole
title, wrapped; the last action with its full moment, "published Wed 28 Oct
2026, 12:08", in the second line's own verb; and the whole note path with the
home as `~`, or the row's own "no note". It takes no click and carries no
control. Until the first click on any document row a fourth quiet line says
"Click opens in Google Docs", the way the labels under the icons teach the
icons once, and that first click is a ninth key in the app's own store. The
rule for adding a line: the card is the row uncut, never the row plus. A new
fact on it is a decision entry, not a line. Out, named: the Drive link,
pinned-since, the Claude Code session, anything read from Drive, and a card
on a NOW row.

**The row opens the document, and the Google Docs icon goes.** A click on a
document row opens its document in Google Docs, down the one path a NOW row
already takes. The first icon went with it, because an icon that does what
the row under it does is a second control for one action, and NOW rows open
with no icon. Four icons stay: the note, the chat, the link and the pin, and
the strip under the first row is four labels. A row whose id Drive could not
have written opens nothing, as a NOW row does. The right-click and the held
press keep the menu, and the held press takes the card away first. This
supersedes one sentence of the fourth look: "a DOCUMENTS row keeps its icon
and gains no row click". The rest of that entry holds.

**The panel is 360 points wide**, from 320. The title column gains the
icon's 28 and the width's 40, so a name shows about a third more.

**The empty column stays empty.** The blank before each name is what makes
every title start on one edge, and it carries the red mark of a failed run
and nothing else. The space beside DOCUMENTS stays empty.

**The firm's mark goes at the foot, in its own milestone after this one.**
Of the three places drawn, beside DOCUMENTS, at the foot, and in the header,
Nail chose the foot: a quiet row under the last hairline with a small
monochrome mark, drawn from a template image in one grey, and nothing at
all, no placeholder and no gap, on a machine that has no picture. It is
after, not together, because it changes what the app may read: the app
reads three things by invariant and the mark is a fourth. The trust guardian
has already said which route it signs, `help --json` naming the cached
file's path and the app reading that one path, and which two it vetoes, the
app reading the cache on its own and the binary handing over bytes. That
milestone gets its own entry, with the guardian's signature on it, when it
is planned. `docs/backlog/the-panel-does-not-show-the-logo.md` stays open
until then, with its place now settled.

Trust guardian, 2026-10-28, on this milestone: no veto. No read, argv list,
signal, URL or presence field is added; the card draws facts the row already
draws, and the ninth key is the person's own click, like the strip's. It
notes that the card shows a full home path without a click, which matters
on a shared screen, and that the half-second rest is the answer to that.

The plan is `docs/plans/completed/2026-10-28-gdoc-v2-m32c-the-fifth-look.md`.

## 2026-10-29. The stuck card loses its open icon: a click on the card already opens the document, so the icon was a second control for one action.

After M32c shipped as v2.25.0, the design reviewer read the renders and
named one should-fix item: the stuck card in NOW, "Export stopped" in scene
e3, still carried an icon that opens the document, the first of five, while
the card itself has been the press that opens the document since the fourth
look. The lead put it to Nail in what he sees, and he answered: "Yes, drop
the open icon from the stuck-run card in the next release; the row already
opens the document." Serves principle 4, one control per action, the same
rule that took the Google Docs icon off the DOCUMENTS rows the day before.

**What goes.** The open icon on a stuck card about a document. The card
keeps the note, the chat, the link and the cross, in that order, and a
click anywhere on the card opens the document, as it did. A stuck card
about a write that created no document keeps the chat and the cross, as it
did. The machine's own card, the sign-in that stopped working, keeps Sign
in and opens nothing, as it did. Nothing else in the panel draws the Google
Docs glyph after this, so the glyph leaves the icon set rather than staying
as a shape nothing uses.

**What does not change.** The press itself: a NOW row's and a stuck card's
click still reach the opener down the one path they took, and that press
still teaches nothing about the DOCUMENTS card's hint, which only a
DOCUMENTS row's own click puts away. The dismiss cross stays the last icon.

**One still beside it.** The plan also makes a render that forces the card
on a row draw that row shaded, because a card is only ever up on a hovered
row and a still says what the app shows. Nothing in the app sets a forced
card; it is the lead's how, written here so the plan and the entry agree.

Trust guardian: not called. No read, argv list, signal, URL or presence
field changes, and no Go file is touched; the change removes a control and
adds nothing the app reads.

The plan is `docs/plans/2026-10-29-gdoc-v2-m32d-the-stuck-cards-open-icon.md`.

## 2026-10-29. The logo inside the column: the mark ends in line with the text, and the label sits level with it.

Nail sent a screenshot of the cover of "Ch 4. Target Market, Eligibility and
Cardholder Journey: review draft v0.1", published that day with v2.25.0, and
wrote: "speak with designer - im doubt that logo is on right position". The
lead measured the screenshot (MEASURED.md, "The 29 October cover in pixels")
and put it to the design reviewer, the seat that drew nothing. Its finding:
the mark hangs 40 pt past the text's right edge while the label starts at the
text's left edge, so the header shares no right edge with the page, and a
reader sees a slip rather than a choice; should-fix. Its recommendation: the
mark's right edge flush with the text column, and the label lowered to sit
level with the mark's middle. The lead put that to Nail in what he sees, with
the recommendation, and he answered: "ok". Serves principle 3, because the
house look is the one a reader trusts, and the first page of every document
opened with something that read as an error.

**The mark ends in line with the text.** `offset_x_pt` becomes 381.43. With
the mark 111.75 pt wide its right side lands 493.18 pt from the column's left
edge, which is the column's right edge, and 51.05 pt from the paper's edge,
the margin the body keeps. The width holds at 111.75 pt, the mark's own,
decided 2026-10-28. This supersedes one clause of that entry, the place, and
its "Nail chose that over a mark that ends in line with the text". The firm's
template put the mark in the margin, and on 28 October the template was
matched, not judged. Today it was judged.

**The label sits level with the mark.** On the 29 October cover the label's
centre is 6 pt above the mark's centre. The label moves down 6 pt and the
mark stays at the header margin: the first header paragraph gets six points
before it, and the mark's offset from that paragraph goes from -5.15 to
-11.15 pt, so the paragraph moves and the mark does not. Docs draws a
positioned picture in a header by its own rules, and today's screenshot shows
the mark's top at the header margin where the house states a frame 5 pt
higher, so the lead checks the published page by eye after the release, the
way today's screenshot was measured. A label that is still not level is a
second pass with two numbers, not a blocker. The drift gate's known list
names the top offset against the master with this entry as its reason, beside
the width and the left offset it already names, and the left offset's reason
becomes this entry.

**Where it lands.** Every document built or published after the release. The
lead publishes today's chapter again from its note after Nail's `gdoc update`
and tells him where it is. The run is M32e, today, the second run of the day
and a small one: one Go task, no screen, `Review: go`. The week's stopwatch
takes its row.

Trust guardian: not called. Two numbers and six points in the house file,
their tests and the drift gate. No read, grant, URL, argv list or presence
field changes.

The plan is `docs/plans/2026-10-29-gdoc-v2-m32e-the-logo-inside-the-column.md`.

## 2026-10-30. The mark six points down: Docs measures a picture's offset from the top of its paragraph's space before, so the offset returns to -5.15 pt and the label's six points carry the mark with it.

v2.27.0 shipped the 2026-10-29 entry at 20:03Z. The lead published the Ch 4
review note again with it into the test folder and measured the cover twice,
in Drive's PDF export and on the screenshot Nail sent of his screen
(MEASURED.md, "The two covers in a PDF export"): the mark's right edge is on
the text column within a point, and the label came down its six points, but
the mark rose six points too, so the label's centre sits 5.5 pt below the
mark's where it sat 6.5 pt above. The entry had the mark's offset from its
paragraph go from -5.15 to -11.15 pt so that the paragraph's six points of
space before would move the label and not the mark. Docs does not read it
that way: it measures the offset from the top of the space before, so the six
points moved the mark as well, and the -11.15 lifted it six more. Nail asked:
"from symmetry perspective, the text for internal use only and logo itself,
are they aligned?" The design reviewer, over the screenshot and both crops:
no, the mark sits high and the pair reads as two items; the target is the
centre of the wordmark's lowercase body, which on this mark lands within half
a point of its geometric centre; move the mark down 6 pt; and the mark's top
at 6.8 pt from the paper's edge reads cramped, which is a second reason.

**The offset returns to -5.15 pt.** `offset_y_pt` is the master's own value
again, and the six points before the first header paragraph stay. In the PDF
export that puts the mark's centre at 29.17 pt against the label's 28.67, and
on Nail's screen the same half point. The drift gate's known list loses the
top offset entry it gained on 2026-10-29, because the house and the master
now read the same value to a thousandth and a row that close is never in the
list; the width and the left offset stay named. The 2026-10-29 entry holds in
everything but that number: the place, the width, and the label's six points.

**Where it lands.** Every document built or published after the release. The
lead runs it as a small fix, one number and the tests that state it, from the
checkout on a branch to a green pull request, with no plan file and no
worker, and asks Nail for the release number. The lead measures the next
published cover the same two ways and writes the row.

Trust guardian: not called. One number in the house file, its tests and the
drift gate. No read, grant, URL, argv list or presence field changes.

## 2026-10-29. The firm's mark beside DOCUMENTS: 14 pt tall on the label's right edge in the label's own ink, read from the one file `help --json` names, and nothing drawn where there is none.

The fifth look's entry of 2026-10-28 put the firm's mark at the foot of the
panel, as its own later milestone. On 2026-10-29 the lead showed Nail where
that was, on the v2.25.0 render with a grey mark under Quit, and he wrote,
with a screenshot whose red arrow pointed at the empty right side of the
DOCUMENTS label: "хочу в месте куда указывает стрелка", then "speak with
desingber about precise position". The visual designer gave the position,
the lead drew it on the same render in both appearances, and Nail answered:
"Да, логотип стоит правильно. Запиши это как решение вместо «внизу панели»
и готовь веху." Serves principle 3, the firm's documents under the firm's
mark, and principle 4, because the only file read is one gdoc already keeps
and nothing is built for a machine that has none.

**Where, exactly.** In the DOCUMENTS label's own 28 pt row, as the trailing
item after the label: 14 pt tall, 38.5 pt wide at the file's 2.75 to 1, its
right edge on the content edge 20 pt from the panel's right side, the edge
every icon, value and time ends on, and centred on the row, 7 pt from its
top, which puts its baseline within a device pixel of the label's. 14 and
not 16, because at 14 the wordmark's lowercase body is the height of the
label's capitals and the two words read at one size. Its ink is the label's
own, `SectionLabel.ink`, tertiary on dark and secondary on light, drawn as a
template image in that one ink: the palette has no fainter text grey, and a
grey of its own would be a new literal. It is drawn exactly where the
DOCUMENTS label is drawn, over the "no documents" line as well, in both
appearances, and with no rule of its own: a machine that has the file has
built a document, so a first run has nothing to draw. It is not a press and
has no tooltip.

**What the app reads for it.** One more file: the path bare `help --json`
names under `logo_path`, and no other form of the help carries it, which
is where `internal/asset` caches the house logo
beside the token, `assets/<id>`, after the first build or publish that
reached Drive. The binary names the path from the house file it carries and
never fetches, stats or reads the logo for the help. The app opens that one
path read-only without following a link, accepts a regular file of at most
a megabyte whose bytes open as PNG, and draws nothing otherwise: no placeholder, no gap, and nothing
moves. This is the one route the trust guardian said on 2026-10-28 it would
sign, and the two it vetoed stay vetoed: the app reading the cache on its
own, with its own copy of the Drive id, and the binary handing the bytes
over. The invariant "reads three things" becomes four, with its test.

**What this supersedes.** One clause of the fifth look's entry, the foot.
The card, the row's press, the 360 pt width and the blank column before each
title all hold. The 2026-10-28 amendment in the design principles said the
space beside the label "is not a space for a picture"; the designer's
objection to this place stands on the record, principle 5 among them, a mark
over the list says these are the firm's documents, which the fifth look
called half true. The place is Nail's, and he chose it twice.

**What stays out.** A picture in the public repository: the renders for
review draw a stand-in shape made by the test, never the firm's file. A
"no logo yet" line or a file watcher. Any read of Drive by the app.

Trust guardian, 2026-10-29: signed, after one veto on the plan's test that
the plan took. The app reads one more file, the path bare `help --json`
names, through `MarkFile` alone, a regular PNG of at most a megabyte whose
bytes reach one image and nothing else, and
`SourceRulesTests.testAByteIsReadOnlyInTheFiveReaders` refuses every read
spelling outside five named files; no argv list, signal, URL, grant or
presence field is added, and `help` reads nothing for the path.

The plan is `docs/plans/2026-10-29-gdoc-v2-m32f-the-firms-mark-beside-documents.md`.

## 2026-10-30. The mark, sharp and a press: drawn from a bitmap made at its own pixel size, and a click opens the picture's page in Drive, at the address bare `help --json` names beside the path.

v2.29.0 shipped the mark beside DOCUMENTS at 08:23Z. Nail looked at it on
his own screen within the hour and sent a crop of the header and the label
with the real wordmark in place: "logo is good in general but im doubt
about its resolution. also, when i click i expect defualt browser with
picture from gdrive to be openned".

**The resolution.** The file is not the problem. The cached logo is a
509 by 185 pixel PNG, and the label draws it 77 by 28 pixels on a 2x
screen, exactly the 14 pt the entry above asked for. The lead measured
Nail's crop against the same file downsampled properly to the same size:
the on-screen mark has 93 half-grey edge pixels where an area-averaged
downsample has about 300. The view hands the full bitmap to the compositor
and lets it scale by a factor of six and a half, which drops samples and
leaves the letters' edges ragged, while the words beside it are
anti-aliased. So the mark is drawn from a bitmap made once at the drawn
pixel size, the label's 14 pt at the screen's own scale, at the system's
highest interpolation quality, which averages the source pixels each output
pixel covers instead of picking one of them, and the view scales nothing. The
test for it shrinks a picture of one-pixel stripes and expects a flat grey,
which a sampler that drops pixels cannot give. The size, the place and the ink
of the 2026-10-29 entry do not move.

**The press.** A click on the mark opens the picture's own page in Google
Drive in the default browser, `https://drive.google.com/file/d/<id>/view`.
The tooltip after half a second is "Open in Google Drive", in the voice of
"Open in Google Docs"; the hover goes darker like every action's, and the
pointer stays the arrow every press in the panel has. Where there is no file there is no mark and no press,
and nothing says so. The app still holds no Drive id: bare `help --json`
names the page beside the path, as `logo_url`, built by the binary from
the id it already carries in the house file, on the one form of the help
that carries `logo_path` and on no other, so the pipe goldens and the brief
do not change. The app opens the address it was handed and no other, through
the one Opener, as a fifth verb beside the document, the link, the note and
Claude, after LinkLine has checked it is that one shape: the Drive host, the
file path, an id of the document id's alphabet and floor, and the view
suffix. The host joins the closed list of two in the app's source rule, and
the rule's test names three. Where the bytes are there and the address is
not, the mark draws and does not press.

**What this supersedes.** One sentence of the 2026-10-29 entry: "It is not
a press and has no tooltip." The fifth look's "one action, one control"
holds: nothing else on the panel opens the picture.

**What stays out.** A copy of the Drive id in the app. A tooltip or a line
where there is no mark. Any colour on the mark, pressed or not. Any read of
Drive by the app: opening a page in the browser is the system's act on an
address the binary named, the same act as opening a document.

Trust guardian, 2026-10-30: signed. The app opens one more address and
reads no more bytes. The address is `https://drive.google.com/file/d/<id>/view`.
The binary builds it from the id in the house file it embeds, and names it
as `logo_url` on bare `help --json` alone, beside a `logo_path` that already
carries the same id. `LinkLine.markPageURL` builds it again from its parts
once the prefix, the suffix and the id's alphabet and floor are checked, in
the poller and again in `Opener.openMark`. The browser opens it with no
credential of gdoc's. `SourceRulesTests.testTheOnlySchemesAndHostsAreGooglesAndTheVaults`
names three hosts and no fourth. `testTheSystemIsAskedOnlyThroughTheOpenerAndTheRelauncher`
still names two files, and `testAByteIsReadOnlyInTheFiveReaders` still
names five. No argv list, signal, grant, scope, presence field or wire
request is added. The app holds no Drive id, and `help` reads nothing for
the address: `TestHelpNamesTheLogosPageInDrive`.

The plan is `docs/plans/2026-10-30-gdoc-v2-m32h-the-mark-sharp-and-a-press.md`.

## 2026-10-30. The reopen count: after an update the notice row counts five seconds down and the app reopens itself at zero; "Quit and reopen" is kept for the one case the reopen did not happen.

Nail pressed Update to v2.29.0 in the panel and wrote: "when i click update
you show then text, quit and reopen, i expect timer where, which indicate
that to be reopenned". The record and the app's own stamp say what happened:
`gdoc update` ended at 08:30:05Z, the relaunch stamp was written at
08:30:10Z, and the process running since then carries `--relaunched-by`.
The app did reopen itself, as the panel entry of 2026-10-17 decided and M24
built, about seven seconds after the update ended: the bundle watcher's
debounce, the next five-second tick that found the child gone, and the two
seconds the relauncher waits before it opens the new instance. For those
seven seconds the panel said "Updated to v2.29.0. Quit and reopen", which
promises a manual act the app was about to do itself. That is a broken
promise under principle 5, and the fix is the words and a count the person
can see, not the mechanism.

**What the row says.** After an update that replaced the bundle, the
notice row counts down in whole seconds from five: "Updated to v2.29.0.
Reopens in 5", then 4, 3, 2, 1, one tick a second, and the app opens its
new instance when the count reaches zero. The count starts when the update
child has ended, or at once when the bundle changed with no child up, and
it is the relauncher's settle: the open happens at zero and not two seconds
later. While a relaunch is held by a guard that can clear, the update still
running or the child still alive, the row says "Updated to v2.29.0. Reopens
after the update" (amended 2026-11-02 from "Reopens when the update
finishes", which the design review found cut mid-word on the 360 pt row in
scene e12: the words changed, the rule did not). Only when the relaunch was
refused for good, the
identifier or the signature on disk is not this app's, or this version was
already tried within ten minutes, or when the open itself failed, does the
row say "Updated to v2.29.0. Quit and reopen", as it does today. The
panel's rule that no time predicts anything is kept in the one way the
sign-in's countdown kept it: the count is a clock the app itself runs, and
at zero the app acts.

**What does not change.** The relaunch is `NSWorkspace.openApplication`
from the relauncher alone, once per on-disk version, never while an update
runs, the old instance quitting only after the new one is up. No argv list,
no process, no new program run, no new read, no new file. The tick is one
second while a count runs, as it already is while a child is up, and five
seconds after.

Trust guardian: not called. Words, a count the app already waits out, and
the order of two existing steps. No read, grant, URL, argv list or presence
field changes.

The plan is `docs/plans/2026-10-30-gdoc-v2-m32i-the-reopen-count.md`.

## 2026-11-03. A sign within seconds: a live session acknowledges every marked thread a window hands over before it reads the window, and the poll is every second.

Nail, on the live review of his concept paper that morning: "do we use follow
comments?", then "feedback pulling comments too long, i want be quick", and on
the proposal: "Add a "Looking into this now", also can we pull every second?".

**What was measured.** The session watched the document under `--follow`.
His comment was written at 04:35:33Z; the follow handed it over three
seconds later. The suggestion landed in the document 80 seconds after the
comment and the receipt in its thread after 93, of which gdoc on the wire
was about twelve: a listing, a proposal with its three read-backs, a listing
again and the reply. The other eighty seconds were the session reading the
chapter sources and the hub and thinking, and for all of them the thread
showed nothing. The research of 2026-10-27,
`docs/v2/research/how-ai-skills-talk-to-gdoc.md`, had the automatic
acknowledgment as its last idea, "S, needs Nail's decision", and this is
that decision.

**The acknowledgment, first.** On every window a live session is handed, the
one line `Looking into this now.` goes into every thread the window names
whose marker is not `none`, before the window is read. It is posted on the
ids the follow's line carries, so the session reads nothing and judges
nothing before it goes out, and the person sees a sign about ten seconds
after writing: one model turn and one reply. The one-shot rule is unchanged:
there the acknowledgment is written only when the work will take noticeably
long. The two-messages rule is unchanged too: the acknowledgment is the
first of the two and the receipt or the plain failure sentence is the second,
and a thread the session stopped on keeps its acknowledgment until the person
decides. The session posts it, not the binary: the binary still writes
nothing into a thread on its own decision, which is what the research's
rule R2 protects, and a session that dies after acknowledging leaves the
dangling "on it" that the next run's Step 2 check already reads as work not
proven done. The rule is in `review.md` and the moment in `live.md`:
`TestEveryReviewRuleLandedOnce` and
`TestALiveSessionAcknowledgesBeforeItReadsTheWindow`.

**The poll, every second.** `waitInterval` is one second, under `--wait` and
`--follow` alike. The 2026-09-18 table counted Docs reads, and a quiet tick
has not made one since the quiet-poll rule: the listing goes out every tick,
the document is read only on a tick that carried something, and Drive meters
a listing in units it barely touches. So sixty listings a minute for one
person is what a quiet live hour costs, and the Docs pool is untouched by it.
What this buys is at most one second off the three the follow took to notice,
and Nail asked for it knowing the eighty are elsewhere. What does not change:
the interval is a constant and never a flag, the first poll happens at once,
the deadline bounds the call, and the loop is the skill's.
`TestTheWaitIntervalIsOneSecond` pins the literal, and the next change to it
is an entry here first.

Trust guardian: not called. One constant, and a line the session already
knows how to post, through the same `reply` and the same guard.

A domain choice with no principle above it, by the 2026-08-29 live-review
argument: the comment and the reply arrive within seconds, and a sign at
ten seconds is closer to that than silence for ninety.

## 2026-11-05. The watch posts the sign itself within seconds, and a reply sent from a draft is news when it is sent.

Nail, on the evening of 2026-11-03 at 23:14 local, with a screenshot of the
live review of his concept paper beside the thread: "it appears only after
14s - can we do it earlier and faster?". Five questions were put to him on
2026-11-03 and he answered "ok" on 2026-11-05, which takes the
recommendation on every one.

**What was measured.** From the review session's transcript and the presence
record, with the instants Drive printed. He pressed Reply at 19:14:03.879Z.
The follow saw it at 19:14:04 and the Monitor tool woke the session at
19:14:04.5. The session thought until 19:14:09.9, streamed the `reply` call
for the acknowledgment by 19:14:13.6 and the `comments --since` call by
19:14:18.5, and Claude Code runs a message's tools only once the whole message
has streamed, so `gdoc reply` ran from 19:14:20 to 19:14:21.3. The
acknowledgment landed seventeen seconds after the post: the wire was two and
a half seconds, the session fourteen. The morning's entry had estimated "one
model turn and one reply, about ten seconds"; a turn is not ten seconds when
it thinks and types two commands.

**The questions, and his answers.** 1. "Now you see the sign about 14 s after
Reply. After this, about 4 s: the watch posts it before the session wakes. Or
keep it with the session, at about 8 s?" 2. "Is this right: you typed "ai! a"
at 22:38 and pressed Reply at 23:14? Drive dates the reply 22:38, the watch saw
it at 23:14, and nothing in between." 3. "Where: the thread only. The sign
reads the same, the answer and the suggestion come later as today." 4. "If 2
is yes: a reply you started typing before gdoc's last answer and sent after it
is missed today until the thread moves again. After this, it is seen when you
press Reply. In the same release?" 5. "Order: before the list of programs gdoc
may run, or after?" The recommendation line: "1 the watch posts it, 2 yes, 3
ok, 4 yes, same release, 5 before." His answer: "ok".

**The watch posts the sign.** `comments --follow` takes `--acknowledge
<words>`. On every window it hands over, before it writes the line, the watch
writes those words into every thread of the window that carries a marked item
gdoc did not write itself, once per thread, through the same `reply` write
with the same check, the same mark in front and the same read-back. The line
then says which threads were acknowledged, and the session writes the sign
itself only into a thread the line says the watch could not. A watch with no
`--acknowledge` writes nothing, as before. This reverses one sentence of the
2026-11-03 entry, "The session posts it, not the binary", and nothing else of
it: the sign is still the first of a thread's two messages, the receipt or the
plain failure sentence is still the second, the one-shot rule is unchanged,
and a session that dies after the sign still leaves the "on it" that the next
run's Step 2 reads as work not proven done. Why this is not the binary judging:
the words and the standing instruction are the session's, given once when the
watch starts, and the rule the watch applies is the wake rule it already has,
a marker that is not `none` on an item gdoc did not write, which the morning's
entry already said "asks for no judgement". What moved is who carries out the
instruction, from a model turn of fourteen seconds to a write of one. A watch
that could not post the sign into a thread says so on the line and hands the
window over anyway: the sign is a courtesy and the window is the work. Two
refusals the trust guardian asked for before it signed, both before any read:
words that open with `ai:`, `ai?` or `ai!`, because under an empty mark
gdoc's own sign would wake the watch that wrote it and be written again every
second; and chat is never offered the flag, so no comment can reach it. The
guardian's sentence: "The watch writes only the caller's words, behind the
mark, into threads the wake rule names, on the level `open` already grants;
it refuses words that would wake itself, and chat is never offered the flag."
`TestTheWatchAcknowledgesEveryMarkedThreadBeforeItHandsTheWindowOver`,
`TestAWatchWithoutTheWordsWritesNothing`,
`TestAnAcknowledgmentThatFailedIsOnTheLineAndTheWindowStillGoesOut`,
`TestTheAcknowledgmentGoesOncePerThread`,
`TestAcknowledgeWordsOpeningWithAMarkerAreRefusedBeforeAnyRead` and
`TestTheLivePageLeavesTheSignToTheWatch`.

**A reply sent from a draft.** Docs keeps a reply somebody typed and did not
send, and posts it later with the draft's createdTime. Measured 2026-11-05 on
the thread above: the reply "ai! a" carries created 18:38:38.928Z and
modified 19:14:03.879Z, and the first follow, polling every second from a
cursor at 18:37:02.504Z, never handed it over in 1,208 polls, because the
follow's news rule asked a reply's createdTime alone. It was handed over when
the thread's modifiedTime moved at 19:14:03.879Z, which was the Reply press.
Had the draft been started before the cursor, the thread would have moved and
the reply still not been news. So a reply carries `modified` beside
`created`, and the follow's news rule asks both instants of a reply: news when
either is past the cursor. The line keeps `created` alone, on the skeptic's
point that a line exists to say whether to look. A comment's own rule
is unchanged, for the reason the 2026-10-27 entry gives: a comment edited is
not a comment asked again, and a reply's edit is read as the follow-up it is.
`TestAReplyCarriesWhenItWasLastModified` and
`TestAReplyDraftedBeforeTheCursorAndSentAfterItIsNews`.

**Order and release.** Both ship together, before the list of programs gdoc
may run, which stays an open decision of 2026-11-03.

## 2026-11-05. A task in a note is a checklist item in the document, with a name chip and a date chip.

Nail, 2026-11-05: "how can we create checklist tasks from md file. i suppose i
will write smth [] task 1. it means i expect in google doc task list. think how
can we instruct whom assignee and how we notate date in md files and cli
binary". The case he named: the questions from a PDF go into a note as tasks,
and when he says publish they arrive as a checklist. Then, mid-research: "be
sure you do changes in mcp as well".

**What was measured.** `docs/v2/research/checklist-tasks.md` holds it. The
Docs schema, revision 20261028, has `BULLET_CHECKBOX`, `insertPerson` and
`insertDate`, and no field for a ticked box or for a Docs task. The Tasks API
marks `assignmentInfo` output only. `TestLiveChecklistProbe` put a checklist,
a person chip and a date chip into four throwaway documents, directly and in
SUGGEST mode, and every one landed; in SUGGEST mode each landed as a
suggestion. A checklist level reads with no number and no glyph symbol, which
is how a reader tells it from a bullet. Whether a tick or a Docs task shows in
a read is not measured yet: that needs a person's click on the document
`TestLiveChecklistForHands` kept in the test folder.

**The questions, and his answers.** 1. "Today `- [ ]` shows in the document
as a "☐" character. After this, it is a real box you can tick. The person
shows as a name chip and the date as a date chip. In chat, Claude can also
read these boxes and suggest new ones in a document." 2. "`- [ ] Which bank
holds the account? @anna 2026-11-20`. Here `@anna` means Anna at your own
company address, and a full email also works. The date is year-month-day.
Both go at the end of the line." 3. "A name chip does not notify Anna. The
closest thing to a real assignment is a comment assigned to her, which sends
her an email. When you publish: (A) Anna gets that email, or (B) she only sees
her name in the document, and you press "Assign as a task" yourself where you
want it." 4. "Google cannot tick the box. (A) It shows as an empty box with
the words crossed out, or (B) it stays as today's ☒ character." 5. "Open this
document. Tick the first box, and press "Assign as a task" on the second.
That tells me if gdoc can see ticks when it reads a document back into a
note." The recommendation line: "1 yes, 2 as written, 3 B, 4 A, 5 you do the
clicks when you have a minute. Chat will not get publishing: you still
publish a note from Claude Code." His answer: "ok".

**The notation.** A task is a GFM task list item. At the end of its line, after
the words, it may carry one owner, `@name` or `@name@domain`, and one due date,
`YYYY-MM-DD`, in either order. Tokens anywhere else are words. Two owners, two
dates, a date that is not a day on the calendar, or an owner that is not an
address are refused by name before anything is sent, because a file gdoc half
understands never reaches a document. A bare `@name` takes its domain from the
`domain` setting, and a bare name with no setting is refused with a
sentence naming the setting. The domain is not read from the signed-in
account: that read is a grant `login` and `auth status` alone hold, and a
third caller would be a widening for its own decision. It is not in the house
style either, because no file in this repository carries the firm's domain.

**What lands.** `publish` keeps the docx as it is. After the upload, on the
document the guard's own create made, one more batch turns each task paragraph
into a checklist item, takes the ballot character out, and inserts the person
chip and the date chip where the tokens stood. A done item, `[x]`, lands as an
unticked box with its words struck through, because nothing can tick it. The
read-back counts the checklist items and the chips against the note and says
`verified: false` on any difference. No comment is assigned and nobody is
emailed by a publish. `propose` takes a task list inside a block, and it lands
as one SUGGEST batch with the chips in it, so `withdraw` still takes it back
whole. `read` and `export` print a checklist item as `- [ ] words`, with a
person chip as `@email` and a date chip as `YYYY-MM-DD` at the end, so the
note and the read use one notation. A tick prints as `[x]` only once the hand
test shows the read carries one; until then every item prints unticked and
the reader says so in the envelope.

**The trust guardian's signature.** The guardian vetoed the run on 2026-11-05
until a chip naming an address that is not the signed-in account was measured,
because chat refuses `assignee` for the mail it sends. Measured 2026-11-06 in
MEASURED.md, Nail's answer "No email". The guardian's sentence: "A person chip
writes an address into the body, and was measured on 2026-11-06 to mail and
share with nobody. It is therefore text the card shows, and chat takes it only
as a full address." Its other condition is in the plan: every chip in a
proposed block must carry the block's suggestion id, or the run stops.

**Chat.** `read` and `propose` carry the same notation, and nothing else in
chat changes: chat still has no `publish`. A proposed task that names an owner
shows that owner's address on the card, because a chip names a person.

Serves principle 3, uncertainty never resolves toward the destructive answer:
a notation gdoc half understands is refused rather than guessed, a tick the
binary cannot see is said rather than assumed, and nobody is emailed by a
publish they did not ask for.

## 2026-11-07. Body text is 12pt whatever gdoc is doing: a block's new paragraphs take the house look restyle writes, and a block is at most five kilobytes.

Nail, 2026-11-07, looking at a suggestion gdoc had proposed into a published
document: "interesting that smth text on 11 fronts size not 12 as usually i
expected". Then: "so, i expect then that irrespectivelly which activity i do,
body text must be 12".

**What was wrong.** The house style has two sizes for prose. The Normal style
is 11pt, and body text is 12pt, justified, with 12pt below, written directly
on every paragraph by `build` and by `restyle`. A block proposal stated only
the named style on its new paragraphs and cleared only the five marks the
content can carry, so a new paragraph showed Normal's 11pt, left aligned. In
front of a heading in a document gdoc had not restyled it could take the
heading's face and colour instead. The words kind was never affected: its new
words go inside a paragraph that already has its look.
`docs/backlog/a-block-inherits-the-look-of-what-it-lands-in-front-of.md`, removed
by this change, held the open question: does a block match its neighbours or
the house? This is the answer: the house.

**The rule.** Every new paragraph of a block takes the house look of its named
style, except in a block after the document's last paragraph, which is the look a restyle writes over a paragraph of that style:
body text at the body size, alignment and spacing, a list item with the list
gap and the last one with the body's, and a heading at its own size.
`restyle.BlockLook` is restyle's own `paragraphLook` and `textLook` handed to
propose as a `propose.Look`, so a proposed paragraph and a restyled one
cannot drift apart. propose does not read the house style itself; the command
hands it the look, as it hands the words. The paragraph half goes in the
request that names the style, and the text half after the clearing request
and before the marks, one request per run of neighbouring paragraphs that look
the same. A block after the document's last paragraph takes no look: see what
was measured below.

**What it costs, and the new limit.** The look makes a batch larger. One text
request per paragraph took the worst block MaxContent allowed past the guard's
one-megabyte peek, which `TestALargeBlockStaysUnderThePeek` caught; the text
look is now grouped by neighbours. The review the same day found what that test
could not see, because its look was the same for every style: headings
alternating with body text group nothing, and at eight kilobytes that shape
built 1.35 megabytes. The guard would refuse it with a sentence about a
truncated body, which tells the author nothing. Asked, Nail chose a smaller
limit over keeping eight kilobytes and measuring each batch before it is sent:
"ok 5 then". MaxContent is five kilobytes, about 800 words, and the worst shape
now builds about 840 kilobytes.
`TestTheWorstBlockWithTheHouseLookStaysUnderThePeek` in restyle builds it with
the real house look.

**What was measured, 2026-11-07.** Whether the extra style requests still fold
into one suggestion id is Google's answer, not ours. `TestLiveProposeBlock`
now hands the house look to all three of its blocks and counts their ids across
every suggested key, where it used to count only the last block's. The after
block came back with one id. The replace block came back with two, the second
under `ListPropertiesChanges`, and the same run with no look left the same
second id: it is older than the look, and
`docs/backlog/a-replace-blocks-list-leaves-a-second-suggestion-id.md` holds it.
With those two accepted, all eight body paragraphs they added read 12pt and
justified.

The review found that the test's third block, the one meant to sit after the
document's last paragraph, never did: the setup ended its paragraphs with a
newline, so the document kept an empty last paragraph behind them. With that
fixed, the batch gdoc has sent since M14 left two ids at the end, and with the
look five. Asked, Nail chose "Ship, end stays as today": a block at the end
takes no look, so it is still 11pt and still two ids, and
`docs/backlog/a-block-at-the-end-of-a-document-is-not-one-suggestion.md` holds
both defects. The test counts the replace block and the end block at two ids
each, so a third fails it, and the three withdrawals left the document reading
as it did before.

The pins: `TestBlockBatchWritesTheLookItIsHandedOnEveryNewParagraph`,
`TestTheLookComesBetweenTheClearingAndTheMarks`,
`TestNeighboursThatLookTheSameShareOneTextRequest`,
`TestABlockAtTheEndTakesNoLook`,
`TestNoLookWritesTheBatchItAlwaysWrote`, `TestAListEndsWhereTheListItemsEnd`,
`TestBlockLookIsTheHouseBodyLook`,
`TestTheWorstBlockWithTheHouseLookStaysUnderThePeek` and
`TestProposeWritesTheHouseBodyLookIntoABlock`.

A domain choice with no principle above it: the house style, and Nail made it.

## 2026-11-22. A skill offers to install gdoc when the machine has none, and signs in after.

Nail's decision, taken in chat on the date above: "if gdoc is missing install
from github then auth". The hub is a folder a team syncs, so a colleague has
the skills the moment the folder arrives and may have no binary yet. Until now
a skill on such a machine failed on its first call and said nothing a person
could act on.

**What a skill does now.** It looks for `gdoc` on PATH and then in
`~/.local/bin`, where the release installer writes, because the installer
never edits PATH. Finding none, it says so, asks, and on a yes runs the
release installer with no flag, then `gdoc auth login`, then starts again. On
a no it stops. The five skills say it in the same words.

**What is unchanged.** `gdoc update` still runs when a person types it and
never otherwise. The session runs the installer only where there is no gdoc
to replace, and only after a yes. The binary still comes from a GitHub release
checked against its checksum, and the token still lives beside the config and
never in the hub.

**The alternative, declined for now.** The binary carried in the hub itself,
run in place or installed from there. It moves the source of the binary from a
checked release to whoever can write to the synced folder, and whether a
binary that arrives through the sync client runs at all is not measured.

**Not tested.** No run on a machine without gdoc has been made. The tests
below read the skills' words, not a session following them.

The pins: `TestEverySkillOffersTheInstallWhenGdocIsMissing` and
`TestAMissingGdocStepThatDoesNotAskIsCaught`.

A domain choice with no principle above it: how a colleague gets the binary,
and Nail made it.

## 2026-11-28. Work runs the way Etude's does: Backlog.md, one task in one branch in one PR, and no ralphex, revmux or umputun plugins.

Nail's decision, taken in chat on the date above, in his words (Russian):
"Давай-ка, если мы еще не переехали, переедем как вот в этюде или в
хеликоптере. Возьмем вот этот backlog подход и вот этот подход к разработке.
Вот эти все инпутуновские штуки давай уберем отсюда из GDoc. Переедем
полностью на подход, как мы это делаем в этюде. Мне там нравится." The
"инпутуновские" things are the umputun tools: ralphex, revmux and the cc-thingz
plugins.

**What changed.**

- The work is in Backlog.md under `backlog/`, task ids GD-n, changed with the
  `backlog` CLI. The 51 files of `docs/backlog/` became GD-1 to GD-51, each
  with its old `worth` as a label and its old path in its description. A
  comment in the tree that named one of those files now names its task.
- One task, one branch, one PR. Statuses are To Do, In Progress, To check and
  Done, as in Etude.
- Per task, the Compound Engineering loop. Lessons go to `docs/solutions/`.
- `make milestone`, the `.ralphex/` folder, the `.revmux/` folder, the meter,
  `docs/team/measure.md` and the platform operator seat are gone. The umputun
  plugins are off in `.claude/settings.json`.
- `make release` stays, and its script moved to `scripts/release.sh` with its
  test. It was never ralphex's: it pushes, opens the PR, waits for the checks
  and stops until Nail's go.

**What is unchanged.** The trust guardian and the design reviewer, the decision
entry before the spec, TDD, the go for a release, and every invariant in
`CLAUDE.md`. The plans under `docs/plans/` stay as specs.

**Not carried over.** The run logs ralphex kept under `.ralphex/progress/` were
never in git. They were moved to `~/gdoc-ralphex-archive/` on Nail's machine and
nothing reads them.

A domain choice with no principle above it: how the work is run, and Nail made
it.

## 2026-11-28. Edit mode: on the person's word, `propose --edit` writes words directly and paints them yellow, and `seen` takes the yellow off.

Nail's decision, taken in chat on the date above, in his words (Russian, as
dictated): "В GDoc мне надо добавить возможность, чтобы правки вносились в двух
режимах. Либо suggested mode, как это сделано сейчас, либо прям исправление
напрямую. Для этого потребуется изменение guard, видимо, и каких-то там рулов.
Но давайте поменяем. По умолчанию работает suggested mode. Но если напрямую
сказать, например, live review или изменить документ напрямую, прям явно
сказано, что не в suggested mode, а в режиме редактирования, то меняется
напрямую текст без suggested. Но текст выделяется желтым. И вторая команда: я
должен иметь возможность сказать, все, что пометил желтым в режиме
редактирования, убери выделение. Типа, я окей с ним, я их прочитал, я их
увидел. Там будет много правок, и я не хочу делать на каждом accept
suggestions."

It answers two drafts that waited for him: the yellow door of 2026-11-03 and
the green in-place mode of 2026-11-07
(`docs/v2/research/2026-11-07-in-place/lead-design.md`). It amends principle 3:
a handed-in document may now have its words changed without a suggestion, in
one bounded way.

**The sentence the trust guardian signed.** "A handed-in document may be edited
directly only at LevelEdit, opened by GrantEdit for the one id named on that
command line, for one run. Each batch inserts words and paints exactly what it
inserted the edit yellow, or clears that yellow, over spans the command granted
from its own read at the required revision. Nothing at that level deletes
outside a granted span, touches another segment or tab, retries a moved
revision, or is reached from `gdoc mcp`."

**What the guardian vetoed, and what lifted it.** The first design let the
guard judge the two batches by their shape alone. The guard cannot see a colour
or a paragraph mark, so a clear could have taken every highlight in a document,
and a delete could have crossed a paragraph. The veto was lifted by
`AllowEditSpans`: the command grants the exact spans it found in its own read,
with that read's revision, and the guard refuses any other span and any other
revision. The guardian also asked for the two refusals under "What an edit
refuses" and for the edit level to be judged before any other rule about a
request kind. All of it is built as asked.

**What changed.**

- A fourth write level, `LevelEdit`, with one door, `Policy.GrantEdit`. It
  raises an id that was handed in, for one run. It leaves an id at the full
  level or at the in-place level where it is, and `AllowFile` cannot hand the
  level out.
- At that level a batch is one of two exact grammars, whatever `writeMode`
  would say. An edit is three requests: delete a granted span, insert words at
  its start, paint exactly those words. A clear is `updateTextStyle` requests
  that set the background of granted spans to no colour. Both carry
  `requiredRevisionId` and nothing else in `writeControl`. A suggestion batch
  is refused there too: one run is one mode.
- `gdoc propose <url> --from <file> --edit` writes each words entry directly.
  The flag is on the command line or nowhere: no setting, note or file turns
  it on, and `gdoc mcp` never offers it. It takes no `--md`, because there is
  no suggestion to record.
- `gdoc seen <url>` is the eighteenth command. It clears every body run whose
  background is exactly the edit yellow and reports how many. It takes no
  quote and no range.
- The edit yellow is `#FFF59D`, outside the house palette. The house yellow
  `#FFD500` is a mark the author makes, so `seen` never matches it, and
  `export` brings an edit home as plain words.
- The review skill uses `--edit` only when the person asked for edit mode in
  words, in that session. It says so once, replies in the thread with the old
  words after each edit made from a comment, and never runs `seen` unasked.

**What the code review added, the same day.** Two reviewers read the branch,
Codex and a Claude session that had not written it. A span grant now names its
grammar, so spans `seen` granted carry no edit, and it is spent by the batch it
carries, so a replay is refused. The guard also refuses text Docs would not
store as sent, a private-use character among them, because the paint is
counted in the units sent. Left as it is: `seen` answers `ok: true` with
`verified: false` when its read-back does not hold, where `propose --edit`
answers `ok: false`; and the span grant names no document id, which is
harmless while one policy raises one id.

**What an edit refuses.** A block entry, and a plain deletion, because there
would be nothing to paint. A quote that already carries a background, because
`seen` must never be able to erase a mark somebody made. A quote that is a
link, changes style part way, or stands at a style edge, because Docs gives
inserted text its neighbour's style. Each stays a suggestion.

**Read back.** After an edit the document is read again: the new words stand
where the quote stood, painted, with no suggestion id and the look of the old
words. After a clear: no yellow run is left and the text is the same,
character for character. The docx export is not read: the guardian's skeptic
dropped it, since a direct edit claims nothing about being a suggestion and the
Docs read is already a route the write did not go out on.

**The provenance gate was dropped on purpose.** The 2026-11-07 draft let an
edit only into a document a note records publishing. Nail wants to fix
documents he is handed. The guardian did not veto it: the id comes only from
the positional argument of that command line.

**What is unchanged.** Suggestions are the default. gdoc never accepts,
rejects or deletes anyone else's suggestion. A multi-tab document is refused.
Chat in Claude Desktop proposes and never edits. Identity is never a gate, so
a live review in edit mode acts on a colleague's marked comment as on Nail's.

**Measured**, 2026-11-28, MEASURED.md, "A painted direct edit, a stale
revision, and two ways to clear a highlight".

**Not built.** A plain deletion in edit mode, a block in edit mode, more than
one edit in one batch, and the mirror into the hub note.

The pins: `TestALevelEditBatchMeetsAGrammarWhateverWriteModeSays`,
`TestNothingAtLevelEditPaintsOutsideItsOwnInsertion`,
`TestAnEditDeletesOnlyAGrantedSpan`,
`TestAClearChangesNoCharacterAndTouchesOnlyGrantedSpans`,
`TestAnEditBatchWithoutTheGrantedRevisionIsRefused`,
`TestNoSuggestionKindOrNamedRangeCarriesAtLevelEdit`,
`TestAllowFileCannotOpenTheEditDoor`, `TestGrantEditNeverAdmitsAnUnknownID`,
`TestGrantEditLeavesACreatedDocumentAtFull`, `TestGrantEditRefusesAnInPlaceID`,
`TestTheEditGrantDiesWithThePolicy`, `TestTheEditYellowIsNoHouseColour`,
`TestGrantEditHasTwoCallers`, `TestEditAndSeenAreNeverOfferedInChat`,
`TestEditModeIsOnlyTheFlagOnTheLine`,
`TestAnEditSpanCarryingABackgroundOrStyleEdgeIsRefused`,
`TestAnEditAnswerNamingNoRevisionStopsTheRun`,
`TestSeenClearsOnlyRunsOfExactlyTheEditYellow` and, against real Docs,
`TestLiveEditModeWritesPaintsAndClears`.

Serves principle 3, amended: the reach is still one document named on the
command line, and the write is still bounded by the guard rather than by the
caller.

## 2026-11-28. A quote that stands more than once is placed by the words near it: a words entry may carry `near`.

Nail's report, in chat on the date above (Russian, as dictated): a session
told him to change three table cells by hand, and he asked "А почему мы не
поддерживаем, что ли, редактирование в таблице? Если это API позволяет делать,
ну давай делай задачку". gdoc had refused nothing. The cells read "USDT
Exchange Service Provider" and "Crypto terms", each stands in the document
more than once, and the session did not send them, because a quote that is
not there exactly once is refused. In running text the answer is to quote
more of the sentence. A table cell is its whole paragraph, so there is no
more to quote, and the same holds for a short heading and for a bold term
that opens a paragraph.

**The rule.** A words entry may carry `near`: words that stand in the
document exactly once, as written text. They name a place. The quote is then
looked for in the paragraph that holds those words, and, where that
paragraph does not hold the quote and sits in a table, in the paragraphs of
its table row. The quote must stand exactly once there, or the entry is
refused. Only the quote changes. Without `near` nothing changes: exactly
once in the document.

**What it does not do.** There is no occurrence number and no index in an
entry. A place is still named by text read fresh, so the invariant "a change
names text, never a stored index" holds as written; what moves is the ground
"exactly once" is counted over, from the document to a place the caller
named by words that are themselves there exactly once.

**The read-back.** The second route asks whether the preview still carries
the quote. With a quote that stands elsewhere too, asking the whole tab
would pass on a direct edit, so with `near` it asks the same place: the
preview must hold `near` exactly once and the quote in that paragraph or
row.

**The sentence the trust guardian signed.** "`near` moves the ground that
'exactly once' is counted over, never the rule: it is text found by FindSpan's
own rules at the read's revision, the quote must stand exactly once in its
paragraph or row, crossings counted, and the preview read-back asks that same
place for the quote and for a replacement that contains it."

**Out, for now.** A block's anchors, `annotate`, and the chat tools take no
`near`. Each is its own task when somebody meets it.

Serves principle 3: the write lands on the words the caller chose and
nowhere a guess would put it.

## 2026-11-28. An edit keeps the look of the words it replaces: the insert goes at the span's end, in front of the delete.

Nail's decision, in chat on the date above, after a session sent glossary
headings as suggestions because edit mode refused a bold term beside plain
text. Asked "Разрешить прямой правке сохранять вид слов (жирный остаётся
жирным)?", he answered: "2: да, пусть правка сохраняет вид слов".

**What changes.** The edit batch was delete, insert at the span's start,
paint. Docs gives inserted text the style of the character in front of it, so
the new words took the neighbour's look and every quote at a style edge was
refused. The batch is now insert at the span's end, delete the span, paint.
The character in front of the insert is the last quoted character, so the new
words take the old words' look. Measured the same day, MEASURED.md, "An insert
at the end of the words it replaces takes their look".

**What does not.** The same three request kinds, one granted span, the
revision it was read in, the edit yellow under the mask `backgroundColor`, and
no style field anywhere. A quote that is a link, already carries a highlight,
or changes style part way is still refused. The delete-first order is refused
by the guard: one shape, not two.

**The sentence the trust guardian signed.** "The edit inserts at the granted
span's end and then deletes the span, so the new words take the last quoted
character's look; the guard binds the insert index to that span's end and the
paint to its start, and nothing but the order and that one index changed."

Pins: `TestAnEditInsertsAtTheGrantedSpansEndBeforeItDeletes`,
`TestTheDeleteFirstOrderIsRefused`,
`TestAnEditInsertingAtTheSpanStartIsRefused`,
`TestAnEditPaintingAtTheInsertIndexIsRefused`,
`TestAnEditDeletingItsOwnInsertionIsRefused`,
`TestAnEditAtAStyleEdgeKeepsTheLookOfTheOldWords` and
`TestAnEditSpanCarryingABackgroundALinkOrTwoStylesIsRefused`, which replaces
`TestAnEditSpanCarryingABackgroundOrStyleEdgeIsRefused` of the entry above.

Serves principle 3, amended 2026-11-28: the reach and the bound of the edit
door are what they were.

## 2026-11-28. A replace block over a colleague's comment is proposed, and names the comment.

Nail's decision, in chat on the date above. A session had told him to delete
a heading and five list items by hand, because gdoc refused a replace whose
paragraphs held somebody's comment. Shown the two outcomes, he answered: "3:
да, предлагай удаление как suggestion и называй комментарий".

**The rule.** A replace block whose paragraphs hold a comment's anchor is
proposed as a suggestion like any other, and its result carries
`over_comments`, the ids of every comment anchored in the paragraphs it would
delete. The skill tells the person whose threads those are before they
accept. A replace whose paragraphs hold a pending suggestion is still refused
and still names every id: that would be a suggestion about a suggestion.

**Why it is safe.** A suggestion takes nothing out. The words and the thread
stand until a person accepts, and that person has been told. The binary still
judges nothing: it names the comments and leaves whether they matter to the
reader.

**Not measured.** How the docx witness reads a suggested deletion over an
anchored comment. The three read-backs run as they do for any replace, and
report what they find.

A domain choice under principle 3: nothing is deleted without a person's
accept.

## 2026-11-28. One edit replaces and writes at most 1000 units, where the ceiling was 300.

Nail's decision, in chat on the date above. He asked where the limit of 300
characters on one direct edit came from, and was told: it is gdoc's own number
and not Google's, it was taken from the chat hold of 2026-10-03 on a `propose`
that removes more than 300 characters, and nobody measured it or argued for it
in the edit mode entry above. He answered: "подними потолок до 1000".

**The rule.** One edit deletes at most 1000 UTF-16 code units and inserts at
most 1000. The command refuses a longer quote or a longer replacement before
it reads the document, and the guard refuses the same on the wire.

**What does not move.** The two grammars, the yellow, the two callers of
`GrantEdit` and its absence from `gdoc mcp` are what the edit mode entry made
them. The chat hold on a `propose` that removes more than 300 characters is
another rule about another door, and stays at 300.

**What bounds an edit.** The trust guardian's sentence: "The ceiling is checked
after the granted-span check and adds to it. A delete is bounded by a span the
command found in one paragraph of its own read, at the required revision. An
insert is bounded by the 1000 unit ceiling and the one-paragraph text rule.
Neither can reach a second paragraph, a pending suggestion or content the read
does not index, at any size."

**Why a ceiling stays at all.** A direct edit has no reject button, and the
grant names no size for the insert. The ceiling is the whole bound on how many
words one call can land, and it keeps a mistaken call to part of one paragraph
and not a whole long one.

**Not measured.** That Docs carries a batch of this size as it carries a small
one. Nothing in its documentation sets a limit near it, and the first edit
over 300 units Nail sees land in a real document is the measurement.

The tests: `TestAnEditSpanOverTheCeilingIsRefused` in the guard, and
`TestAnEditIsWordsForWords` in `internal/edit`, each stating 1000
and 1001 as literals.

Serves principle 3, amended 2026-11-28: the door is the same door, and its
ceiling is higher.

## 2026-12-16. Edit mode writes a block directly: whole new paragraphs behind a quoted one, in the house look, painted yellow.

Nail's decision, in chat on the date above. He saw a bullet list added "in
edit mode" to a published document whose items stood further apart than the
list above it, and asked for the same gap. The measurement, backlog task
GD-59: gdoc had not written that list. `propose --edit` took words inside one
paragraph only, so the session wrote the new chapter with the Google Docs
connector, and each new paragraph took the 12pt of the list item it landed
behind, where the house puts 3pt between items. He was asked: "Разрешаешь gdoc
в edit-режиме писать новые абзацы и списки напрямую, жёлтым?" and answered: "Так,
ну я разрешаю, да, эти изменения."

It replaces one line of the edit mode entry of 2026-11-28, "Not built: ... a
block in edit mode", and widens the edit door by a third grammar.

**The rule.** With `--edit`, an entry of the block kind that names `after` is
written directly. Its paragraphs take the look a block suggestion takes, the
one `restyle.BlockLook` hands, so list items carry the house gap between them
and the body gap after the last. Every new character is painted the edit
yellow, no comment is left, and `gdoc seen` takes the yellow off as it does
for words.

**The sentence the trust guardian signed.** "A block edit inserts whole new
paragraphs at one index the command granted from its own read at the required
revision, the start of the paragraph behind a quoted one, as text that ends in
a paragraph mark and carries no control character but the newline, under the
1000 unit ceiling. It takes the bullets off its whole insertion before it
gives any, styles nothing outside that insertion, paints exactly that
insertion the edit yellow as its last request, and deletes nothing. It has the
two callers `GrantEdit` already has, and `gdoc mcp` reaches none of it."

**What the guardian vetoed, and what lifted it.** The first design named
`createParagraphBullets` and no `deleteParagraphBullets`. MEASURED.md, "A block
of new paragraphs, proposed in one SUGGEST batch", holds that new text takes
the list membership of the paragraph it lands in front of, and that a preset
over an inherited list turns the whole list. As a suggestion a person can
reject that. Written directly it would have renumbered the author's list
outside the yellow, where `seen` never finds it. Two rules lifted the veto,
both held by the guard on the wire: the second request takes the bullets off
exactly the insertion, before any are given, and the inserted text ends in a
newline and does not begin with one, so the insertion is whole paragraphs and
never joins the paragraph behind.

**What stays a suggestion.** A replace block, because it deletes whole
paragraphs and this grammar deletes nothing. A block after the document's last
paragraph, whose text opens with a newline. A task list, which nobody has
asked for in edit mode. A block over 1000 units, which goes in as 2 blocks.
A place where the paragraph behind opens with a pending suggestion.

**What does not move.** Suggestions are the default. The two callers of
`GrantEdit`, its absence from `gdoc mcp`, the words grammar, the clear and the
1000 unit ceiling are what the entries of 2026-11-28 made them.

**Not measured.** That a direct insert at the start of a heading leaves the
heading its id, and that the neighbouring list keeps its glyph once the
bullets come off first. `TestLiveEditModeWritesABlock` asks both of a document
it makes itself.

The tests: `TestABlockEditStylesNothingOutsideItsInsertion`,
`TestABlockEditTakesBulletsOffItsWholeInsertionFirst`,
`TestABlockEditEndsInAParagraphMark`, `TestABlockEditCarriesNoTab`,
`TestOnlyThePaintNamesABackground` and `TestABlockEditDeletesNothing` in the
guard, and `TestAnEditIsWordsOrABlockAfter` and
`TestABlockEditIsReadBackPaintedAndSpaced` in `internal/edit`.

Serves principle 3, amended 2026-11-28: the door is the same door, and it
carries whole new paragraphs as well as words.
