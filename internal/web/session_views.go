package web

import (
	"fmt"
	"html/template"
	"math"
	"time"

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
	PreviousURL string // empty at the first question
	NextURL     string // after the last question, this leads to the session
	FinishURL   string // empty when the session is finished
}

type imageView struct {
	URL string
	Alt string
}

type optionView struct {
	ID     int64
	HTML   template.HTML
	Chosen bool
	Marked bool // known to be correct
}

// resultView is shown once the answer may be revealed.
type resultView struct {
	Answered     bool
	Correct      bool
	Explanation  template.HTML // empty when there is none
	CorrectSoFar int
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
		AnswerURL:   questionURL(s.ID, item.Number),
		NextURL:     sessionURL(s.ID),
	}
	if q.Image != nil {
		view.Image = &imageView{URL: imageURL(q.Image.Path), Alt: q.Image.Alt}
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
			Answered:     item.Answer != nil,
			Correct:      item.Answer != nil && item.Answer.Correct,
			Explanation:  template.HTML(q.ExplanationHTML),
			CorrectSoFar: s.Score().Correct,
		}
	}
	if item.Number > 1 {
		view.PreviousURL = questionURL(s.ID, item.Number-1)
	}
	if item.Number < len(s.Items) {
		view.NextURL = questionURL(s.ID, item.Number+1)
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
	Answered    int
	Total       int
	Questions   []examQuestionLink
}

// examQuestionLink leads to a question of an open exam.
type examQuestionLink struct {
	Number   int
	URL      string
	Answered bool
}

func newExamStatus(s study.Session, v visitor, timeLeft time.Duration) examStatus {
	status := examStatus{
		SubjectName: subjectName(s.Subject, v.Language),
		SessionURL:  sessionURL(s.ID),
		FinishURL:   finishURL(s.ID),
		// Rounded up, so that the countdown never ends before the exam.
		SecondsLeft: int(math.Ceil(timeLeft.Seconds())),
		Answered:    s.Score().Answered,
		Total:       len(s.Items),
	}
	for _, item := range s.Items {
		status.Questions = append(status.Questions, examQuestionLink{
			Number: item.Number, URL: questionURL(s.ID, item.Number), Answered: item.Answer != nil,
		})
	}
	return status
}

// Clock formats the time left as minutes and seconds.
func (e examStatus) Clock() string {
	return fmt.Sprintf("%d:%02d", e.SecondsLeft/60, e.SecondsLeft%60)
}

// examView is the overview of an open exam.
type examView struct {
	Exam examStatus
}

// examQuestionView is a question of an open exam.
type examQuestionView struct {
	questionView
	Exam examStatus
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
	Answers     []answerLink
}

// answerLink leads back to a question with its result.
type answerLink struct {
	Number  int
	URL     string
	Correct bool
}

func newSummaryView(s study.Session, v visitor) summaryView {
	score := s.Score()
	view := summaryView{
		SubjectName: subjectName(s.Subject, v.Language),
		SubjectURL:  subjectURL(s.Subject.Slug),
		Percent:     score.Percent(),
		Correct:     score.Correct,
		OutOf:       score.Answered,
	}
	if s.Mode == study.ModeExam {
		view.IsExam = true
		view.Passed = score.PassesExam()
		view.Percent = score.ExamPercent()
		view.OutOf = score.Total
	}
	for _, item := range s.Items {
		if s.Reveals(item.Number) {
			view.Answers = append(view.Answers, answerLink{
				Number:  item.Number,
				URL:     questionURL(s.ID, item.Number),
				Correct: item.Answer != nil && item.Answer.Correct,
			})
		}
	}
	return view
}
