package web

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

// practiceLengths are the session lengths offered on the subject page.
var practiceLengths = []int{10, 20, study.MaxPracticeQuestions}

// subjectView is the data of the subject page.
type subjectView struct {
	subjectCard
	PracticeLengths []int
}

func (a *app) showSubject(w http.ResponseWriter, r *http.Request) {
	summary, found, err := a.findSubject(r, r.PathValue("slug"))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	a.render(w, r, http.StatusOK, subjectPage, subjectView{
		subjectCard:     newSubjectCard(summary, visitorFrom(r).Language),
		PracticeLengths: practiceLengths,
	})
}

func (a *app) findSubject(r *http.Request, slug string) (summary question.SubjectSummary, found bool, err error) {
	summaries, err := a.Subjects.SubjectSummaries(r.Context())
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
	switch {
	case errors.Is(err, study.ErrInvalidCount), errors.Is(err, study.ErrNoQuestions):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case err != nil:
		a.serverError(w, r, err)
	default:
		http.Redirect(w, r, sessionURL(sessionID), http.StatusSeeOther)
	}
}

// showPractice leads to the current question or, at the end, shows the summary.
func (a *app) showPractice(w http.ResponseWriter, r *http.Request) {
	session, ok := a.requestedSession(w, r)
	if !ok {
		return
	}
	if current, open := session.Current(); open && !session.Finished() {
		http.Redirect(w, r, questionURL(session.ID, current.Number), http.StatusSeeOther)
		return
	}
	a.render(w, r, http.StatusOK, summaryPage, newSummaryView(session, visitorFrom(r)))
}

// showQuestion shows the current question, or an earlier one with its result.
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
	current, _ := session.Current()
	canAnswer := !session.Finished() && item.Number == current.Number
	if item.Answer == nil && !canAnswer {
		http.Redirect(w, r, sessionURL(session.ID), http.StatusSeeOther)
		return
	}

	q, err := a.Study.Question(r.Context(), item)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, questionPage, newQuestionView(session, item, q, visitorFrom(r)))
}

func (a *app) answerQuestion(w http.ResponseWriter, r *http.Request) {
	sessionID, number := int64(pathNumber(r, "id")), pathNumber(r, "number")
	optionID, _ := strconv.ParseInt(r.PostFormValue("option"), 10, 64) // 0 is no option

	err := a.Study.Answer(r.Context(), visitorFrom(r).User.ID, sessionID, number, optionID)
	switch {
	case errors.Is(err, study.ErrNotFound):
		http.NotFound(w, r)
	case err == nil,
		// These come from double clicks and old tabs. The question page
		// shows the actual state, which is the best answer.
		errors.Is(err, study.ErrFinished),
		errors.Is(err, study.ErrNotCurrent),
		errors.Is(err, study.ErrUnknownOption):
		http.Redirect(w, r, questionURL(sessionID, number), http.StatusSeeOther)
	default:
		a.serverError(w, r, err)
	}
}

func (a *app) finishPractice(w http.ResponseWriter, r *http.Request) {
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

func sessionURL(sessionID int64) string {
	return fmt.Sprintf("/practice/%d", sessionID)
}

func questionURL(sessionID int64, number int) string {
	return fmt.Sprintf("/practice/%d/questions/%d", sessionID, number)
}

// questionView is the data of the question page.
type questionView struct {
	SubjectName string
	Number      int
	Score       study.Score
	Prompt      template.HTML
	Image       *imageView // nil when there is no image
	Options     []optionView
	Result      *resultView // nil until answered, so the page cannot give it away
	AnswerURL   string
	FinishURL   string // empty when the session is finished
}

type imageView struct {
	URL string
	Alt string
}

type optionView struct {
	ID     int64
	HTML   template.HTML
	Marked bool // known to be correct
	Chosen bool
}

// resultView is shown after answering.
type resultView struct {
	Correct     bool
	Explanation template.HTML // empty when there is none
	NextURL     string
	IsLast      bool
}

// newQuestionView prepares a question for the template. The texts were
// rendered from our own Markdown files without raw HTML, so they are safe to
// use as template.HTML.
func newQuestionView(s study.Session, item study.Item, q study.Question, v visitor) questionView {
	view := questionView{
		SubjectName: subjectName(s.Subject, v.Language),
		Number:      item.Number,
		Score:       s.Score(),
		Prompt:      template.HTML(q.PromptHTML),
		AnswerURL:   questionURL(s.ID, item.Number),
	}
	if !s.Finished() {
		view.FinishURL = sessionURL(s.ID) + "/finish"
	}
	if q.Image != nil {
		view.Image = &imageView{URL: imageURL(q.Image.Path), Alt: q.Image.Alt}
	}
	for _, o := range q.Options {
		option := optionView{ID: o.ID, HTML: template.HTML(o.HTML)}
		if item.Answer != nil {
			option.Marked = o.Correct
			option.Chosen = o.ID == item.Answer.OptionID
		}
		view.Options = append(view.Options, option)
	}
	if item.Answer != nil {
		view.Result = &resultView{
			Correct:     item.Answer.Correct,
			Explanation: template.HTML(q.ExplanationHTML),
			NextURL:     nextURL(s, item),
			IsLast:      item.Number == len(s.Items),
		}
	}
	return view
}

// nextURL leads to the following question, or to the summary after the last.
func nextURL(s study.Session, item study.Item) string {
	if item.Number == len(s.Items) {
		return sessionURL(s.ID)
	}
	return questionURL(s.ID, item.Number+1)
}

// summaryView is the data of the page shown when a session is over.
type summaryView struct {
	SubjectName string
	SubjectURL  string
	Score       study.Score
	Answers     []answerLink
}

// answerLink leads back to an answered question.
type answerLink struct {
	Number  int
	URL     string
	Correct bool
}

func newSummaryView(s study.Session, v visitor) summaryView {
	view := summaryView{
		SubjectName: subjectName(s.Subject, v.Language),
		SubjectURL:  subjectURL(s.Subject.Slug),
		Score:       s.Score(),
	}
	for _, item := range s.Items {
		if item.Answer != nil {
			view.Answers = append(view.Answers, answerLink{
				Number: item.Number, URL: questionURL(s.ID, item.Number), Correct: item.Answer.Correct,
			})
		}
	}
	return view
}

func subjectURL(slug string) string {
	return "/subjects/" + url.PathEscape(slug)
}
