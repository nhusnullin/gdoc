package guard

// This file holds the third grammar of the edit level: a block, which is whole
// new paragraphs written directly behind a quoted one and painted yellow.
//
// Nail's decision of 2026-12-16, DECISIONS.md. The grammar is bounded by one
// index the command granted out of its own read and by the units the batch
// itself inserts, so every test here is written as an attack first.

import (
	"fmt"
	"strings"
	"testing"
)

// blockText is two new paragraphs, 8 units, so the insertion is [20,28).
const blockText = "One\nTwo\n"

// editingBlock returns the policy of one block edit: DOC1 raised to the edit
// level and granted the index 20 at REV1.
func editingBlock(t *testing.T) *Policy {
	t.Helper()
	p := NewPolicy()
	p.AllowFile("DOC1", LevelSuggest)
	p.GrantEdit("DOC1")
	p.AllowEditSpans(EditBlock, editRevision, []Span{{Start: 20, End: 20}})
	return p
}

func blockInsert(at int, text string) string {
	return fmt.Sprintf(`{"insertText":{"location":{"index":%d},"text":%q}}`, at, text)
}

func bulletsOff(start, end int) string {
	return fmt.Sprintf(`{"deleteParagraphBullets":{"range":{"startIndex":%d,"endIndex":%d}}}`, start, end)
}

func paraStyle(start, end int, fields string) string {
	return fmt.Sprintf(`{"updateParagraphStyle":{"range":{"startIndex":%d,"endIndex":%d},"paragraphStyle":{"namedStyleType":"NORMAL_TEXT"},"fields":%q}}`, start, end, fields)
}

func textStyle(start, end int, style, fields string) string {
	return fmt.Sprintf(`{"updateTextStyle":{"range":{"startIndex":%d,"endIndex":%d},"textStyle":%s,"fields":%q}}`, start, end, style, fields)
}

func bulletsOn(start, end int, preset string) string {
	return fmt.Sprintf(`{"createParagraphBullets":{"range":{"startIndex":%d,"endIndex":%d},"bulletPreset":%q}}`, start, end, preset)
}

func paint(start, end int) string {
	return textStyle(start, end, `{"backgroundColor":`+editYellowJSON+`}`, "backgroundColor")
}

func blockBatch(revision string, reqs ...string) []byte {
	return []byte(`{"requests":[` + strings.Join(reqs, ",") + `],"writeControl":{"requiredRevisionId":"` + revision + `"}}`)
}

// goodBlock is the whole of a block edit: the insert, the bullets off the
// insertion, the styling inside it, the bullets on, and the paint last.
func goodBlock() []byte {
	return blockBatch(editRevision,
		blockInsert(20, blockText),
		bulletsOff(20, 28),
		paraStyle(20, 24, "namedStyleType"),
		paraStyle(24, 28, "namedStyleType"),
		textStyle(20, 28, `{}`, "bold,italic,underline,strikethrough,link"),
		bulletsOn(20, 28, "BULLET_DISC_CIRCLE_SQUARE"),
		paint(20, 28))
}

func TestAGrantedBlockEditIsCarried(t *testing.T) {
	carried(t, editingBlock(t), goodBlock())
}

func TestABlockEditInsertsAtTheGrantedIndex(t *testing.T) {
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(21, blockText), bulletsOff(21, 29), paint(21, 29)),
		"a block inserted at an index the run did not grant")
	refusedEdit(t, editingBlock(t), blockBatch("REV2",
		blockInsert(20, blockText), bulletsOff(20, 28), paint(20, 28)),
		"a block sent against another revision")
}

func TestABlockEditEndsInAParagraphMark(t *testing.T) {
	for _, text := range []string{"One\nTwo", "\nOne\nTwo", "\nOne\n", "", "\n"} {
		units := len(text)
		refusedEdit(t, editingBlock(t), blockBatch(editRevision,
			blockInsert(20, text), bulletsOff(20, 20+units), paint(20, 20+units)),
			fmt.Sprintf("a block whose text is %q, which is not whole paragraphs", text))
	}
}

func TestABlockEditCarriesNoTab(t *testing.T) {
	for _, text := range []string{"\tOne\n", "One\r\n", "One\vTwo\n", "One\u2028Two\n", "One\uFEFF\n", "One\uE000\n"} {
		units := len([]rune(text))
		refusedEdit(t, editingBlock(t), blockBatch(editRevision,
			blockInsert(20, text), bulletsOff(20, 20+units), paint(20, 20+units)),
			fmt.Sprintf("a block whose text is %q", text))
	}
}

func TestABlockEditOverTheCeilingIsRefused(t *testing.T) {
	at := strings.Repeat("a", 999) + "\n"
	carried(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, at), bulletsOff(20, 1020), paint(20, 1020)))
	over := strings.Repeat("a", 1000) + "\n"
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, over), bulletsOff(20, 1021), paint(20, 1021)),
		"a block of 1001 units")
}

func TestABlockEditTakesBulletsOffItsWholeInsertionFirst(t *testing.T) {
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, blockText),
		bulletsOn(20, 28, "BULLET_DISC_CIRCLE_SQUARE"),
		paint(20, 28)),
		"a block that gives bullets before it takes the inherited ones off")
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, blockText),
		bulletsOff(20, 24),
		bulletsOn(20, 28, "BULLET_DISC_CIRCLE_SQUARE"),
		paint(20, 28)),
		"a block that takes the bullets off only part of its insertion")
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, blockText),
		bulletsOff(20, 29),
		paint(20, 28)),
		"a block that takes the bullets off a paragraph it did not insert")
}

// A second list given over a paragraph an earlier request already listed is
// how a batch would reach the author's list after the bullets came off: the
// first preset, matching the list in front, joins it, and the second turns
// the whole of it. So each paragraph is given a list once, in rising order,
// over whole paragraphs, and no bullets come off again in between.
func TestABlockEditGivesEachParagraphOneList(t *testing.T) {
	twice := map[string][]string{
		"the same range twice": {
			bulletsOn(20, 28, "BULLET_DISC_CIRCLE_SQUARE"), bulletsOn(20, 28, "NUMBERED_DECIMAL_ALPHA_ROMAN")},
		"a second list over the first paragraph again": {
			bulletsOn(20, 28, "BULLET_DISC_CIRCLE_SQUARE"), bulletsOn(20, 24, "NUMBERED_DECIMAL_ALPHA_ROMAN")},
		"lists out of order": {
			bulletsOn(24, 28, "BULLET_DISC_CIRCLE_SQUARE"), bulletsOn(20, 24, "NUMBERED_DECIMAL_ALPHA_ROMAN")},
		"a range that ends inside a paragraph, and the rest of it listed again": {
			bulletsOn(20, 22, "BULLET_DISC_CIRCLE_SQUARE"), bulletsOn(22, 28, "NUMBERED_DECIMAL_ALPHA_ROMAN")},
		"a range that starts inside a paragraph": {
			bulletsOn(21, 28, "BULLET_DISC_CIRCLE_SQUARE")},
		"bullets taken off again in between": {
			bulletsOn(20, 24, "BULLET_DISC_CIRCLE_SQUARE"), bulletsOff(20, 24), bulletsOn(24, 28, "NUMBERED_DECIMAL_ALPHA_ROMAN")},
	}
	for why, mid := range twice {
		reqs := append([]string{blockInsert(20, blockText), bulletsOff(20, 28)}, mid...)
		refusedEdit(t, editingBlock(t), blockBatch(editRevision, append(reqs, paint(20, 28))...), why)
	}
	carried(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, blockText), bulletsOff(20, 28),
		bulletsOn(20, 24, "BULLET_DISC_CIRCLE_SQUARE"), bulletsOn(24, 28, "NUMBERED_DECIMAL_ALPHA_ROMAN"),
		paint(20, 28)))
}

func TestABlockEditStylesNothingOutsideItsInsertion(t *testing.T) {
	outside := map[string]string{
		"a paragraph style before the insertion":  paraStyle(19, 24, "namedStyleType"),
		"a paragraph style past the insertion":    paraStyle(24, 29, "namedStyleType"),
		"a text style past the insertion":         textStyle(20, 29, `{}`, "bold"),
		"bullets given past the insertion":        bulletsOn(20, 29, "BULLET_DISC_CIRCLE_SQUARE"),
		"bullets taken off before the insertion":  bulletsOff(19, 28),
		"an empty range":                          textStyle(24, 24, `{}`, "bold"),
		"a range naming a tab":                    `{"updateTextStyle":{"range":{"startIndex":20,"endIndex":28,"tabId":"t.1"},"textStyle":{},"fields":"bold"}}`,
		"a range naming a segment":                `{"updateParagraphStyle":{"range":{"startIndex":20,"endIndex":28,"segmentId":"kix.h1"},"paragraphStyle":{},"fields":"alignment"}}`,
		"a bullet preset outside the closed list": bulletsOn(20, 28, "BULLET_CHECKBOX"),
	}
	for why, req := range outside {
		refusedEdit(t, editingBlock(t), blockBatch(editRevision,
			blockInsert(20, blockText), bulletsOff(20, 28), req, paint(20, 28)), why)
	}
}

func TestOnlyThePaintNamesABackground(t *testing.T) {
	for _, fields := range []string{"backgroundColor", "bold,backgroundColor", "*", "bold, backgroundColor", "backgroundColor.color", ""} {
		refusedEdit(t, editingBlock(t), blockBatch(editRevision,
			blockInsert(20, blockText), bulletsOff(20, 28),
			textStyle(20, 28, `{}`, fields), paint(20, 28)),
			fmt.Sprintf("a text style in a block whose mask is %q", fields))
	}
	for _, fields := range []string{"*", "shading", "shading.backgroundColor", ""} {
		refusedEdit(t, editingBlock(t), blockBatch(editRevision,
			blockInsert(20, blockText), bulletsOff(20, 28),
			paraStyle(20, 28, fields), paint(20, 28)),
			fmt.Sprintf("a paragraph style in a block whose mask is %q", fields))
	}
	// The paint itself is exactly the insertion, exactly the yellow, and last.
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, blockText), bulletsOff(20, 28), paint(20, 27)),
		"a paint that leaves part of the insertion unpainted")
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, blockText), bulletsOff(20, 28), paint(19, 28)),
		"a paint that reaches a character the batch did not insert")
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, blockText), bulletsOff(20, 28)),
		"a block with no paint")
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, blockText), bulletsOff(20, 28), paint(20, 28),
		textStyle(20, 28, `{}`, "bold")),
		"a block whose paint is not its last request")
	refusedEdit(t, editingBlock(t), blockBatch(editRevision,
		blockInsert(20, blockText), bulletsOff(20, 28),
		textStyle(20, 28, `{"backgroundColor":{}}`, "backgroundColor")),
		"a block whose last request clears a background where it should paint")
}

func TestABlockEditDeletesNothing(t *testing.T) {
	foreign := map[string]string{
		"a delete":         `{"deleteContentRange":{"range":{"startIndex":20,"endIndex":24}}}`,
		"a second insert":  blockInsert(20, "More\n"),
		"a comment":        `{"insertComment":{"range":{"startIndex":20,"endIndex":23},"content":"why"}}`,
		"a person chip":    `{"insertPerson":{"location":{"index":23},"personProperties":{"email":"a@example.com"}}}`,
		"a date chip":      `{"insertDate":{"location":{"index":23},"dateElementProperties":{"timestamp":"2026-12-16T00:00:00Z"}}}`,
		"a named range":    `{"createNamedRange":{"name":"x","range":{"startIndex":20,"endIndex":28}}}`,
		"a rejection":      `{"rejectSuggestion":{"suggestionId":"suggest.abc"}}`,
		"a table":          `{"insertTable":{"rows":1,"columns":1,"location":{"index":20}}}`,
		"a document style": `{"updateDocumentStyle":{"documentStyle":{},"fields":"marginTop"}}`,
	}
	for why, req := range foreign {
		refusedEdit(t, editingBlock(t), blockBatch(editRevision,
			blockInsert(20, blockText), bulletsOff(20, 28), req, paint(20, 28)), why+" inside a block edit")
	}
	refusedEdit(t, editingBlock(t), []byte(`{"requests":[`+blockInsert(20, blockText)+`,`+bulletsOff(20, 28)+`,`+paint(20, 28)+
		`],"writeControl":{"requiredRevisionId":"REV1","writeMode":"SUGGEST"}}`),
		"a block edit that names a write mode")
}

func TestABlockGrantIsForOneGrammarAndOneBatch(t *testing.T) {
	refusedEdit(t, editingBlock(t), editBatch(editRevision, 20, 20, "new words", 20, 29, editYellowJSON),
		"a words batch under a block grant")
	refusedEdit(t, editingBlock(t), clearBatch(editRevision, Span{Start: 20, End: 28}),
		"a clear under a block grant")
	refusedEdit(t, editing(t), blockBatch(editRevision,
		blockInsert(14, blockText), bulletsOff(14, 22), paint(14, 22)),
		"a block batch under a words grant")
	p := NewPolicy()
	p.AllowFile("DOC1", LevelSuggest)
	p.GrantEdit("DOC1")
	p.AllowEditSpans(EditClear, editRevision, []Span{{Start: 20, End: 28}})
	refusedEdit(t, p, goodBlock(), "a block batch under a clear grant")

	spent := editingBlock(t)
	carried(t, spent, goodBlock())
	refusedEdit(t, spent, goodBlock(), "the same block batch judged a second time")
}

func TestAnUnreadableBlockGrantOpensNothing(t *testing.T) {
	for why, spans := range map[string][]Span{
		"no index":                   nil,
		"two indexes":                {{Start: 20, End: 20}, {Start: 30, End: 30}},
		"a span where an index goes": {{Start: 20, End: 28}},
		"an index before the body":   {{Start: 0, End: 0}},
	} {
		p := editingBlock(t)
		p.AllowEditSpans(EditBlock, editRevision, spans)
		refusedEdit(t, p, goodBlock(), "a block batch after a grant naming "+why)
	}
}
