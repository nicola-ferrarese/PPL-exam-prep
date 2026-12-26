package question

import (
	"context"
	"fmt"
	"io/fs"
)

// Repository stores the question bank.
type Repository interface {
	// ReplaceBank makes the stored bank match the given one, or changes
	// nothing when it fails. Missing questions are archived, never deleted.
	ReplaceBank(ctx context.Context, bank Bank) (Changes, error)
}

// Changes counts what an import did to the stored questions.
type Changes struct {
	Added     int
	Updated   int
	Restored  int // archived earlier, now present again
	Archived  int
	Unchanged int
}

func (c Changes) String() string {
	return fmt.Sprintf("%d added, %d updated, %d restored, %d archived, %d unchanged",
		c.Added, c.Updated, c.Restored, c.Archived, c.Unchanged)
}

// Import loads the content folder and stores it. Nothing is stored when the
// content has any problem.
func Import(ctx context.Context, content fs.FS, repo Repository) (Changes, error) {
	bank, err := Load(content)
	if err != nil {
		return Changes{}, err
	}
	changes, err := repo.ReplaceBank(ctx, bank)
	if err != nil {
		return Changes{}, fmt.Errorf("store questions: %w", err)
	}
	return changes, nil
}
