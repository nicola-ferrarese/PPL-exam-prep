// Package study contains the rules of answering questions: which ones to ask,
// what counts as correct and when a session ends. It knows nothing about SQL
// or HTTP.
package study

import (
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

// Mode is a way of studying.
type Mode string

const (
	// ModePractice shows the correct answer right after each question.
	ModePractice Mode = "practice"

	// ModeMistakes is practice with questions the user got wrong before.
	ModeMistakes Mode = "mistakes"

	// ModeExam has a time limit, lets the user move between questions and
	// change answers, and shows no result before the end.
	ModeExam Mode = "exam"
)

// examPassPercent is the share of correct answers needed to pass.
const examPassPercent = 75

// Session is a series of questions that one user works through.
type Session struct {
	ID         int64
	UserID     int64
	Mode       Mode
	Subject    question.Subject
	StartedAt  time.Time
	Deadline   time.Time // zero when there is no time limit
	FinishedAt time.Time // zero while the session is open
	Items      []Item
}

// Item is one question of a session.
type Item struct {
	Number      int // position in the session, starting at 1
	QuestionID  int64
	ShuffleSeed int64   // decides the order of the options
	Answer      *Answer // nil until answered
	Marked      bool    // the user wants to look at it again
}

// Answer is what the user chose. Correct is stored and not looked up again, so
// editing a question later does not rewrite history.
type Answer struct {
	OptionID int64 // 0 when the option no longer exists
	Correct  bool
	At       time.Time
	Duration time.Duration
}

// Finished reports whether the session accepts no more answers.
func (s Session) Finished() bool { return !s.FinishedAt.IsZero() }

// Item returns the question with the given number.
func (s Session) Item(number int) (Item, bool) {
	if number < 1 || number > len(s.Items) {
		return Item{}, false
	}
	return s.Items[number-1], true
}

// CanAnswer reports whether the user may answer a question now. The order is
// up to the user. Only an exam allows changing an answer, as the other modes
// have already shown the correct one.
func (s Session) CanAnswer(number int) bool {
	item, exists := s.Item(number)
	if !exists || s.Finished() {
		return false
	}
	return s.Mode == ModeExam || item.Answer == nil
}

// Reveals reports whether the user may see the correct answer to a question.
// Everything that shows results must ask this first.
func (s Session) Reveals(number int) bool {
	item, exists := s.Item(number)
	if !exists {
		return false
	}
	if s.Mode == ModeExam {
		return s.Finished()
	}
	return item.Answer != nil
}

// NextOpen returns the first question without an answer after the given number.
// It continues from the start, so skipped questions come up again, and never
// returns the given question itself. Number 0 searches from the start.
func (s Session) NextOpen(number int) (Item, bool) {
	for i := range s.Items {
		item := s.Items[(number+i)%len(s.Items)]
		if item.Answer == nil && item.Number != number {
			return item, true
		}
	}
	return Item{}, false
}

// Resume returns the question to continue with: the next one without an answer
// after the latest answer.
func (s Session) Resume() (Item, bool) {
	latest := 0
	var latestAt time.Time
	for _, item := range s.Items {
		if item.Answer != nil && !item.Answer.At.Before(latestAt) {
			latest, latestAt = item.Number, item.Answer.At
		}
	}
	return s.NextOpen(latest)
}

// Score counts the results so far.
func (s Session) Score() Score {
	score := Score{Total: len(s.Items)}
	for _, item := range s.Items {
		if item.Answer == nil {
			continue
		}
		score.Answered++
		if item.Answer.Correct {
			score.Correct++
		}
	}
	return score
}

// lastActivity is when the user last did something in this session.
func (s Session) lastActivity() time.Time {
	last := s.StartedAt
	for _, item := range s.Items {
		if item.Answer != nil && item.Answer.At.After(last) {
			last = item.Answer.At
		}
	}
	return last
}

// automaticEnd returns when the session ended without the user's doing: at the
// deadline of an exam, or with the last answer of a practice. An incomplete
// practice stays open, so that the user can continue it on another day.
func (s Session) automaticEnd(now time.Time) (end time.Time, ended bool) {
	if s.Mode == ModeExam {
		return s.Deadline, !now.Before(s.Deadline)
	}
	return s.lastActivity(), s.Score().Answered == len(s.Items)
}

// Score is the result of a session.
type Score struct {
	Correct  int
	Answered int
	Total    int
}

// Percent is the share of correct answers among the answered questions.
func (s Score) Percent() int {
	if s.Answered == 0 {
		return 0
	}
	return 100 * s.Correct / s.Answered
}

// ExamPercent is the share of correct answers among all questions. In an exam,
// a question without an answer is a wrong one.
func (s Score) ExamPercent() int {
	if s.Total == 0 {
		return 0
	}
	return 100 * s.Correct / s.Total
}

// PassesExam reports whether the score is enough to pass.
func (s Score) PassesExam() bool {
	return s.ExamPercent() >= examPassPercent
}
