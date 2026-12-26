package store

import (
	"path/filepath"
	"testing"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

// openTestStore uses a real database file, so the tests cover the real SQL.
func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

func testQuestion(id, prompt string) question.Question {
	return question.Question{
		ID:          id,
		SubjectSlug: "meteorologia",
		PromptHTML:  prompt,
		Options:     []question.Option{{HTML: "Sì", Correct: true}, {HTML: "No"}},
	}
}

func testBank(questions ...question.Question) question.Bank {
	return question.Bank{
		Subjects: []question.Subject{{
			Slug: "meteorologia", NameIT: "Meteorologia", NameEN: "Meteorology",
			Exam: question.ExamRules{Questions: 16, Minutes: 20},
		}},
		Questions: questions,
	}
}

func replaceBank(t *testing.T, s *Store, bank question.Bank) question.Changes {
	t.Helper()
	changes, err := s.ReplaceBank(t.Context(), bank)
	if err != nil {
		t.Fatal(err)
	}
	return changes
}

// queryValue returns the single value selected by a query.
func queryValue[T any](t *testing.T, s *Store, query string, args ...any) T {
	t.Helper()
	var v T
	if err := s.db.QueryRowContext(t.Context(), query, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return v
}

func TestReplaceBankCountsChanges(t *testing.T) {
	s := openTestStore(t)
	one, two := testQuestion("met-001", "Uno?"), testQuestion("met-002", "Due?")
	twoEdited := testQuestion("met-002", "Due, corretta?")

	// Each step continues from the database left by the previous one.
	steps := []struct {
		name string
		bank question.Bank
		want question.Changes
	}{
		{"first import", testBank(one, two), question.Changes{Added: 2}},
		{"same content", testBank(one, two), question.Changes{Unchanged: 2}},
		{"edited question", testBank(one, twoEdited), question.Changes{Updated: 1, Unchanged: 1}},
		{"removed question", testBank(one), question.Changes{Archived: 1, Unchanged: 1}},
		{"still removed", testBank(one), question.Changes{Unchanged: 1}},
		{"question comes back", testBank(one, two), question.Changes{Restored: 1, Unchanged: 1}},
	}
	for _, step := range steps {
		if got := replaceBank(t, s, step.bank); got != step.want {
			t.Errorf("%s: changes = %+v, want %+v", step.name, got, step.want)
		}
	}
}

func TestReplaceBankStoresEveryField(t *testing.T) {
	s := openTestStore(t)
	q := testQuestion("met-001", "Uno?")
	q.Image = &question.Image{Path: "meteorologia/x.png", Alt: "Una nube"}
	q.ExplanationHTML = "Perché sì"
	q.ExplanationImage = &question.Image{Path: "meteorologia/y.png", Alt: "Un disegno"}
	replaceBank(t, s, testBank(q))

	got := queryValue[string](t, s, `
		SELECT concat_ws('|', s.slug, prompt_html, image_path, image_alt,
		                 explanation_html, explanation_image_path, explanation_image_alt, o.html)
		FROM questions q
		JOIN subjects s ON s.id = q.subject_id
		JOIN options o ON o.question_id = q.id AND o.is_correct = 1
		WHERE external_id = 'met-001'`)
	if want := "meteorologia|Uno?|meteorologia/x.png|Una nube|Perché sì|meteorologia/y.png|Un disegno|Sì"; got != want {
		t.Errorf("stored %q, want %q", got, want)
	}
}

// Statistics will refer to the database ID, so it must survive edits,
// archiving and restoring.
func TestReplaceBankKeepsDatabaseID(t *testing.T) {
	s := openTestStore(t)
	const selectID = `SELECT id FROM questions WHERE external_id = 'met-001'`
	other := testQuestion("met-002", "Due?")

	replaceBank(t, s, testBank(testQuestion("met-001", "Uno?"), other))
	before := queryValue[int64](t, s, selectID)
	replaceBank(t, s, testBank(other))
	replaceBank(t, s, testBank(testQuestion("met-001", "Uno, corretta?"), other))

	if after := queryValue[int64](t, s, selectID); after != before {
		t.Errorf("database ID changed from %d to %d", before, after)
	}
}

func TestReplaceBankReplacesOptions(t *testing.T) {
	s := openTestStore(t)
	q := testQuestion("met-001", "Uno?")
	replaceBank(t, s, testBank(q))
	q.Options = []question.Option{{HTML: "No"}, {HTML: "Forse"}, {HTML: "Sì", Correct: true}}
	replaceBank(t, s, testBank(q))

	got := queryValue[string](t, s, `SELECT group_concat(html ORDER BY position) FROM options`)
	if want := "No,Forse,Sì"; got != want {
		t.Errorf("options = %q, want %q", got, want)
	}
}

func TestReplaceBankArchivesMissingSubjects(t *testing.T) {
	s := openTestStore(t)
	old := testBank(testQuestion("met-001", "Uno?"))
	replaceBank(t, s, old)

	replacement := testBank(testQuestion("nav-001", "Due?"))
	replacement.Subjects[0].Slug = "navigazione"
	replacement.Questions[0].SubjectSlug = "navigazione"
	replaceBank(t, s, replacement)

	const active = `SELECT group_concat(slug) FROM subjects WHERE archived_at IS NULL`
	if got := queryValue[string](t, s, active); got != "navigazione" {
		t.Errorf("active subjects = %q, want navigazione", got)
	}
}

func TestReplaceBankChangesNothingOnFailure(t *testing.T) {
	s := openTestStore(t)
	replaceBank(t, s, testBank(testQuestion("met-001", "Uno?")))

	broken := testQuestion("met-002", "Due?")
	broken.Options[1].Correct = true // breaks the one_correct_option index
	edited := testQuestion("met-001", "Modificata?")
	if _, err := s.ReplaceBank(t.Context(), testBank(edited, broken)); err == nil {
		t.Fatal("ReplaceBank() error = nil")
	}

	got := queryValue[string](t, s, `SELECT group_concat(prompt_html) FROM questions`)
	if got != "Uno?" {
		t.Errorf("questions = %q, want the original one only", got)
	}

	// A transaction left open would keep the write lock and block this.
	want := question.Changes{Updated: 1}
	if got := replaceBank(t, s, testBank(edited)); got != want {
		t.Errorf("import after a failure: changes = %+v, want %+v", got, want)
	}
}

// A new field in question.Question must not change the hash of the questions
// that do not use it. Otherwise the next import would update all of them.
func TestContentHashIsStable(t *testing.T) {
	got, err := contentHash(testQuestion("met-001", "Uno?"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "a6dc52fb95f1ae48c69d6bd3f1eb298429fff6233c28b5044893dfb7244eb3e7"; got != want {
		t.Errorf("contentHash() = %s, want %s", got, want)
	}
}

func TestNewImageKeepsTheChosenOption(t *testing.T) {
	f := newStudyFixture(t)
	session := f.createSession(t, f.userID, f.questionIDs[0])
	answer := f.correctAnswer(t, f.questionIDs[0], 1010)
	f.saveAnswer(t, session.ID, 1, answer)

	q := testQuestion("met-001", "Uno?")
	q.ExplanationImage = &question.Image{Path: "x.png"}
	replaceBank(t, f.Store, testBank(q))
	if got := f.load(t, session.ID).Items[0].Answer.OptionID; got != answer.OptionID {
		t.Errorf("chosen option = %d, want %d", got, answer.OptionID)
	}

	q.Options = []question.Option{{HTML: "Sì", Correct: true}, {HTML: "Forse"}}
	replaceBank(t, f.Store, testBank(q))
	if got := queryValue[string](t, f.Store, `SELECT group_concat(html) FROM options WHERE question_id = ?`, f.questionIDs[0]); got != "Sì,Forse" {
		t.Errorf("options = %q, want the edited ones", got)
	}
}
