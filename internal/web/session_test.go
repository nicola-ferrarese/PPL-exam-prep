package web

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
)

// An option is a button in an exam and a radio button in a practice.
var optionButton = regexp.MustCompile(`name="option" value="(\d+)"[^>]*>(?:<span>)?(\w+)<`)

// optionValue returns the form value of the option with the given text.
func (p page) optionValue(t *testing.T, text string) string {
	t.Helper()
	for _, match := range optionButton.FindAllStringSubmatch(p.body, -1) {
		if match[2] == text {
			return match[1]
		}
	}
	t.Fatalf("no option %q in:\n%s", text, p.body)
	return ""
}

// startPractice logs in and starts a session. It returns the session's URL.
func (b *browser) startPractice() string {
	b.t.Helper()
	b.login()
	p := b.post("/practice", url.Values{"subject": {"meteorologia"}, "count": {"10"}})
	if p.status != http.StatusSeeOther || !strings.HasPrefix(p.location, "/sessions/") {
		b.t.Fatalf("start practice: status %d to %q", p.status, p.location)
	}
	return p.location
}

// answer opens a question and chooses the option with the given text.
func (b *browser) answer(questionURL, text string) page {
	b.t.Helper()
	option := b.get(questionURL).optionValue(b.t, text)
	return b.post(questionURL, url.Values{"option": {option}})
}

func TestPracticeFromStartToEnd(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	session := b.startPractice()
	first, second, third := session+"/questions/1", session+"/questions/2", session+"/questions/3"

	b.get(session).wantRedirect(t, first)
	b.get(first).wantPage(t, http.StatusOK, "Domanda 1 di 3")

	b.answer(first, "Giusta").wantRedirect(t, first)
	b.get(first).wantPage(t, http.StatusOK, "✓ Corretto!")
	b.get(first).wantPage(t, http.StatusOK, "<p>Perché sì.</p>")
	b.get(first).wantPage(t, http.StatusOK, `href="`+second+`"`)

	b.answer(second, "Errata").wantRedirect(t, second)
	b.get(second).wantPage(t, http.StatusOK, "✗ Sbagliato")
	b.get(second).wantPage(t, http.StatusOK, "✗ La tua risposta")

	b.answer(third, "Giusta").wantRedirect(t, third)
	b.get(third).wantPage(t, http.StatusOK, "Vedi il risultato")

	b.get(session).wantPage(t, http.StatusOK, "66%")
	b.get(session).wantPage(t, http.StatusOK, "2 corrette su 3")
}

// wantNoClues checks that a page does not tell which option is correct.
func wantNoClues(t *testing.T, body string) {
	t.Helper()
	for _, clue := range []string{"Perché sì", "correct", "Corrett", "wrong", "Risposta corretta", "verdict", "met-00"} {
		if strings.Contains(body, clue) {
			t.Errorf("the page contains %q:\n%s", clue, body)
		}
	}
}

func TestOpenQuestionDoesNotRevealTheAnswer(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	body := b.get(b.startPractice() + "/questions/1").body
	wantNoClues(t, body)
}

func TestPracticeAsksToCheckTheAnswer(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	first := b.startPractice() + "/questions/1"
	b.get(first).wantPage(t, http.StatusOK, `<input type="radio" name="option"`)
	b.get(first).wantPage(t, http.StatusOK, "Controlla la risposta</button>")

	b.answer(first, "Giusta")
	if strings.Contains(b.get(first).body, "Controlla la risposta") {
		t.Error("an answered question can be checked again")
	}
}

func TestAnswerCannotBeChanged(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	first := b.startPractice() + "/questions/1"
	right := b.get(first).optionValue(t, "Giusta")
	b.answer(first, "Errata")

	b.post(first, url.Values{"option": {right}}).wantRedirect(t, first)
	b.get(first).wantPage(t, http.StatusOK, "✗ Sbagliato")
}

func TestInvalidOptionShowsTheQuestionAgain(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	first := b.startPractice() + "/questions/1"
	for _, option := range []string{"", "x", "999999"} {
		b.post(first, url.Values{"option": {option}}).wantRedirect(t, first)
		b.get(first).wantPage(t, http.StatusOK, `name="option"`)
	}
}

// boxes returns the classes and numbers of the question boxes on a page.
func (p page) boxes() string {
	box := regexp.MustCompile(`<li><a class="([\w ]*)" href="[^"]+"( aria-current="true")?[^>]*>(\d+)`)
	var found []string
	for _, match := range box.FindAllStringSubmatch(p.body, -1) {
		text := match[3] + strings.ReplaceAll(match[1], " ", "+")
		if match[2] != "" {
			text = "[" + text + "]"
		}
		found = append(found, text)
	}
	return strings.Join(found, " ")
}

func (p page) wantBoxes(t *testing.T, want string) {
	t.Helper()
	if got := p.boxes(); got != want {
		t.Errorf("boxes = %q, want %q", got, want)
	}
}

func TestQuestionsInAnyOrder(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	session := b.startPractice()
	first, second, third := session+"/questions/1", session+"/questions/2", session+"/questions/3"
	b.get(first).wantBoxes(t, "[1] 2 3")
	b.get(first).wantPage(t, http.StatusOK, `href="`+second+`">Salta la domanda`)

	b.answer(third, "Giusta").wantRedirect(t, third)
	b.get(third).wantBoxes(t, "1 2 [3correct]")
	b.get(third).wantPage(t, http.StatusOK, `href="`+first+`">Prossima domanda`)

	b.answer(second, "Errata").wantRedirect(t, second)
	p := b.get(first)
	p.wantBoxes(t, "[1] 2wrong 3correct")
	if strings.Contains(p.body, "Salta la domanda") {
		t.Error("the last open question can be skipped")
	}

	b.post(session+"/finish", nil).wantRedirect(t, session)
	b.get(session).wantBoxes(t, "2wrong 3correct") // question 1 has nothing to show
	b.get(second).wantBoxes(t, "[2wrong] 3correct")
}

func TestMarkQuestion(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	session := b.startPractice()
	first := session + "/questions/1"
	mark, unmark := url.Values{"marked": {"true"}}, url.Values{"marked": {"false"}}

	b.get(first).wantPage(t, http.StatusOK, `name="marked" value="true" aria-pressed="false"`)
	b.post(first+"/mark", mark).wantRedirect(t, first)
	b.get(first).wantBoxes(t, "[1+marked] 2 3")
	b.get(first).wantPage(t, http.StatusOK, `name="marked" value="false" aria-pressed="true"`)

	b.answer(first, "Errata")
	b.get(first).wantBoxes(t, "[1wrong+marked] 2 3")
	b.post(session+"/finish", nil)
	b.get(session).wantBoxes(t, "1wrong+marked")
	b.post(first+"/mark", unmark).wantRedirect(t, first)
	b.get(first).wantBoxes(t, "[1wrong]")

	b.post(session+"/questions/4/mark", mark).wantPage(t, http.StatusNotFound, "")
}

func TestContinuePractice(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	const subject = "/subjects/meteorologia"
	session := b.startPractice()
	b.answer(session+"/questions/1", "Errata")
	b.get(subject).wantPage(t, http.StatusOK, `href="`+session+`">Continua (1 su 3)`)
	b.get(session).wantRedirect(t, session+"/questions/2")

	review := b.post("/mistakes", meteorology).location
	b.get(subject).wantPage(t, http.StatusOK, `href="`+review+`">Continua (0 su 1)`)

	b.post(session+"/finish", nil)
	if body := b.get(subject).body; strings.Contains(body, `href="`+session+`"`) {
		t.Error("a finished practice can be continued")
	}
}

func TestPracticeLengths(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	b.login()
	p := b.get("/subjects/meteorologia")
	p.wantPage(t, http.StatusOK, `<option value="1000">Tutte (3)</option>`)
	if strings.Contains(p.body, "<option>10</option>") {
		t.Error("offers more questions than there are")
	}
	all := b.post("/practice", url.Values{"subject": {"meteorologia"}, "count": {"1000"}}).location
	b.get(all+"/questions/1").wantBoxes(t, "[1] 2 3")
	two := b.post("/practice", url.Values{"subject": {"meteorologia"}, "count": {"2"}}).location
	b.get(two+"/questions/1").wantBoxes(t, "[1] 2")

	if got := lengthsBelow(21); !slices.Equal(got, []int{10, 20}) {
		t.Errorf("lengthsBelow(21) = %v, want 10 and 20", got)
	}
}

func TestUnknownQuestions(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	session := b.startPractice()
	b.get(session+"/questions/4").wantPage(t, http.StatusNotFound, "")
	b.get(session+"/questions/x").wantPage(t, http.StatusNotFound, "")
}

func TestFinishPracticeEarly(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	session := b.startPractice()
	b.post(session+"/finish", nil).wantRedirect(t, session)
	b.get(session).wantPage(t, http.StatusOK, "Non hai risposto a nessuna domanda.")
	b.get(session+"/questions/1").wantRedirect(t, session)
}

func TestPracticeIsPrivate(t *testing.T) {
	options := newTestApp(t)
	session := openBrowser(t, options).startPractice()

	_, err := options.Auth.Register(t.Context(), auth.Registration{
		Username: "anna", Password: testPassword, Role: auth.RoleAdmin, Language: "it",
	})
	if err != nil {
		t.Fatal(err)
	}
	other := openBrowser(t, options)
	other.post("/login", credentials("anna", testPassword)).wantRedirect(t, "/")

	for _, path := range []string{session, session + "/questions/1"} {
		if got := other.get(path).status; got != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, got)
		}
	}
	for _, path := range []string{session + "/questions/1", session + "/questions/1/mark", session + "/finish"} {
		if got := other.post(path, nil).status; got != http.StatusNotFound {
			t.Errorf("POST %s = %d, want 404", path, got)
		}
	}
}

func TestStartPracticeRejectsBadForms(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	b.login()
	for _, form := range []url.Values{
		{"subject": {"meteorologia"}},
		{"subject": {"meteorologia"}, "count": {"many"}},
		{"subject": {"meteorologia"}, "count": {"1001"}},
		{"subject": {"cucina"}, "count": {"10"}},
	} {
		if got := b.post("/practice", form).status; got != http.StatusBadRequest {
			t.Errorf("%v: status = %d, want 400", form, got)
		}
	}
}

func TestSubjectPage(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	b.get("/subjects/meteorologia").wantRedirect(t, "/login?next=%2Fsubjects%2Fmeteorologia")
	b.login()
	b.get("/").wantPage(t, http.StatusOK, `href="/subjects/meteorologia"`)
	b.get("/subjects/meteorologia").wantPage(t, http.StatusOK, "Numero di domande")
	b.get("/subjects/cucina").wantPage(t, http.StatusNotFound, "")
}

func TestImages(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	const image = "/images/meteorologia/images/una%20nube.png"
	if got := b.get(image).status; got != http.StatusSeeOther {
		t.Errorf("without login: status = %d, want a redirect", got)
	}

	question := b.startPractice() + "/questions/1"
	b.get(question).wantPage(t, http.StatusOK, `src="`+image+`" alt="Una nube"`)
	p := b.get(image)
	p.wantPage(t, http.StatusOK, "picture")
	if got, want := p.header.Get("Cache-Control"), "private, no-cache"; got != want {
		t.Errorf("Cache-Control = %q, want %q", got, want)
	}

	b.answer(question, "Errata")
	b.get(question).wantPage(t, http.StatusOK, `src="/images/meteorologia/images/disegno.png" alt="Perché sì, in figura"`)

	for _, path := range []string{
		"/images/meteorologia/nubi.md", // contains the answers
		"/images/meteorologia/",
		"/images/missing.png",
	} {
		if got := b.get(path).status; got != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, got)
		}
	}
}

func TestHTMXReceivesFragments(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	question := b.startPractice() + "/questions/1"
	getWithHTMX := func() page {
		req := b.request(http.MethodGet, question, nil)
		req.Header.Set("HX-Request", "true")
		return b.send(req)
	}

	p := getWithHTMX()
	p.wantPage(t, http.StatusOK, "Domanda 1 di 3")
	p.wantPage(t, http.StatusOK, `value="`+question+`" hx-swap-oob="true"`)
	if strings.Contains(p.body, "<html") {
		t.Error("HTMX received the whole page")
	}

	b.post("/logout", nil)
	p = getWithHTMX()
	if got, want := p.header.Get("HX-Redirect"), "/login?next="+url.QueryEscape(question); got != want {
		t.Errorf("after logout: HX-Redirect = %q, want %q", got, want)
	}
}
