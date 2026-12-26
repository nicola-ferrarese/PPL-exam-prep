package study

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

const (
	// MaxPracticeQuestions limits the length of a practice session. It is far
	// more than any subject has, so it also serves to ask for all questions.
	MaxPracticeQuestions = 1000

	// maxAnswerDuration keeps breaks from counting as study time.
	maxAnswerDuration = 5 * time.Minute
)

// Errors that callers are expected to handle.
var (
	ErrNotFound      = errors.New("not found")
	ErrNoQuestions   = errors.New("the subject has no questions")
	ErrInvalidCount  = fmt.Errorf("the number of questions must be between 1 and %d", MaxPracticeQuestions)
	ErrFinished      = errors.New("the session is finished")
	ErrNotAnswerable = errors.New("this question cannot be answered now")
	ErrUnknownOption = errors.New("the question has no such option")
)

// Repository stores sessions. Lookups that match nothing return ErrNotFound.
type Repository interface {
	// PracticeQuestions picks up to limit question IDs of a subject: first
	// those the user never answered, then those answered longest ago. Both
	// groups are in random order.
	PracticeQuestions(ctx context.Context, userID int64, subjectSlug string, limit int) ([]int64, error)

	// MistakeQuestions picks up to limit question IDs of a subject whose
	// latest answer by the user was wrong. Open exams do not count, as this
	// would reveal their results.
	MistakeQuestions(ctx context.Context, userID int64, subjectSlug string, limit int) ([]int64, error)

	// ExamQuestions picks up to limit random question IDs of a subject.
	ExamQuestions(ctx context.Context, subjectSlug string, limit int) ([]int64, error)

	Subject(ctx context.Context, slug string) (question.Subject, error)

	// CreateSession stores a new session for the subject with the given slug.
	// It ignores the session's ID and returns the new one. An open session of
	// the same user, subject and mode ends, so there is never more than one.
	CreateSession(ctx context.Context, session Session) (int64, error)

	// Session finds a session only if it belongs to the user.
	Session(ctx context.Context, userID, sessionID int64) (Session, error)

	// SaveAnswer stores the answer to an item. It returns ErrNotAnswerable if
	// the item already has an answer.
	SaveAnswer(ctx context.Context, sessionID int64, number int, answer Answer) error

	// ChangeAnswer stores the answer to an item, replacing an earlier one. It
	// returns ErrFinished if the session has ended.
	ChangeAnswer(ctx context.Context, sessionID int64, number int, answer Answer) error

	// MarkItem sets or removes the mark of an item.
	MarkItem(ctx context.Context, sessionID int64, number int, marked bool) error

	// OpenSession returns the ID of the user's unfinished session in a subject.
	OpenSession(ctx context.Context, userID int64, subjectSlug string, mode Mode) (int64, error)

	FinishSession(ctx context.Context, sessionID int64, at time.Time) error

	// CloseExpiredExams finishes the user's open exams past their deadline.
	CloseExpiredExams(ctx context.Context, userID int64, now time.Time) error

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
// shorter than count when the subject has fewer questions. It replaces a
// practice that is still open.
func (s *Service) StartPractice(ctx context.Context, userID int64, subjectSlug string, count int) (int64, error) {
	if count < 1 || count > MaxPracticeQuestions {
		return 0, ErrInvalidCount
	}
	questionIDs, err := s.repo.PracticeQuestions(ctx, userID, subjectSlug, count)
	if err != nil {
		return 0, fmt.Errorf("pick questions: %w", err)
	}
	return s.start(ctx, Session{UserID: userID, Mode: ModePractice, Subject: question.Subject{Slug: subjectSlug}}, questionIDs)
}

// Mistakes returns the questions of a subject the user should review, up to
// the maximum length of a session.
func (s *Service) Mistakes(ctx context.Context, userID int64, subjectSlug string) ([]int64, error) {
	// The mistakes of a forgotten exam count as soon as its time is up.
	if err := s.repo.CloseExpiredExams(ctx, userID, s.now()); err != nil {
		return nil, fmt.Errorf("close expired exams: %w", err)
	}
	questionIDs, err := s.repo.MistakeQuestions(ctx, userID, subjectSlug, MaxPracticeQuestions)
	if err != nil {
		return nil, fmt.Errorf("find mistakes: %w", err)
	}
	return questionIDs, nil
}

// StartMistakes begins a session with the user's mistakes and returns its ID.
func (s *Service) StartMistakes(ctx context.Context, userID int64, subjectSlug string) (int64, error) {
	questionIDs, err := s.Mistakes(ctx, userID, subjectSlug)
	if err != nil {
		return 0, err
	}
	rand.Shuffle(len(questionIDs), func(i, j int) {
		questionIDs[i], questionIDs[j] = questionIDs[j], questionIDs[i]
	})
	return s.start(ctx, Session{UserID: userID, Mode: ModeMistakes, Subject: question.Subject{Slug: subjectSlug}}, questionIDs)
}

// StartExam begins an exam and returns its ID. An exam that is still open is
// continued, so leaving and starting again gives no extra time.
func (s *Service) StartExam(ctx context.Context, userID int64, subjectSlug string) (int64, error) {
	open, isOpen, err := s.OpenSession(ctx, userID, subjectSlug, ModeExam)
	if err != nil || isOpen {
		return open.ID, err
	}
	subject, err := s.repo.Subject(ctx, subjectSlug)
	if err != nil {
		return 0, fmt.Errorf("load subject: %w", err)
	}
	questionIDs, err := s.repo.ExamQuestions(ctx, subjectSlug, subject.Exam.Questions)
	if err != nil {
		return 0, fmt.Errorf("pick questions: %w", err)
	}
	return s.start(ctx, Session{
		UserID:   userID,
		Mode:     ModeExam,
		Subject:  subject,
		Deadline: s.now().Add(time.Duration(subject.Exam.Minutes) * time.Minute),
	}, questionIDs)
}

// OpenSession returns the session the user can still continue, if any.
func (s *Service) OpenSession(ctx context.Context, userID int64, subjectSlug string, mode Mode) (session Session, isOpen bool, err error) {
	sessionID, err := s.repo.OpenSession(ctx, userID, subjectSlug, mode)
	if errors.Is(err, ErrNotFound) {
		return Session{}, false, nil
	}
	if err != nil {
		return Session{}, false, fmt.Errorf("find open session: %w", err)
	}
	session, err = s.Session(ctx, userID, sessionID) // closes it if it should have ended
	if err != nil {
		return Session{}, false, err
	}
	return session, !session.Finished(), nil
}

// start completes a new session with its questions and stores it.
func (s *Service) start(ctx context.Context, session Session, questionIDs []int64) (int64, error) {
	if len(questionIDs) == 0 {
		return 0, ErrNoQuestions
	}
	session.StartedAt = s.now()
	for i, id := range questionIDs {
		session.Items = append(session.Items, Item{Number: i + 1, QuestionID: id, ShuffleSeed: rand.Int64()})
	}
	sessionID, err := s.repo.CreateSession(ctx, session)
	if err != nil {
		return 0, fmt.Errorf("create session: %w", err)
	}
	return sessionID, nil
}

// Session returns a session of the user. If it should have ended by now, it is
// closed first.
func (s *Service) Session(ctx context.Context, userID, sessionID int64) (Session, error) {
	session, err := s.repo.Session(ctx, userID, sessionID)
	if err != nil {
		return Session{}, fmt.Errorf("load session: %w", err)
	}
	end, ended := session.automaticEnd(s.now())
	if session.Finished() || !ended {
		return session, nil
	}
	if err := s.repo.FinishSession(ctx, session.ID, end); err != nil {
		return Session{}, fmt.Errorf("close session: %w", err)
	}
	session.FinishedAt = end
	return session, nil
}

// TimeLeft returns how long the user can still work on an exam.
func (s *Service) TimeLeft(session Session) time.Duration {
	return max(0, session.Deadline.Sub(s.now()))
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

// Answer records the user's choice for a question.
func (s *Service) Answer(ctx context.Context, userID, sessionID int64, number int, optionID int64) error {
	session, err := s.Session(ctx, userID, sessionID)
	if err != nil {
		return err
	}
	if session.Finished() {
		return ErrFinished
	}
	if !session.CanAnswer(number) {
		return ErrNotAnswerable
	}
	item, _ := session.Item(number) // CanAnswer made sure that it exists
	answer, err := s.evaluate(ctx, session, item, optionID)
	if err != nil {
		return err
	}

	if session.Mode == ModeExam {
		err = s.repo.ChangeAnswer(ctx, session.ID, number, answer)
	} else {
		err = s.repo.SaveAnswer(ctx, session.ID, number, answer)
	}
	if err != nil {
		return fmt.Errorf("save answer: %w", err)
	}
	return nil
}

// evaluate turns the chosen option into an answer with its result.
func (s *Service) evaluate(ctx context.Context, session Session, item Item, optionID int64) (Answer, error) {
	q, err := s.repo.Question(ctx, item.QuestionID)
	if err != nil {
		return Answer{}, fmt.Errorf("load question: %w", err)
	}
	option, ok := q.option(optionID)
	if !ok {
		return Answer{}, ErrUnknownOption // the question was edited in the meantime
	}

	now := s.now()
	// This includes reading the previous explanation, which is study time too.
	duration := min(now.Sub(session.lastActivity()), maxAnswerDuration)
	if item.Answer != nil {
		duration += item.Answer.Duration // the time before changing the answer
	}
	return Answer{OptionID: option.ID, Correct: option.Correct, At: now, Duration: duration}, nil
}

// Mark sets or removes the user's mark on a question. It says nothing about the
// answer, so it is allowed at any time.
func (s *Service) Mark(ctx context.Context, userID, sessionID int64, number int, marked bool) error {
	session, err := s.Session(ctx, userID, sessionID)
	if err != nil {
		return err
	}
	if _, exists := session.Item(number); !exists {
		return ErrNotFound
	}
	if err := s.repo.MarkItem(ctx, session.ID, number, marked); err != nil {
		return fmt.Errorf("mark question: %w", err)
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
