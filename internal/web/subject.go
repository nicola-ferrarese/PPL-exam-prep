package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

// practiceLengths are the session lengths offered on the subject page, next to
// all questions of the subject.
var practiceLengths = []int{10, 20, 50}

// subjectView is the data of the subject page, which offers the study modes.
type subjectView struct {
	subjectCard
	OpenPractice    *openSessionView // nil when there is none to continue
	OpenMistakes    *openSessionView
	PracticeLengths []int // shorter than the whole subject
	AllQuestions    int   // the form value that asks for all questions
	MistakeCount    int
	ExamQuestions   int
	ExamMinutes     int
	ExamIsOpen      bool
}

// openSessionView is a session the user can continue.
type openSessionView struct {
	URL      string
	Answered int
	Total    int
}

func (a *app) showSubject(w http.ResponseWriter, r *http.Request) {
	v := visitorFrom(r)
	summary, found, err := a.findSubject(r.Context(), r.PathValue("slug"))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	mistakes, err := a.Study.Mistakes(r.Context(), v.User.ID, summary.Slug)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	openPractice, err := a.openSession(r.Context(), v.User.ID, summary.Slug, study.ModePractice)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	openMistakes, err := a.openSession(r.Context(), v.User.ID, summary.Slug, study.ModeMistakes)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	openExam, err := a.openSession(r.Context(), v.User.ID, summary.Slug, study.ModeExam)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, subjectPage, subjectView{
		subjectCard:     newSubjectCard(summary, v.Language),
		OpenPractice:    openPractice,
		OpenMistakes:    openMistakes,
		PracticeLengths: lengthsBelow(summary.QuestionCount),
		AllQuestions:    study.MaxPracticeQuestions,
		MistakeCount:    len(mistakes),
		ExamQuestions:   min(summary.Exam.Questions, summary.QuestionCount),
		ExamMinutes:     summary.Exam.Minutes,
		ExamIsOpen:      openExam != nil,
	})
}

// openSession returns nil when there is no session to continue.
func (a *app) openSession(ctx context.Context, userID int64, slug string, mode study.Mode) (*openSessionView, error) {
	session, isOpen, err := a.Study.OpenSession(ctx, userID, slug, mode)
	if err != nil || !isOpen {
		return nil, err
	}
	score := session.Score()
	return &openSessionView{URL: sessionURL(session.ID), Answered: score.Answered, Total: score.Total}, nil
}

func lengthsBelow(questionCount int) []int {
	var lengths []int
	for _, length := range practiceLengths {
		if length < questionCount {
			lengths = append(lengths, length)
		}
	}
	return lengths
}

func (a *app) findSubject(ctx context.Context, slug string) (summary question.SubjectSummary, found bool, err error) {
	summaries, err := a.Subjects.SubjectSummaries(ctx)
	if err != nil {
		return question.SubjectSummary{}, false, err
	}
	for _, s := range summaries {
		if s.Slug == slug {
			return s, true, nil
		}
	}
	return question.SubjectSummary{}, false, nil
}

func (a *app) startPractice(w http.ResponseWriter, r *http.Request) {
	// A value that is not a number becomes 0, which StartPractice refuses.
	count, _ := strconv.Atoi(r.PostFormValue("count"))
	sessionID, err := a.Study.StartPractice(r.Context(), visitorFrom(r).User.ID, r.PostFormValue("subject"), count)
	a.openStarted(w, r, sessionID, err)
}

func (a *app) startMistakes(w http.ResponseWriter, r *http.Request) {
	sessionID, err := a.Study.StartMistakes(r.Context(), visitorFrom(r).User.ID, r.PostFormValue("subject"))
	a.openStarted(w, r, sessionID, err)
}

func (a *app) startExam(w http.ResponseWriter, r *http.Request) {
	sessionID, err := a.Study.StartExam(r.Context(), visitorFrom(r).User.ID, r.PostFormValue("subject"))
	a.openStarted(w, r, sessionID, err)
}

// openStarted responds to the attempt to start a session.
func (a *app) openStarted(w http.ResponseWriter, r *http.Request, sessionID int64, err error) {
	switch {
	case errors.Is(err, study.ErrNotFound):
		http.NotFound(w, r)
	case errors.Is(err, study.ErrInvalidCount), errors.Is(err, study.ErrNoQuestions):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case err != nil:
		a.serverError(w, r, err)
	default:
		http.Redirect(w, r, sessionURL(sessionID), http.StatusSeeOther)
	}
}

func subjectURL(slug string) string {
	return "/subjects/" + url.PathEscape(slug)
}
