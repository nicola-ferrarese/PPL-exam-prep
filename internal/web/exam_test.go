package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

var meteorology = url.Values{"subject": {"meteorologia"}}

// startExam logs in and starts an exam. It returns the session's URL.
func (b *browser) startExam() string {
	b.t.Helper()
	b.login()
	p := b.post("/exams", meteorology)
	if p.status != http.StatusSeeOther {
		b.t.Fatalf("start exam: status %d", p.status)
	}
	return p.location
}

func TestExamFromStartToEnd(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	exam := b.startExam()
	first, third := exam+"/questions/1", exam+"/questions/3"

	b.get(exam).wantPage(t, http.StatusOK, "Risposte date: 0 su 3")
	b.get(exam).wantPage(t, http.StatusOK, "<exam-timer")
	b.answer(third, "Giusta").wantRedirect(t, third)
	b.answer(first, "Errata").wantRedirect(t, first)
	b.answer(first, "Giusta").wantRedirect(t, first) // changed
	b.get(exam).wantPage(t, http.StatusOK, "Risposte date: 2 su 3")

	b.post(exam+"/finish", nil).wantRedirect(t, exam)
	b.get(exam).wantPage(t, http.StatusOK, "66%")
	b.get(exam).wantPage(t, http.StatusOK, "2 corrette su 3")
	b.get(exam).wantPage(t, http.StatusOK, "Esame non superato")
	b.get(first).wantPage(t, http.StatusOK, "✓ Corretto!")
	b.get(exam+"/questions/2").wantPage(t, http.StatusOK, "✗ Non risposta")
}

func TestPassedExam(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	exam := b.startExam()
	for _, number := range []string{"1", "2", "3"} {
		b.answer(exam+"/questions/"+number, "Giusta")
	}
	b.post(exam+"/finish", nil)
	b.get(exam).wantPage(t, http.StatusOK, "Esame superato")
}

// Right and wrong answers must look the same until the exam is handed in.
func TestOpenExamGivesNoClues(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	exam := b.startExam()
	b.answer(exam+"/questions/1", "Giusta")
	b.answer(exam+"/questions/2", "Errata")

	for _, path := range []string{exam, exam + "/questions/1", exam + "/questions/2", exam + "/questions/3"} {
		wantNoClues(t, b.get(path).body)
	}
	b.get(exam+"/questions/3").wantBoxes(t, "1answered 2answered [3]")
	for _, path := range []string{"/questions/1", "/questions/2"} {
		if got := strings.Count(b.get(exam+path).body, `aria-pressed="true">`); got != 2 { // the option and the language
			t.Errorf("%s: %d pressed buttons, want the chosen option to be marked", path, got)
		}
	}
	b.get("/subjects/meteorologia").wantPage(t, http.StatusOK, "Nessun errore da ripassare.")
}

func TestOpenExamIsContinued(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	b.login()
	b.get("/subjects/meteorologia").wantPage(t, http.StatusOK, "Inizia l&#39;esame")
	exam := b.startExam()
	b.get("/subjects/meteorologia").wantPage(t, http.StatusOK, "Continua l&#39;esame")
	b.post("/exams", meteorology).wantRedirect(t, exam)
}

func TestAnswerAfterHandingIn(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	exam := b.startExam()
	option := b.get(exam+"/questions/1").optionValue(t, "Giusta")
	b.post(exam+"/finish", nil)

	b.post(exam+"/questions/1", url.Values{"option": {option}}).wantRedirect(t, exam)
	b.get(exam).wantPage(t, http.StatusOK, "0 corrette su 3")
}

func TestReviewMistakes(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	practice := b.startPractice()
	b.answer(practice+"/questions/1", "Errata")

	b.get("/subjects/meteorologia").wantPage(t, http.StatusOK, "Domande da ripassare: 1")
	review := b.post("/mistakes", meteorology).location
	b.get(review+"/questions/1").wantPage(t, http.StatusOK, "Domanda 1 di 1")
	b.answer(review+"/questions/1", "Giusta")
	b.get(review+"/questions/1").wantPage(t, http.StatusOK, "✓ Corretto!")
	b.get("/subjects/meteorologia").wantPage(t, http.StatusOK, "Nessun errore da ripassare.")
}

func TestStartErrors(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	b.login()
	if got := b.post("/mistakes", meteorology).status; got != http.StatusBadRequest {
		t.Errorf("review without mistakes: status = %d, want 400", got)
	}
	if got := b.post("/exams", url.Values{"subject": {"cucina"}}).status; got != http.StatusNotFound {
		t.Errorf("exam in an unknown subject: status = %d, want 404", got)
	}
}
