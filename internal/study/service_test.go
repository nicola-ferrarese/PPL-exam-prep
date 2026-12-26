package study

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

const (
	testUser   = int64(1)
	wrongID    = int64(10)
	correctID  = int64(11)
	testSlug   = "meteorologia"
	startCount = 3
)

// memoryRepository holds the latest session. Every question has the same options.
type memoryRepository struct {
	questionIDs []int64
	mistakeIDs  []int64
	session     Session
}

func (r *memoryRepository) PracticeQuestions(_ context.Context, _ int64, _ string, limit int) ([]int64, error) {
	return r.questionIDs[:min(limit, len(r.questionIDs))], nil
}

func (r *memoryRepository) MistakeQuestions(context.Context, int64, string, int) ([]int64, error) {
	return r.mistakeIDs, nil
}

func (r *memoryRepository) ExamQuestions(_ context.Context, _ string, limit int) ([]int64, error) {
	return r.questionIDs[:min(limit, len(r.questionIDs))], nil
}

func (r *memoryRepository) Subject(_ context.Context, slug string) (question.Subject, error) {
	if slug != testSlug {
		return question.Subject{}, ErrNotFound
	}
	return question.Subject{Slug: slug, Exam: question.ExamRules{Questions: 2, Minutes: 20}}, nil
}

func (r *memoryRepository) OpenSession(_ context.Context, _ int64, _ string, mode Mode) (int64, error) {
	if r.session.Mode != mode || r.session.Finished() {
		return 0, ErrNotFound
	}
	return r.session.ID, nil
}

func (r *memoryRepository) ChangeAnswer(ctx context.Context, sessionID int64, number int, a Answer) error {
	return r.SaveAnswer(ctx, sessionID, number, a)
}

func (r *memoryRepository) CreateSession(_ context.Context, s Session) (int64, error) {
	s.ID = r.session.ID + 1
	r.session = s
	return s.ID, nil
}

func (r *memoryRepository) Session(_ context.Context, userID, sessionID int64) (Session, error) {
	if r.session.ID != sessionID || r.session.UserID != userID {
		return Session{}, ErrNotFound
	}
	s := r.session
	s.Items = slices.Clone(s.Items)
	return s, nil
}

func (r *memoryRepository) SaveAnswer(_ context.Context, _ int64, number int, a Answer) error {
	r.session.Items[number-1].Answer = &a
	return nil
}

func (r *memoryRepository) MarkItem(_ context.Context, _ int64, number int, marked bool) error {
	r.session.Items[number-1].Marked = marked
	return nil
}

func (r *memoryRepository) FinishSession(_ context.Context, _ int64, at time.Time) error {
	r.session.FinishedAt = at
	return nil
}

func (r *memoryRepository) CloseExpiredExams(context.Context, int64, time.Time) error { return nil }

func (r *memoryRepository) Question(context.Context, int64) (Question, error) {
	return Question{Options: []Option{{ID: wrongID}, {ID: correctID, Correct: true}, {ID: 12}, {ID: 13}}}, nil
}

type fixture struct {
	*Service
	repo *memoryRepository
	now  time.Time
}

func newFixture() *fixture {
	f := &fixture{
		repo: &memoryRepository{questionIDs: []int64{101, 102, 103}},
		now:  time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
	}
	f.Service = NewService(f.repo)
	f.Service.now = func() time.Time { return f.now }
	return f
}

// start begins a session with three questions.
func (f *fixture) start(t *testing.T) int64 {
	t.Helper()
	id, err := f.StartPractice(t.Context(), testUser, testSlug, startCount)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (f *fixture) answer(t *testing.T, sessionID int64, number int, optionID int64) {
	t.Helper()
	if err := f.Answer(t.Context(), testUser, sessionID, number, optionID); err != nil {
		t.Fatalf("answer question %d: %v", number, err)
	}
}

func (f *fixture) session(t *testing.T, sessionID int64) Session {
	t.Helper()
	s, err := f.Session(t.Context(), testUser, sessionID)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestPracticeFromStartToEnd(t *testing.T) {
	f := newFixture()
	id := f.start(t)

	f.now = f.now.Add(20 * time.Second)
	f.answer(t, id, 1, correctID)
	f.now = f.now.Add(40 * time.Second)
	f.answer(t, id, 2, wrongID)

	s := f.session(t, id)
	if s.Finished() {
		t.Error("finished with one question left")
	}
	if got := s.Items[1].Answer.Duration; got != 40*time.Second {
		t.Errorf("duration = %s, want 40s", got)
	}

	f.answer(t, id, 3, correctID)
	lastAnswer := f.now
	f.now = f.now.Add(time.Minute)
	s = f.session(t, id)
	if !s.FinishedAt.Equal(lastAnswer) {
		t.Errorf("finished at %s, want the time of the last answer, %s", s.FinishedAt, lastAnswer)
	}
	if got, want := s.Score(), (Score{Correct: 2, Answered: 3, Total: 3}); got != want || got.Percent() != 66 {
		t.Errorf("score = %+v (%d%%), want %+v (66%%)", got, got.Percent(), want)
	}
}

func TestPracticeInAnyOrder(t *testing.T) {
	f := newFixture()
	id := f.start(t)
	wantNext := func(after, want int) {
		t.Helper()
		if next, _ := f.session(t, id).NextOpen(after); next.Number != want {
			t.Errorf("next open question after %d = %d, want %d", after, next.Number, want)
		}
	}
	wantNext(0, 1)
	wantNext(1, 2)
	wantNext(3, 1) // continues from the start

	f.answer(t, id, 3, correctID)
	if f.session(t, id).Finished() {
		t.Error("finished with skipped questions left")
	}
	f.answer(t, id, 1, correctID)
	wantNext(1, 2)
	wantNext(2, 0) // only question 2 itself is left

	f.answer(t, id, 2, correctID)
	if !f.session(t, id).Finished() {
		t.Error("not finished after answering everything")
	}
}

func TestStartPracticeErrors(t *testing.T) {
	f := newFixture()
	for _, count := range []int{-1, 0, MaxPracticeQuestions + 1} {
		if _, err := f.StartPractice(t.Context(), testUser, testSlug, count); !errors.Is(err, ErrInvalidCount) {
			t.Errorf("count %d: error = %v, want ErrInvalidCount", count, err)
		}
	}
	empty := NewService(&memoryRepository{})
	if _, err := empty.StartPractice(t.Context(), testUser, testSlug, 10); !errors.Is(err, ErrNoQuestions) {
		t.Errorf("empty subject: error = %v, want ErrNoQuestions", err)
	}
}

func TestAnswerErrors(t *testing.T) {
	const otherUser = testUser + 1
	tests := []struct {
		name     string
		user     int64
		number   int
		optionID int64
		want     error
	}{
		{"question already answered", testUser, 1, correctID, ErrNotAnswerable},
		{"question does not exist", testUser, 99, correctID, ErrNotAnswerable},
		{"option does not exist", testUser, 2, 999, ErrUnknownOption},
		{"session of somebody else", otherUser, 2, correctID, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			id := f.start(t)
			f.answer(t, id, 1, wrongID)
			if err := f.Answer(t.Context(), tt.user, id, tt.number, tt.optionID); !errors.Is(err, tt.want) {
				t.Errorf("Answer() error = %v, want %v", err, tt.want)
			}
			if got := f.session(t, id).Score(); got != (Score{Answered: 1, Total: 3}) {
				t.Errorf("score changed to %+v", got)
			}
		})
	}
}

func TestFinishEarly(t *testing.T) {
	f := newFixture()
	id := f.start(t)
	f.answer(t, id, 1, correctID)
	finishedAt := f.now
	for range 2 { // the second time changes nothing
		if err := f.Finish(t.Context(), testUser, id); err != nil {
			t.Fatal(err)
		}
		f.now = f.now.Add(time.Minute)
	}
	if got := f.session(t, id).FinishedAt; !got.Equal(finishedAt) {
		t.Errorf("finished at %s, want %s", got, finishedAt)
	}
	if err := f.Answer(t.Context(), testUser, id, 2, correctID); !errors.Is(err, ErrFinished) {
		t.Errorf("answer after finishing: error = %v, want ErrFinished", err)
	}
}

func TestPracticeCanBeContinued(t *testing.T) {
	f := newFixture()
	wantOpen := func(want bool) {
		t.Helper()
		_, isOpen, err := f.OpenSession(t.Context(), testUser, testSlug, ModePractice)
		if err != nil || isOpen != want {
			t.Errorf("open = %v, %v; want %v", isOpen, err, want)
		}
	}
	wantOpen(false)
	id := f.start(t)
	f.answer(t, id, 2, correctID) // question 1 is skipped

	f.now = f.now.Add(7 * 24 * time.Hour)
	wantOpen(true)
	if next, _ := f.session(t, id).Resume(); next.Number != 3 {
		t.Errorf("continues with question %d, want 3, after the latest answer", next.Number)
	}
	f.answer(t, id, 3, correctID)
	if next, _ := f.session(t, id).Resume(); next.Number != 1 {
		t.Errorf("continues with question %d, want 1, the skipped one", next.Number)
	}
	f.answer(t, id, 1, correctID)
	wantOpen(false)
}

func TestMark(t *testing.T) {
	f := newFixture()
	id := f.start(t)
	for _, marked := range []bool{true, true, false} {
		if err := f.Mark(t.Context(), testUser, id, 2, marked); err != nil {
			t.Fatal(err)
		}
		s := f.session(t, id)
		if s.Items[1].Marked != marked || s.Items[0].Marked {
			t.Errorf("after Mark(2, %v): items = %+v", marked, s.Items)
		}
	}
	if err := f.Mark(t.Context(), testUser, id, 99, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown question: error = %v, want ErrNotFound", err)
	}
	if err := f.Mark(t.Context(), testUser+1, id, 1, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("session of somebody else: error = %v, want ErrNotFound", err)
	}
}

func TestLongBreakIsNotStudyTime(t *testing.T) {
	f := newFixture()
	id := f.start(t)
	f.now = f.now.Add(20 * time.Minute)
	f.answer(t, id, 1, correctID)
	if got := f.session(t, id).Items[0].Answer.Duration; got != maxAnswerDuration {
		t.Errorf("duration = %s, want %s", got, maxAnswerDuration)
	}
}

func TestOptionOrder(t *testing.T) {
	f := newFixture()
	order := func(seed int64) []int64 {
		q, err := f.Question(t.Context(), Item{ShuffleSeed: seed})
		if err != nil {
			t.Fatal(err)
		}
		var ids []int64
		for _, o := range q.Options {
			ids = append(ids, o.ID)
		}
		return ids
	}

	first := order(1)
	if again := order(1); !slices.Equal(first, again) {
		t.Errorf("same seed gives %v and %v", first, again)
	}
	differs := false
	for seed := range int64(20) {
		differs = differs || !slices.Equal(first, order(seed))
	}
	if !differs {
		t.Error("the options are never shuffled")
	}
}

func TestPercentWithoutAnswers(t *testing.T) {
	if got := (Score{Total: 3}).Percent(); got != 0 {
		t.Errorf("Percent() = %d, want 0", got)
	}
}
