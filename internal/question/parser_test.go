package question

import (
	"reflect"
	"strings"
	"testing"
)

const testFile = "meteorologia/nubi.md"

// frontMatterBlock takes lines 1 to 3, so the text after it starts on line 4.
const frontMatterBlock = "---\nsubject: meteorologia\n---\n"

func TestParseFile(t *testing.T) {
	source := frontMatterBlock + `
## met-001

Quale nube è **associata** ai temporali?

![Una nube](images/nube.png)

- [ ] Cirro
- [x] Cumulo*nembo*
- [ ] Strato

> È la nube dei temporali.
>
> ![Un disegno](images/disegno.png)

## met-002

Con QNH < 1013?

- [x] Sì
- [ ] No
`
	want := []Question{
		{
			ID:          "met-001",
			SubjectSlug: "meteorologia",
			PromptHTML:  "<p>Quale nube è <strong>associata</strong> ai temporali?</p>\n",
			Image:       &Image{Path: "meteorologia/images/nube.png", Alt: "Una nube"},
			Options: []Option{
				{HTML: "Cirro"},
				{HTML: "Cumulo<em>nembo</em>", Correct: true},
				{HTML: "Strato"},
			},
			ExplanationHTML:  "<p>È la nube dei temporali.</p>",
			ExplanationImage: &Image{Path: "meteorologia/images/disegno.png", Alt: "Un disegno"},
		},
		{
			ID:          "met-002",
			SubjectSlug: "meteorologia",
			PromptHTML:  "<p>Con QNH &lt; 1013?</p>\n",
			Options:     []Option{{HTML: "Sì", Correct: true}, {HTML: "No"}},
		},
	}

	for name, input := range map[string]string{
		"unix line endings":    source,
		"windows line endings": strings.ReplaceAll(source, "\n", "\r\n"),
	} {
		t.Run(name, func(t *testing.T) {
			located, problems := parseFile(testFile, []byte(input))
			if len(problems) > 0 {
				t.Fatalf("unexpected problems:\n%v", problems)
			}
			if got := withoutLocations(located); !reflect.DeepEqual(got, want) {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}

func TestParseFileProblems(t *testing.T) {
	const (
		heading = "## met-001\n"         // line 4
		prompt  = "Domanda?\n\n"         // lines 5-6
		options = "- [x] Sì\n- [ ] No\n" // lines 7-8
	)
	tests := []struct {
		name   string
		source string
		want   string // "line: part of the message"
	}{
		{"no front matter", heading + prompt + options, `1: must start with a "---" block`},
		{"front matter not closed", "---\nsubject: x\n", `1: must start with a "---" block`},
		{"no subject", "---\nsubject:\n---\n" + heading + prompt + options, `1: "subject" is missing`},
		{"unknown front matter key", "---\nsubjet: x\n---\n", `1: `},
		{"text before heading", frontMatterBlock + "Ciao\n\n" + heading + prompt + options, "4: text before the first"},
		{"bad ID", frontMatterBlock + "## MET 001\n" + prompt + options, `4: question ID "MET 001"`},
		{"no prompt", frontMatterBlock + heading + options, "4: question \"met-001\" has no text"},
		{"no options", frontMatterBlock + heading + prompt, "4: question \"met-001\" has 0 options"},
		{"one option", frontMatterBlock + heading + prompt + "- [x] Sì\n", "4: question \"met-001\" has 1 options"},
		{"no correct option", frontMatterBlock + heading + prompt + "- [ ] Sì\n- [ ] No\n", "4: question \"met-001\" has 0 correct"},
		{"two correct options", frontMatterBlock + heading + prompt + "- [x] Sì\n- [x] No\n", "4: question \"met-001\" has 2 correct"},
		{"missing checkbox", frontMatterBlock + heading + prompt + options + "- Forse\n", "9: option must start with"},
		{"empty option", frontMatterBlock + heading + prompt + options + "- [ ] \n", "9: option is empty"},
		{"option with two paragraphs", frontMatterBlock + heading + prompt + "- [x] Sì\n\n  Ancora\n\n- [ ] No\n", "7: option must be a single paragraph"},
		{"two option lists", frontMatterBlock + heading + prompt + options + "\n* [ ] Forse\n", "10: only one list of options"},
		{"text after options", frontMatterBlock + heading + prompt + options + "\nPerché\n", "10: unexpected text after the options"},
		{"early explanation", frontMatterBlock + heading + prompt + "> Perché\n\n" + options, "7: explanation must come after"},
		{"two images", frontMatterBlock + heading + prompt + "![a](a.png)\n\n![b](b.png)\n\n" + options, "9: only one image"},
		{"image after options", frontMatterBlock + heading + prompt + options + "\n![a](a.png)\n", "10: image must come before"},
		{"two images in the explanation", frontMatterBlock + heading + prompt + options + "\n> ![a](a.png)\n>\n> ![b](b.png)\n", "12: explanation can have only one image"},
		{"image inside the explanation text", frontMatterBlock + heading + prompt + options + "\n> Vedi ![a](a.png)\n", "10: image must be alone"},
		{"image inside text", frontMatterBlock + heading + "Vedi ![a](a.png)\n\n" + options, "5: image must be alone"},
		{"inline HTML", frontMatterBlock + heading + "Una <b>domanda</b>\n\n" + options, "5: HTML is not supported"},
		{"HTML block", frontMatterBlock + heading + prompt + "<div>ciao</div>\n\n" + options, "7: HTML is not supported"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, problems := parseFile(testFile, []byte(tt.source))
			assertProblem(t, problems, testFile, tt.want)
		})
	}
}

// assertProblem checks that some problem in file matches "line: message part".
func assertProblem(t *testing.T, problems Problems, file, want string) {
	t.Helper()
	line, message, _ := strings.Cut(want, ": ")
	for _, p := range problems {
		s := p.String()
		if strings.HasPrefix(s, file+":"+line+": ") && strings.Contains(s, message) {
			return
		}
	}
	t.Errorf("no problem matches %q in:\n%v", want, problems)
}

// FuzzParseFile feeds random input to the parser. It must never panic, and
// whatever it accepts must be a complete question.
func FuzzParseFile(f *testing.F) {
	f.Add(frontMatterBlock + "## met-001\n\nDomanda?\n\n![a](a.png)\n\n- [x] Sì\n- [ ] No\n\n> Perché\n")
	f.Add(frontMatterBlock + "## \n- \n- [ ]\n>\n")
	f.Add("---\n---\n")

	f.Fuzz(func(t *testing.T, source string) {
		questions, problems := parseFile("a.md", []byte(source))
		if len(problems) > 0 {
			return
		}
		for _, q := range questions {
			if q.ID == "" || q.SubjectSlug == "" || q.PromptHTML == "" || countCorrect(q.Options) != 1 {
				t.Errorf("accepted an incomplete question: %+v", q)
			}
		}
	})
}
