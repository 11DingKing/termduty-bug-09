package store_test

import (
	"context"
	"os"
	"testing"
	"time"

)

func TestRebuildIndexManifestCountsOnlyReadableRows(t *testing.T) {
	st, _ := newTestStore(t)
	c := mustCollector(t, st, "RB1")
	base := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	mustReading(t, st, c.ID, base, 4)
	manifest, err := st.Readings().Manifest(context.Background())
	if err != nil || len(manifest) != 1 { t.Fatalf("manifest: %v len=%d", err, len(manifest)) }
	f, err := os.OpenFile(manifest[0].Path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil { t.Fatalf("open shard: %v", err) }
	_, _ = f.WriteString("not-json\n")
	_ = f.Close()
	if _, err := st.Readings().RebuildIndex(context.Background()); err != nil { t.Fatalf("rebuild: %v", err) }
	got, err := st.Readings().Manifest(context.Background())
	if err != nil || len(got) != 1 { t.Fatalf("rebuilt manifest: %v len=%d", err, len(got)) }
	if got[0].Count != 1 { t.Fatalf("manifest count=%d want 1 readable row", got[0].Count) }
}
