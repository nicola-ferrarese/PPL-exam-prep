package study

import (
	"errors"
	"testing"
	"time"
)

const examDuration = 20 * time.Minute // as in memoryRepository.Subject

// startExam begins an exam with two questions.
func (f *fixture) startExam(t *testing.T) int64 {
	t.Helper()
	id, err := f.StartExam(t.Context(), testUser, testSlug)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestExamAnswersCanChangeInAnyOrder(t *testing.T) {
	f := newFixture()
	id := f.startExam(t)
	if got := len(f.session(t, id).Items); got != 2 {
		t.Fatalf("exam has %d questions, want 2", got)
	}

	f.now = f.now.Add(10 * time.Second)
	f.answer(t, id, 2, wrongID)
	f.now = f.now.Add(20 * time.Second)
	f.answer(t, id, 1, correctID)
	f.now = f.now.Add(30 * time.Second)
	f.answer(t, id, 2, correctID)

	s := f.session(t, id)
	if s.Finished() {
		t.Error("finished without handing in")
	}
	if got := s.Score(); got != (Score{Correct: 2, Answered: 2, Total: 2}) {
		t.Errorf("score = %+v", got)
	}
	if got := s.Items[1].Answer.Duration; got != 40*time.Second {
		t.Errorf("time on the changed answer = %s, want both parts, 40s", got)
	}
}

func TestExamRevealsNothingBeforeTheEnd(t *testing.T) {
	f := newFixture()
	id := f.startExam(t)
	f.answer(t, id, 1, wrongID)

	s := f.session(t, id)
	if s.Reveals(1) || s.Reveals(2) {
		t.Error("an open exam reveals answers")
	}
	if err := f.Finish(t.Context(), testUser, id); err != nil {
		t.Fatal(err)
	}
	s = f.session(t, id)
	if !s.Reveals(1) || !s.Reveals(2) {
		t.Error("a finished exam hides answers")
	}
	if s.Reveals(3) {
		t.Error("reveals a question that does not exist")
	}
}

func TestExamEndsAtTheDeadline(t *testing.T) {
	f := newFixture()
	id := f.startExam(t)
	f.answer(t, id, 1, correctID)
	deadline := f.now.Add(examDuration)

	f.now = deadline.Add(-time.Second)
	f.answer(t, id, 1, wrongID)
	if got := f.TimeLeft(f.session(t, id)); got != time.Second {
		t.Errorf("time left = %s, want 1s", got)
	}

	f.now = deadline
	if err := f.Answer(t.Context(), testUser, id, 1, correctID); !errors.Is(err, ErrFinished) {
		t.Errorf("answer at the deadline: error = %v, want ErrFinished", err)
	}
	f.now = deadline.Add(48 * time.Hour)
	s := f.session(t, id)
	if !s.FinishedAt.Equal(deadline) {
		t.Errorf("finished at %s, want the deadline, %s", s.FinishedAt, deadline)
	}
	if got := f.TimeLeft(s); got != 0 {
		t.Errorf("time left = %s, want 0", got)
	}
}

func TestStartExamContinuesAnOpenOne(t *testing.T) {
	f := newFixture()
	first := f.startExam(t)
	f.now = f.now.Add(time.Minute)
	if again := f.startExam(t); again != first {
		t.Error("a second exam was started while the first is open")
	}
	f.now = f.now.Add(examDuration)
	if next := f.startExam(t); next == first {
		t.Error("an expired exam was continued")
	}
}

func TestStartExamErrors(t *testing.T) {
	f := newFixture()
	if _, err := f.StartExam(t.Context(), testUser, "cucina"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown subject: error = %v, want ErrNotFound", err)
	}
	f.repo.questionIDs = nil
	if _, err := f.StartExam(t.Context(), testUser, testSlug); !errors.Is(err, ErrNoQuestions) {
		t.Errorf("empty subject: error = %v, want ErrNoQuestions", err)
	}
}

func TestExamScore(t *testing.T) {
	tests := []struct {
		score       Score
		wantPercent int
		wantPass    bool
	}{
		{Score{Correct: 12, Answered: 16, Total: 16}, 75, true},
		{Score{Correct: 11, Answered: 16, Total: 16}, 68, false},
		{Score{Correct: 11, Answered: 11, Total: 16}, 68, false}, // the rest counts as wrong
		{Score{Correct: 149, Answered: 200, Total: 200}, 74, false},
		{Score{}, 0, false},
	}
	for _, tt := range tests {
		if got := tt.score.ExamPercent(); got != tt.wantPercent {
			t.Errorf("%+v: ExamPercent() = %d, want %d", tt.score, got, tt.wantPercent)
		}
		if got := tt.score.PassesExam(); got != tt.wantPass {
			t.Errorf("%+v: PassesExam() = %v, want %v", tt.score, got, tt.wantPass)
		}
	}
}

func TestMistakesWorkLikePractice(t *testing.T) {
	f := newFixture()
	if _, err := f.StartMistakes(t.Context(), testUser, testSlug); !errors.Is(err, ErrNoQuestions) {
		t.Errorf("without mistakes: error = %v, want ErrNoQuestions", err)
	}

	f.repo.mistakeIDs = []int64{102, 103}
	id, err := f.StartMistakes(t.Context(), testUser, testSlug)
	if err != nil {
		t.Fatal(err)
	}
	f.answer(t, id, 1, correctID)
	s := f.session(t, id)
	first, second := s.Items[0].QuestionID, s.Items[1].QuestionID
	if s.Mode != ModeMistakes || min(first, second) != 102 || max(first, second) != 103 {
		t.Errorf("unexpected session: %+v", s)
	}
	if !s.Reveals(1) || s.Reveals(2) {
		t.Error("want the first question revealed and the second not")
	}
	if !s.CanAnswer(2) || s.CanAnswer(1) {
		t.Error("want only the second question open")
	}
}
