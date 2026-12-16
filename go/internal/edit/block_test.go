package edit

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gdoc/internal/docsreq"
	"gdoc/internal/propose"
)

// para is one paragraph of a test document as the Docs API writes it: its
// runs, its named style, the space below it and whether it is a list item.
type para struct {
	runs       []piece
	style      string
	spaceBelow float64
	bullet     bool
}

// styled is a one-tab Docs answer built of whole paragraphs, indexed from 1.
func styled(revision string, paragraphs ...para) []byte {
	at := 1
	var out []string
	for _, p := range paragraphs {
		start := at
		var els []string
		for _, r := range p.runs {
			style := r.style
			if style == "" {
				style = "{}"
			}
			end := at + len([]rune(r.text))
			els = append(els, fmt.Sprintf(`{"startIndex":%d,"endIndex":%d,"textRun":{"content":%q,"textStyle":%s}}`, at, end, r.text, style))
			at = end
		}
		named := p.style
		if named == "" {
			named = "NORMAL_TEXT"
		}
		bullet := ""
		if p.bullet {
			bullet = `,"bullet":{"listId":"kix.list.1"}`
		}
		out = append(out, fmt.Sprintf(`{"startIndex":%d,"endIndex":%d,"paragraph":{"elements":[%s],"paragraphStyle":{"namedStyleType":%q,"spaceBelow":{"magnitude":%g,"unit":"PT"}}%s}}`,
			start, at, strings.Join(els, ","), named, p.spaceBelow, bullet))
	}
	return []byte(`{"documentId":"DOC1","revisionId":"` + revision + `","tabs":[{"tabProperties":{"tabId":"t.0"},"documentTab":{"body":{"content":[` + strings.Join(out, ",") + `]}}}]}`)
}

func yellow(text string) []piece { return []piece{{text, yellowJS}} }

// houseGaps is the look the tests hand: 3pt under a list item, 12pt under the
// last one and under body text. The values are literals, as the house states
// them, and the read-back is asked about exactly these.
func houseGaps(style string, bulleted, lastInList bool) (*docsreq.Fields, *docsreq.Fields) {
	f := docsreq.NewFields()
	if bulleted && !lastInList {
		f.Put("spaceBelow", docsreq.Points(3))
	} else {
		f.Put("spaceBelow", docsreq.Points(12))
	}
	return f, nil
}

var (
	// "Intro words.\n" is [1,14) and "The end.\n" starts at 14, so a block
	// after the intro goes in at 14.
	blockBefore = styled("REV1",
		para{runs: []piece{{"Intro words.\n", ""}}, spaceBelow: 12},
		para{runs: []piece{{"The end.\n", ""}}, spaceBelow: 12})
	blockAfter = styled("REV2",
		para{runs: []piece{{"Intro words.\n", ""}}, spaceBelow: 12},
		para{runs: yellow("One\n"), spaceBelow: 3, bullet: true},
		para{runs: yellow("Two\n"), spaceBelow: 12, bullet: true},
		para{runs: []piece{{"The end.\n", ""}}, spaceBelow: 12})
	list = propose.Proposal{Kind: propose.KindBlock, After: "Intro words.", Content: "- One\n- Two", Why: "Two more."}
)

func kinds(t *testing.T, raw json.RawMessage) ([]string, []map[string]json.RawMessage) {
	t.Helper()
	var body struct {
		Requests     []map[string]json.RawMessage `json:"requests"`
		WriteControl map[string]string            `json:"writeControl"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if len(body.WriteControl) != 1 || body.WriteControl["requiredRevisionId"] != "REV1" {
		t.Errorf("a block edit is sent against the revision it read and names no write mode: %v", body.WriteControl)
	}
	var out []string
	for _, r := range body.Requests {
		for k := range r {
			out = append(out, k)
		}
	}
	return out, body.Requests
}

func TestApplyBlockGrantsOneIndexAndWritesWholeParagraphs(t *testing.T) {
	s := &fakeSession{reads: [][]byte{blockBefore, blockAfter}}
	var grants []granted
	res, err := ApplyBlock(context.Background(), s, testDocID, list, nil, houseGaps, mark, recorder(&grants))
	if err != nil {
		t.Fatalf("ApplyBlock: %v", err)
	}
	if len(grants) != 1 || grants[0].revision != "REV1" || len(grants[0].spans) != 1 || grants[0].spans[0] != (Span{Start: 14, End: 14}) {
		t.Fatalf("a block edit grants the one index it read, 14 at REV1, got %+v", grants)
	}
	posts := s.posts()
	if len(posts) != 1 {
		t.Fatalf("one block edit is one write, and %d went out", len(posts))
	}
	got, reqs := kinds(t, posts[0].body)
	if len(got) < 4 || got[0] != "insertText" || got[1] != "deleteParagraphBullets" || got[len(got)-1] != "updateTextStyle" {
		t.Fatalf("the batch is the insert, the bullets off, the look and the paint last, got %v", got)
	}
	for _, k := range got {
		if k == "deleteContentRange" || k == "insertComment" {
			t.Errorf("a block edit deletes nothing and leaves no comment, and the batch carries %s", k)
		}
	}
	if string(reqs[0]["insertText"]) != `{"location":{"index":14},"text":"One\nTwo\n"}` {
		t.Errorf("the insert = %s", reqs[0]["insertText"])
	}
	if string(reqs[1]["deleteParagraphBullets"]) != `{"range":{"endIndex":22,"startIndex":14}}` {
		t.Errorf("the bullets come off exactly the insertion, [14,22), got %s", reqs[1]["deleteParagraphBullets"])
	}
	paint := string(reqs[len(reqs)-1]["updateTextStyle"])
	if !strings.Contains(paint, `"range":{"endIndex":22,"startIndex":14}`) || !strings.Contains(paint, `"fields":"backgroundColor"`) {
		t.Errorf("the paint covers exactly the insertion, got %s", paint)
	}
	body := string(posts[0].body)
	if !strings.Contains(body, `"spaceBelow":{"magnitude":3,"unit":"PT"}`) || !strings.Contains(body, `"spaceBelow":{"magnitude":12,"unit":"PT"}`) {
		t.Errorf("the first item takes the item gap and the last the body gap: %s", body)
	}
	if !res.Verified || !res.Checks.Words || !res.Checks.Painted || !res.Checks.Look {
		t.Errorf("the block landed as written, painted and spaced, and the result says %+v %v", res.Checks, res.Warnings)
	}
}

func TestABlockEditIsReadBackPaintedAndSpaced(t *testing.T) {
	cases := map[string]struct {
		after []byte
		wrong func(Checks) bool
	}{
		"every item with the body gap, which is the list GD-59 measured": {
			after: styled("REV2",
				para{runs: []piece{{"Intro words.\n", ""}}, spaceBelow: 12},
				para{runs: yellow("One\n"), spaceBelow: 12, bullet: true},
				para{runs: yellow("Two\n"), spaceBelow: 12, bullet: true},
				para{runs: []piece{{"The end.\n", ""}}, spaceBelow: 12}),
			wrong: func(c Checks) bool { return c.Words && c.Painted && !c.Look },
		},
		"an item that is no list item": {
			after: styled("REV2",
				para{runs: []piece{{"Intro words.\n", ""}}, spaceBelow: 12},
				para{runs: yellow("One\n"), spaceBelow: 3},
				para{runs: yellow("Two\n"), spaceBelow: 12, bullet: true},
				para{runs: []piece{{"The end.\n", ""}}, spaceBelow: 12}),
			wrong: func(c Checks) bool { return c.Words && c.Painted && !c.Look },
		},
		"a paragraph mark left unpainted": {
			after: styled("REV2",
				para{runs: []piece{{"Intro words.\n", ""}}, spaceBelow: 12},
				para{runs: []piece{{"One", yellowJS}, {"\n", ""}}, spaceBelow: 3, bullet: true},
				para{runs: yellow("Two\n"), spaceBelow: 12, bullet: true},
				para{runs: []piece{{"The end.\n", ""}}, spaceBelow: 12}),
			wrong: func(c Checks) bool { return c.Words && !c.Painted },
		},
		"the second item unpainted": {
			after: styled("REV2",
				para{runs: []piece{{"Intro words.\n", ""}}, spaceBelow: 12},
				para{runs: yellow("One\n"), spaceBelow: 3, bullet: true},
				para{runs: []piece{{"Two\n", ""}}, spaceBelow: 12, bullet: true},
				para{runs: []piece{{"The end.\n", ""}}, spaceBelow: 12}),
			wrong: func(c Checks) bool { return c.Words && !c.Painted },
		},
		"the block not there at all": {
			after: blockBefore,
			wrong: func(c Checks) bool { return !c.Words },
		},
	}
	for name, tc := range cases {
		s := &fakeSession{reads: [][]byte{blockBefore, tc.after}}
		var grants []granted
		res, err := ApplyBlock(context.Background(), s, testDocID, list, nil, houseGaps, mark, recorder(&grants))
		if err != nil {
			t.Fatalf("%s: the write happened, so nothing is raised: %v", name, err)
		}
		if res.Verified || !tc.wrong(res.Checks) || len(res.Warnings) == 0 {
			t.Errorf("%s: must be reported and not verified, got %+v %v", name, res.Checks, res.Warnings)
		}
	}
}

func TestABlockEditRefusesAPlaceItCannotWriteWholeParagraphsAt(t *testing.T) {
	pendingBehind := []byte(strings.Replace(string(blockBefore),
		`"textRun":{"content":"The end.\n"`, `"textRun":{"suggestedInsertionIds":["suggest.a"],"content":"The end.\n"`, 1))
	cases := map[string]struct {
		doc []byte
		p   propose.Proposal
	}{
		"after the document's last paragraph": {blockBefore, propose.Proposal{Kind: propose.KindBlock, After: "The end.", Content: "More.", Why: "More."}},
		"in front of a pending suggestion":    {pendingBehind, list},
	}
	for name, tc := range cases {
		s := &fakeSession{reads: [][]byte{tc.doc}}
		var grants []granted
		_, err := ApplyBlock(context.Background(), s, testDocID, tc.p, nil, houseGaps, mark, recorder(&grants))
		if err == nil || !strings.Contains(err.Error(), "suggestion") {
			t.Errorf("%s: must be refused and sent to a suggestion, got %v", name, err)
		}
		if len(grants) != 0 || len(s.posts()) != 0 {
			t.Errorf("%s: nothing is granted and nothing is sent, got %d grants and %d writes", name, len(grants), len(s.posts()))
		}
	}
}

// A new item written between two items of a list is read back with the gap
// between items, 3pt, and not with the 12pt that ends a list.
func TestABlockInTheMiddleOfAListTakesTheItemGap(t *testing.T) {
	before := styled("REV1",
		para{runs: []piece{{"Old one\n", ""}}, spaceBelow: 3, bullet: true},
		para{runs: []piece{{"Old two\n", ""}}, spaceBelow: 12, bullet: true},
		para{runs: []piece{{"The end.\n", ""}}, spaceBelow: 12})
	after := styled("REV2",
		para{runs: []piece{{"Old one\n", ""}}, spaceBelow: 3, bullet: true},
		para{runs: yellow("Between\n"), spaceBelow: 3, bullet: true},
		para{runs: []piece{{"Old two\n", ""}}, spaceBelow: 12, bullet: true},
		para{runs: []piece{{"The end.\n", ""}}, spaceBelow: 12})
	s := &fakeSession{reads: [][]byte{before, after}}
	var grants []granted
	item := propose.Proposal{Kind: propose.KindBlock, After: "Old one", Content: "- Between", Why: "One more."}
	res, err := ApplyBlock(context.Background(), s, testDocID, item, nil, houseGaps, mark, recorder(&grants))
	if err != nil {
		t.Fatal(err)
	}
	body := string(s.posts()[0].body)
	if !strings.Contains(body, `"spaceBelow":{"magnitude":3,"unit":"PT"}`) || strings.Contains(body, `"spaceBelow":{"magnitude":12,"unit":"PT"}`) {
		t.Errorf("an item in front of a list item is written with the item gap, 3pt: %s", body)
	}
	if !res.Verified {
		t.Errorf("the item came back with 3pt below it, as written, and the result says %+v %v", res.Checks, res.Warnings)
	}
}
