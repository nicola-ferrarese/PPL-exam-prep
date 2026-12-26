package stats

import (
	"context"
	"testing"
	"time"
	_ "time/tzdata" // the test must not depend on the machine's time zones

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

// fakeRepository returns prepared results.
type fakeRepository struct {
	subjects []SubjectFigures
	exams    []ExamScore
	answers  []AnswerResult
	since    time.Time // the last argument of AnswersSince
}

func (r *fakeRepository) CloseExpiredExams(context.Context, int64, time.Time) error { return nil }

func (r *fakeRepository) SubjectFigures(context.Context, int64) ([]SubjectFigures, error) {
	return r.subjects, nil
}

func (r *fakeRepository) ExamScores(context.Context, int64) ([]ExamScore, error) {
	return r.exams, nil
}

func (r *fakeRepository) AnswersSince(_ context.Context, _ int64, since time.Time) ([]AnswerResult, error) {
	r.since = since
	return r.answers, nil
}

func report(t *testing.T, repo *fakeRepository, now time.Time) Report {
	t.Helper()
	s := NewService(repo)
	s.now = func() time.Time { return now }
	r, err := s.Report(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func subject(slug string, f Figures) SubjectFigures {
	return SubjectFigures{Subject: question.Subject{Slug: slug}, Figures: f}
}

func TestReportAddsUpSubjects(t *testing.T) {
	passed := study.Score{Correct: 3, Answered: 4, Total: 4}
	failed := study.Score{Correct: 2, Answered: 2, Total: 4}
	r := report(t, &fakeRepository{
		subjects: []SubjectFigures{
			subject("met", Figures{Bank: 10, Seen: 5, Answered: 8, Correct: 6, Sessions: 2, StudyTime: 5 * time.Minute}),
			subject("nav", Figures{Bank: 30, Seen: 5, Answered: 12, Correct: 7, Sessions: 1, StudyTime: 4 * time.Minute}),
		},
		exams: []ExamScore{{"met", passed}, {"met", failed}, {"nav", failed}, {"archived", passed}},
	}, time.Now())

	want := Figures{Bank: 40, Seen: 10, Answered: 20, Correct: 13, Sessions: 3, StudyTime: 9 * time.Minute, Exams: 3, ExamsPassed: 1}
	if r.Total != want {
		t.Errorf("total = %+v\nwant    %+v", r.Total, want)
	}
	if got := r.Subjects[0]; got.Exams != 2 || got.ExamsPassed != 1 {
		t.Errorf("met: %d of %d exams passed, want 1 of 2", got.ExamsPassed, got.Exams)
	}
	if got := r.Total.CorrectPercent(); got != 65 {
		t.Errorf("correct = %d%%, want 65%%", got)
	}
	if got := r.Total.SeenPercent(); got != 25 {
		t.Errorf("seen = %d%%, want 25%%", got)
	}
	if got := r.Total.AverageSession(); got != 3*time.Minute {
		t.Errorf("average session = %s, want 3m", got)
	}
}

func TestReportWithoutAnyAnswer(t *testing.T) {
	r := report(t, &fakeRepository{}, time.Now())
	if r.Total.CorrectPercent() != 0 || r.Total.SeenPercent() != 0 || r.Total.AverageSession() != 0 {
		t.Errorf("total = %+v, want only zeros", r.Total)
	}
	if len(r.Days) != historyDays {
		t.Errorf("%d days, want %d", len(r.Days), historyDays)
	}
}

func TestReportGroupsAnswersByLocalDay(t *testing.T) {
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	// Summer time ended on 25 October 2026, so that day had 25 hours.
	now := time.Date(2026, 10, 26, 9, 0, 0, 0, rome)
	repo := &fakeRepository{answers: []AnswerResult{
		{At: time.Date(2026, 10, 24, 22, 30, 0, 0, time.UTC), Correct: true}, // 00:30 on the 25th in Rome
		{At: time.Date(2026, 10, 25, 22, 30, 0, 0, time.UTC), Correct: true}, // 23:30 on the 25th
		{At: time.Date(2026, 10, 25, 23, 30, 0, 0, time.UTC)},                // 00:30 on the 26th
	}}
	days := report(t, repo, now).Days

	yesterday, today := days[historyDays-2], days[historyDays-1]
	if yesterday.Correct != 2 || yesterday.Wrong != 0 {
		t.Errorf("yesterday = %+v, want 2 correct", yesterday)
	}
	if today.Correct != 0 || today.Wrong != 1 {
		t.Errorf("today = %+v, want 1 wrong", today)
	}
	if want := time.Date(2026, 10, 13, 0, 0, 0, 0, rome); !days[0].Date.Equal(want) || !repo.since.Equal(want) {
		t.Errorf("first day = %s, asked since %s, want %s", days[0].Date, repo.since, want)
	}
}
