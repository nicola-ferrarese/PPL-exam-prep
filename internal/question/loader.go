package question

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

const (
	subjectsFile = "subjects.yaml"
	readmeFile   = "README.md" // documentation, not questions
)

var imageExtensions = []string{".png", ".jpg", ".jpeg", ".webp", ".gif"}

// Load reads and checks the whole content folder. Mistakes in the files are
// returned together as an error of type Problems.
func Load(content fs.FS) (Bank, error) {
	subjects, err := loadSubjects(content)
	if err != nil {
		return Bank{}, err
	}
	files, err := findQuestionFiles(content)
	if err != nil {
		return Bank{}, fmt.Errorf("list question files: %w", err)
	}

	var located []locatedQuestion
	var problems Problems
	for _, file := range files {
		source, err := fs.ReadFile(content, file)
		if err != nil {
			return Bank{}, fmt.Errorf("read questions: %w", err)
		}
		questions, fileProblems := parseFile(file, source)
		located = append(located, questions...)
		problems = append(problems, fileProblems...)
	}
	problems = append(problems, checkBank(content, subjects, located)...)

	if len(problems) > 0 {
		problems.sortByLocation()
		return Bank{}, problems
	}
	return Bank{Subjects: subjects, Questions: withoutLocations(located)}, nil
}

func findQuestionFiles(content fs.FS) ([]string, error) {
	var files []string
	err := fs.WalkDir(content, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && path.Ext(file) == ".md" && entry.Name() != readmeFile {
			files = append(files, file)
		}
		return nil
	})
	return files, err
}

// checkBank finds mistakes that are not visible within a single file.
func checkBank(content fs.FS, subjects []Subject, questions []locatedQuestion) Problems {
	var problems Problems

	// An empty bank usually means a wrong or unmounted folder. Accepting it
	// would archive every question in the database.
	if len(questions) == 0 {
		problems.add(Location{File: subjectsFile, Line: 1}, "no questions found next to this file")
	}

	firstUse := make(map[string]Location)
	for _, q := range questions {
		if previous, used := firstUse[q.ID]; used {
			problems.add(q.Location, "question ID %q is already used at %s:%d", q.ID, previous.File, previous.Line)
		} else {
			firstUse[q.ID] = q.Location
		}
		if !hasSubject(subjects, q.SubjectSlug) {
			problems.add(q.Location, "subject %q is not listed in %s", q.SubjectSlug, subjectsFile)
		}
		for _, img := range []*Image{q.Image, q.ExplanationImage} {
			if img == nil {
				continue
			}
			if err := checkImage(content, img.Path); err != nil {
				problems.add(q.Location, "image: %v", err)
			}
		}
	}
	return problems
}

func hasSubject(subjects []Subject, slug string) bool {
	return slices.ContainsFunc(subjects, func(s Subject) bool { return s.Slug == slug })
}

// IsImageFile reports whether file has the name of a supported image.
func IsImageFile(file string) bool {
	return slices.Contains(imageExtensions, strings.ToLower(path.Ext(file)))
}

// checkImage needs no protection against "../" paths: fs.FS refuses any path
// outside its root.
func checkImage(content fs.FS, file string) error {
	if !IsImageFile(file) {
		return fmt.Errorf("%s: format must be one of %s", file, strings.Join(imageExtensions, ", "))
	}
	info, err := fs.Stat(content, file)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a file", file)
	}
	return nil
}

func withoutLocations(located []locatedQuestion) []Question {
	questions := make([]Question, len(located))
	for i, l := range located {
		questions[i] = l.Question
	}
	return questions
}
