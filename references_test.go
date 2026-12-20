package main

import "testing"

func TestTestamentOfRef(t *testing.T) {
	cases := map[string]string{
		"Genesis 1:1":        "ot",
		"Ps 23:1":            "ot",
		"Psalms 86:5":        "ot",
		"1 Samuel 17:4":      "ot",
		"Song of Songs 2:1":  "ot",
		"Malachi 3:6":        "ot",
		"Matthew 5:3":        "nt",
		"Mark 1:1":           "nt",
		"John 3:16":          "nt",
		"1 Corinthians 13":   "nt",
		"Colossians 1:13":    "nt",
		"Revelation 22:21":   "nt",
		"Rev 1:1":            "nt",
		"Tobit 1:1":          "ot",
		"1 Maccabees 2:1":    "ot",
		"Canticles 2:1":      "ot",
		"NotABook 1:1":       "",
		"jonathan 5:9":       "",
	}
	for ref, want := range cases {
		if got := testamentOfRef(ref); got != want {
			t.Errorf("testamentOfRef(%q) = %q, want %q", ref, got, want)
		}
	}
}

func TestValidateRefForTemplate(t *testing.T) {
	// Valid combinations
	for _, c := range [][2]string{
		{"hebrew-ot", "Psalm 86:5"},
		{"greek-ot", "Genesis 1:1"},
		{"greek-nt", "Colossians 1:13"},
		{"english", "John 3:16"},
		{"english", "Psalm 23:1"},
		{"english", "Tobit 3:1"},            // apocrypha is OT
	} {
		if err := validateRefForTemplate(c[0], c[1]); err != nil {
			t.Errorf("validateRefForTemplate(%q, %q) unexpected error: %v", c[0], c[1], err)
		}
	}

	// Mismatches
	for _, c := range [][2]string{
		{"hebrew-ot", "John 3:16"},
		{"greek-ot", "Acts 1:8"},
		{"greek-nt", "Psalm 23:1"},
		{"english", "jonathan 5:9"},   // unrecognized book with chapter:verse
		{"hebrew-ot", "jonathan 5:9"}, // ditto
		{"english", "jonathan"},       // unrecognized book, no chapter:verse
		{"english", "Unidentified Book"},
	} {
		if err := validateRefForTemplate(c[0], c[1]); err == nil {
			t.Errorf("validateRefForTemplate(%q, %q) expected error, got nil", c[0], c[1])
		}
	}
}
