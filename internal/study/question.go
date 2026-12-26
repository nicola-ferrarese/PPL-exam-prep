package study

import (
	"math/rand/v2"
	"slices"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

// Question is a question as it is asked: unlike question.Question, which
// describes the Markdown, its options can be identified and shuffled.
type Question struct {
	PromptHTML       string
	Image            *question.Image // nil when there is no image
	Options          []Option
	ExplanationHTML  string          // empty when there is no explanation
	ExplanationImage *question.Image // nil when there is no image
}

// Option is one possible answer.
type Option struct {
	ID      int64
	HTML    string
	Correct bool
}

func (q Question) option(id int64) (Option, bool) {
	i := slices.IndexFunc(q.Options, func(o Option) bool { return o.ID == id })
	if i < 0 {
		return Option{}, false
	}
	return q.Options[i], true
}

// shuffled returns q with its options in the order given by seed. The same
// seed gives the same order, so reloading the page does not move the options.
func (q Question) shuffled(seed int64) Question {
	random := rand.New(rand.NewPCG(uint64(seed), 0))
	q.Options = slices.Clone(q.Options) // leave the caller's slice alone
	random.Shuffle(len(q.Options), func(i, j int) {
		q.Options[i], q.Options[j] = q.Options[j], q.Options[i]
	})
	return q
}
