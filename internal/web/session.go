package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

// These handlers serve every study mode. What may be answered or revealed is
// decided by study.Session, never here.

// showSession shows the result of a finished session. An open exam gets an
// overview, and open practice continues where the user left off.
func (a *app) showSession(w http.ResponseWriter, r *http.Request) {
	session, ok := a.requestedSession(w, r)
	if !ok {
		return
	}
	v := visitorFrom(r)
	if session.Finished() {
		a.render(w, r, http.StatusOK, summaryPage, newSummaryView(session, v))
		return
	}
	if session.Mode == study.ModeExam {
		a.render(w, r, http.StatusOK, examPage, examView{
			Exam:  newExamStatus(session, v, a.Study.TimeLeft(session)),
			Boxes: newQuestionBoxes(session, 0),
		})
		return
	}
	next, _ := session.Resume() // open practice always has one
	http.Redirect(w, r, questionURL(session.ID, next.Number), http.StatusSeeOther)
}

// showQuestion shows a question to answer, or one with its result.
func (a *app) showQuestion(w http.ResponseWriter, r *http.Request) {
	session, ok := a.requestedSession(w, r)
	if !ok {
		return
	}
	item, ok := session.Item(pathNumber(r, "number"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !canOpen(session, item.Number) {
		http.Redirect(w, r, sessionURL(session.ID), http.StatusSeeOther)
		return
	}
	q, err := a.Study.Question(r.Context(), item)
	if err != nil {
		a.serverError(w, r, err)
		return
	}

	v := visitorFrom(r)
	if session.Mode == study.ModeExam && !session.Finished() {
		view := newExamQuestionView(session, item, q, v, a.Study.TimeLeft(session))
		a.render(w, r, http.StatusOK, examQuestionPage, view)
		return
	}
	a.render(w, r, http.StatusOK, questionPage, newQuestionView(session, item, q, v))
}

func (a *app) answerQuestion(w http.ResponseWriter, r *http.Request) {
	sessionID, number := int64(pathNumber(r, "id")), pathNumber(r, "number")
	optionID, _ := strconv.ParseInt(r.PostFormValue("option"), 10, 64) // 0 is no option

	err := a.Study.Answer(r.Context(), visitorFrom(r).User.ID, sessionID, number, optionID)
	switch {
	case errors.Is(err, study.ErrNotFound):
		http.NotFound(w, r)
	case errors.Is(err, study.ErrFinished): // e.g. the time is up
		http.Redirect(w, r, sessionURL(sessionID), http.StatusSeeOther)
	case err == nil,
		// These come from double clicks and old tabs. The question page
		// shows the actual state, which is the best answer.
		errors.Is(err, study.ErrNotAnswerable),
		errors.Is(err, study.ErrUnknownOption):
		http.Redirect(w, r, questionURL(sessionID, number), http.StatusSeeOther)
	default:
		a.serverError(w, r, err)
	}
}

func (a *app) markQuestion(w http.ResponseWriter, r *http.Request) {
	sessionID, number := int64(pathNumber(r, "id")), pathNumber(r, "number")
	marked := r.PostFormValue("marked") == "true"
	err := a.Study.Mark(r.Context(), visitorFrom(r).User.ID, sessionID, number, marked)
	switch {
	case errors.Is(err, study.ErrNotFound):
		http.NotFound(w, r)
	case err != nil:
		a.serverError(w, r, err)
	default:
		http.Redirect(w, r, questionURL(sessionID, number), http.StatusSeeOther)
	}
}

func (a *app) finishSession(w http.ResponseWriter, r *http.Request) {
	sessionID := int64(pathNumber(r, "id"))
	err := a.Study.Finish(r.Context(), visitorFrom(r).User.ID, sessionID)
	switch {
	case errors.Is(err, study.ErrNotFound):
		http.NotFound(w, r)
	case err != nil:
		a.serverError(w, r, err)
	default:
		http.Redirect(w, r, sessionURL(sessionID), http.StatusSeeOther)
	}
}

// requestedSession loads the session named in the URL. When it returns false,
// it has already sent the response.
func (a *app) requestedSession(w http.ResponseWriter, r *http.Request) (study.Session, bool) {
	session, err := a.Study.Session(r.Context(), visitorFrom(r).User.ID, int64(pathNumber(r, "id")))
	switch {
	case errors.Is(err, study.ErrNotFound):
		http.NotFound(w, r)
	case err != nil:
		a.serverError(w, r, err)
	default:
		return session, true
	}
	return study.Session{}, false
}

// pathNumber reads a number from the URL. Anything else becomes 0, which no
// session or question uses, so it leads to "not found".
func pathNumber(r *http.Request, name string) int {
	n, _ := strconv.Atoi(r.PathValue(name))
	return n
}
