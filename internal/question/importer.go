package question

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sync"
	"time"
)

// CommandLine is the user ID of imports that no user started.
const CommandLine int64 = 0

const historyLength = 10

// ErrImportRunning means that another import has not finished yet.
var ErrImportRunning = errors.New("an import is already running")

// Repository stores the question bank and the history of its imports.
type Repository interface {
	// ReplaceBank makes the stored bank match the given one, or changes
	// nothing when it fails. Missing questions are archived, never deleted.
	ReplaceBank(ctx context.Context, bank Bank) (Changes, error)

	SaveImportRun(ctx context.Context, run ImportRun) error

	// ImportRuns returns the latest runs, newest first.
	ImportRuns(ctx context.Context, limit int) ([]ImportRun, error)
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

// ImportRun is the record of one import.
type ImportRun struct {
	At       time.Time
	UserID   int64  // CommandLine when no user started it
	Username string // filled in when reading, empty for CommandLine
	Changes  Changes
	Error    string // empty when it worked
}

// Importer brings the content folder into the repository.
type Importer struct {
	content fs.FS
	repo    Repository
	now     func() time.Time
	running sync.Mutex // held during an import
}

// NewImporter returns a ready-to-use Importer.
func NewImporter(content fs.FS, repo Repository) *Importer {
	return &Importer{content: content, repo: repo, now: time.Now}
}

// Run imports the content folder and records the outcome. When the content has
// any problem, the questions stay as they are.
func (i *Importer) Run(ctx context.Context, userID int64) (Changes, error) {
	if !i.running.TryLock() {
		return Changes{}, ErrImportRunning
	}
	defer i.running.Unlock()

	run := ImportRun{At: i.now(), UserID: userID}
	changes, err := i.replaceBank(ctx)
	run.Changes = changes
	if err != nil {
		run.Error = err.Error()
	}
	// Also record an import that failed because ctx was canceled.
	if saveErr := i.repo.SaveImportRun(context.WithoutCancel(ctx), run); saveErr != nil {
		return changes, errors.Join(err, fmt.Errorf("record import: %w", saveErr))
	}
	return changes, err
}

func (i *Importer) replaceBank(ctx context.Context) (Changes, error) {
	bank, err := Load(i.content)
	if err != nil {
		return Changes{}, err
	}
	changes, err := i.repo.ReplaceBank(ctx, bank)
	if err != nil {
		return Changes{}, fmt.Errorf("store questions: %w", err)
	}
	return changes, nil
}

// History returns the latest imports, newest first.
func (i *Importer) History(ctx context.Context) ([]ImportRun, error) {
	return i.repo.ImportRuns(ctx, historyLength)
}
