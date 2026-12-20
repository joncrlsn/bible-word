package main

import (
	"fmt"
	"sort"
	"strings"
)

// Bible book names (full and common abbreviations), matched case-insensitively
// against the start of the reference.
var oldTestamentBooks = []string{
	"genesis", "gen",
	"exodus", "ex", "exod",
	"leviticus", "lev",
	"numbers", "num",
	"deuteronomy", "deut",
	"joshua", "josh",
	"judges", "judg",
	"ruth",
	"1 samuel", "1 sam",
	"2 samuel", "2 sam",
	"1 kings", "1 kgs",
	"2 kings", "2 kgs",
	"1 chronicles", "1 chr",
	"2 chronicles", "2 chr",
	"ezra",
	"nehemiah", "neh",
	"esther", "est",
	"job",
	"psalms", "psalm", "ps",
	"proverbs", "prov",
	"ecclesiastes", "eccl",
	"song of songs", "song", "canticles",
	"isaiah", "isa",
	"jeremiah", "jer",
	"lamentations", "lam",
	"ezekiel", "ezek", "ez",
	"daniel", "dan",
	"hosea", "hos",
	"joel",
	"amos",
	"obadiah", "obad",
	"jonah",
	"micah", "mic",
	"nahum", "nah",
	"habakkuk", "hab",
	"zephaniah", "zeph",
	"haggai", "hag",
	"zechariah", "zech",
	"malachi", "mal",
	// Apocrypha / Septuagint books (part of the LXX tradition)
	"tobit",
	"judith",
	"esther additions",
	"1 maccabees",
	"2 maccabees",
	"3 maccabees",
	"4 maccabees",
	"wisdom of solomon", "wisdom",
	"sirach", "ecclesiasticus",
	"baruch",
	"letter of jeremiah",
	"song of the three children",
	"prayer of manasseh",
	"1 esdras",
	"2 esdras",
	"4 ezra",
}

var newTestamentBooks = []string{
	"matthew", "matt",
	"mark",
	"luke",
	"john",
	"acts",
	"romans", "rom",
	"1 corinthians", "1 cor",
	"2 corinthians", "2 cor",
	"galatians", "gal",
	"ephesians", "eph",
	"philippians", "phil",
	"colossians", "col",
	"1 thessalonians", "1 thess",
	"2 thessalonians", "2 thess",
	"1 timothy", "1 tim",
	"2 timothy", "2 tim",
	"titus",
	"philemon",
	"hebrews", "heb",
	"james",
	"1 peter", "1 pet",
	"2 peter", "2 pet",
	"1 john",
	"2 john",
	"3 john",
	"jude",
	"revelation", "rev",
}

// allBooks maps lowercase book name -> testament ("ot" or "nt"), sorted by
// descending length so multi-word names match before their prefixes
// (e.g. "song of songs" before "song", "1 samuel" before nothing conflicts).
var allBooks = buildBookIndex()

func buildBookIndex() map[string]string {
	books := make(map[string]string, len(oldTestamentBooks)+len(newTestamentBooks))
	for _, b := range oldTestamentBooks {
		books[b] = "ot"
	}
	for _, b := range newTestamentBooks {
		books[b] = "nt"
	}
	return books
}

// bookNamesSorted returns book names longest-first for prefix matching
var bookNamesSorted = func() []string {
	names := make([]string, 0, len(allBooks))
	for name := range allBooks {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return len(names[i]) > len(names[j]) })
	return names
}()

// testamentOfBook returns "ot", "nt", or "" if the book can't be identified
func testamentOfBook(book string) string {
	return allBooks[strings.ToLower(strings.TrimSpace(book))]
}

// testamentOfRef extracts the book name from a reference like
// "1 Corinthians 13:4" or "Ps 23:1" and returns its testament.
// Returns "" if no known book matches the start of the reference.
func testamentOfRef(ref string) string {
	normalized := strings.ToLower(strings.TrimSpace(ref))
	for _, name := range bookNamesSorted {
		if strings.HasPrefix(normalized, name) {
			// The book name must be followed by end-of-string, whitespace,
			// or a chapter number — prevents "john" matching "johnny"
			rest := normalized[len(name):]
			if rest == "" || rest[0] == ' ' || (rest[0] >= '0' && rest[0] <= '9') {
				return allBooks[name]
			}
		}
	}
	return ""
}

// promptLabel returns the display label for a template name
func promptLabel(template string) string {
	if l, ok := templateLabels[template]; ok {
		return l
	}
	return template
}

// validateRefForTemplate checks that the scripture reference's testament
// matches the prompt template (e.g. hebrew-ot/greek-ot need OT books,
// greek-nt needs NT books). Templates without a testament suffix (english)
// accept any recognized reference. Unrecognized books are rejected.
func validateRefForTemplate(template, ref string) error {
	testament := testamentOfRef(ref)
	if testament == "" {
		return fmt.Errorf("could not identify a Bible book in %q — check the spelling", ref)
	}

	var want string
	switch {
	case strings.HasSuffix(template, "-ot"):
		want = "ot"
	case strings.HasSuffix(template, "-nt"):
		want = "nt"
	default:
		return nil // template covers both testaments
	}

	if testament == want {
		return nil
	}

	var bookName string
	normalized := strings.ToLower(strings.TrimSpace(ref))
	for _, name := range bookNamesSorted {
		if strings.HasPrefix(normalized, name) {
			rest := normalized[len(name):]
			if rest == "" || rest[0] == ' ' || (rest[0] >= '0' && rest[0] <= '9') {
				bookName = name
				break
			}
		}
	}

	which := "Old Testament"
	if testament == "nt" {
		which = "New Testament"
	}
	suggest := promptLabel("hebrew-ot") + ", " + promptLabel("greek-ot") + ", or " + promptLabel("english")
	if testament == "nt" {
		suggest = promptLabel("greek-nt") + " or " + promptLabel("english")
	}

	return fmt.Errorf("%q is a %s book (%s) — use the %s prompt instead of %q",
		bookName, which, ref, suggest, promptLabel(template))
}
