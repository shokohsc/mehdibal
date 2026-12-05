package station

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"
)

// Syncer fetches the open-data catalog and writes it to the store.
type Syncer struct {
	source    Source
	writer    Writer
	interval  time.Duration
	batchSize int
	logger    *slog.Logger
	running   atomic.Bool
}

// NewSyncer creates a Syncer.
func NewSyncer(source Source, writer Writer, interval time.Duration, batchSize int, logger *slog.Logger) *Syncer {
	if logger == nil {
		logger = slog.Default()
	}
	if batchSize < 1 {
		batchSize = 400
	}
	return &Syncer{
		source:    source,
		writer:    writer,
		interval:  interval,
		batchSize: batchSize,
		logger:    logger,
	}
}

// Start runs an optional immediate synchronization, then repeats on a ticker
// until the context is cancelled.
func (s *Syncer) Start(ctx context.Context, immediate bool) {
	if immediate {
		s.RunOnce(ctx)
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.RunOnce(ctx)
		}
	}
}

// RunOnce performs one full synchronization. Overlapping calls are skipped.
func (s *Syncer) RunOnce(ctx context.Context) {
	if !s.running.CompareAndSwap(false, true) {
		s.logger.Warn("station sync already running, skipping")
		return
	}
	defer s.running.Store(false)

	started := time.Now()
	s.logger.Info("station sync started")

	stations, err := s.source.Fetch(ctx)
	if err != nil {
		s.logger.Error("station sync fetch failed", "error", err)
		return
	}
	if len(stations) == 0 {
		s.logger.Error("station sync received no stations, aborting")
		return
	}

	previous, err := s.writer.StationCount(ctx)
	if err != nil {
		s.logger.Error("station sync could not count existing stations", "error", err)
		return
	}

	// Guard against a truncated upstream export wiping the catalog.
	if previous >= 100 && int64(len(stations))*10 < previous*7 {
		guardErr := fmt.Errorf("refusing sync: source returned %d stations, database has %d", len(stations), previous)
		if runID, beginErr := s.writer.BeginSync(ctx); beginErr == nil {
			s.finishRun(ctx, runID, "failed", len(stations), guardErr)
		}
		s.logger.Error("station sync aborted by safety guard", "error", guardErr)
		return
	}

	runID, err := s.writer.BeginSync(ctx)
	if err != nil {
		s.logger.Error("station sync could not create run", "error", err)
		return
	}

	for offset := 0; offset < len(stations); offset += s.batchSize {
		end := offset + s.batchSize
		if end > len(stations) {
			end = len(stations)
		}
		if err := s.writer.SaveBatch(ctx, runID, stations[offset:end]); err != nil {
			s.finishRun(ctx, runID, "failed", len(stations), err)
			s.logger.Error("station sync failed writing batch", "error", err, "offset", offset)
			return
		}
	}

	pruned, err := s.writer.PruneStations(ctx, runID)
	if err != nil {
		s.finishRun(ctx, runID, "failed", len(stations), err)
		s.logger.Error("station sync failed pruning stale stations", "error", err)
		return
	}

	if err := s.writer.FinishSync(ctx, runID, "success", len(stations), nil); err != nil {
		s.logger.Error("station sync could not finish run", "error", err)
		return
	}

	s.logger.Info("station sync finished",
		"stations", len(stations),
		"pruned", pruned,
		"duration", time.Since(started),
	)
}

func (s *Syncer) finishRun(ctx context.Context, runID int64, status string, count int, syncErr error) {
	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	if err := s.writer.FinishSync(finishCtx, runID, status, count, syncErr); err != nil {
		s.logger.Error("station sync could not record failed run", "error", err)
	}
}
