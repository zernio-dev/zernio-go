package zerniov2

import (
	"context"
	"strings"
	"testing"
)

type fakePagination struct {
	nextCursor string
	hasMore    bool
}

func (page fakePagination) GetNextCursor() string { return page.nextCursor }
func (page fakePagination) GetHasMore() bool      { return page.hasMore }

func TestPaginateFollowsNextCursorUntilHasMoreIsFalse(t *testing.T) {
	pages := map[string]struct {
		items      []string
		pagination fakePagination
	}{
		"":   {[]string{"a", "b"}, fakePagination{"c1", true}},
		"c1": {[]string{"c"}, fakePagination{"", false}},
	}
	var cursors []string
	fetch := func(_ context.Context, cursor string) ([]string, CursorPagination, error) {
		cursors = append(cursors, cursor)
		page := pages[cursor]
		return page.items, page.pagination, nil
	}
	var items []string
	for item, err := range Paginate(context.Background(), fetch) {
		if err != nil {
			t.Fatalf("paginate: %v", err)
		}
		items = append(items, item)
	}
	if strings.Join(items, ",") != "a,b,c" || strings.Join(cursors, ",") != ",c1" {
		t.Fatalf("items %v cursors %v", items, cursors)
	}
}

func TestPaginateStopsOnARepeatedCursor(t *testing.T) {
	fetch := func(_ context.Context, cursor string) ([]string, CursorPagination, error) {
		return []string{"x"}, fakePagination{"same", true}, nil
	}
	var lastErr error
	count := 0
	for _, err := range Paginate(context.Background(), fetch) {
		count++
		lastErr = err
	}
	if lastErr == nil || count != 3 {
		t.Fatalf("want two items then an error, got %d yields and %v", count, lastErr)
	}
}

func TestPaginateStopsWhenTheCallerBreaks(t *testing.T) {
	calls := 0
	fetch := func(_ context.Context, cursor string) ([]string, CursorPagination, error) {
		calls++
		return []string{"x", "y"}, fakePagination{"next", true}, nil
	}
	for range Paginate(context.Background(), fetch) {
		break
	}
	if calls != 1 {
		t.Fatalf("want one page fetched, got %d", calls)
	}
}
