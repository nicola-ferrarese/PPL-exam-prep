package store

import (
	"slices"
	"testing"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

func TestSubjectSummaries(t *testing.T) {
	s := openTestStore(t)
	bank := testBank(testQuestion("met-001", "Uno?"), testQuestion("met-002", "Due?"))
	meteorology := bank.Subjects[0]
	navigation := question.Subject{
		Slug: "navigazione", NameIT: "Navigazione", NameEN: "Navigation",
		Exam: question.ExamRules{Questions: 10, Minutes: 15},
	}
	bank.Subjects = []question.Subject{navigation, meteorology}
	replaceBank(t, s, bank)
	bank.Questions = bank.Questions[:1] // archives met-002
	replaceBank(t, s, bank)

	got, err := s.SubjectSummaries(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []question.SubjectSummary{
		{Subject: navigation, QuestionCount: 0},
		{Subject: meteorology, QuestionCount: 1},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
