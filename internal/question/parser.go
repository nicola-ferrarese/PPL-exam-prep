package question

import (
	"bytes"
	"path"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const (
	questionHeadingLevel = 2
	minOptions           = 2
	maxOptions           = 6
)

var validID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// locatedQuestion remembers where a question was written, for error messages.
type locatedQuestion struct {
	Question
	Location Location
}

// parser reads one question file. It collects problems instead of stopping at
// the first one.
type parser struct {
	file     string
	subject  string
	body     []byte // the Markdown below the front matter
	bodyLine int    // line of the file where body starts
	problems Problems
}

// parseFile reads every question in a Markdown file. The questions are only
// usable when no problems are returned.
func parseFile(file string, source []byte) ([]locatedQuestion, Problems) {
	source = bytes.ReplaceAll(source, []byte("\r\n"), []byte("\n"))
	p := &parser{file: file}

	header, body, bodyLine, err := splitFrontMatter(source)
	if err != nil {
		p.problems.add(p.atLine(1), "%v", err)
		return nil, p.problems
	}
	meta, err := parseFrontMatter(header)
	if err != nil {
		p.problems.add(p.atLine(1), "%v", err)
		return nil, p.problems
	}
	p.subject, p.body, p.bodyLine = meta.Subject, body, bodyLine

	var questions []locatedQuestion
	for _, s := range p.splitSections() {
		questions = append(questions, p.parseQuestion(s))
	}
	return questions, p.problems
}

// section is a question heading and the blocks below it.
type section struct {
	heading *ast.Heading
	blocks  []ast.Node
}

// splitSections groups the blocks of the document by question heading.
func (p *parser) splitSections() []section {
	document := markdown.Parser().Parse(text.NewReader(p.body))

	var sections []section
	for block := range children(document) {
		if h, ok := block.(*ast.Heading); ok && h.Level == questionHeadingLevel {
			sections = append(sections, section{heading: h})
			continue
		}
		if len(sections) == 0 {
			p.problems.add(p.locate(block), `text before the first "## question-id" heading`)
			continue
		}
		current := &sections[len(sections)-1]
		current.blocks = append(current.blocks, block)
	}
	return sections
}

func (p *parser) parseQuestion(s section) locatedQuestion {
	q := locatedQuestion{Location: p.locate(s.heading)}
	q.SubjectSlug = p.subject
	q.ID = string(bytes.TrimSpace(s.heading.Lines().Value(p.body)))
	if !validID.MatchString(q.ID) {
		p.problems.add(q.Location, "question ID %q must use only lowercase letters, digits and single hyphens", q.ID)
	}

	for _, block := range s.blocks {
		p.addBlock(&q.Question, block)
	}
	p.checkComplete(q)
	return q
}

// addBlock stores one block in the part of the question it belongs to. The
// expected order is prompt and image, then options, then explanation.
func (p *parser) addBlock(q *Question, block ast.Node) {
	at := p.locate(block)

	if img := standaloneImage(block); img != nil {
		p.addImage(q, img, at)
		return
	}
	if block.Kind() == ast.KindBlockquote {
		p.addExplanation(q, block)
		return
	}
	p.rejectUnsupported(block)

	hasOptions := len(q.Options) > 0
	switch {
	case isOptionList(block):
		if hasOptions {
			p.problems.add(at, "a question can have only one list of options")
			return
		}
		q.Options = p.parseOptions(block)
	case hasOptions:
		p.problems.add(at, `unexpected text after the options; start explanations with ">"`)
	default:
		q.PromptHTML += p.render(block)
	}
}

func (p *parser) addImage(q *Question, img *ast.Image, at Location) {
	switch {
	case q.Image != nil:
		p.problems.add(at, "a question can have only one image")
	case len(q.Options) > 0:
		p.problems.add(at, `the image must come before the options, or after ">" in the explanation`)
	default:
		q.Image = p.newImage(img)
	}
}

func (p *parser) newImage(img *ast.Image) *Image {
	return &Image{
		// Links are relative to the Markdown file, as on GitHub.
		Path: path.Join(path.Dir(p.file), string(img.Destination)),
		Alt:  plainText(img, p.body),
	}
}

// addExplanation stores the text and the image of a block quote.
func (p *parser) addExplanation(q *Question, quote ast.Node) {
	if len(q.Options) == 0 {
		p.problems.add(p.locate(quote), "the explanation must come after the options")
		return
	}
	var html strings.Builder
	for block := range children(quote) {
		img := standaloneImage(block)
		if img == nil {
			p.rejectUnsupported(block)
			html.WriteString(p.render(block))
			continue
		}
		if q.ExplanationImage != nil {
			p.problems.add(p.locate(block), "an explanation can have only one image")
			continue
		}
		q.ExplanationImage = p.newImage(img)
	}
	q.ExplanationHTML += strings.TrimSpace(html.String())
}

func (p *parser) parseOptions(list ast.Node) []Option {
	var options []Option
	for item := range children(list) {
		options = append(options, p.parseOption(item))
	}
	return options
}

// parseOption reads a list item such as "- [x] Cumulonembo".
func (p *parser) parseOption(item ast.Node) Option {
	at := p.locate(item)

	box := checkBox(item)
	if box == nil {
		p.problems.add(at, `option must start with "[ ]" or "[x]"`)
		return Option{}
	}
	if item.ChildCount() > 1 {
		p.problems.add(at, "option must be a single paragraph")
	}

	line := box.Parent()
	line.RemoveChild(line, box)
	option := Option{HTML: p.renderChildren(line), Correct: box.IsChecked}
	if option.HTML == "" {
		p.problems.add(at, "option is empty")
	}
	return option
}

func (p *parser) checkComplete(q locatedQuestion) {
	if q.PromptHTML == "" {
		p.problems.add(q.Location, "question %q has no text", q.ID)
	}
	if n := len(q.Options); n < minOptions || n > maxOptions {
		p.problems.add(q.Location, "question %q has %d options, want %d to %d", q.ID, n, minOptions, maxOptions)
		return
	}
	if n := countCorrect(q.Options); n != 1 {
		p.problems.add(q.Location, "question %q has %d correct options, want exactly 1", q.ID, n)
	}
}

func countCorrect(options []Option) int {
	n := 0
	for _, o := range options {
		if o.Correct {
			n++
		}
	}
	return n
}

// rejectUnsupported reports content that would silently disappear or break
// once rendered.
func (p *parser) rejectUnsupported(block ast.Node) {
	for n := range descendants(block) {
		switch n.Kind() {
		case ast.KindImage:
			p.problems.add(p.locate(block), "an image must be alone in its own paragraph")
		case ast.KindHTMLBlock, ast.KindRawHTML:
			p.problems.add(p.locate(block), "HTML is not supported, use Markdown")
		}
	}
}

// locate converts a node's byte offset in the body to a line of the file.
func (p *parser) locate(n ast.Node) Location {
	offset := min(max(n.Pos(), 0), len(p.body))
	return p.atLine(p.bodyLine + bytes.Count(p.body[:offset], []byte("\n")))
}

func (p *parser) atLine(line int) Location {
	return Location{File: p.file, Line: line}
}
