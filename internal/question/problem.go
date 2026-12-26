package question

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Location is a place in a content file.
type Location struct {
	File string
	Line int
}

// Problem is one mistake in the content files.
type Problem struct {
	Location
	Message string
}

func (p Problem) String() string {
	return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Message)
}

// Problems is an error holding every mistake found, so that they can all be
// fixed in one go.
type Problems []Problem

func (ps Problems) Error() string {
	lines := make([]string, len(ps))
	for i, p := range ps {
		lines[i] = p.String()
	}
	return strings.Join(lines, "\n")
}

func (ps *Problems) add(at Location, format string, args ...any) {
	*ps = append(*ps, Problem{Location: at, Message: fmt.Sprintf(format, args...)})
}

func (ps Problems) sortByLocation() {
	slices.SortStableFunc(ps, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
}
