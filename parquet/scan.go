package parquet

import (
	"math"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/lazy"
)

type Source struct {
	Path  string
	Limit int
}

func (s Source) Scan(columns []string) (*gframe.DataFrame, error) {
	return ReadColumns(s.Path, s.Limit, columns...)
}

// ScanRange reads at most s.Limit rows and skips row groups outside ranges.
// It may return extra rows, so callers must still apply the filter.
func (s Source) ScanRange(
	columns []string, ranges map[string]lazy.Range,
) (*gframe.DataFrame, error) {
	return readColumns(s.Path, s.Limit, ranges, columns...)
}

// ScanLimit reads at most limit rows and ignores s.Limit.
// If limit is 0, it returns an empty DataFrame with the correct schema,
// without reading any row.
func (s Source) ScanLimit(
	columns []string, limit int,
) (*gframe.DataFrame, error) {
	return ReadColumns(s.Path, limit, columns...)
}

// ScanChunks reads at most s.Limit rows in total.
// It calls fn once per row group instead of loading everything in memory.
func (s Source) ScanChunks(
	columns []string, fn func(chunk *gframe.DataFrame) error,
) error {
	return scanChunks(s.Path, s.Limit, wantSet(columns), fn)
}

// ScanParquet returns a LazyFrame that reads the Parquet file at path.
// Without limit, it reads all rows.
// If limit is 0, it reads no rows, which is useful to check the schema.
func ScanParquet(path string, limit ...int) *gframe.LazyFrame {
	l := math.MaxInt
	if len(limit) > 0 {
		l = limit[0]
	}
	return gframe.NewLazyFrame(
		Source{
			Path:  path,
			Limit: l,
		},
	)
}
