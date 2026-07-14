package yourapp

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/sync/errgroup"
)

// App is the assembled application produced by [Build]. Construction is
// complete by the time an App value exists: [App.Run] only starts work.
type App struct {
	log  slog.Handler
	jobs []func(context.Context) error
}

// Run emits a start record, then runs every registered job in parallel and
// blocks until they all return, the first job fails, or ctx is cancelled. The
// first non-nil job error cancels the remaining jobs and is returned; jobs must
// honour ctx cancellation to shut down.
func (a *App) Run(ctx context.Context) error {
	rec := slog.NewRecord(time.Now(), slog.LevelInfo, "application starting", 0)
	//nolint:errcheck,gosec // a failed start record must not stop the application
	a.log.Handle(ctx, rec)

	group, subCtx := errgroup.WithContext(ctx)
	for _, job := range a.jobs {
		group.Go(func() error { return job(subCtx) })
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("running jobs: %w", err)
	}

	return nil
}
