// This file is a block written directly: whole new paragraphs behind a quoted
// one, in the look a block suggestion takes, painted the edit yellow. Nail's
// decision of 2026-12-16, DECISIONS.md. doc.go, "A block: whole paragraphs
// behind a quoted one", holds the rules and the test that pins each.

package edit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gdoc/internal/docs"
	"gdoc/internal/docsreq"
	"gdoc/internal/propose"
)

// checkBlock is the shape rule for a block edit, answered from the entry
// alone: it goes after a paragraph, it holds no task list, and what it would
// insert is at most MaxUnits.
func checkBlock(p propose.Proposal, mark string) error {
	if err := p.Check(mark); err != nil {
		return err
	}
	if p.After == "" {
		return errors.New("a block that replaces paragraphs deletes them, and a direct edit deletes nothing; propose this one as a suggestion in a run without --edit")
	}
	content, err := propose.ParseContent(p.Content, p.Domain)
	if err != nil {
		return err
	}
	// The place is not known yet and the text does not depend on it, so the
	// size and the task refusal are asked of the block laid out at any index.
	_, text, err := propose.DirectBlock(propose.Placement{Insert: 1}, content, nil)
	if err != nil {
		return err
	}
	if n := docsreq.Len(text); n > MaxUnits {
		return fmt.Errorf("the block is %d units long with its paragraph marks, and one edit writes at most %d; split it into 2 blocks, or propose it as a suggestion", n, MaxUnits)
	}
	return nil
}

// ApplyBlock writes one block directly: read, place, check the ground, grant
// the one index, write once, read back. held is a read the caller already
// has, which must have just come back; nil reads.
//
// It fails only before the write. After the batch has gone out the paragraphs
// exist, and everything from there is reported rather than raised.
func ApplyBlock(ctx context.Context, s Session, docID string, p propose.Proposal, held *docs.Document, look propose.Look, mark string, grant Grant) (Result, error) {
	out := Result{After: p.After, Content: p.Content}
	if p.Kind != propose.KindBlock {
		return out, fmt.Errorf("this entry is not a block, and ApplyBlock writes blocks")
	}
	if err := checkBlock(p, mark); err != nil {
		return out, err
	}
	content, err := propose.ParseContent(p.Content, p.Domain)
	if err != nil {
		return out, err
	}
	d, err := readOneTab(ctx, s, docID, held)
	if err != nil {
		return out, err
	}
	if d.RevisionID == "" {
		return out, errors.New("the read named no revision, and an edit is sent only against the revision its place was read in")
	}
	place, err := propose.PlaceAfter(d, p.After, content)
	if err != nil {
		return out, err
	}
	reqs, text, err := propose.DirectBlock(place, content, look)
	if err != nil {
		return out, err
	}
	if err := blockGround(d, place.Insert); err != nil {
		return out, err
	}
	grant(d.RevisionID, []Span{{Start: place.Insert, End: place.Insert}})
	if err := post(ctx, s, docID, BlockBatch(reqs, place.Insert, text, d.RevisionID), &out.Outcome, &out.Warnings); err != nil {
		return out, err
	}

	after, err := docs.Fetch(ctx, s, docID)
	if err != nil {
		out.Warnings = append(out.Warnings, fmt.Sprintf("the document could not be read back, so the edit could not be confirmed: %v", err))
		return out, nil
	}
	var why []string
	out.Checks, why = readBackBlock(after, place.Insert, content, look, place.BehindIsListItem)
	out.Warnings = append(out.Warnings, why...)
	out.Verified = out.Checks.all()
	return out, nil
}

// BlockBatch is the whole write for a block: the requests DirectBlock built,
// then the paint over exactly what they inserted, sent against the revision
// the place was read in. The paint is last because the guard's grammar says
// so, and because a request after it could otherwise take the colour off.
func BlockBatch(reqs []any, at int, text, revision string) []byte {
	colour, _ := docsreq.Color(Yellow)
	all := append(append([]any{}, reqs...), map[string]any{"updateTextStyle": map[string]any{
		"range":     map[string]any{"startIndex": at, "endIndex": at + docsreq.Len(text)},
		"textStyle": map[string]any{"backgroundColor": colour},
		"fields":    "backgroundColor",
	}})
	raw, _ := json.Marshal(map[string]any{
		"requests":     all,
		"writeControl": map[string]any{"requiredRevisionId": revision},
	})
	return raw
}

// blockGround refuses a place where a pending suggestion stands on either
// side of the insert: the paragraph the block follows, or the one it goes in
// front of. Direct text set against a suggested insertion is not measured,
// and the block would sit inside somebody's proposal.
func blockGround(d *docs.Document, at int) error {
	for _, p := range allParagraphs(d.Tabs[0].Body) {
		if p.EndIndex != at && p.StartIndex != at {
			continue
		}
		for _, run := range p.Runs {
			if len(run.InsertionIDs) > 0 || len(run.DeletionIDs) > 0 {
				return errors.New("a pending suggestion stands in the paragraph the block follows or in the one behind it, and a direct edit is not written into somebody's proposal. Propose this one as a suggestion, or settle that suggestion first")
			}
		}
	}
	return nil
}

// readBackBlock is the three facts about a block edit, read out of the
// document as it stands after the write: every new paragraph stands where it
// was written and is not pending, every character of it carries the edit
// yellow, its paragraph mark included, and each paragraph has the named
// style, the list membership and the space below it that it was written with.
func readBackBlock(d *docs.Document, at int, content []propose.Para, look propose.Look, continues bool) (Checks, []string) {
	var c Checks
	if len(d.Tabs) != 1 {
		return c, []string{"the read-back holds more than one tab, so the block could not be found"}
	}
	byStart := map[int]*docs.Paragraph{}
	for _, p := range allParagraphs(d.Tabs[0].Body) {
		byStart[p.StartIndex] = p
	}
	words, painted, sameLook := true, true, true
	var warns []string
	for i, want := range content {
		text := want.Text() + "\n"
		got := byStart[at]
		at += docsreq.Len(text)
		if got == nil || got.EndIndex != at || paragraphText(got) != text || pending(got) {
			words = false
			warns = append(warns, fmt.Sprintf("the read-back does not carry the new paragraph %q where it was written, or carries it as a pending suggestion", want.Text()))
			break
		}
		painted = painted && len(got.Runs) > 0
		for _, run := range got.Runs {
			painted = painted && strings.EqualFold(run.Background, Yellow)
		}
		bulleted := want.List != propose.NotAList
		last := propose.LastInList(content, i, continues)
		if why := lookHolds(got, want, bulleted, last, look); why != "" {
			sameLook = false
			warns = append(warns, why)
		}
	}
	c.Words = words
	if !words {
		return c, warns
	}
	c.Painted = painted
	if !painted {
		warns = append(warns, "the new paragraphs are in the document and the edit yellow is not on every character of them, so gdoc seen may not find them")
	}
	c.Look = sameLook
	return c, warns
}

// lookHolds says in words what about one new paragraph is not as it was
// written, or nothing. The space below is asked only where the look stated
// one, and it is the gap between list items that this exists for: a list
// whose every item carries the body gap is the list GD-59 measured.
func lookHolds(got *docs.Paragraph, want propose.Para, bulleted, last bool, look propose.Look) string {
	if got.Style != want.Style {
		return fmt.Sprintf("the new paragraph %q came back as %s where %s was written; look at it in the document", want.Text(), got.Style, want.Style)
	}
	if (got.Bullet != nil) != bulleted {
		return fmt.Sprintf("the new paragraph %q came back with a list marker it was not written with, or without the one it was; look at it in the document", want.Text())
	}
	if look == nil {
		return ""
	}
	para, _ := look(want.Style, bulleted, last)
	if para == nil {
		return ""
	}
	below, stated := para.Set["spaceBelow"].(map[string]any)
	if !stated {
		return ""
	}
	if pt, _ := below["magnitude"].(float64); got.SpaceBelowPt != pt {
		return fmt.Sprintf("the new paragraph %q has %gpt below it where %gpt was written, so the list is not spaced as the house spaces one; look at it in the document", want.Text(), got.SpaceBelowPt, pt)
	}
	return ""
}

func paragraphText(p *docs.Paragraph) string {
	var b strings.Builder
	for _, run := range p.Runs {
		b.WriteString(run.Text)
	}
	return b.String()
}

func pending(p *docs.Paragraph) bool {
	for _, run := range p.Runs {
		if len(run.InsertionIDs) > 0 || len(run.DeletionIDs) > 0 {
			return true
		}
	}
	return false
}

// allParagraphs is every paragraph of a body, tables walked into.
func allParagraphs(bs []docs.Block) []*docs.Paragraph {
	var out []*docs.Paragraph
	for _, b := range bs {
		if b.Paragraph != nil {
			out = append(out, b.Paragraph)
			continue
		}
		if b.Table == nil {
			continue
		}
		for _, row := range b.Table.Rows {
			for _, cell := range row {
				out = append(out, allParagraphs(cell.Blocks)...)
			}
		}
	}
	return out
}
