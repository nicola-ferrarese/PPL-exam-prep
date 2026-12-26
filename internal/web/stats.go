package web

import (
	"fmt"
	"net/http"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/stats"
)

// statsView is the data of the statistics page.
type statsView struct {
	Total    stats.Figures
	Subjects []subjectStats
	Chart    chart
}

// subjectStats is one row of the table of subjects.
type subjectStats struct {
	Name string
	URL  string
	stats.Figures
}

func (a *app) showStats(w http.ResponseWriter, r *http.Request) {
	v := visitorFrom(r)
	report, err := a.Stats.Report(r.Context(), v.User.ID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	view := statsView{Total: report.Total, Chart: newChart(report.Days)}
	for _, s := range report.Subjects {
		view.Subjects = append(view.Subjects, subjectStats{
			Name: subjectName(s.Subject, v.Language), URL: subjectURL(s.Subject.Slug), Figures: s.Figures,
		})
	}
	a.render(w, r, http.StatusOK, statsPage, view)
}

// formatDuration shows a study time, e.g. "1 h 05 min". The units are the same
// in both languages.
func formatDuration(d time.Duration) string {
	hours, minutes := int(d.Hours()), int(d.Minutes())%60
	switch {
	case hours > 0:
		return fmt.Sprintf("%d h %02d min", hours, minutes)
	case minutes > 0:
		return fmt.Sprintf("%d min", minutes)
	default:
		return fmt.Sprintf("%d s", int(d.Seconds()))
	}
}
