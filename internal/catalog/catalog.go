// Package catalog gives the server the puzzle generator of the current card
// dataset.
//
// The site does not embed the dataset. Loader reads the dataset that
// keyforge-data publishes to the public bucket, and reads it again when it
// changes, so a new card or set needs no deploy. This is the loader of
// gallery.keyforge.cards. Static serves one dataset, for tests.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// DefaultURL is the pointer file of the published dataset.
const DefaultURL = "https://storage.googleapis.com/mklv-keyforge-cards-public/" + card.LatestPath

// Snapshot is the generator of one dataset version.
type Snapshot struct {
	Catalog   *category.Catalog
	Generator *puzzle.Generator
}

// NewSnapshot builds the catalog and the generator of a dataset.
func NewSnapshot(ds *card.Dataset) *Snapshot {
	c := category.Build(ds)

	return &Snapshot{Catalog: c, Generator: puzzle.NewGenerator(c)}
}

// Source gives the current snapshot.
type Source interface {
	// Current returns the current snapshot, or nil before the first load.
	Current() *Snapshot
}

// Static is a Source with one snapshot.
type Static struct{ snap *Snapshot }

// NewStatic returns a Source of the dataset.
func NewStatic(ds *card.Dataset) *Static { return &Static{snap: NewSnapshot(ds)} }

// Current returns the snapshot.
func (s *Static) Current() *Snapshot { return s.snap }

// ImageURL returns the absolute URL of an image path. It returns an empty
// string for an empty path.
func ImageURL(path string) string {
	if path == "" {
		return ""
	}

	return card.ImageBase + path
}

// DefaultInterval is the time between two checks of the dataset.
const DefaultInterval = 5 * time.Minute

// The largest files that the loader reads.
const (
	maxDataset = 256 << 20
	maxPointer = 64 << 10
)

// Loader is a Source that reads the dataset from a URL and reads it again
// when it changes. On an error it keeps the last good dataset.
type Loader struct {
	URL      string
	HTTP     *http.Client
	Log      *slog.Logger
	Interval time.Duration

	snap    atomic.Pointer[Snapshot]
	mu      sync.Mutex
	version string
}

// NewLoader returns a Loader of the pointer URL. Call Refresh or Run to read
// the dataset.
func NewLoader(url string, log *slog.Logger) *Loader {
	if log == nil {
		log = slog.Default()
	}

	return &Loader{
		URL:      url,
		HTTP:     &http.Client{Timeout: time.Minute},
		Log:      log,
		Interval: DefaultInterval,
	}
}

// Current returns the snapshot of the last good dataset, or nil.
func (l *Loader) Current() *Snapshot { return l.snap.Load() }

// Refresh reads the pointer file, and then the version file that it names
// when the version changed. On an error it keeps the last good dataset.
func (l *Loader) Refresh(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	var latest card.Latest
	if err := l.getJSON(ctx, l.URL, maxPointer, &latest); err != nil {
		return fmt.Errorf("the dataset pointer: %w", err)
	}

	if latest.Version == "" || latest.URL == "" {
		return errors.New("catalog: the dataset pointer has no version")
	}

	if latest.Version == l.version {
		return nil
	}

	var ds card.Dataset
	if err := l.getJSON(ctx, latest.URL, maxDataset, &ds); err != nil {
		return fmt.Errorf("the dataset %s: %w", latest.Version, err)
	}

	snap := NewSnapshot(&ds)
	l.snap.Store(snap)
	l.version = ds.Version
	l.Log.Info(
		"dataset loaded",
		"version", ds.Version,
		"cards", len(ds.Cards),
		"entries", len(snap.Catalog.Entries),
		"categories", len(snap.Catalog.Categories),
	)

	return nil
}

func (l *Loader) getJSON(ctx context.Context, url string, limit int64, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := l.HTTP.Do(req)
	if err != nil {
		return err
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			l.Log.Warn("close the dataset response", "error", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return errors.New(resp.Status)
	}

	return json.NewDecoder(io.LimitReader(resp.Body, limit)).Decode(v)
}

// Run reads the dataset now and then at each interval, until the context
// ends. It logs the errors.
func (l *Loader) Run(ctx context.Context) {
	t := time.NewTicker(l.Interval)
	defer t.Stop()

	for {
		if err := l.Refresh(ctx); err != nil && ctx.Err() == nil {
			l.Log.Warn("refresh the dataset", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
