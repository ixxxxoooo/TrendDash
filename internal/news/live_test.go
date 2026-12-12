package news

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestLiveSources(t *testing.T) {
	if os.Getenv("TRENDDASH_LIVE") != "1" {
		t.Skip("set TRENDDASH_LIVE=1")
	}
	client := data.NewNetHTTPClient(15 * time.Second)
	fetchers := NewFetchers(client, time.Now)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	for _, id := range AllSources {
		t.Run(string(id), func(t *testing.T) {
			f := fetchers[id]
			items, err := f.Fetch(ctx, time.Time{}, 5)
			if err != nil {
				t.Fatal(err)
			}
			if len(items) == 0 {
				t.Fatal("empty feed")
			}
			t.Logf("%s: %d 条,首条 %s %q", id, len(items), items[0].Time.Format(time.RFC3339), truncateRunes(items[0].Title+items[0].Content, 40))
		})
	}
}
