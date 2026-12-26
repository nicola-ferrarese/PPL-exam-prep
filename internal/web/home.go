package web

import (
	"net/http"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

// subjectCard is one subject on the home page.
type subjectCard struct {
	Slug          string
	URL           string
	Name          string
	QuestionCount int
}

func (a *app) showHome(w http.ResponseWriter, r *http.Request) {
	summaries, err := a.Subjects.SubjectSummaries(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	language := visitorFrom(r).Language
	cards := make([]subjectCard, len(summaries))
	for i, s := range summaries {
		cards[i] = newSubjectCard(s, language)
	}
	a.render(w, r, http.StatusOK, homePage, cards)
}

func newSubjectCard(s question.SubjectSummary, language i18n.Language) subjectCard {
	return subjectCard{
		Slug:          s.Slug,
		URL:           subjectURL(s.Slug),
		Name:          subjectName(s.Subject, language),
		QuestionCount: s.QuestionCount,
	}
}

func subjectName(s question.Subject, language i18n.Language) string {
	if language == i18n.English {
		return s.NameEN
	}
	return s.NameIT
}
