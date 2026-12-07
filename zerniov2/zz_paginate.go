package zerniov2

import (
	"context"
	"fmt"
	"iter"
)

type CursorPagination interface {
	GetNextCursor() string
	GetHasMore() bool
}

type PageFetcher[T any] func(ctx context.Context, cursor string) ([]T, CursorPagination, error)

func Paginate[T any](ctx context.Context, fetchPage PageFetcher[T]) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		cursor := ""
		for {
			items, pagination, err := fetchPage(ctx, cursor)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			if pagination == nil || !pagination.GetHasMore() || pagination.GetNextCursor() == "" {
				return
			}
			if pagination.GetNextCursor() == cursor {
				yield(zero, fmt.Errorf("zernio v2: the API answered the cursor it was sent (%s); stopping to avoid an endless loop", cursor))
				return
			}
			cursor = pagination.GetNextCursor()
		}
	}
}
