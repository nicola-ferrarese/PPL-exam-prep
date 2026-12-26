package web

import (
	"net/http"
	"testing"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/stats"
)

func TestStatsPage(t *testing.T) {
	options := newTestApp(t)
	b := openBrowser(t, options)
	practice := b.startPractice()
	b.answer(practice+"/questions/1", "Giusta")
	b.answer(practice+"/questions/2", "Errata")

	p := b.get("/stats")
	p.wantPage(t, http.StatusOK, "<dt>Risposte corrette</dt><dd>50%</dd>")
	p.wantPage(t, http.StatusOK, "<dt>Domande viste</dt><dd>66%</dd>")
	p.wantPage(t, http.StatusOK, "<dt>Sessioni</dt><dd>1</dd>")
	p.wantPage(t, http.StatusOK, "<td>2 / 3</td>")
	p.wantPage(t, http.StatusOK, "<td>1</td><td>1</td>") // today in the table

	// Every user sees only their own results.
	registerUser(t, options, "anna")
	other := openBrowser(t, options)
	other.post("/login", credentials("anna", testPassword))
	other.get("/stats").wantPage(t, http.StatusOK, "<dt>Risposte corrette</dt><dd>–</dd>")
}

func TestFormatDuration(t *testing.T) {
	tests := map[time.Duration]string{
		0:                               "0 s",
		59 * time.Second:                "59 s",
		12*time.Minute + 40*time.Second: "12 min",
		time.Hour + 5*time.Minute:       "1 h 05 min",
		26 * time.Hour:                  "26 h 00 min",
	}
	for d, want := range tests {
		if got := formatDuration(d); got != want {
			t.Errorf("formatDuration(%s) = %q, want %q", d, got, want)
		}
	}
}

func TestRoundAxis(t *testing.T) {
	for n, want := range map[int]int{0: 4, 4: 4, 5: 10, 11: 20, 21: 40, 40: 40, 41: 100, 101: 200, 3000: 4000} {
		if got := roundAxis(n); got != want {
			t.Errorf("roundAxis(%d) = %d, want %d", n, got, want)
		}
	}
}

func TestChartColumns(t *testing.T) {
	c := newChart([]stats.Day{{Correct: 5, Wrong: 5}, {Wrong: 5}, {}})
	if c.Max != 10 || c.Width != 3*columnWidth {
		t.Fatalf("chart = %+v", c)
	}
	both, onlyWrong, empty := c.Columns[0], c.Columns[1], c.Columns[2]
	if both.Correct.Y != 80 || both.Correct.Height != 80 {
		t.Errorf("correct part = %+v, want the lower half", both.Correct)
	}
	if both.Wrong.Y != 0 || both.Wrong.Height != 80-barGap {
		t.Errorf("wrong part = %+v, want the upper half minus the gap", both.Wrong)
	}
	if onlyWrong.Wrong.Y != 80 || onlyWrong.Wrong.Height != 80 {
		t.Errorf("only wrong = %+v, want it to start at the bottom", onlyWrong.Wrong)
	}
	if empty.Correct.Height != 0 || empty.Wrong.Height != 0 {
		t.Errorf("empty day = %+v, want no bars", empty)
	}
}
