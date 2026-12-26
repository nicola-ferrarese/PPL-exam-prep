package store

import (
	"slices"
	"testing"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/stats"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

func (f studyFixture) wantFigures(t *testing.T, when string, want stats.Figures) {
	t.Helper()
	subjects, err := f.SubjectFigures(t.Context(), f.userID)
	if err != nil || len(subjects) != 1 {
		t.Fatalf("%s: SubjectFigures() = %+v, %v; want one subject", when, subjects, err)
	}
	if got := subjects[0].Figures; got != want {
		t.Errorf("%s:\ngot  %+v\nwant %+v", when, got, want)
	}
}

func TestSubjectFigures(t *testing.T) {
	f := newStudyFixture(t)
	first, second := f.questionIDs[0], f.questionIDs[1]
	f.wantFigures(t, "before studying", stats.Figures{Bank: 3})

	f.createSession(t, f.userID, first) // without answers, it does not count
	for range 2 {
		session := f.createSession(t, f.userID, first, second)
		f.saveAnswer(t, session.ID, 1, f.correctAnswer(t, first, 1010), false) // 7 seconds
		f.saveAnswer(t, session.ID, 2, wrongAnswer(1020), true)                // 0 seconds
	}
	other := createAccount(t, f.Store, "anna")
	otherSession := f.createSession(t, other.ID, first)
	f.saveAnswer(t, otherSession.ID, 1, f.correctAnswer(t, first, 1010), true)

	want := stats.Figures{Bank: 3, Seen: 2, Answered: 4, Correct: 2, Sessions: 2, StudyTime: 14 * time.Second}
	f.wantFigures(t, "after two sessions", want)

	replaceBank(t, f.Store, testBank(testQuestion("met-001", "Uno?")))
	want.Bank, want.Seen = 1, 1
	f.wantFigures(t, "with archived questions", want)
}

func TestOpenExamIsNotCounted(t *testing.T) {
	f := newStudyFixture(t)
	exam := f.createExam(t, f.questionIDs...)
	if err := f.ChangeAnswer(t.Context(), exam.ID, 1, f.correctAnswer(t, f.questionIDs[0], 1010)); err != nil {
		t.Fatal(err)
	}
	check := func(when string, wantAnswers int, wantExams []stats.ExamScore) {
		t.Helper()
		answers, err := f.AnswersSince(t.Context(), f.userID, time.Unix(0, 0))
		if err != nil || len(answers) != wantAnswers {
			t.Errorf("%s: answers = %+v, %v; want %d", when, answers, err, wantAnswers)
		}
		exams, err := f.ExamScores(t.Context(), f.userID)
		if err != nil || !slices.Equal(exams, wantExams) {
			t.Errorf("%s: exams = %+v, %v; want %+v", when, exams, err, wantExams)
		}
	}
	closeExpired := func(now time.Time) {
		t.Helper()
		if err := f.CloseExpiredExams(t.Context(), f.userID, now); err != nil {
			t.Fatal(err)
		}
	}

	closeExpired(exam.Deadline.Add(-time.Second))
	check("open exam", 0, nil)
	f.wantFigures(t, "open exam", stats.Figures{Bank: 3})

	closeExpired(exam.Deadline)
	check("expired exam", 1, []stats.ExamScore{
		{SubjectSlug: "meteorologia", Score: study.Score{Correct: 1, Answered: 1, Total: 3}},
	})
	if got := f.load(t, exam.ID).FinishedAt; !got.Equal(exam.Deadline) {
		t.Errorf("finished at %s, want the deadline", got)
	}
}

func TestAnswersSince(t *testing.T) {
	f := newStudyFixture(t)
	session := f.createSession(t, f.userID, f.questionIDs[0], f.questionIDs[1])
	f.saveAnswer(t, session.ID, 1, f.correctAnswer(t, f.questionIDs[0], 1010), false)
	f.saveAnswer(t, session.ID, 2, wrongAnswer(1020), true)

	got, err := f.AnswersSince(t.Context(), f.userID, time.Unix(1011, 0))
	if want := []stats.AnswerResult{{At: time.Unix(1020, 0)}}; err != nil || !slices.Equal(got, want) {
		t.Errorf("AnswersSince() = %+v, %v; want %+v", got, err, want)
	}
}

func TestImportRuns(t *testing.T) {
	s := openTestStore(t)
	user := createAccount(t, s, "nico")
	first := question.ImportRun{At: time.Unix(1000, 0), Error: "a.md:4: broken"}
	second := question.ImportRun{
		At: time.Unix(2000, 0), UserID: user.ID,
		Changes: question.Changes{Added: 1, Updated: 2, Restored: 3, Archived: 4, Unchanged: 5},
	}
	for _, run := range []question.ImportRun{first, second} {
		if err := s.SaveImportRun(t.Context(), run); err != nil {
			t.Fatal(err)
		}
	}
	second.Username = "nico"
	for limit, want := range map[int][]question.ImportRun{1: {second}, 10: {second, first}} {
		if got, err := s.ImportRuns(t.Context(), limit); err != nil || !slices.Equal(got, want) {
			t.Errorf("limit %d:\ngot  %+v, %v\nwant %+v", limit, got, err, want)
		}
	}
}
