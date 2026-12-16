// The command table: every command gdoc answers, described once.
//
// Nothing else in this package lists a command or a flag. The dispatcher walks
// this table, the usage line is joined from it, and the parser each command is
// handed is built from the flags its entry names. A new command cannot answer a
// caller without being here, and a flag cannot be taken without being written
// down beside the sentence that says what it is for.

package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"gdoc/internal/emit"
	"gdoc/internal/tasks"
)

// kind is what a flag's value is, and it has two readers. Help prints the
// placeholder for it, and the parser learns from it whether the flag carries a
// value at all. One field, so the two cannot drift apart.
type kind int

const (
	kindNone kind = iota
	kindFile
	kindFolderID
	kindCursor
	kindDuration
	// kindText is words rather than a name for something somewhere. The parser
	// takes the value as it was typed, spaces and quotes included, and the
	// command uses it as it stands, so nothing on this machine and nothing in
	// Drive is looked up for it. The text case in
	// TestEveryFlagIsReadTheWayItsKindSays holds the reading, and
	// TestATextFlagIsOpaqueToBothScripts holds what Tab offers after it, which
	// is nothing.
	kindText
)

// placeholder is the value as a reader sees it, or the empty string for a flag
// that takes none.
func (k kind) placeholder() string {
	switch k {
	case kindFile:
		return "<file>"
	case kindFolderID:
		return "<folder id>"
	case kindCursor:
		return "<cursor>"
	case kindDuration:
		return "<duration>"
	case kindText:
		return "<text>"
	}
	return ""
}

// need is how a flag stands in the call. Help prints the difference, and it is
// not decoration: a usage line that shows an optional flag as required teaches
// a call nobody has a value for, and one that runs two alternatives together
// teaches a call the binary refuses. The table is the only place that knows,
// the way it is the only place that knows the flag exists.
type need int

const (
	// needOptional is the quiet one, and it is the zero value because most
	// flags are. A flag marked wrong in either direction fails
	// TestEveryRequiredFlagIsOneTheCommandRefusesToRunWithout.
	needOptional need = iota
	needRequired
	needEither
)

// word is how the need reaches a skill, spelled rather than numbered, because
// a number in the object would have to be looked up somewhere.
func (n need) word() string {
	switch n {
	case needRequired:
		return "required"
	case needEither:
		return "either"
	}
	return "optional"
}

// flag is one flag of one command: what a caller types, what it carries, how it
// stands in the call, and one sentence saying what it is for.
type flag struct {
	name    string
	value   kind
	need    need
	summary string
}

// jsonFlag is help's one flag, and it is named here because two readers take
// it: the parser, from the table entry below, and helpWords, which takes it off
// the line before looking for a command. A literal in both places could drift
// into a flag only one of them answers to.
const jsonFlag = "--json"

// briefFlag is help's second flag, the setup call of every skill: the mark in
// effect and the release notice, with the table left out. It is named here
// because two readers take it, the parser from the table entry below and
// cmdHelp, which answers a different object under it.
const briefFlag = "--brief"

// markTopic is the one word `gdoc help` answers that names no command. The
// seven authoring marks are a thing a colleague asks the binary about, and
// they belong to no command: build and publish write them, export reads them
// back, and the palette is house.yaml's. It is named here because three
// readers take it: cmdHelp, which branches on it before the table is walked,
// and both completion scripts, which offer it after the word help.
const markTopic = "marks"

// The four flags every command takes, and the one spelling each has. They are
// named here because three readers take them: takeSettings, which lifts them
// off the line before any command's parser sees it, the help, which lists
// them under their own heading, and both completion scripts, which offer them
// after any command. One of the four is experimental, so only the first of
// those three readers meets it.
//
// domainFlag is tasks.DomainFlag, so the flag a person types and the flag a
// refusal about a bare owner names are one word.
const (
	configFlag   = "--config"
	markFlag     = "--mark"
	presenceFlag = "--presence"
	domainFlag   = tasks.DomainFlag
)

// settingFlag is a flag that belongs to no command, with the one bit a
// command's flag cannot carry: whether it is experimental.
//
// An experimental flag is in this table with its sentence, and in no screen
// and no script. It is not hidden: `gdoc help --json` carries it where it is
// in effect, which is the one place a caller that is already using it looks.
// What it buys is that a flag one person is trying out changes no word of the
// help every other colleague reads, so the fifteen screens and both
// completion scripts stay as they are:
// TestAnExperimentalFlagIsInTheTableAndInNoScreen.
type settingFlag struct {
	flag
	experimental bool
}

// settingFlags are the flags that belong to no command, because they belong to
// all of them. They are in this file rather than beside takeSettings, so this
// table stays the only place a flag of gdoc is written down.
//
// They are not in any entry's flags, and that is the difference: an entry's
// flag reaches that command's parser, and these three are off the line before
// the parser runs, including for mcp, which has no parser at all. So they are
// in no usage line and in no entry of the help object, and the three that are
// not experimental are in the help a person reads and in both completion
// scripts: TestEverySettingFlagIsInHelpAndInBothScripts.
//
// A function, as commands() is, so nothing a caller is handed points into a
// table somebody else is reading.
func settingFlags() []settingFlag {
	return []settingFlag{
		{flag: flag{configFlag, kindFile, needOptional, "the settings file to use instead of settings.yaml in the config folder"}},
		{flag: flag{markFlag, kindText, needOptional, "the mark gdoc writes in front of its words in a thread; an empty mark writes the words alone, and then nothing in the thread says which words are gdoc's"}},
		{flag: flag{domainFlag, kindText, needOptional, "the domain a bare owner in a note's task takes, so - [ ] ask @anna writes the chip for anna at that domain; an address written out in full is never changed by it"}},
		{
			flag:         flag{presenceFlag, kindText, needOptional, "record what this run is doing into the presence file in the config folder, for the menu bar app to read; true or false, and off unless something says otherwise"},
			experimental: true,
		},
	}
}

// shownSettingFlags is the setting flags a reader is offered: every one that is
// not experimental. It is what the help a person reads, both help screens and
// both completion scripts walk, so none of them has to know which flags are
// which.
func shownSettingFlags() []flag {
	shown := make([]flag, 0, len(settingFlags()))
	for _, f := range settingFlags() {
		if f.experimental {
			continue
		}
		shown = append(shown, f.flag)
	}
	return shown
}

// command is one entry in the table. words are the positional arguments in the
// order they are typed, named the way a reader sees them, and their count is
// what the parser insists on.
//
// group is the job the command does, and it is read by the screen alone: the
// grouped help a person reads on a terminal. The object carries no such field,
// because a group is a way to find a command on a page and not a fact about
// it: TestEveryCommandHasAGroup and TestTheGroupIsNotInTheObject.
type command struct {
	name     string
	group    string
	words    []string
	anyWords bool
	flags    []flag
	summary  string
	example  string
	run      func(ctx context.Context, a *args, errOut io.Writer) emit.Result
	// topics are the words this command answers that name no command of
	// their own. Only help has any, and today only one, markTopic. Both
	// completion scripts offer them where they offer a command's flags, so
	// the one word nobody can guess is there is a Tab away:
	// TestBothCompletionScriptsListTheMarksTopic.
	topics []string
	// notes are the lines about this command that belong to no flag: syntax
	// it reads out of a note or a proposals file, and where the binary
	// answers the rest. One sentence each, in the order a reader meets
	// them, and build, publish and propose have them today.
	//
	// They reach the object as well as the screen, unlike group, because a
	// note is a fact about what the command carries and a group is a way to
	// find it on a page. The field is absent for a command with none: here
	// "takes none" and "said nothing" are the same answer, which is not
	// true of words and flags: TestHelpBuildNamesFootnotesAndMarks and
	// TestHelpPublishAndProposeNameTheTaskNotation.
	notes []string
	// report is whether a run of this command reaches the presence record:
	// the start and the end internal/presence writes where the flag is on.
	// It is the work a person is waiting on, so the twelve commands that
	// read or write a document, or replace this binary, or make a browser
	// trip, carry it, and `auth status`, probe, build, help, completion and
	// mcp do not: a question about the token and a page of help are not a
	// run to watch, build is one local file, probe is a throwaway, and mcp
	// is the session every other event is reported under.
	//
	// readsBack is whether this command reads its own write back, and it is
	// the only thing that lets a verified into the record: update and
	// restyle print verified: false to mean no write happened, which must
	// never be kept as a failed read-back.
	// TestOnlyTheReadBackWritersCarryVerified.
	report    bool
	readsBack bool
}

// anyCount is the word count of a command that takes however many words it is
// handed, and whose own function says what it will take. Two commands carry
// it. help takes another command's name, which is two words, or one, or none
// at all. completion takes one shell, and counts the words itself so that a
// missing one is refused naming a shell rather than naming a document, which
// is what the parser's refusal for one missing word says.
const anyCount = -1

// wants is the number of words the parser insists on, in both directions.
func (c command) wants() int {
	if c.anyWords {
		return anyCount
	}
	return len(c.words)
}

// nameWords is the command as typed, split. "auth status" is two words.
func (c command) nameWords() []string { return strings.Fields(c.name) }

// flagSet is what the parser is handed: the entry's flags, name against
// whether it carries a value. Derived rather than written twice, so a flag this
// command takes is a flag the help prints.
func (c command) flagSet() flagSet {
	spec := make(flagSet, len(c.flags))
	for _, f := range c.flags {
		spec[f.name] = f.value != kindNone
	}
	return spec
}

// commands is the whole of gdoc. The order is the order a reader meets them:
// the credential, then reading, then writing, then the two that make a document
// out of a note, and last the one that describes the rest.
//
// It is a function and not a variable because help is an entry in the table and
// reads the table, and a variable that refers to itself through a function is an
// initialization cycle Go refuses. Each caller is handed its own slice, so
// nothing can keep a pointer into a table somebody else is reading.
func commands() []command {
	return []command{
		{
			name:    "auth status",
			group:   groupAccount,
			summary: "Say whether gdoc has a token, when it expires, and what it may reach.",
			example: "gdoc auth status",
			run: func(ctx context.Context, _ *args, errOut io.Writer) emit.Result {
				return cmdAuthStatus(ctx, errOut)
			},
		},
		{
			name:    "auth login",
			group:   groupAccount,
			summary: "Print the Google sign-in URL and wait for the browser to come back.",
			example: "gdoc auth login",
			report:  true,
			run: func(ctx context.Context, _ *args, errOut io.Writer) emit.Result {
				return authLogin(ctx, errOut)
			},
		},
		{
			name:  "auth logout",
			group: groupAccount,
			summary: "Remove the token from this computer. The grant stays at Google until you take it away " +
				"in your account settings.",
			example: "gdoc auth logout",
			report:  true,
			run: func(_ context.Context, _ *args, _ io.Writer) emit.Result {
				return cmdAuthLogout()
			},
		},
		{
			name:  "read",
			group: groupRead,
			words: []string{"<url>"},
			flags: []flag{
				{"--structure", kindNone, needOptional, "print the tree of tabs, headings and tables instead of the text"},
			},
			summary: "Print the document as text, with the ids a comment or a suggestion is named by.",
			example: "gdoc read https://docs.google.com/document/d/1AbC.../edit",
			report:  true,
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdRead(ctx, a)
			},
		},
		{
			name:  "comments",
			group: groupRead,
			words: []string{"<url>"},
			flags: []flag{
				{"--since", kindCursor, needOptional, "only what is newer than this cursor, which an earlier run printed"},
				{"--witness", kindNone, needOptional, "export the document and say which threads the export still shows"},
				{"--wait", kindDuration, needOptional, "wait this long for something new before answering, written as 9m or 90s"},
				{"--follow", kindDuration, needOptional, "keep looking for this long, printing one line per window that carries something marked for gdoc"},
				{"--acknowledge", kindText, needOptional, "under --follow, write these words into every thread that wakes a window, before its line; the sign the live review shows within seconds"},
			},
			summary: "List the comment threads with their ranges, their replies and the next cursor.",
			example: "gdoc comments https://docs.google.com/document/d/1AbC.../edit --since <cursor> --follow 29m",
			report:  true,
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdComments(ctx, a)
			},
		},
		{
			name:  "suggestions",
			group: groupRead,
			words: []string{"<url>"},
			flags: []flag{
				{"--md", kindFile, needOptional, "the note paired with this document, to say which of gdoc's own proposals have gone"},
			},
			summary: "List the suggestions pending in the document.",
			example: "gdoc suggestions https://docs.google.com/document/d/1AbC.../edit --md note.md",
			report:  true,
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdSuggestions(ctx, a)
			},
		},
		{
			name:  "export",
			group: groupRead,
			words: []string{"<url>"},
			flags: []flag{
				{"--out", kindFile, needRequired, "the Markdown file to write, or the note this document is already paired with"},
			},
			summary: "Write the document into the hub as Markdown, one file per tab, with its pictures beside it.",
			example: "gdoc export https://docs.google.com/document/d/1AbC.../edit --out note.md",
			report:  true,
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdExport(ctx, a)
			},
		},
		{
			name:  "restyle",
			group: groupWrite,
			words: []string{"<url>"},
			flags: []flag{
				{"--dry-run", kindNone, needEither, "survey the document and write nothing into it"},
				{"--from", kindFile, needEither, "the survey a dry run wrote, which says the document has not moved since"},
				{"--fields", kindFile, needOptional, "the cover values, which propose the house template as well as the styling"},
			},
			summary: "Survey a document against the house style, or apply that style where the document stands.",
			example: "gdoc restyle https://docs.google.com/document/d/1AbC.../edit --dry-run",
			report:  true,
			run: func(_ context.Context, a *args, _ io.Writer) emit.Result {
				return cmdRestyle(a)
			},
		},
		{
			name:  "probe",
			group: groupAccount,
			flags: []flag{
				{"--folder", kindFolderID, needRequired, "the Drive folder the throwaway document is created in"},
			},
			summary: "Create a throwaway document and say whether Docs honours a suggestion today.",
			example: "gdoc probe --folder 1AbC...",
			run: func(_ context.Context, a *args, _ io.Writer) emit.Result {
				return cmdProbe(a)
			},
		},
		{
			name:  "reply",
			group: groupWrite,
			words: []string{"<url>", "<comment id>"},
			flags: []flag{
				{"--body", kindText, needEither, "the words of the reply, typed on the line"},
				{"--body-file", kindFile, needEither, "the file holding the words of the reply"},
			},
			summary: "Write one reply into a comment thread, under your mark.",
			// The file form, because an example is one line read word by
			// word (TestEveryExampleIsACallTheTableAccepts) and a reply's
			// words have spaces in them. The usage line above it offers
			// --body first, which is the route a person types.
			example:   "gdoc reply https://docs.google.com/document/d/1AbC.../edit AAAA1234 --body-file reply.txt",
			report:    true,
			readsBack: true,
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdReply(ctx, a)
			},
		},
		{
			name:  "propose",
			group: groupWrite,
			words: []string{"<url>"},
			flags: []flag{
				{"--from", kindFile, needRequired, "the file holding the changes to propose: an entry is either words inside one paragraph (quoted, replacement, and near, words standing once beside a quote that stands more than once) or a block of new paragraphs (kind: block, content, and after or replace_from and replace_to), and every entry carries why, the reason a thread will show"},
				{"--md", kindFile, needOptional, "the note to record the proposals in, so they can be taken back later"},
				{"--folder", kindFolderID, needOptional, "ignored: propose no longer creates a working copy, and the flag will be removed in a later release"},
				{editFlag, kindNone, needOptional, "edit mode: write the change directly instead of proposing it, and paint what is new yellow; words entries and blocks that go after a paragraph, and only when the person asked for edit mode in words"},
			},
			summary: "Propose changes as native suggestions, each with the comment that says why.",
			notes: []string{
				"With --edit nothing is proposed: each words entry replaces its quote in the document itself, the new words are highlighted yellow, and no comment is left. gdoc seen takes the yellow off. The new words keep the look of the words they replace, bold among them. A block entry that names after is written directly too: its new paragraphs go in behind the quoted one in the house look, so list items stand as far apart as in a published list, and all of it is highlighted yellow. A block of at most 1000 characters, paragraph ends counted, goes in one entry. A block that replaces paragraphs, a block after the document's last paragraph, a task list, a quote that is a link or already highlighted, and a quote that changes style part way are refused there and stay suggestions.",
				"A block's content may hold one task list, one level deep: - [ ] words becomes a box in the document, and at the end of that line one owner and one due date become chips, @anna@example.com or a bare @anna with --domain or the domain setting in effect, and 2026-11-20. A - [x] line is refused here, because a block carries no strike, and from chat an owner is written out as the whole address.",
			},
			example:   "gdoc propose https://docs.google.com/document/d/1AbC.../edit --from changes.json --md note.md",
			report:    true,
			readsBack: true,
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdPropose(ctx, a)
			},
		},
		{
			name:  "withdraw",
			group: groupWrite,
			words: []string{"<url>", "<suggestion id>"},
			flags: []flag{
				{"--md", kindFile, needRequired, "the note that records which suggestions gdoc wrote"},
			},
			summary:   "Take back one pending suggestion, and only one gdoc proposed itself.",
			example:   "gdoc withdraw https://docs.google.com/document/d/1AbC.../edit suggest.abc123 --md note.md",
			report:    true,
			readsBack: true,
			run: func(_ context.Context, a *args, _ io.Writer) emit.Result {
				return cmdWithdraw(a)
			},
		},
		{
			name:      "seen",
			group:     groupWrite,
			words:     []string{"<url>"},
			summary:   "Take the yellow off every direct edit gdoc made, once you have read them. No word changes.",
			example:   "gdoc seen https://docs.google.com/document/d/1AbC.../edit",
			report:    true,
			readsBack: true,
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdSeen(ctx, a)
			},
		},
		{
			name:  "annotate",
			group: groupWrite,
			words: []string{"<url>"},
			flags: []flag{
				{"--quote", kindText, needEither, "the exact words in the document to leave the comment on"},
				{"--from", kindFile, needEither, "the file holding the comments to leave, each with the words it goes on"},
				{"--body-file", kindFile, needOptional, "the file holding the reason, which --quote needs"},
			},
			summary:   "Leave a comment on the exact words you quote, under your mark, changing nothing.",
			example:   "gdoc annotate https://docs.google.com/document/d/1AbC.../edit --from annotations.json",
			report:    true,
			readsBack: true,
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdAnnotate(ctx, a)
			},
		},
		{
			name:  "build",
			group: groupMake,
			flags: []flag{
				{"--md", kindFile, needRequired, "the note to build"},
				{"--out", kindFile, needRequired, "the docx file to write"},
				{"--house", kindFile, needOptional, "a house style file other than the one inside gdoc"},
				{"--force", kindNone, needOptional, "replace the out file if something is already there"},
			},
			summary: "Build the note as a house-style docx on this machine, reaching only for the house logo.",
			notes: []string{
				"A footnote is set under the page: [^1] where the mark goes and [^1]: the words on a line of their own, numbered in the order a reader meets the marks. A mark that names no note, a note nothing marks, one label defined twice, and a mark inside a heading or a table cell are refused naming the line.",
				"==words== and a colour emoji opening a highlight are Obsidian's own marks, and a comment is a grey aside: <!-- words --> or Obsidian's %% words %%, inside a sentence or on lines of its own. [words]{.pencil}, the span the aside was written as before milestone 20, is refused naming the line. Run gdoc help marks for the seven, their colours, and which three are counted on this envelope.",
				"--- on a line of its own is a page break: the document starts a new page there, and ***, ___ and - - - are that same break. A break before nothing, at the end of a note or before its footnote definitions, and a break directly before another one, are left out, because the page they open holds nothing. body.page_breaks on this envelope is the pages the document got, not the lines the note held.",
			},
			example: "gdoc build --md note.md --out note.docx",
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdBuild(ctx, a)
			},
		},
		{
			name:  "publish",
			group: groupMake,
			flags: []flag{
				{"--md", kindFile, needRequired, "the note to publish"},
				{"--folder-id", kindFolderID, needRequired, "the Drive folder the document is created in"},
				{"--house", kindFile, needOptional, "a house style file other than the one inside gdoc"},
			},
			summary: "Build the note as a house-style document and upload it into one folder.",
			notes: []string{
				"A line the note writes as - [ ] words is a task, and the document gets a box a reader ticks. At the end of that line, after the words, one owner and one due date become chips: @anna@example.com or a bare @anna with --domain or the domain setting in effect, and 2026-11-20, in either order. A - [x] line is done and its words are struck through. A bare owner with no domain in effect, two owners, two dates, a date that is not a calendar day, a nested task and a task in a numbered list are each refused by name before anything is uploaded.",
				"A chip is text that knows an address: this publish emails nobody, shares the document with nobody and assigns nothing. checks.tasks on the envelope is the read-back of the boxes and the chips, and it is true for a note with no task.",
			},
			example:   "gdoc publish --md note.md --folder-id 1AbC...",
			report:    true,
			readsBack: true,
			run: func(ctx context.Context, a *args, _ io.Writer) emit.Result {
				return cmdPublish(ctx, a)
			},
		},
		{
			name:  updateCommand,
			group: groupAccount,
			flags: []flag{
				{"--check", kindNone, needOptional, "say what a run would take, and write nothing"},
				{"--major", kindNone, needOptional, "take a release across a major boundary, which is never taken without this"},
				{"--nightly", kindNone, needOptional, "take the newest release there is, cut by the nightly or by hand"},
				{"--rollback", kindNone, needOptional, "put the binary that was here before the last update back"},
				{"--desktop", kindNone, needOptional, "write the Claude Desktop extension from the release this run installed, and open it"},
			},
			summary: "Replace this gdoc with the newest release, or say what one would take.",
			example: "gdoc update",
			report:  true,
			run: func(ctx context.Context, a *args, errOut io.Writer) emit.Result {
				return cmdUpdate(ctx, a, errOut)
			},
		},
		{
			name:    "mcp",
			group:   groupAccount,
			summary: "Serve gdoc to Claude Desktop over stdin and stdout, as a protocol session rather than one object.",
			example: "gdoc mcp",
			run: func(_ context.Context, _ *args, _ io.Writer) emit.Result {
				return cmdMCP()
			},
		},
		{
			name:     "help",
			group:    groupAccount,
			words:    []string{"<command>"},
			anyWords: true,
			topics:   []string{markTopic},
			flags: []flag{
				{jsonFlag, kindNone, needOptional, "print the JSON object even on a terminal, and keep stderr plain"},
				{briefFlag, kindNone, needOptional, "print the mark in effect and the release notice alone, without the table"},
			},
			summary: "Print every command gdoc takes, or the words and flags of one.",
			example: "gdoc help publish",
			run: func(ctx context.Context, a *args, errOut io.Writer) emit.Result {
				return cmdHelp(ctx, a.positional, a.has(jsonFlag), a.has(briefFlag), errOut, a.set)
			},
		},
		{
			name:     "completion",
			group:    groupAccount,
			words:    []string{"<shell>"},
			anyWords: true,
			flags: []flag{
				{"--out", kindFile, needRequired, "the file to write the completion script to"},
				{"--force", kindNone, needOptional, "replace the out file if something is already there"},
				{loaderFlag, kindNone, needOptional, "write a loader that asks the gdoc on PATH for its completion at every new shell, instead of the script itself"},
			},
			summary: "Write the completion script for one shell, and say the line that turns it on.",
			example: "gdoc completion zsh --out ~/.gdoc-completion.zsh",
			run: func(_ context.Context, a *args, _ io.Writer) emit.Result {
				return cmdCompletion(a)
			},
		},
	}
}

// usageLine names every command that exists, in the table's order. It is what
// a refusal prints, so a caller who typed a word gdoc does not know reads the
// words it does know.
func usageLine() string {
	table := commands()
	names := make([]string, 0, len(table))
	for _, c := range table {
		names = append(names, c.name)
	}
	return "Commands: " + strings.Join(names, ", ")
}

// unknownCommand is the one refusal for a word gdoc does not answer to,
// wherever the word came from: typed as a command, or handed to help.
func unknownCommand(args []string) emit.Result {
	return emit.Result{OK: false,
		Error: fmt.Sprintf("unknown command %q. %s", strings.Join(args, " "), usageLine())}
}

// match finds the entry whose name the arguments open with, longest first, so
// "auth status" is found where a bare "auth" would match nothing. It returns
// nil when no entry matches, which is the unknown command.
func match(args []string) *command {
	table := commands()
	var found *command
	var longest int
	for i := range table {
		words := table[i].nameWords()
		if len(words) > len(args) || len(words) <= longest {
			continue
		}
		if !equalWords(args[:len(words)], words) {
			continue
		}
		found, longest = &table[i], len(words)
	}
	return found
}

func equalWords(got, want []string) bool {
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
