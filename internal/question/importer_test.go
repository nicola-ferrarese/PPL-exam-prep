package question

import (
	"context"
	"errors"
	"testing"
	"testing/fstest"
)

// fakeRepository records what it is asked to store.
type fakeRepository struct {
	saved []Bank
	err   error
}

func (r *fakeRepository) ReplaceBank(_ context.Context, bank Bank) (Changes, error) {
	r.saved = append(r.saved, bank)
	return Changes{Added: len(bank.Questions)}, r.err
}

func TestImportStoresValidContent(t *testing.T) {
	repo := &fakeRepository{}
	changes, err := Import(t.Context(), contentWith(fstest.MapFS{"a.md": questionFile("met-001", "Uno?")}), repo)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Changes{Added: 1}); changes != want {
		t.Errorf("changes = %+v, want %+v", changes, want)
	}
}

func TestImportStoresNothingWhenContentIsInvalid(t *testing.T) {
	repo := &fakeRepository{}
	content := contentWith(fstest.MapFS{
		"good.md": questionFile("met-001", "Uno?"),
		"bad.md":  questionFile("BAD", "Due?"),
	})
	if _, err := Import(t.Context(), content, repo); err == nil {
		t.Error("Import() error = nil")
	}
	if len(repo.saved) != 0 {
		t.Error("the repository was called despite invalid content")
	}
}

func TestImportReportsRepositoryFailure(t *testing.T) {
	diskFull := errors.New("disk full")
	content := contentWith(fstest.MapFS{"a.md": questionFile("met-001", "Uno?")})
	if _, err := Import(t.Context(), content, &fakeRepository{err: diskFull}); !errors.Is(err, diskFull) {
		t.Errorf("Import() error = %v, want %v", err, diskFull)
	}
}
