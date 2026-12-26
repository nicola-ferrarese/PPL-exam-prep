package question

import (
	"bytes"
	"errors"

	"github.com/goccy/go-yaml"
)

const frontMatterFence = "---\n"

var errNoFrontMatter = errors.New(`file must start with a "---" block that names the subject`)

// frontMatter is the YAML block at the top of a question file.
type frontMatter struct {
	Subject string `yaml:"subject"`
}

// splitFrontMatter separates the YAML block from the Markdown below it.
// bodyLine is the line of the file on which the Markdown starts.
func splitFrontMatter(source []byte) (header, body []byte, bodyLine int, err error) {
	rest, ok := bytes.CutPrefix(source, []byte(frontMatterFence))
	if !ok {
		return nil, nil, 0, errNoFrontMatter
	}
	header, body, ok = bytes.Cut(rest, []byte("\n"+frontMatterFence))
	if !ok {
		return nil, nil, 0, errNoFrontMatter
	}
	headerLines := bytes.Count(header, []byte("\n")) + 1
	const fenceLines = 2
	return header, body, headerLines + fenceLines + 1, nil
}

func parseFrontMatter(header []byte) (frontMatter, error) {
	var fm frontMatter
	if err := decodeYAML(header, &fm); err != nil {
		return frontMatter{}, err
	}
	if fm.Subject == "" {
		return frontMatter{}, errors.New(`"subject" is missing`)
	}
	return fm, nil
}

// decodeYAML rejects unknown keys, so a typo is an error and not ignored.
func decodeYAML(data []byte, into any) error {
	if err := yaml.UnmarshalWithOptions(data, into, yaml.Strict()); err != nil {
		const colored, withSource = false, false
		return errors.New(yaml.FormatError(err, colored, withSource))
	}
	return nil
}
