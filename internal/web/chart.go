package web

import "github.com/nicola-ferrarese/PPL-exam-prep/internal/stats"

// Sizes in the coordinates of the SVG. The browser stretches its width to the
// page; its height is the height in pixels.
const (
	chartHeight = 160
	columnWidth = 20 // one day, including the space around the bar
	barWidth    = 9
	barGap      = 2 // between the two parts of a bar
)

// chart is a column per day, with correct answers below wrong ones.
type chart struct {
	Width, Height int
	Max           int // value at the top of the axis
	Columns       []chartColumn
}

type chartColumn struct {
	stats.Day
	X       int // left edge of the column
	Correct bar
	Wrong   bar
}

// bar is a rectangle in SVG coordinates, where Y grows downwards.
type bar struct {
	X, Y, Width, Height int
}

// Half is the value in the middle of the axis.
func (c chart) Half() int { return c.Max / 2 }

// ColumnWidth lets the template draw the area that reacts to the mouse.
func (c chart) ColumnWidth() int { return columnWidth }

func newChart(days []stats.Day) chart {
	busiest := 0
	for _, day := range days {
		busiest = max(busiest, day.Correct+day.Wrong)
	}
	c := chart{Width: columnWidth * len(days), Height: chartHeight, Max: roundAxis(busiest)}
	for i, day := range days {
		c.Columns = append(c.Columns, newChartColumn(day, columnWidth*i, c.Max))
	}
	return c
}

func newChartColumn(day stats.Day, x, axisMax int) chartColumn {
	correctTop := chartHeight - chartHeight*day.Correct/axisMax
	wrongTop := chartHeight - chartHeight*(day.Correct+day.Wrong)/axisMax
	wrongBottom := correctTop
	if day.Correct > 0 {
		wrongBottom -= barGap
	}
	barX := x + (columnWidth-barWidth)/2
	return chartColumn{
		Day:     day,
		X:       x,
		Correct: bar{X: barX, Y: correctTop, Width: barWidth, Height: chartHeight - correctTop},
		Wrong:   bar{X: barX, Y: wrongTop, Width: barWidth, Height: max(0, wrongBottom-wrongTop)},
	}
}

// roundAxis returns the first of 4, 10, 20, 40, 100, 200, ... that is at least
// n. All of them can be halved for the label in the middle.
func roundAxis(n int) int {
	for scale := 1; ; scale *= 10 {
		for _, step := range []int{4, 10, 20} {
			if step*scale >= n {
				return step * scale
			}
		}
	}
}
