// Package question defines the question bank and reads it from Markdown files.
//
// The package knows nothing about SQL or HTTP. It describes what it needs from
// a database through the Repository interface.
package question

// Bank is the complete set of subjects and questions.
type Bank struct {
	Subjects  []Subject // in display order
	Questions []Question
}

// Subject is one of the exam subjects, such as meteorology.
type Subject struct {
	Slug   string // permanent identifier, e.g. "meteorologia"
	NameIT string
	NameEN string
	Exam   ExamRules
}

// ExamRules describes the real exam for one subject.
type ExamRules struct {
	Questions int
	Minutes   int
}

// SubjectSummary is a subject with the size of its question bank.
type SubjectSummary struct {
	Subject
	QuestionCount int
}

// Question is a multiple-choice question with exactly one correct option.
// Fields ending in HTML hold safe HTML rendered from Markdown.
type Question struct {
	ID              string // permanent identifier, e.g. "met-001"
	SubjectSlug     string
	PromptHTML      string
	Image           *Image // nil when the question has no image
	Options         []Option
	ExplanationHTML string // empty when there is no explanation

	// ExplanationImage is nil when the explanation has no image. It is omitted
	// from the JSON then, so that content hashes from before it existed stay
	// valid.
	ExplanationImage *Image `json:",omitempty"`
}

// Image is a picture shown with a question or its explanation.
type Image struct {
	Path string // relative to the content folder
	Alt  string // description for people who cannot see the image
}

// Option is one possible answer.
type Option struct {
	HTML    string
	Correct bool
}
