// This file is a block written directly, under `propose --edit`: the same
// paragraphs in the same look as a block proposal, with no comment, no chip
// and no delete. internal/edit holds the rules of that write and sends it, and
// internal/guard holds the grammar the batch must meet.

package propose

import (
	"errors"

	"gdoc/internal/docsreq"
)

// DirectBlock is the requests that write a block's paragraphs directly at
// place, and the text they insert. The caller adds the paint and the revision.
//
// The order is the guard's grammar (DECISIONS.md, 2026-12-16): the insert, the
// bullets taken off the whole insertion, the look, and the lists given last.
// The bullets come off first because new text takes the list of the paragraph
// it lands in front of, and a preset over an inherited list turns that whole
// list (MEASURED.md, "A block of new paragraphs, proposed in one SUGGEST
// batch"). In a suggestion a person can reject that. Written directly it would
// change the author's list outside the paint. Off the list first, the new
// items make a list of their own, and a plain paragraph is left with no bullet,
// which is what plainStretches does for a proposal.
//
// It refuses what a direct write has no shape for: a replace, which deletes
// paragraphs; a place after the document's last paragraph, whose text opens
// with a newline; and a task list, whose chips are units no run holds.
// TestDirectBlockTakesTheBulletsOffBeforeItGivesAny and
// TestDirectBlockRefusesAReplaceTheEndAndATask are the pins.
func DirectBlock(place Placement, content []Para, look Look) ([]any, string, error) {
	switch {
	case place.Replaces():
		return nil, "", errors.New("a block that replaces paragraphs deletes them, and a direct edit deletes nothing; propose this one as a suggestion")
	case place.AtEnd:
		return nil, "", errors.New("the block goes after the document's last paragraph, and a direct edit writes whole paragraphs in front of one; propose this one as a suggestion, or quote a paragraph with a paragraph behind it")
	}
	for _, p := range content {
		if p.List == TaskList {
			return nil, "", errors.New("the block holds a task list, and a direct edit writes no checkbox and no chip; propose this one as a suggestion")
		}
	}
	l := layOutBlock(place, content)
	reqs := []any{
		map[string]any{"insertText": map[string]any{
			"location": map[string]any{"index": place.Insert},
			"text":     l.Text,
		}},
		docsreq.DeleteBullets(place.Insert, place.Insert+utf16Len(l.Text)),
	}
	reqs = append(reqs, styleRequests(l, place, content, look, place.BehindIsListItem)...)
	for _, s := range listStretches(content) {
		reqs = append(reqs, map[string]any{"createParagraphBullets": map[string]any{
			"range":        spanOf(l.Paras[s.from].Start, l.Paras[s.to].End),
			"bulletPreset": bulletPresets[content[s.from].List],
		}})
	}
	return reqs, l.Text, nil
}
