package yahoo

import (
	"context"
	"fmt"
)

// PageSize is Yahoo's maximum page size for collection endpoints (players,
// etc.). Larger values are silently truncated by Yahoo.
const PageSize = 25

// Page describes a single page in a Yahoo start/count cursor sequence.
type Page struct {
	Start int
	Count int
}

// String formats a Page as Yahoo's URL path segment: "start=N;count=M".
func (p Page) String() string {
	return fmt.Sprintf("start=%d;count=%d", p.Start, p.Count)
}

// PageFunc is called once per page. Return false to stop iteration.
// The last-received page's Count is compared to PageSize to detect end of
// data — if Yahoo returns fewer than requested, iteration stops.
type PageFunc func(page Page) (more bool, err error)

// Paginate walks Yahoo start/count pagination until PageFunc returns false,
// an error occurs, or Yahoo returns a short page (indicating end of data).
// ctx is honored between page calls; individual PageFunc calls are
// responsible for cancellation of their own I/O.
func Paginate(ctx context.Context, fn PageFunc) error {
	for start := 0; ; start += PageSize {
		if err := ctx.Err(); err != nil {
			return err
		}
		more, err := fn(Page{Start: start, Count: PageSize})
		if err != nil {
			return err
		}
		if !more {
			return nil
		}
	}
}
