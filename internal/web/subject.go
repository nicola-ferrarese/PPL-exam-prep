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

// practiceLengths are the session lengths offered on the subject page.
var practiceLengths = []int{10, 20, study.MaxPracticeQuestions}

// subjectView is the data of the subject page, which offers the study modes.
type subjectView struct {
	subjectCard
	PracticeLengths []int
	MistakeCount    int
	ExamQuestions   int
	ExamMinutes     int
	ExamIsOpen      bool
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
	_, examIsOpen, err := a.Study.OpenExam(r.Context(), v.User.ID, summary.Slug)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, subjectPage, subjectView{
		subjectCard:     newSubjectCard(summary, v.Language),
		PracticeLengths: practiceLengths,
		MistakeCount:    len(mistakes),
		ExamQuestions:   min(summary.Exam.Questions, summary.QuestionCount),
		ExamMinutes:     summary.Exam.Minutes,
		ExamIsOpen:      examIsOpen,
	})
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
