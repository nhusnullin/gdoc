package propose

import (
	"encoding/json"
	"strings"
	"testing"

	"gdoc/internal/docs"
	"gdoc/internal/docsreq"
)

func directKinds(t *testing.T, reqs []any) []string {
	t.Helper()
	var out []string
	for _, r := range reqs {
		for k := range r.(map[string]any) {
			out = append(out, k)
		}
	}
	return out
}

func TestDirectBlockTakesTheBulletsOffBeforeItGivesAny(t *testing.T) {
	content, err := ParseContent("Intro.\n\n- One\n- Two\n\n1. First", "")
	if err != nil {
		t.Fatal(err)
	}
	reqs, text, err := DirectBlock(Placement{Tab: "t.0", Insert: 40}, content, nil)
	if err != nil {
		t.Fatal(err)
	}
	if text != "Intro.\nOne\nTwo\nFirst\n" {
		t.Fatalf("the text is whole paragraphs, each with its own mark, got %q", text)
	}
	kinds := directKinds(t, reqs)
	if kinds[0] != "insertText" || kinds[1] != "deleteParagraphBullets" {
		t.Fatalf("the insert, then the bullets off, got %v", kinds)
	}
	raw, _ := json.Marshal(reqs[1])
	if string(raw) != `{"deleteParagraphBullets":{"range":{"endIndex":61,"startIndex":40}}}` {
		t.Errorf("the bullets come off exactly the insertion, [40,61), got %s", raw)
	}
	gives, offs := 0, 0
	for i, k := range kinds {
		switch k {
		case "createParagraphBullets":
			gives++
			if i < 2 {
				t.Error("no list is given before the bullets come off")
			}
		case "deleteParagraphBullets":
			offs++
		case "deleteContentRange", "insertComment", "insertPerson", "insertDate":
			t.Errorf("a direct block carries no %s", k)
		}
	}
	if gives != 2 || offs != 1 {
		t.Errorf("a disc stretch and a numbered one are two lists given, after one removal: %d given, %d removed", gives, offs)
	}
	all, _ := json.Marshal(reqs)
	if strings.Contains(string(all), "SUGGEST") || strings.Contains(string(all), "backgroundColor") {
		t.Errorf("the caller adds the paint and the revision, and nothing here names a write mode or a background: %s", all)
	}
}

// A block whose last item goes in front of a list item is not the last of
// that list, so it takes the gap between items. Told it was the last, a new
// item in the middle of a list would stand 12pt above the next one.
func TestADirectBlockInFrontOfAListItemIsNotTheLastOfItsList(t *testing.T) {
	content, err := ParseContent("- One\n- Two", "")
	if err != nil {
		t.Fatal(err)
	}
	asked := func(place Placement) []bool {
		var lasts []bool
		look := func(style string, bulleted, lastInList bool) (*docsreq.Fields, *docsreq.Fields) {
			lasts = append(lasts, lastInList)
			return nil, nil
		}
		if _, _, err := DirectBlock(place, content, look); err != nil {
			t.Fatal(err)
		}
		return lasts[:2]
	}
	if got := asked(Placement{Insert: 9}); got[0] || !got[1] {
		t.Errorf("in front of a plain paragraph the second item is the last of its list, got %v", got)
	}
	if got := asked(Placement{Insert: 9, BehindIsListItem: true}); got[0] || got[1] {
		t.Errorf("in front of a list item neither new item is the last of the list, got %v", got)
	}
}

func TestDirectBlockRefusesAReplaceTheEndAndATask(t *testing.T) {
	plain, _ := ParseContent("More.", "")
	task, err := ParseContent("- [ ] ask the board", "")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		place   Placement
		content []Para
	}{
		"a replace":                {Placement{Insert: 5, Delete: docs.Range{Tab: "t.0", Start: 5, End: 9}}, plain},
		"after the last paragraph": {Placement{Insert: 5, AtEnd: true}, plain},
		"a task list":              {Placement{Insert: 5}, task},
	}
	for name, tc := range cases {
		if _, _, err := DirectBlock(tc.place, tc.content, nil); err == nil || !strings.Contains(err.Error(), "suggestion") {
			t.Errorf("%s must be refused and sent to a suggestion, got %v", name, err)
		}
	}
}
