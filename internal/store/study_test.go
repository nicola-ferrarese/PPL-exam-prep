package store

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

// studyFixture is a database with one user and three questions.
type studyFixture struct {
	*Store
	userID      int64
	questionIDs []int64 // of met-001, met-002 and met-003
}

func newStudyFixture(t *testing.T) studyFixture {
	t.Helper()
	s := openTestStore(t)
	replaceBank(t, s, testBank(
		testQuestion("met-001", "Uno?"), testQuestion("met-002", "Due?"), testQuestion("met-003", "Tre?")))
	f := studyFixture{Store: s, userID: createAccount(t, s, "nico").ID}
	for _, externalID := range []string{"met-001", "met-002", "met-003"} {
		f.questionIDs = append(f.questionIDs,
			queryValue[int64](t, s, `SELECT id FROM questions WHERE external_id = ?`, externalID))
	}
	return f
}

// createSession starts a session with the given questions.
func (f studyFixture) createSession(t *testing.T, userID int64, questionIDs ...int64) study.Session {
	t.Helper()
	session := study.Session{
		UserID:    userID,
		Mode:      study.ModePractice,
		Subject:   testBank().Subjects[0],
		StartedAt: time.Unix(1000, 0),
	}
	for i, id := range questionIDs {
		session.Items = append(session.Items, study.Item{Number: i + 1, QuestionID: id, ShuffleSeed: int64(-i)})
	}
	id, err := f.CreateSession(t.Context(), session)
	if err != nil {
		t.Fatal(err)
	}
	session.ID = id
	return session
}

// correctAnswer returns the right answer to a question, given at a time in
// Unix seconds.
func (f studyFixture) correctAnswer(t *testing.T, questionID, at int64) study.Answer {
	t.Helper()
	optionID := queryValue[int64](t, f.Store, `SELECT id FROM options WHERE question_id = ? AND is_correct = 1`, questionID)
	return study.Answer{OptionID: optionID, Correct: true, At: time.Unix(at, 0), Duration: 7 * time.Second}
}

func (f studyFixture) saveAnswer(t *testing.T, sessionID int64, number int, a study.Answer) {
	t.Helper()
	if err := f.SaveAnswer(t.Context(), sessionID, number, a); err != nil {
		t.Fatal(err)
	}
}

func (f studyFixture) load(t *testing.T, sessionID int64) study.Session {
	t.Helper()
	s, err := f.Session(t.Context(), f.userID, sessionID)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestStudySessionRoundTrip(t *testing.T) {
	f := newStudyFixture(t)
	want := f.createSession(t, f.userID, f.questionIDs[0], f.questionIDs[1])
	if got := f.load(t, want.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("new session:\ngot  %+v\nwant %+v", got, want)
	}

	first, last := f.correctAnswer(t, f.questionIDs[0], 1010), f.correctAnswer(t, f.questionIDs[1], 1020)
	f.saveAnswer(t, want.ID, 1, first)
	f.saveAnswer(t, want.ID, 2, last)
	if err := f.FinishSession(t.Context(), want.ID, last.At); err != nil {
		t.Fatal(err)
	}
	want.Items[0].Answer, want.Items[1].Answer = &first, &last
	want.FinishedAt = last.At
	if got := f.load(t, want.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("finished session:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestSessionBelongsToOneUser(t *testing.T) {
	f := newStudyFixture(t)
	other := createAccount(t, f.Store, "anna")
	session := f.createSession(t, other.ID, f.questionIDs[0])
	if _, err := f.Session(t.Context(), f.userID, session.ID); !errors.Is(err, study.ErrNotFound) {
		t.Errorf("Session() error = %v, want ErrNotFound", err)
	}
}

func TestFirstAnswerWins(t *testing.T) {
	f := newStudyFixture(t)
	session := f.createSession(t, f.userID, f.questionIDs[0])
	answer := f.correctAnswer(t, f.questionIDs[0], 1010)
	f.saveAnswer(t, session.ID, 1, answer)

	second := study.Answer{OptionID: answer.OptionID, At: time.Unix(1011, 0)}
	if err := f.SaveAnswer(t.Context(), session.ID, 1, second); !errors.Is(err, study.ErrNotAnswerable) {
		t.Errorf("SaveAnswer() error = %v, want ErrNotAnswerable", err)
	}
	got := f.load(t, session.ID)
	if *got.Items[0].Answer != answer || got.Finished() {
		t.Errorf("the second answer changed the session: %+v", got)
	}
}

func TestPracticeQuestionsPrefersUnseenThenOldest(t *testing.T) {
	f := newStudyFixture(t)
	recent, old, unseen := f.questionIDs[0], f.questionIDs[1], f.questionIDs[2]
	session := f.createSession(t, f.userID, recent, old)
	f.saveAnswer(t, session.ID, 1, f.correctAnswer(t, recent, 2000))
	f.saveAnswer(t, session.ID, 2, f.correctAnswer(t, old, 1500))

	// Another user's answers must not matter.
	other := createAccount(t, f.Store, "anna")
	otherSession := f.createSession(t, other.ID, unseen)
	f.saveAnswer(t, otherSession.ID, 1, f.correctAnswer(t, unseen, 3000))

	for limit, want := range map[int][]int64{1: {unseen}, 2: {unseen, old}} {
		got, err := f.PracticeQuestions(t.Context(), f.userID, "meteorologia", limit)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("limit %d: got %v, %v; want %v", limit, got, err, want)
		}
	}

	// A session with both answered questions has them in either order.
	seenOrders := map[int64]bool{}
	for range 50 {
		got, err := f.PracticeQuestions(t.Context(), f.userID, "meteorologia", 10)
		if err != nil || len(got) != 3 || got[0] != unseen {
			t.Fatalf("got %v, %v; want all three, %d first", got, err, unseen)
		}
		seenOrders[got[1]] = true
	}
	if len(seenOrders) != 2 {
		t.Error("answered questions always come in the same order")
	}

	if got, err := f.PracticeQuestions(t.Context(), f.userID, "navigazione", 10); err != nil || len(got) != 0 {
		t.Errorf("unknown subject: got %v, %v; want nothing", got, err)
	}
}

func TestPracticeQuestionsSkipsArchived(t *testing.T) {
	f := newStudyFixture(t)
	replaceBank(t, f.Store, testBank(testQuestion("met-002", "Due?")))
	got, err := f.PracticeQuestions(t.Context(), f.userID, "meteorologia", 10)
	if want := []int64{f.questionIDs[1]}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
}

func TestStudyQuestion(t *testing.T) {
	s := openTestStore(t)
	q := testQuestion("met-001", "Uno?")
	q.Image = &question.Image{Path: "x.png", Alt: "Una nube"}
	q.ExplanationImage = &question.Image{Path: "y.png", Alt: "Un disegno"}
	q.ExplanationHTML = "Perché sì"
	replaceBank(t, s, testBank(q))
	id := queryValue[int64](t, s, `SELECT id FROM questions`)

	got, err := s.Question(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	for i := range got.Options {
		if got.Options[i].ID == 0 {
			t.Error("option without ID")
		}
		got.Options[i].ID = 0
	}
	want := study.Question{
		PromptHTML: "Uno?", Image: q.Image, ExplanationHTML: "Perché sì", ExplanationImage: q.ExplanationImage,
		Options: []study.Option{{HTML: "Sì", Correct: true}, {HTML: "No"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if _, err := s.Question(t.Context(), id+1); !errors.Is(err, study.ErrNotFound) {
		t.Errorf("unknown question: error = %v, want ErrNotFound", err)
	}
}

// Editing or removing a question must not change past results.
func TestImportKeepsStudyHistory(t *testing.T) {
	f := newStudyFixture(t)
	session := f.createSession(t, f.userID, f.questionIDs[0], f.questionIDs[1])
	f.saveAnswer(t, session.ID, 1, f.correctAnswer(t, f.questionIDs[0], 1010))
	f.saveAnswer(t, session.ID, 2, f.correctAnswer(t, f.questionIDs[1], 1020))

	edited := testQuestion("met-001", "Modificata?")
	edited.Options[0].Correct, edited.Options[1].Correct = false, true
	replaceBank(t, f.Store, testBank(edited)) // and removes the others

	got := f.load(t, session.ID)
	if want := (study.Score{Correct: 2, Answered: 2, Total: 2}); got.Score() != want {
		t.Errorf("score = %+v, want %+v", got.Score(), want)
	}
	if id := got.Items[0].Answer.OptionID; id != 0 {
		t.Errorf("replaced option still has ID %d", id)
	}
}

func TestNewSessionReplacesTheOpenOne(t *testing.T) {
	f := newStudyFixture(t)
	other := createAccount(t, f.Store, "anna")
	othersPractice := f.createSession(t, other.ID, f.questionIDs[0])
	exam := f.createExam(t, f.questionIDs[0])
	old := f.createSession(t, f.userID, f.questionIDs[0])
	current := f.createSession(t, f.userID, f.questionIDs[1])

	if !f.load(t, old.ID).Finished() {
		t.Error("the old practice is still open")
	}
	if f.load(t, current.ID).Finished() || f.load(t, exam.ID).Finished() {
		t.Error("the new practice or the exam was finished")
	}
	got, err := f.OpenSession(t.Context(), other.ID, "meteorologia", study.ModePractice)
	if err != nil || got != othersPractice.ID {
		t.Errorf("other user's practice = %d, %v; want %d", got, err, othersPractice.ID)
	}
}

func TestMarkItem(t *testing.T) {
	f := newStudyFixture(t)
	session := f.createSession(t, f.userID, f.questionIDs[0], f.questionIDs[1])
	for _, marked := range []bool{true, false} {
		if err := f.MarkItem(t.Context(), session.ID, 2, marked); err != nil {
			t.Fatal(err)
		}
		items := f.load(t, session.ID).Items
		if items[1].Marked != marked || items[0].Marked {
			t.Errorf("after MarkItem(2, %v): items = %+v", marked, items)
		}
	}
}
