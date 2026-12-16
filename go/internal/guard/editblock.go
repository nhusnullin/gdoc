package guard

import (
	"encoding/json"
	"strings"
	"unicode/utf16"
)

// This file holds the third grammar of the edit level: a block, whole new
// paragraphs written directly at one granted index and painted the edit
// yellow. Nail's decision of 2026-12-16, DECISIONS.md. doc.go, "The third
// grammar: a block", holds why each rule is what it is.

// blockPresets is every list a block edit may give its paragraphs: the disc
// list and the numbered one, which are the two a block suggestion writes. The
// checkbox preset is left out, because a task list stays a suggestion.
var blockPresets = map[string]bool{
	"BULLET_DISC_CIRCLE_SQUARE":    true,
	"NUMBERED_DECIMAL_ALPHA_ROMAN": true,
}

// judgeBlock holds the block grammar. The batch is, in order: one insertText
// at the granted index, one deleteParagraphBullets over exactly what it
// inserted, any number of styling requests whose ranges lie inside the
// insertion, and the paint over exactly the insertion, last.
//
// The guard sees the index and the text, so it holds every range itself by
// arithmetic on the units sent. What it cannot see is that the index is the
// start of a paragraph, which is the grant's word, as a span is the grant's
// word for an edit.
func judgeBlock(reqs []map[string]json.RawMessage, granted *editGrant) error {
	if len(reqs) < 3 {
		return refuse("a block edit is at least three requests, the insertText, the deleteParagraphBullets over it and the paint, and this batch carries %d", len(reqs))
	}
	ins, ok := exactObject(asObject(reqs[0]["insertText"]), "location", "text")
	if !ok {
		return refuse("the first request of a block edit is an insertText carrying location and text and nothing else")
	}
	loc, ok := exactObject(asObject(ins["location"]), "index")
	if !ok {
		return refuse("the location of a block edit's insertText carries exactly index; a segment or a tab is not named there")
	}
	at, ok := exactIndex(loc["index"])
	if !ok || !granted.spans[Span{Start: at, End: at}] {
		return refuse("a block edit inserts at the one index this run read and granted, and this one inserts elsewhere")
	}
	var text string
	if json.Unmarshal(ins["text"], &text) != nil || text == "" {
		return refuse("a block edit inserts paragraphs, and this one inserts nothing")
	}
	// Whole paragraphs and nothing else. Text with no final newline joins the
	// paragraph behind, whose mark would then sit inside the last new
	// paragraph and take its style. Text that opens with one hands the mark
	// of the paragraph in front to the block.
	if !strings.HasSuffix(text, "\n") || strings.HasPrefix(text, "\n") {
		return refuse("a block edit inserts whole paragraphs: its text ends in a newline and does not begin with one")
	}
	for _, r := range text {
		if (r < 0x20 && r != '\n') || r == 0x7F || r == 0x2028 || r == 0x2029 {
			return refuse("a block edit's text carries U+%04X, and the newline is the only control character a block carries", r)
		}
		if notStoredAsSent(r) {
			return refuse("a block edit's text carries U+%04X, which Docs may not store as sent, so the paint could not be held to the insertion", r)
		}
	}
	units := len(utf16.Encode([]rune(text)))
	if units > editCeiling {
		return refuse("the block edit inserts %d units, and one edit inserts at most %d", units, editCeiling)
	}
	whole := Span{Start: at, End: at + units}

	// The bullets come off the whole insertion before any are given. New text
	// takes the list of the paragraph it lands in front of, and a preset over
	// an inherited list turns that whole list, the author's items with it.
	off, ok := exactObject(asObject(reqs[1]["deleteParagraphBullets"]), "range")
	if !ok {
		return refuse("the second request of a block edit is a deleteParagraphBullets carrying range and nothing else")
	}
	if span, ok := exactSpan(off["range"]); !ok || span != whole {
		return refuse("a block edit takes the bullets off exactly what it inserted, [%d,%d), before it gives any", whole.Start, whole.End)
	}

	// Where a paragraph of the insertion may start or end, as an index: the
	// insertion's own start, and one past every newline in it.
	edges := map[int]bool{at: true}
	unit := at
	for _, r := range text {
		unit += len(utf16.Encode([]rune{r}))
		if r == '\n' {
			edges[unit] = true
		}
	}
	listed := at
	for _, req := range reqs[2 : len(reqs)-1] {
		span, isList, err := judgeBlockStyle(req, whole)
		if err != nil {
			return err
		}
		if !isList {
			continue
		}
		// Each paragraph is given a list once. A preset that matches the list
		// in front joins it, and a second preset over that paragraph would
		// then turn the author's whole list, outside the paint. So the lists
		// come in rising order over whole paragraphs and never overlap.
		if !edges[span.Start] || !edges[span.End] {
			return refuse("a block edit gives a list to whole paragraphs, and [%d,%d) begins or ends inside one", span.Start, span.End)
		}
		if span.Start < listed {
			return refuse("a block edit gives each paragraph a list once, in order, and [%d,%d) names a paragraph an earlier request listed", span.Start, span.End)
		}
		listed = span.End
	}

	style, ok := exactObject(asObject(reqs[len(reqs)-1]["updateTextStyle"]), "range", "textStyle", "fields")
	if !ok {
		return refuse("the last request of a block edit is the paint: an updateTextStyle carrying range, textStyle and fields and nothing else")
	}
	if painted, ok := exactSpan(style["range"]); !ok || painted != whole {
		return refuse("a block edit paints exactly what it inserted, [%d,%d), and this one paints another range", whole.Start, whole.End)
	}
	if !isBackgroundMask(style["fields"]) {
		return refuse("a block edit's paint names backgroundColor in fields and nothing else")
	}
	ts, ok := exactObject(asObject(style["textStyle"]), "backgroundColor")
	if !ok || !isEditYellow(ts["backgroundColor"]) {
		return refuse("a block edit paints its paragraphs %s and sets nothing else", EditYellow)
	}
	return nil
}

// judgeBlockStyle is one request between the bullets coming off and the
// paint: a paragraph style, a text style or a list given, over a range that
// lies wholly inside the insertion. No mask names a background, so the paint
// is the one request that decides the colour. The bullets come off once, in
// the second request, and not again here. It returns the range, and whether
// the request gives a list.
func judgeBlockStyle(req map[string]json.RawMessage, whole Span) (Span, bool, error) {
	var raw json.RawMessage
	var kind string
	for k, v := range req {
		kind, raw = k, v
	}
	var body map[string]json.RawMessage
	var ok bool
	switch kind {
	case "updateParagraphStyle":
		if body, ok = exactObject(asObject(raw), "range", "paragraphStyle", "fields"); !ok {
			return Span{}, false, refuse("an updateParagraphStyle in a block edit carries range, paragraphStyle and fields and nothing else")
		}
		if asObject(body["paragraphStyle"]) == nil || !isBlockMask(body["fields"], "shading") {
			return Span{}, false, refuse("an updateParagraphStyle in a block edit names the fields it sets, and neither * nor a shading")
		}
	case "updateTextStyle":
		if body, ok = exactObject(asObject(raw), "range", "textStyle", "fields"); !ok {
			return Span{}, false, refuse("an updateTextStyle in a block edit carries range, textStyle and fields and nothing else")
		}
		if asObject(body["textStyle"]) == nil || !isBlockMask(body["fields"], "backgroundColor") {
			return Span{}, false, refuse("an updateTextStyle in a block edit names the fields it sets, and neither * nor backgroundColor: the paint is the one request that names a background")
		}
	case "createParagraphBullets":
		if body, ok = exactObject(asObject(raw), "range", "bulletPreset"); !ok {
			return Span{}, false, refuse("a createParagraphBullets in a block edit carries range and bulletPreset and nothing else")
		}
		var preset string
		if json.Unmarshal(body["bulletPreset"], &preset) != nil || !blockPresets[preset] {
			return Span{}, false, refuse("a block edit gives its paragraphs the disc list or the numbered one, and this preset is neither")
		}
	default:
		return Span{}, false, refuse("between the bullets coming off and the paint a block edit carries updateParagraphStyle, updateTextStyle and createParagraphBullets, and this request is %q", kind)
	}
	span, ok := exactSpan(body["range"])
	if !ok {
		return Span{}, false, refuse("a range in a block edit carries exactly startIndex and endIndex, as whole numbers; a segment or a tab is not named there")
	}
	if span.Start < whole.Start || span.End > whole.End {
		return Span{}, false, refuse("a block edit styles nothing outside what it inserted, [%d,%d), and this %s names [%d,%d)", whole.Start, whole.End, kind, span.Start, span.End)
	}
	return span, kind == "createParagraphBullets", nil
}

// isBlockMask reads a field mask and says whether it names at least one
// field, each spelled in letters and dots, and none of them the banned one.
// `*` is not a field name, so it is refused with everything else that is not:
// it would reset the background the paint is about to set, and every field
// the request did not state.
func isBlockMask(raw json.RawMessage, banned string) bool {
	var mask string
	if json.Unmarshal(raw, &mask) != nil || mask == "" {
		return false
	}
	for _, name := range strings.Split(mask, ",") {
		if name == "" || strings.Contains(name, banned) {
			return false
		}
		for _, c := range name {
			if !(c >= 'a' && c <= 'z') && !(c >= 'A' && c <= 'Z') && c != '.' {
				return false
			}
		}
	}
	return true
}
