package store

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

// createExam starts an exam with the given questions.
func (f studyFixture) createExam(t *testing.T, questionIDs ...int64) study.Session {
	t.Helper()
	exam := study.Session{
		UserID:    f.userID,
		Mode:      study.ModeExam,
		Subject:   testBank().Subjects[0],
		StartedAt: time.Unix(1000, 0),
		Deadline:  time.Unix(2200, 0),
	}
	for i, id := range questionIDs {
		exam.Items = append(exam.Items, study.Item{Number: i + 1, QuestionID: id})
	}
	id, err := f.CreateSession(t.Context(), exam)
	if err != nil {
		t.Fatal(err)
	}
	exam.ID = id
	return exam
}

// wrongAnswer returns a wrong answer given at a time in Unix seconds.
func wrongAnswer(at int64) study.Answer {
	return study.Answer{OptionID: 1, Correct: false, At: time.Unix(at, 0)}
}

func (f studyFixture) wantMistakes(t *testing.T, when string, want ...int64) {
	t.Helper()
	got, err := f.MistakeQuestions(t.Context(), f.userID, "meteorologia", 10)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%s: mistakes = %v, %v; want %v", when, got, err, want)
	}
}

func TestExamRoundTrip(t *testing.T) {
	f := newStudyFixture(t)
	want := f.createExam(t, f.questionIDs...)
	if got := f.load(t, want.ID); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestChangeAnswerUntilTheExamEnds(t *testing.T) {
	f := newStudyFixture(t)
	exam := f.createExam(t, f.questionIDs[0])
	first, second := wrongAnswer(1010), f.correctAnswer(t, f.questionIDs[0], 1020)
	for _, answer := range []study.Answer{first, second} {
		if err := f.ChangeAnswer(t.Context(), exam.ID, 1, answer); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.FinishSession(t.Context(), exam.ID, time.Unix(1030, 0)); err != nil {
		t.Fatal(err)
	}
	if err := f.ChangeAnswer(t.Context(), exam.ID, 1, wrongAnswer(1040)); !errors.Is(err, study.ErrFinished) {
		t.Errorf("after the end: error = %v, want ErrFinished", err)
	}
	if got := *f.load(t, exam.ID).Items[0].Answer; got != second {
		t.Errorf("answer = %+v, want %+v", got, second)
	}
}

func TestOpenExam(t *testing.T) {
	f := newStudyFixture(t)
	f.createSession(t, f.userID, f.questionIDs[0]) // practice is not an exam
	if _, err := f.OpenSession(t.Context(), f.userID, "meteorologia", study.ModeExam); !errors.Is(err, study.ErrNotFound) {
		t.Errorf("without exam: error = %v, want ErrNotFound", err)
	}

	exam := f.createExam(t, f.questionIDs[0])
	if got, err := f.OpenSession(t.Context(), f.userID, "meteorologia", study.ModeExam); err != nil || got != exam.ID {
		t.Errorf("open exam = %d, %v; want %d", got, err, exam.ID)
	}
	other := createAccount(t, f.Store, "anna")
	if _, err := f.OpenSession(t.Context(), other.ID, "meteorologia", study.ModeExam); !errors.Is(err, study.ErrNotFound) {
		t.Errorf("other user: error = %v, want ErrNotFound", err)
	}

	if err := f.FinishSession(t.Context(), exam.ID, time.Unix(1030, 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.OpenSession(t.Context(), f.userID, "meteorologia", study.ModeExam); !errors.Is(err, study.ErrNotFound) {
		t.Errorf("finished exam: error = %v, want ErrNotFound", err)
	}
}

func TestExamQuestions(t *testing.T) {
	f := newStudyFixture(t)
	archived := f.questionIDs[2]
	replaceBank(t, f.Store, testBank(testQuestion("met-001", "Uno?"), testQuestion("met-002", "Due?")))

	got, err := f.ExamQuestions(t.Context(), "meteorologia", 10)
	if err != nil || len(got) != 2 || slices.Contains(got, archived) {
		t.Errorf("got %v, %v; want the two active questions", got, err)
	}
	if got, err := f.ExamQuestions(t.Context(), "meteorologia", 1); err != nil || len(got) != 1 {
		t.Errorf("limit 1: got %v, %v", got, err)
	}
}

func TestMistakesFollowTheLatestAnswer(t *testing.T) {
	f := newStudyFixture(t)
	first, second := f.questionIDs[0], f.questionIDs[1]
	f.wantMistakes(t, "before studying")

	session := f.createSession(t, f.userID, first, second)
	f.saveAnswer(t, session.ID, 1, wrongAnswer(1010))
	f.saveAnswer(t, session.ID, 2, wrongAnswer(1005))
	f.wantMistakes(t, "two wrong answers, oldest first", second, first)

	review := f.createSession(t, f.userID, first)
	f.saveAnswer(t, review.ID, 1, f.correctAnswer(t, first, 1020))
	f.wantMistakes(t, "one corrected", second)

	again := f.createSession(t, f.userID, first)
	f.saveAnswer(t, again.ID, 1, wrongAnswer(1020)) // within the same second
	f.wantMistakes(t, "wrong again", second, first)

	other := createAccount(t, f.Store, "anna")
	otherSession := f.createSession(t, other.ID, second)
	f.saveAnswer(t, otherSession.ID, 1, f.correctAnswer(t, second, 1030))
	f.wantMistakes(t, "another user's answer", second, first)

	replaceBank(t, f.Store, testBank(testQuestion("met-001", "Uno?")))
	f.wantMistakes(t, "one question archived", first)
}

// Otherwise the mistakes would tell which exam answers are wrong.
func TestOpenExamDoesNotCreateMistakes(t *testing.T) {
	f := newStudyFixture(t)
	exam := f.createExam(t, f.questionIDs[0])
	if err := f.ChangeAnswer(t.Context(), exam.ID, 1, wrongAnswer(1010)); err != nil {
		t.Fatal(err)
	}
	f.wantMistakes(t, "during the exam")
	if err := f.FinishSession(t.Context(), exam.ID, time.Unix(1030, 0)); err != nil {
		t.Fatal(err)
	}
	f.wantMistakes(t, "after the exam", f.questionIDs[0])
}
