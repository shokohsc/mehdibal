package station

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"
)

type fakeSource struct {
	stations []SourceStation
	err      error
	calls    int
}

func (f *fakeSource) Fetch(context.Context) ([]SourceStation, error) {
	f.calls++
	return f.stations, f.err
}

type fakeWriter struct {
	count       int64
	beginCalls  int
	saveBatches []int
	pruneCalls  int
	finishCalls int
	lastStatus  string
	lastErr     error
}

func (f *fakeWriter) BeginSync(context.Context) (int64, error) {
	f.beginCalls++
	return int64(f.beginCalls), nil
}

func (f *fakeWriter) SaveBatch(_ context.Context, _ int64, stations []SourceStation) error {
	f.saveBatches = append(f.saveBatches, len(stations))
	return nil
}

func (f *fakeWriter) PruneStations(context.Context, int64) (int64, error) {
	f.pruneCalls++
	return 0, nil
}

func (f *fakeWriter) FinishSync(_ context.Context, _ int64, status string, _ int, syncErr error) error {
	f.finishCalls++
	f.lastStatus = status
	f.lastErr = syncErr
	return nil
}

func (f *fakeWriter) StationCount(context.Context) (int64, error) {
	return f.count, nil
}

func testSyncer(source Source, writer Writer, batchSize int) *Syncer {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewSyncer(source, writer, time.Minute, batchSize, logger)
}

func TestSyncerWritesInBatches(t *testing.T) {
	stations := make([]SourceStation, 7)
	writer := &fakeWriter{count: 7}
	source := &fakeSource{stations: stations}

	testSyncer(source, writer, 3).RunOnce(context.Background())

	if writer.beginCalls != 1 {
		t.Fatalf("begin calls = %d", writer.beginCalls)
	}
	if len(writer.saveBatches) != 3 {
		t.Fatalf("batches = %#v", writer.saveBatches)
	}
	if writer.saveBatches[0] != 3 || writer.saveBatches[1] != 3 || writer.saveBatches[2] != 1 {
		t.Fatalf("batch sizes = %#v", writer.saveBatches)
	}
	if writer.pruneCalls != 1 {
		t.Fatalf("prune calls = %d", writer.pruneCalls)
	}
	if writer.lastStatus != "success" {
		t.Fatalf("status = %q", writer.lastStatus)
	}
}

func TestSyncerRefusesToShrinkCatalog(t *testing.T) {
	source := &fakeSource{stations: make([]SourceStation, 50)}
	writer := &fakeWriter{count: 1000}

	testSyncer(source, writer, 100).RunOnce(context.Background())

	if len(writer.saveBatches) != 0 {
		t.Fatalf("unexpected saves: %#v", writer.saveBatches)
	}
	if writer.pruneCalls != 0 {
		t.Fatalf("unexpected prune")
	}
	if writer.lastStatus != "failed" || writer.lastErr == nil {
		t.Fatalf("status = %q, err = %v", writer.lastStatus, writer.lastErr)
	}
}

func TestSyncerAbortsOnEmptySource(t *testing.T) {
	source := &fakeSource{stations: nil}
	writer := &fakeWriter{count: 10}

	testSyncer(source, writer, 100).RunOnce(context.Background())

	if writer.beginCalls != 0 || writer.finishCalls != 0 {
		t.Fatalf("unexpected run: begin=%d finish=%d", writer.beginCalls, writer.finishCalls)
	}
}

func TestSyncerAbortsOnFetchError(t *testing.T) {
	source := &fakeSource{err: errors.New("network down")}
	writer := &fakeWriter{count: 10}

	testSyncer(source, writer, 100).RunOnce(context.Background())

	if writer.beginCalls != 0 {
		t.Fatalf("unexpected run")
	}
}
