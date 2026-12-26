package web

import (
	"fmt"
	"html/template"
	"math"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

// This file prepares study sessions for the templates.

func sessionURL(sessionID int64) string {
	return fmt.Sprintf("/sessions/%d", sessionID)
}

func finishURL(sessionID int64) string {
	return sessionURL(sessionID) + "/finish"
}

func questionURL(sessionID int64, number int) string {
	return fmt.Sprintf("/sessions/%d/questions/%d", sessionID, number)
}

// questionView is a question, with or without its result.
type questionView struct {
	SubjectName string
	Number      int
	Total       int
	Prompt      template.HTML
	Image       *imageView // nil when there is no image
	Options     []optionView
	Result      *resultView // nil while the answer must stay hidden
	AnswerURL   string
	Marked      bool
	MarkURL     string
	NextURL     string // empty when there is no other question to go to
	SessionURL  string
	FinishURL   string // empty when the session is finished
	Boxes       questionBoxes
}

// questionBoxes are the numbered links to the questions of a session.
type questionBoxes struct {
	Answered int
	Total    int
	Links    []questionLink
}

// questionLink leads to one question. It shows a result only when the session
// reveals it.
type questionLink struct {
	Number     int
	URL        string
	Current    bool // the question on this page
	Answered   bool
	HasResult  bool
	WasCorrect bool
	Marked     bool
}

// newQuestionBoxes links to every question that can be opened. Number is the
// question on the current page, or 0.
func newQuestionBoxes(s study.Session, number int) questionBoxes {
	boxes := questionBoxes{Answered: s.Score().Answered, Total: len(s.Items)}
	for _, item := range s.Items {
		if !canOpen(s, item.Number) {
			continue
		}
		link := questionLink{
			Number:    item.Number,
			URL:       questionURL(s.ID, item.Number),
			Current:   item.Number == number,
			Answered:  item.Answer != nil,
			HasResult: s.Reveals(item.Number),
			Marked:    item.Marked,
		}
		if link.HasResult {
			link.WasCorrect = link.Answered && item.Answer.Correct
		}
		boxes.Links = append(boxes.Links, link)
	}
	return boxes
}

// canOpen reports whether there is anything to see at a question. There is not
// if a practice was finished without answering it.
func canOpen(s study.Session, number int) bool {
	return s.CanAnswer(number) || s.Reveals(number)
}

// nextQuestion returns where to go after a question: in open practice to the
// next one without an answer, otherwise simply to the next one.
func nextQuestion(s study.Session, number int) (next int, ok bool) {
	if s.Mode != study.ModeExam && !s.Finished() {
		item, ok := s.NextOpen(number)
		return item.Number, ok
	}
	for next := number + 1; next <= len(s.Items); next++ {
		if canOpen(s, next) {
			return next, true
		}
	}
	return 0, false
}

type imageView struct {
	URL string
	Alt string
}

func newImageView(img *question.Image) *imageView {
	if img == nil {
		return nil
	}
	return &imageView{URL: imageURL(img.Path), Alt: img.Alt}
}

type optionView struct {
	ID     int64
	HTML   template.HTML
	Chosen bool
	Marked bool // known to be correct
}

// resultView is shown once the answer may be revealed.
type resultView struct {
	Answered         bool
	Correct          bool
	Explanation      template.HTML // empty when there is none
	ExplanationImage *imageView    // nil when there is none
	CorrectSoFar     int
}

// newQuestionView prepares a question for the template. The texts were
// rendered from our own Markdown files without raw HTML, so they are safe to
// use as template.HTML.
func newQuestionView(s study.Session, item study.Item, q study.Question, v visitor) questionView {
	reveal := s.Reveals(item.Number)
	view := questionView{
		SubjectName: subjectName(s.Subject, v.Language),
		Number:      item.Number,
		Total:       len(s.Items),
		Prompt:      template.HTML(q.PromptHTML),
		Image:       newImageView(q.Image),
		AnswerURL:   questionURL(s.ID, item.Number),
		Marked:      item.Marked,
		MarkURL:     questionURL(s.ID, item.Number) + "/mark",
		SessionURL:  sessionURL(s.ID),
		Boxes:       newQuestionBoxes(s, item.Number),
	}
	for _, o := range q.Options {
		view.Options = append(view.Options, optionView{
			ID:     o.ID,
			HTML:   template.HTML(o.HTML),
			Chosen: item.Answer != nil && item.Answer.OptionID == o.ID,
			Marked: reveal && o.Correct,
		})
	}
	if reveal {
		view.Result = &resultView{
			Answered:         item.Answer != nil,
			Correct:          item.Answer != nil && item.Answer.Correct,
			Explanation:      template.HTML(q.ExplanationHTML),
			ExplanationImage: newImageView(q.ExplanationImage),
			CorrectSoFar:     s.Score().Correct,
		}
	}
	if next, ok := nextQuestion(s, item.Number); ok {
		view.NextURL = questionURL(s.ID, next)
	}
	if !s.Finished() {
		view.FinishURL = finishURL(s.ID)
	}
	return view
}

// examStatus is the state of an open exam. It must not contain any result.
type examStatus struct {
	SubjectName string
	SessionURL  string
	FinishURL   string
	SecondsLeft int
}

func newExamStatus(s study.Session, v visitor, timeLeft time.Duration) examStatus {
	return examStatus{
		SubjectName: subjectName(s.Subject, v.Language),
		SessionURL:  sessionURL(s.ID),
		FinishURL:   finishURL(s.ID),
		// Rounded up, so that the countdown never ends before the exam.
		SecondsLeft: int(math.Ceil(timeLeft.Seconds())),
	}
}

// Clock formats the time left as minutes and seconds.
func (e examStatus) Clock() string {
	return fmt.Sprintf("%d:%02d", e.SecondsLeft/60, e.SecondsLeft%60)
}

// examView is the overview of an open exam.
type examView struct {
	Exam  examStatus
	Boxes questionBoxes
}

// examQuestionView is a question of an open exam.
type examQuestionView struct {
	questionView
	PreviousURL string // empty at the first question
	Exam        examStatus
}

func newExamQuestionView(s study.Session, item study.Item, q study.Question, v visitor, timeLeft time.Duration) examQuestionView {
	view := examQuestionView{
		questionView: newQuestionView(s, item, q, v),
		Exam:         newExamStatus(s, v, timeLeft),
	}
	if item.Number > 1 {
		view.PreviousURL = questionURL(s.ID, item.Number-1)
	}
	return view
}

// summaryView is the data of the page shown when a session is over.
type summaryView struct {
	SubjectName string
	SubjectURL  string
	IsExam      bool
	Passed      bool // only for exams
	Percent     int
	Correct     int
	OutOf       int
	Boxes       questionBoxes
}

func newSummaryView(s study.Session, v visitor) summaryView {
	score := s.Score()
	view := summaryView{
		SubjectName: subjectName(s.Subject, v.Language),
		SubjectURL:  subjectURL(s.Subject.Slug),
		Percent:     score.Percent(),
		Correct:     score.Correct,
		OutOf:       score.Answered,
		Boxes:       newQuestionBoxes(s, 0),
	}
	if s.Mode == study.ModeExam {
		view.IsExam = true
		view.Passed = score.PassesExam()
		view.Percent = score.ExamPercent()
		view.OutOf = score.Total
	}
	return view
}
