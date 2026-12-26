// Package stats summarizes how a user is doing.
package stats

import (
	"context"
	"fmt"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

// historyDays is how many days the daily history covers, today included.
const historyDays = 14

// Report is everything the statistics page shows.
type Report struct {
	Total    Figures
	Subjects []SubjectFigures // in display order
	Days     []Day            // oldest first, without gaps
}

// Figures are the results of one subject or of all together.
type Figures struct {
	Bank        int // questions available
	Seen        int // of those, answered at least once
	Answered    int
	Correct     int
	Sessions    int // with at least one answer
	StudyTime   time.Duration
	Exams       int
	ExamsPassed int
}

// SubjectFigures are the results of one subject.
type SubjectFigures struct {
	Subject question.Subject
	Figures
}

// Day counts the answers given on one day.
type Day struct {
	Date    time.Time // midnight at the start of the day
	Correct int
	Wrong   int
}

// CorrectPercent is the share of correct answers.
func (f Figures) CorrectPercent() int { return percent(f.Correct, f.Answered) }

// SeenPercent is the share of the question bank answered at least once.
func (f Figures) SeenPercent() int { return percent(f.Seen, f.Bank) }

// AverageSession is the average study time of a session.
func (f Figures) AverageSession() time.Duration {
	if f.Sessions == 0 {
		return 0
	}
	return f.StudyTime / time.Duration(f.Sessions)
}

func (f Figures) plus(other Figures) Figures {
	return Figures{
		Bank:        f.Bank + other.Bank,
		Seen:        f.Seen + other.Seen,
		Answered:    f.Answered + other.Answered,
		Correct:     f.Correct + other.Correct,
		Sessions:    f.Sessions + other.Sessions,
		StudyTime:   f.StudyTime + other.StudyTime,
		Exams:       f.Exams + other.Exams,
		ExamsPassed: f.ExamsPassed + other.ExamsPassed,
	}
}

func percent(part, whole int) int {
	if whole == 0 {
		return 0
	}
	return 100 * part / whole
}

// ExamScore is the result of a finished exam.
type ExamScore struct {
	SubjectSlug string
	Score       study.Score
}

// AnswerResult tells when an answer was given and whether it was correct.
type AnswerResult struct {
	At      time.Time
	Correct bool
}

// Repository reads the results of a user. Open exams must be left out.
type Repository interface {
	CloseExpiredExams(ctx context.Context, userID int64, now time.Time) error

	// SubjectFigures returns every subject in use, without the exam fields.
	SubjectFigures(ctx context.Context, userID int64) ([]SubjectFigures, error)
	ExamScores(ctx context.Context, userID int64) ([]ExamScore, error)
	AnswersSince(ctx context.Context, userID int64, since time.Time) ([]AnswerResult, error)
}

// Service creates reports.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService returns a ready-to-use Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// Report summarizes the results of a user up to now.
func (s *Service) Report(ctx context.Context, userID int64) (Report, error) {
	now := s.now()
	if err := s.repo.CloseExpiredExams(ctx, userID, now); err != nil {
		return Report{}, fmt.Errorf("close expired exams: %w", err)
	}
	subjects, err := s.repo.SubjectFigures(ctx, userID)
	if err != nil {
		return Report{}, fmt.Errorf("load subjects: %w", err)
	}
	exams, err := s.repo.ExamScores(ctx, userID)
	if err != nil {
		return Report{}, fmt.Errorf("load exams: %w", err)
	}
	days := lastDays(now)
	answers, err := s.repo.AnswersSince(ctx, userID, days[0].Date)
	if err != nil {
		return Report{}, fmt.Errorf("load answers: %w", err)
	}

	addExams(subjects, exams)
	addAnswers(days, answers)
	report := Report{Subjects: subjects, Days: days}
	for _, subject := range subjects {
		report.Total = report.Total.plus(subject.Figures)
	}
	return report, nil
}

func addExams(subjects []SubjectFigures, exams []ExamScore) {
	bySlug := make(map[string]*SubjectFigures, len(subjects))
	for i := range subjects {
		bySlug[subjects[i].Subject.Slug] = &subjects[i]
	}
	for _, exam := range exams {
		subject, ok := bySlug[exam.SubjectSlug]
		if !ok {
			continue // the subject is no longer in use
		}
		subject.Exams++
		if exam.Score.PassesExam() {
			subject.ExamsPassed++
		}
	}
}

// lastDays returns empty days up to today, in the time zone of now. time.Date
// handles month ends and days of 23 or 25 hours.
func lastDays(now time.Time) []Day {
	days := make([]Day, historyDays)
	for i := range days {
		daysAgo := historyDays - 1 - i
		days[i].Date = time.Date(now.Year(), now.Month(), now.Day()-daysAgo, 0, 0, 0, 0, now.Location())
	}
	return days
}

func addAnswers(days []Day, answers []AnswerResult) {
	byDate := make(map[string]*Day, len(days))
	for i := range days {
		byDate[days[i].Date.Format(time.DateOnly)] = &days[i]
	}
	for _, answer := range answers {
		day, ok := byDate[answer.At.In(days[0].Date.Location()).Format(time.DateOnly)]
		if !ok {
			continue
		}
		if answer.Correct {
			day.Correct++
		} else {
			day.Wrong++
		}
	}
}
