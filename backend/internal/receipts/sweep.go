package receipts

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// OrphanAge is how old a file must be before a sweep deletes it when no row points at it. A new
// upload saves its file a moment before its row, so a young file may be a save in progress.
const OrphanAge = 24 * time.Hour

// Sweep deletes the files in the store that no live receipt row points at and that are older than
// minAge, and returns how many it deleted. liveKeys returns the keys of the live rows. A file
// that fails to delete is logged and skipped.
func Sweep(ctx context.Context, store Store, liveKeys func(context.Context) (map[uuid.UUID]bool, error), minAge time.Duration) (int, error) {
	stored, err := store.List(ctx)
	if err != nil {
		return 0, err
	}

	live, err := liveKeys(ctx)
	if err != nil {
		return 0, fmt.Errorf("list the live receipts: %w", err)
	}

	count := 0
	cutoff := time.Now().Add(-minAge)

	for _, file := range stored {
		if live[file.Key] || file.ModTime.After(cutoff) {
			continue
		}

		err = store.Delete(ctx, file.Key)
		if err != nil {
			slog.Error("sweep a receipt file", "key", file.Key, "error", err)

			continue
		}

		count++
	}

	return count, nil
}
