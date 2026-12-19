package format_test

import (
	"strings"
	"testing"

	"github.com/awesome-foundation/cfnrain/cft/format"
	"github.com/awesome-foundation/cfnrain/cft/parse"
)

func TestFlowMappingOpeningComment(t *testing.T) {
	oldStyle := format.NodeStyle
	t.Cleanup(func() { format.NodeStyle = oldStyle })
	for _, style := range []string{"", "original", "flow", "tagged", "doublequoted", "singlequoted", "quotescalars", "literal", "folded", "strict-booleans"} {
		t.Run(style, func(t *testing.T) {
			format.NodeStyle = style
			input := "Metadata:\n  # prior\n  名: &p { # open\n    a: value} # close\nResources: {}\n"
			template, err := parse.String(input)
			if err != nil {
				t.Fatal(err)
			}
			out := format.String(template, format.Options{})
			for _, comment := range []string{"# prior", "# open", "# close"} {
				if strings.Count(out, comment) != 1 {
					t.Fatalf("expected %q once:\n%s", comment, out)
				}
			}
			if err := parse.Verify(template, out); err != nil {
				t.Fatal(err)
			}
			again, err := parse.String(out)
			if err != nil {
				t.Fatal(err)
			}
			if second := format.String(again, format.Options{}); second != out {
				t.Fatalf("format changed on second pass:\n%s\n%s", out, second)
			}
		})
	}
}

func TestFlowMappingCommentLineBreaks(t *testing.T) {
	for _, sep := range []string{"\n", "\r", "\r\n", "\u0085", "\u2028", "\u2029"} {
		input := strings.ReplaceAll("Metadata:\n  名: &q\n    { # open\n      a: value} # close\n  Use: *q\n  B: { # second\n    b: item} # end\n", "\n", sep)
		template, err := parse.String(input)
		if err != nil {
			t.Fatal(err)
		}
		out := format.String(template, format.Options{})
		for _, text := range []string{"# open", "value", "# close", "# second", "item", "# end"} {
			if strings.Count(out, text) != 1 {
				t.Errorf("line break %q: expected %q once:\n%s", sep, text, out)
			}
		}
		if err := parse.Verify(template, out); err != nil {
			t.Fatal(err)
		}
	}
}
