package question

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"
)

// fakeRepository records what it is asked to store.
type fakeRepository struct {
	saved     []Bank
	runs      []ImportRun
	err       error
	onReplace func() // called during ReplaceBank, if set
}

func (r *fakeRepository) ReplaceBank(_ context.Context, bank Bank) (Changes, error) {
	if r.onReplace != nil {
		r.onReplace()
	}
	r.saved = append(r.saved, bank)
	return Changes{Added: len(bank.Questions)}, r.err
}

func (r *fakeRepository) SaveImportRun(ctx context.Context, run ImportRun) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	r.runs = append(r.runs, run)
	return nil
}

func (r *fakeRepository) ImportRuns(context.Context, int) ([]ImportRun, error) {
	return r.runs, nil
}

var validContent = contentWith(fstest.MapFS{"a.md": questionFile("met-001", "Uno?")})

func TestImportStoresValidContent(t *testing.T) {
	repo := &fakeRepository{}
	changes, err := NewImporter(validContent, repo).Run(t.Context(), 7)
	if err != nil {
		t.Fatal(err)
	}
	want := Changes{Added: 1}
	if changes != want {
		t.Errorf("changes = %+v, want %+v", changes, want)
	}
	if len(repo.runs) != 1 {
		t.Fatalf("%d runs recorded, want 1", len(repo.runs))
	}
	if run := repo.runs[0]; run.UserID != 7 || run.Changes != want || run.Error != "" || run.At.IsZero() {
		t.Errorf("recorded run = %+v", run)
	}
}

func TestImportStoresNothingWhenContentIsInvalid(t *testing.T) {
	repo := &fakeRepository{}
	content := contentWith(fstest.MapFS{
		"good.md": questionFile("met-001", "Uno?"),
		"bad.md":  questionFile("BAD", "Due?"),
	})
	if _, err := NewImporter(content, repo).Run(t.Context(), CommandLine); err == nil {
		t.Error("Run() error = nil")
	}
	if len(repo.saved) != 0 {
		t.Error("the bank was replaced despite invalid content")
	}
	if len(repo.runs) != 1 || !strings.Contains(repo.runs[0].Error, "bad.md:4") {
		t.Errorf("recorded runs = %+v, want one with the problem", repo.runs)
	}
}

func TestImportReportsRepositoryFailure(t *testing.T) {
	diskFull := errors.New("disk full")
	_, err := NewImporter(validContent, &fakeRepository{err: diskFull}).Run(t.Context(), CommandLine)
	if !errors.Is(err, diskFull) {
		t.Errorf("Run() error = %v, want %v", err, diskFull)
	}
}

func TestOnlyOneImportAtATime(t *testing.T) {
	repo := &fakeRepository{}
	importer := NewImporter(validContent, repo)
	var second error
	repo.onReplace = func() { _, second = importer.Run(t.Context(), CommandLine) }

	if _, err := importer.Run(t.Context(), CommandLine); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(second, ErrImportRunning) {
		t.Errorf("import during an import: error = %v, want ErrImportRunning", second)
	}
	repo.onReplace = nil
	if _, err := importer.Run(t.Context(), CommandLine); err != nil {
		t.Errorf("import afterwards: %v", err)
	}
}

func TestCanceledImportIsRecorded(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	repo := &fakeRepository{err: context.Canceled, onReplace: cancel}
	if _, err := NewImporter(validContent, repo).Run(ctx, CommandLine); !errors.Is(err, context.Canceled) {
		t.Errorf("Run() error = %v, want context.Canceled", err)
	}
	if len(repo.runs) != 1 || repo.runs[0].Error == "" {
		t.Errorf("recorded runs = %+v, want one failure", repo.runs)
	}
}
