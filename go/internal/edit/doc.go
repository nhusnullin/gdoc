// Package edit is a change written directly into a handed-in document, with
// its new words painted yellow, and the yellow taken off again.
//
// Nail's decision of 2026-11-28, DECISIONS.md: suggestions stay the default,
// and a request that says edit mode in words changes the text directly. The
// yellow is how he finds what changed, and `gdoc seen` is how he says he has
// read it. This comment holds the rules, the reason for each, and the test
// that pins it.
//
// # Two shapes: words for words, and a block after a paragraph
//
// An edit of the words kind is a quote found exactly once, replaced by words
// that are not empty. A plain deletion has no shape here, because there would
// be nothing to paint and so nothing to find afterwards. An edit of the block
// kind adds whole paragraphs behind a quoted one, and the section below holds
// its rules. TestAnEditIsWordsOrABlockAfter is the pin.
//
// # A block: whole paragraphs behind a quoted one
//
// Nail's decision of 2026-12-16, DECISIONS.md. A new list had no route in
// edit mode, so a session wrote one around gdoc with another tool, and every
// item took the 12pt of the paragraph it landed behind where the house puts
// 3pt between items (GD-59). So a block that names after is written directly:
// propose.DirectBlock builds the same paragraphs in the same look a block
// suggestion takes, with the bullets taken off the whole insertion first, and
// BlockBatch adds the paint over exactly the insertion, last.
// TestApplyBlockGrantsOneIndexAndWritesWholeParagraphs is the pin.
//
// A block whose last item goes in front of a list item is not the last of a
// list, so it takes the gap between items: a new item between 2 old ones
// reads as one of them. TestABlockInTheMiddleOfAListTakesTheItemGap is the
// pin. What a block cannot do is the other end. An item added behind the
// author's last item leaves that old item the 12pt it had, because a block
// styles nothing outside its own insertion: backlog task GD-60.
//
// A replace block is refused and stays a suggestion, because it deletes whole
// paragraphs and a direct edit deletes nothing. So are a block after the
// document's last paragraph, whose text would open with a newline, a task
// list, and a block over MaxUnits with its paragraph marks counted. A place
// where the paragraph in front or the one behind holds a pending suggestion
// is refused too: direct text set against somebody's proposal is not
// measured. TestAnEditIsWordsOrABlockAfter and
// TestABlockEditRefusesAPlaceItCannotWriteWholeParagraphsAt are the pins.
//
// The read-back asks three things of every new paragraph. It stands where it
// was written and is not pending. Every character of it carries the edit
// yellow, its paragraph mark included. It has the named style, the list
// membership and the space below it that the look stated. The last is the
// gap between list items, which is what this shape exists to get right: a
// list whose items came back with the body gap is reported, not passed.
// TestABlockEditIsReadBackPaintedAndSpaced is the pin.
//
// # The words an edit replaces have one look, and the new words keep it
//
// The quoted words must carry no background, no link and one look. A quote
// that changes style part way is refused, because nobody can say which of the
// new words is bold. A quote that already carries a colour may be the
// author's own mark, which the clear must never be able to erase.
// TestAnEditSpanCarryingABackgroundALinkOrTwoStylesIsRefused is the pin.
//
// What stands beside the quote is not asked, since Nail's yes of 2026-11-28
// to an edit keeping the look of the words it replaces. Docs gives inserted
// text the style of the character in front of it (MEASURED.md, 2026-11-28),
// so Batch inserts at the quote's end, while the old words still stand, and
// then deletes them. A bold term that opens a paragraph stays bold, and plain
// words beside a bold or linked neighbour stay plain. The read-back's look
// check is what says it held, and new words that came back as a link fail it.
// TestBatchInsertsAtTheEndDeletesAndPaintsExactlyTheInsertion and
// TestAnEditAtAStyleEdgeKeepsTheLookOfTheOldWords are the pins.
//
// # The guard holds the span, and the revision
//
// Apply reads the document, finds its span, and hands exactly that span and
// that read's revision to the caller's grant before it writes. The guard then
// refuses a batch that deletes anything else or names another revision, and
// Docs refuses a batch whose revision the document has moved past. Nothing is
// retried: a moved document is a new read and a new judgement, which is the
// caller's. TestApplyGrantsExactlyTheSpanItRead and
// TestAnEditAnswerNamingNoRevisionStopsTheRun are the pins.
//
// # The read-back
//
// The document is read again after the write. The new words must stand where
// the quote stood, painted the edit yellow, carrying no suggestion id and the
// look the old words had. Verified false is reported and not raised, because
// the write happened. The read is a GET and the write a batchUpdate, so the
// read-back is a route the write did not go out on.
// TestAnEditIsReadBackPaintedAndNotPending is the pin.
//
// # The clear
//
// Painted is every body run whose background is exactly the edit yellow and
// which is not pending. Clear grants those spans, sets their background to no
// colour in one batch, and reads back that none is left and that the text is
// the same, character for character. A run of any other colour, the house
// yellow mark included, is not in the list and so is not in the batch.
// TestSeenClearsOnlyRunsOfExactlyTheEditYellow and
// TestAClearThatChangedAWordIsNotVerified are the pins.
package edit
