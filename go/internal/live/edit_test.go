package live

// The acceptance for edit mode, GD-52 and GD-53: a document somebody handed in
// is edited directly through the edit level, the new words are painted, and
// the clear takes the paint off and leaves the house yellow alone.
//
// Two sessions, because two levels. The first creates the document, so the
// guard holds it at the full level and the setup may write anything. The
// second is handed the id the way a command is, at the suggest level, and
// raised by GrantEdit: every write it makes goes through the edit grammars and
// the span grant, against the real Docs API.

import (
	"context"
	"os"
	"strings"
	"testing"

	"gdoc/internal/docs"
	"gdoc/internal/edit"
	"gdoc/internal/gapi"
	"gdoc/internal/guard"
	"gdoc/internal/house"
	"gdoc/internal/propose"
	"gdoc/internal/restyle"
)

func TestLiveEditModeWritesPaintsAndClears(t *testing.T) {
	if os.Getenv(liveVar) != "1" || os.Getenv(writeVar) != "1" {
		t.Skipf("skipped: set %s=1 and %s=1 to create a document in the Drive test folder and edit it; %s names another folder", liveVar, writeVar, folderVar)
	}
	folder := strings.TrimSpace(os.Getenv(folderVar))
	if folder == "" {
		folder = testFolder
	}
	owner := guard.NewPolicy()
	owner.AllowCreateIn(folder)
	s, err := gapi.Open(owner, nil)
	if err != nil {
		t.Fatalf("the session could not be opened: %v", err)
	}
	ctx := context.Background()

	probeDoc(ctx, t, s, folder, "edit mode acceptance", func(id string) {
		url := "https://docs.googleapis.com/v1/documents/" + id + ":batchUpdate"
		setup := map[string]any{"requests": []map[string]any{
			req("insertText", map[string]any{"location": map[string]any{"index": 1}, "text": "The policy is reviewed annually by the board.\nA house marked word."}),
			req("updateTextStyle", map[string]any{"range": rng(55, 61), "textStyle": map[string]any{"backgroundColor": rgb(1, 213.0/255, 0)}, "fields": "backgroundColor"}),
		}}
		if err := s.PostJSON(ctx, url, setup, nil); err != nil {
			t.Fatalf("the setup write failed: %v", err)
		}

		handed := guard.NewPolicy()
		handed.AllowFile(id, guard.LevelSuggest)
		handed.GrantEdit(id)
		e, err := gapi.Open(handed, nil)
		if err != nil {
			t.Fatalf("the second session could not be opened: %v", err)
		}
		grantFor := func(kind guard.EditKind) edit.Grant {
			return func(revision string, spans []edit.Span) {
				out := make([]guard.Span, 0, len(spans))
				for _, sp := range spans {
					out = append(out, guard.Span{Start: sp.Start, End: sp.End})
				}
				handed.AllowEditSpans(kind, revision, out)
			}
		}

		change := propose.Proposal{Quoted: "reviewed annually", Replacement: "reviewed every six months", Why: "The register says twice a year."}
		res, err := edit.Apply(ctx, e, id, change, nil, "⁘", grantFor(guard.EditWords))
		if err != nil {
			t.Fatalf("the edit was refused: %v", err)
		}
		if !res.Verified {
			t.Errorf("the edit did not verify: %+v", res)
		}

		// A suggestion on the same document must be refused in the process:
		// one run is one mode.
		suggest := map[string]any{
			"requests":     []map[string]any{req("insertText", map[string]any{"location": map[string]any{"index": 1}, "text": "x"})},
			"writeControl": map[string]any{"writeMode": "SUGGEST"},
		}
		if err := e.PostJSON(ctx, url, suggest, nil); err == nil {
			t.Error("a SUGGEST batch on a document at the edit level went out")
		}

		cleared, err := edit.Clear(ctx, e, id, grantFor(guard.EditClear))
		if err != nil {
			t.Fatalf("the clear was refused: %v", err)
		}
		if cleared.Cleared != 1 || !cleared.Verified {
			t.Errorf("the clear reports %+v, want one passage cleared and verified", cleared)
		}

		after, err := docs.Fetch(ctx, s, id)
		if err != nil {
			t.Fatalf("the last read failed: %v", err)
		}
		var text strings.Builder
		house := 0
		for _, r := range blockRunsOf(after) {
			text.WriteString(r.Text)
			if r.Background == "#FFD500" {
				house++
			}
			if strings.EqualFold(r.Background, edit.Yellow) {
				t.Errorf("the run %q still carries the edit yellow", r.Text)
			}
		}
		if want := "The policy is reviewed every six months by the board.\nA house marked word.\n"; text.String() != want {
			t.Errorf("the document reads %q, want %q", text.String(), want)
		}
		if house != 1 {
			t.Errorf("the house yellow is on %d runs after the clear, want 1: the clear must leave the author's mark alone", house)
		}
	})
}

// TestLiveEditModeWritesABlock is the acceptance for GD-59 and the two things
// the decision of 2026-12-16 left unmeasured: whole paragraphs written
// directly in front of an author's list leave that list its glyph, and in
// front of a heading leave the heading its words, its style and its id. The
// new items carry the house gaps, which is what the task is about.
func TestLiveEditModeWritesABlock(t *testing.T) {
	if os.Getenv(liveVar) != "1" || os.Getenv(writeVar) != "1" {
		t.Skipf("skipped: set %s=1 and %s=1 to create a document in the Drive test folder and write blocks into it; %s names another folder", liveVar, writeVar, folderVar)
	}
	folder := strings.TrimSpace(os.Getenv(folderVar))
	if folder == "" {
		folder = testFolder
	}
	cfg, err := house.Load()
	if err != nil {
		t.Fatal(err)
	}
	look := restyle.BlockLook(cfg)
	owner := guard.NewPolicy()
	owner.AllowCreateIn(folder)
	s, err := gapi.Open(owner, nil)
	if err != nil {
		t.Fatalf("the session could not be opened: %v", err)
	}
	ctx := context.Background()

	probeDoc(ctx, t, s, folder, "edit mode block acceptance", func(id string) {
		url := "https://docs.googleapis.com/v1/documents/" + id + ":batchUpdate"
		// "Intro paragraph.\n" is [1,18), the two old items [18,44), the
		// heading [44,54).
		setup := map[string]any{"requests": []map[string]any{
			req("insertText", map[string]any{"location": map[string]any{"index": 1}, "text": "Intro paragraph.\nOld item one\nOld item two\nA heading\nLast words."}),
			req("createParagraphBullets", map[string]any{"range": rng(18, 44), "bulletPreset": "BULLET_DISC_CIRCLE_SQUARE"}),
			req("updateParagraphStyle", map[string]any{"range": rng(44, 54), "paragraphStyle": map[string]any{"namedStyleType": "HEADING_1"}, "fields": "namedStyleType"}),
		}}
		if err := s.PostJSON(ctx, url, setup, nil); err != nil {
			t.Fatalf("the setup write failed: %v", err)
		}
		before, err := docs.Fetch(ctx, s, id)
		if err != nil {
			t.Fatalf("the first read failed: %v", err)
		}
		was := paragraphsByText(before)
		if was["Old item one"] == nil || was["Old item one"].Bullet == nil || was["A heading"] == nil || was["A heading"].HeadingID == "" {
			t.Fatalf("the setup did not make a disc list and a heading with an id")
		}

		handed := guard.NewPolicy()
		handed.AllowFile(id, guard.LevelSuggest)
		handed.GrantEdit(id)
		e, err := gapi.Open(handed, nil)
		if err != nil {
			t.Fatalf("the second session could not be opened: %v", err)
		}
		grantFor := func(kind guard.EditKind) edit.Grant {
			return func(revision string, spans []edit.Span) {
				out := make([]guard.Span, 0, len(spans))
				for _, sp := range spans {
					out = append(out, guard.Span{Start: sp.Start, End: sp.End})
				}
				handed.AllowEditSpans(kind, revision, out)
			}
		}

		// A numbered block in front of the author's disc list, and a disc
		// block with a plain paragraph in front of the author's heading.
		blocks := []propose.Proposal{
			{Kind: propose.KindBlock, After: "Intro paragraph.", Content: "1. New first\n2. New second", Why: "Two steps."},
			{Kind: propose.KindBlock, After: "Old item two", Content: "A new paragraph.\n\n- New disc one\n- New disc two", Why: "Two more."},
			// One disc item between the author's two: it is in front of a
			// list item, so it is not the last of a list.
			{Kind: propose.KindBlock, After: "Old item one", Content: "- Between the old", Why: "One more."},
		}
		for _, b := range blocks {
			res, err := edit.ApplyBlock(ctx, e, id, b, nil, look, "⁘", grantFor(guard.EditBlock))
			if err != nil {
				t.Fatalf("the block after %q was refused: %v", b.After, err)
			}
			if !res.Verified {
				t.Errorf("the block after %q did not verify: %+v", b.After, res)
			}
		}

		after, err := docs.Fetch(ctx, s, id)
		if err != nil {
			t.Fatalf("the read after the blocks failed: %v", err)
		}
		now := paragraphsByText(after)
		for _, old := range []string{"Old item one", "Old item two"} {
			p := now[old]
			if p == nil || p.Bullet == nil || p.Bullet.Ordered || p.Bullet.ListID != was[old].Bullet.ListID {
				t.Errorf("the author's item %q must keep its disc and its list, got %+v", old, p)
			}
		}
		if h := now["A heading"]; h == nil || h.Style != "HEADING_1" || h.HeadingID != was["A heading"].HeadingID {
			t.Errorf("the author's heading must keep its style and its id %q, got %+v", was["A heading"].HeadingID, h)
		}
		if p := now["Intro paragraph."]; p == nil || p.Bullet != nil {
			t.Errorf("the paragraph the first block follows must stay a plain paragraph, got %+v", p)
		}
		for text, want := range map[string]struct {
			bullet, ordered bool
			below           float64
		}{
			"New first": {true, true, 3},
			// In front of the author's disc item, so not the last of a run of
			// list items: the house counts a numbered list straight in front
			// of a bulleted one as one run.
			"New second":       {true, true, 3},
			"A new paragraph.": {false, false, 12},
			"New disc one":     {true, false, 3},
			"New disc two":     {true, false, 12},
			"Between the old":  {true, false, 3},
		} {
			p := now[text]
			if p == nil {
				t.Errorf("the new paragraph %q is not in the document", text)
				continue
			}
			if (p.Bullet != nil) != want.bullet || (p.Bullet != nil && p.Bullet.Ordered != want.ordered) {
				t.Errorf("%q: list marker %+v, want bullet %v ordered %v", text, p.Bullet, want.bullet, want.ordered)
			}
			if p.SpaceBelowPt != want.below {
				t.Errorf("%q has %gpt below it, want %g: 3pt between items and 12pt after the last is the house list", text, p.SpaceBelowPt, want.below)
			}
			joined := p.Bullet != nil && p.Bullet.ListID == was["Old item one"].Bullet.ListID
			if text == "Between the old" {
				t.Logf("  the disc item written between the author's disc items joined their list: %v", joined)
			} else if joined {
				t.Errorf("%q joined the author's list, and it is no neighbour of the same kind", text)
			}
		}

		cleared, err := edit.Clear(ctx, e, id, grantFor(guard.EditClear))
		if err != nil {
			t.Fatalf("the clear was refused: %v", err)
		}
		if cleared.Left != 0 || !cleared.Verified {
			t.Errorf("the clear reports %+v, want nothing left and verified", cleared)
		}
	})
}

// paragraphsByText is a document's body paragraphs by their words, without
// the paragraph mark.
func paragraphsByText(d *docs.Document) map[string]*docs.Paragraph {
	out := map[string]*docs.Paragraph{}
	for _, b := range d.Tabs[0].Body {
		if b.Paragraph == nil {
			continue
		}
		var text strings.Builder
		for _, r := range b.Paragraph.Runs {
			text.WriteString(r.Text)
		}
		out[strings.TrimSuffix(text.String(), "\n")] = b.Paragraph
	}
	return out
}
