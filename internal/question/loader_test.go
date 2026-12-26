package question

import (
	"errors"
	"io/fs"
	"maps"
	"strings"
	"testing"
	"testing/fstest"
)

const testSubjects = `
subjects:
  - {slug: meteorologia, name_it: Meteorologia, name_en: Meteorology, exam: {questions: 16, minutes: 20}}
`

func questionFile(id, prompt string) *fstest.MapFile {
	return textFile(frontMatterBlock + "## " + id + "\n\n" + prompt + "\n\n- [x] Sì\n- [ ] No\n")
}

func textFile(content string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(content)}
}

// contentWith returns an in-memory content folder: valid subjects plus files.
func contentWith(files fstest.MapFS) fstest.MapFS {
	content := fstest.MapFS{"subjects.yaml": textFile(testSubjects)}
	maps.Copy(content, files)
	return content
}

func TestLoad(t *testing.T) {
	bank, err := Load(contentWith(fstest.MapFS{
		"README.md":                 textFile("Not a question file."),
		"meteorologia/a.md":         questionFile("met-001", "Uno?\n\n![x](images/x.png)"),
		"meteorologia/b.md":         questionFile("met-002", "Due?"),
		"meteorologia/images/x.png": textFile("png"),
	}))
	if err != nil {
		t.Fatal(err)
	}
	wantSubject := Subject{
		Slug: "meteorologia", NameIT: "Meteorologia", NameEN: "Meteorology",
		Exam: ExamRules{Questions: 16, Minutes: 20},
	}
	if len(bank.Subjects) != 1 || bank.Subjects[0] != wantSubject {
		t.Errorf("subjects = %+v, want %+v", bank.Subjects, wantSubject)
	}
	if len(bank.Questions) != 2 {
		t.Errorf("got %d questions, want 2", len(bank.Questions))
	}
}

func TestLoadProblems(t *testing.T) {
	tests := []struct {
		name  string
		files fstest.MapFS
		file  string
		want  string
	}{
		{
			name:  "no questions",
			files: nil,
			file:  "subjects.yaml", want: "1: no questions found",
		},
		{
			name: "duplicate ID in another file",
			files: fstest.MapFS{
				"a.md": questionFile("met-001", "Uno?"),
				"b.md": questionFile("met-001", "Due?"),
			},
			file: "b.md", want: `4: question ID "met-001" is already used at a.md:4`,
		},
		{
			name:  "unknown subject",
			files: fstest.MapFS{"a.md": textFile("---\nsubject: cucina\n---\n## a-1\n\nUno?\n\n- [x] Sì\n- [ ] No\n")},
			file:  "a.md", want: `4: subject "cucina" is not listed`,
		},
		{
			name:  "missing image",
			files: fstest.MapFS{"a.md": questionFile("met-001", "Uno?\n\n![x](images/x.png)")},
			file:  "a.md", want: "4: image: ",
		},
		{
			name:  "missing image in the explanation",
			files: fstest.MapFS{"a.md": textFile(frontMatterBlock + "## met-001\n\nUno?\n\n- [x] Sì\n- [ ] No\n\n> ![x](images/x.png)\n")},
			file:  "a.md", want: "4: image: ",
		},
		{
			name:  "image outside the content folder",
			files: fstest.MapFS{"a.md": questionFile("met-001", "Uno?\n\n![x](../../secret.png)")},
			file:  "a.md", want: "4: image: ",
		},
		{
			name:  "image format",
			files: fstest.MapFS{"a.md": questionFile("met-001", "Uno?\n\n![x](x.svg)"), "x.svg": textFile("svg")},
			file:  "a.md", want: "4: image: x.svg: format must be",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(contentWith(tt.files))
			problems, ok := errors.AsType[Problems](err)
			if !ok {
				t.Fatalf("Load() error = %v, want Problems", err)
			}
			assertProblem(t, problems, tt.file, tt.want)
		})
	}
}

func TestLoadReportsProblemsFromEveryFileInOrder(t *testing.T) {
	_, err := Load(contentWith(fstest.MapFS{
		"b.md": questionFile("BAD", "Uno?"),
		"a.md": questionFile("met-001", "Uno?\n\n![x](missing.png)"),
	}))
	if err == nil {
		t.Fatal("Load() error = nil")
	}
	lines := strings.Split(err.Error(), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "a.md:") || !strings.HasPrefix(lines[1], "b.md:") {
		t.Errorf("want one problem for a.md, then one for b.md, got:\n%v", err)
	}
}

func TestLoadRejectsBadSubjects(t *testing.T) {
	const valid = "{slug: a, name_it: A, name_en: A, exam: {questions: 1, minutes: 1}}"
	tests := map[string]string{
		"empty file":     "",
		"no subjects":    "subjects: []",
		"unknown key":    "subjects: [{slug: a, color: red}]",
		"bad slug":       "subjects: [{slug: A B, name_it: A, name_en: A, exam: {questions: 1, minutes: 1}}]",
		"missing name":   "subjects: [{slug: a, name_it: A, exam: {questions: 1, minutes: 1}}]",
		"zero minutes":   "subjects: [{slug: a, name_it: A, name_en: A, exam: {questions: 1, minutes: 0}}]",
		"duplicate slug": "subjects: [" + valid + ", " + valid + "]",
	}
	for name, yaml := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Load(fstest.MapFS{"subjects.yaml": textFile(yaml), "a.md": questionFile("met-001", "Uno?")})
			if err == nil || !strings.Contains(err.Error(), "subjects.yaml") {
				t.Errorf("Load() error = %v, want one that names subjects.yaml", err)
			}
		})
	}
}

func TestLoadWithoutSubjectsFile(t *testing.T) {
	if _, err := Load(fstest.MapFS{}); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load() error = %v, want fs.ErrNotExist", err)
	}
}
