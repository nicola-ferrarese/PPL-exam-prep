package question

import (
	"fmt"
	"io/fs"
)

// subjectEntry mirrors one entry of subjects.yaml. It is separate from Subject
// so that the file format and the domain type can change independently.
type subjectEntry struct {
	Slug   string `yaml:"slug"`
	NameIT string `yaml:"name_it"`
	NameEN string `yaml:"name_en"`
	Exam   struct {
		Questions int `yaml:"questions"`
		Minutes   int `yaml:"minutes"`
	} `yaml:"exam"`
}

func loadSubjects(content fs.FS) ([]Subject, error) {
	data, err := fs.ReadFile(content, subjectsFile)
	if err != nil {
		return nil, fmt.Errorf("read subjects: %w", err)
	}
	var file struct {
		Subjects []subjectEntry `yaml:"subjects"`
	}
	if err := decodeYAML(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", subjectsFile, err)
	}
	if len(file.Subjects) == 0 {
		return nil, fmt.Errorf("%s: no subjects", subjectsFile)
	}

	var subjects []Subject
	for i, entry := range file.Subjects {
		if err := entry.validate(); err != nil {
			return nil, fmt.Errorf("%s: subject %d: %w", subjectsFile, i+1, err)
		}
		if hasSubject(subjects, entry.Slug) {
			return nil, fmt.Errorf("%s: slug %q is used twice", subjectsFile, entry.Slug)
		}
		subjects = append(subjects, entry.toSubject())
	}
	return subjects, nil
}

func (e subjectEntry) validate() error {
	switch {
	case !validID.MatchString(e.Slug):
		return fmt.Errorf("slug %q must use only lowercase letters, digits and single hyphens", e.Slug)
	case e.NameIT == "" || e.NameEN == "":
		return fmt.Errorf("%s: name_it and name_en are required", e.Slug)
	case e.Exam.Questions <= 0 || e.Exam.Minutes <= 0:
		return fmt.Errorf("%s: exam questions and minutes must be positive", e.Slug)
	}
	return nil
}

func (e subjectEntry) toSubject() Subject {
	return Subject{
		Slug:   e.Slug,
		NameIT: e.NameIT,
		NameEN: e.NameEN,
		Exam:   ExamRules{Questions: e.Exam.Questions, Minutes: e.Exam.Minutes},
	}
}
