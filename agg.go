package gframe

import "fmt"

// Aggregator is a grouped aggregation, made by SumAgg, MinAgg, etc.
type Aggregator struct {
	col string // "" for CountAgg
	out string

	// newAccumulator returns an empty accumulator for src.
	// It fails if the type of src is not supported.
	newAccumulator func(src Column) (accumulator, error)
}

// accumulator keeps the result of an aggregation for each group.
// Agg calls resize and add for each block of rows, then column once.
type accumulator interface {
	// resize makes room for nGroups groups.
	resize(nGroups int)
	// add adds the rows of col. Row i is in group groupID[i].
	// col is nil for CountAgg.
	add(col Column, groupID []int)
	// column returns one value per group.
	column(name string) (Column, error)
}

// resizeSlice grows s to n elements. New elements are zero.
func resizeSlice[T any](s []T, n int) []T {
	if n <= len(s) {
		return s
	}
	return append(s, make([]T, n-len(s))...)
}

// sourceOf returns the column that a reads in df, or nil for CountAgg.
func sourceOf(a Aggregator, df *DataFrame) (Column, error) {
	if a.col == "" {
		return nil, nil
	}

	c, err := df.GetColumn(a.col)
	if err != nil {
		return nil, fmt.Errorf("agg: unknown column %q", a.col)
	}

	return c, nil
}
