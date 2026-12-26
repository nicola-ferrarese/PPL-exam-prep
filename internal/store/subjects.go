package store

import (
	"context"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

// SubjectSummaries lists the subjects in use, in display order, with their
// number of questions.
func (s *Store) SubjectSummaries(ctx context.Context) ([]question.SubjectSummary, error) {
	const query = `
		SELECT s.slug, s.name_it, s.name_en, s.exam_questions, s.exam_minutes, count(q.id)
		FROM subjects s
		LEFT JOIN questions q ON q.subject_id = s.id AND q.archived_at IS NULL
		WHERE s.archived_at IS NULL
		GROUP BY s.id
		ORDER BY s.position`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []question.SubjectSummary
	for rows.Next() {
		var sum question.SubjectSummary
		err := rows.Scan(&sum.Slug, &sum.NameIT, &sum.NameEN, &sum.Exam.Questions, &sum.Exam.Minutes, &sum.QuestionCount)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, sum)
	}
	return summaries, rows.Err()
}

// Subject implements study.Repository.
func (s *Store) Subject(ctx context.Context, slug string) (question.Subject, error) {
	const query = `
		SELECT slug, name_it, name_en, exam_questions, exam_minutes
		FROM subjects
		WHERE slug = ? AND archived_at IS NULL`
	var subject question.Subject
	err := s.db.QueryRowContext(ctx, query, slug).
		Scan(&subject.Slug, &subject.NameIT, &subject.NameEN, &subject.Exam.Questions, &subject.Exam.Minutes)
	return subject, noRowsAs(study.ErrNotFound, err)
}
