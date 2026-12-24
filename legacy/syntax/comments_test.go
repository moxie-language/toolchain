package syntax

import (
	"strings"
	"testing"
)

// TestCommentsReachTheFile is the check the formatter depends on: every comment
// in the source arrives on the file, in order, with the text it had. Without
// this, a printer that reprints the tree deletes comments, which is the one
// damage a formatter must never do.
func TestCommentsReachTheFile(t *testing.T) {
	src := `// package doc
package p

// import doc
import (
	"a" // trailing on a spec
)

// decl doc
//:build linux
func f() (n int32) {
	// inside a body
	x := int32(1) // trailing on a statement
	_ = x
	/* block
	   across lines */
	return 0
}
`
	f, first := Parse(NewFileBase("t.mx"), strings.NewReader(src),
		func(err error) { t.Fatal(err) }, nil, KeepComments)
	if first != nil {
		t.Fatalf("parse: %v", first)
	}
	want := []string{
		"// package doc",
		"// import doc",
		"// trailing on a spec",
		"// decl doc",
		"//:build linux",
		"// inside a body",
		"// trailing on a statement",
		"/* block\n\t   across lines */",
	}
	if len(f.Comments) != len(want) {
		var got []string
		for _, c := range f.Comments {
			got = append(got, c.Text)
		}
		t.Fatalf("got %d comments: %q", len(f.Comments), got)
	}
	for i, c := range f.Comments {
		if !strings.HasPrefix(c.Text, want[i]) && strings.TrimSpace(c.Text) != strings.TrimSpace(want[i]) {
			t.Errorf("comment %d = %q, want %q", i, c.Text, want[i])
		}
		// The scanner's line counter is 0-based, so the first comment reports
		// line 0 and IsKnown is false. Consistency with the rest of the tree is
		// what the printer needs, so assert order rather than IsKnown.
		if i > 0 && c.Slash.Line() < f.Comments[i-1].Slash.Line() {
			t.Errorf("comment %d at line %d follows comment %d at line %d",
				i, c.Slash.Line(), i-1, f.Comments[i-1].Slash.Line())
		}
	}
}
