package study

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

const (
	// MaxPracticeQuestions limits the length of a practice session.
	MaxPracticeQuestions = 50

	// idleLimit ends sessions that the user walked away from.
	idleLimit = 30 * time.Minute

	// maxAnswerDuration keeps breaks from counting as study time.
	maxAnswerDuration = 5 * time.Minute
)

// Errors that callers are expected to handle.
var (
	ErrNotFound      = errors.New("not found")
	ErrNoQuestions   = errors.New("the subject has no questions")
	ErrInvalidCount  = fmt.Errorf("the number of questions must be between 1 and %d", MaxPracticeQuestions)
	ErrFinished      = errors.New("the session is finished")
	ErrNotCurrent    = errors.New("this is not the current question")
	ErrUnknownOption = errors.New("the question has no such option")
)

// Repository stores sessions. Lookups that match nothing return ErrNotFound.
type Repository interface {
	// PracticeQuestions picks up to limit question IDs of a subject: first
	// those the user never answered, then those answered longest ago.
	PracticeQuestions(ctx context.Context, userID int64, subjectSlug string, limit int) ([]int64, error)

	// CreateSession stores a new session for the subject with the given slug.
	// It ignores the session's ID and returns the new one.
	CreateSession(ctx context.Context, session Session) (int64, error)

	// Session finds a session only if it belongs to the user.
	Session(ctx context.Context, userID, sessionID int64) (Session, error)

	// SaveAnswer stores the answer to an item, and the end of the session
	// when finished is true. It returns ErrNotCurrent if the item already has
	// an answer.
	SaveAnswer(ctx context.Context, sessionID int64, number int, answer Answer, finished bool) error

	FinishSession(ctx context.Context, sessionID int64, at time.Time) error

	// Question also finds archived questions, as old sessions show them.
	Question(ctx context.Context, questionID int64) (Question, error)
}

// Service implements the study rules on top of a Repository.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService returns a ready-to-use Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// StartPractice begins a practice session and returns its ID. The session is
// shorter than count when the subject has fewer questions.
func (s *Service) StartPractice(ctx context.Context, userID int64, subjectSlug string, count int) (int64, error) {
	if count < 1 || count > MaxPracticeQuestions {
		return 0, ErrInvalidCount
	}
	questionIDs, err := s.repo.PracticeQuestions(ctx, userID, subjectSlug, count)
	if err != nil {
		return 0, fmt.Errorf("pick questions: %w", err)
	}
	if len(questionIDs) == 0 {
		return 0, ErrNoQuestions
	}

	session := Session{UserID: userID, Mode: ModePractice, StartedAt: s.now()}
	session.Subject.Slug = subjectSlug
	for i, id := range questionIDs {
		session.Items = append(session.Items, Item{Number: i + 1, QuestionID: id, ShuffleSeed: rand.Int64()})
	}
	sessionID, err := s.repo.CreateSession(ctx, session)
	if err != nil {
		return 0, fmt.Errorf("create session: %w", err)
	}
	return sessionID, nil
}

// Session returns a session of the user. A session left alone for too long is
// closed first, as if the user had finished after the last answer.
func (s *Service) Session(ctx context.Context, userID, sessionID int64) (Session, error) {
	session, err := s.repo.Session(ctx, userID, sessionID)
	if err != nil {
		return Session{}, fmt.Errorf("load session: %w", err)
	}
	lastActivity := session.lastActivity()
	if session.Finished() || s.now().Sub(lastActivity) <= idleLimit {
		return session, nil
	}
	if err := s.repo.FinishSession(ctx, session.ID, lastActivity); err != nil {
		return Session{}, fmt.Errorf("close idle session: %w", err)
	}
	session.FinishedAt = lastActivity
	return session, nil
}

// Question returns the question of an item, with its options in the order the
// user sees them.
func (s *Service) Question(ctx context.Context, item Item) (Question, error) {
	q, err := s.repo.Question(ctx, item.QuestionID)
	if err != nil {
		return Question{}, fmt.Errorf("load question: %w", err)
	}
	return q.shuffled(item.ShuffleSeed), nil
}

// Answer records the user's choice for the current question. The session ends
// with the last answer.
func (s *Service) Answer(ctx context.Context, userID, sessionID int64, number int, optionID int64) error {
	session, err := s.Session(ctx, userID, sessionID)
	if err != nil {
		return err
	}
	if session.Finished() {
		return ErrFinished
	}
	item, ok := session.Current()
	if !ok || item.Number != number {
		return ErrNotCurrent
	}
	q, err := s.repo.Question(ctx, item.QuestionID)
	if err != nil {
		return fmt.Errorf("load question: %w", err)
	}
	option, ok := q.option(optionID)
	if !ok {
		return ErrUnknownOption // the question was edited in the meantime
	}

	now := s.now()
	answer := Answer{
		OptionID: option.ID,
		Correct:  option.Correct,
		At:       now,
		// This includes reading the previous explanation, which is study
		// time as well.
		Duration: min(now.Sub(session.lastActivity()), maxAnswerDuration),
	}
	isLast := number == len(session.Items)
	if err := s.repo.SaveAnswer(ctx, session.ID, number, answer, isLast); err != nil {
		return fmt.Errorf("save answer: %w", err)
	}
	return nil
}

// Finish ends a session early. Finishing twice is not an error.
func (s *Service) Finish(ctx context.Context, userID, sessionID int64) error {
	session, err := s.Session(ctx, userID, sessionID)
	if err != nil || session.Finished() {
		return err
	}
	if err := s.repo.FinishSession(ctx, session.ID, s.now()); err != nil {
		return fmt.Errorf("finish session: %w", err)
	}
	return nil
}
