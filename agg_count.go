package gframe

import "fmt"

// CountAgg returns the number of rows per group, as a float64 column.
func CountAgg(out string) Aggregator {
	return Aggregator{
		out: out,
		newAccumulator: func(Column) (accumulator, error) {
			return &countAccumulator{}, nil
		},
	}
}

// NUniqueAgg returns the number of distinct non-null values of col per group.
// The result is a float64 column, like CountAgg.
// It supports string and int64 columns.
func NUniqueAgg(col, out string) Aggregator {
	return Aggregator{
		col:            col,
		out:            out,
		newAccumulator: newNUniqueAccumulator,
	}
}

// countAccumulator keeps the number of rows of each group.
type countAccumulator struct {
	counts []int
}

func (a *countAccumulator) resize(nGroups int) {
	a.counts = resizeSlice(a.counts, nGroups)
}

func (a *countAccumulator) add(_ Column, groupID []int) {
	for _, g := range groupID {
		a.counts[g]++
	}
}

func (a *countAccumulator) column(name string) (Column, error) {
	return Float64Col(name, toFloat64s(a.counts)), nil
}

func newNUniqueAccumulator(src Column) (accumulator, error) {
	switch src.(type) {
	case *StringColumn:
		return &nUniqueAccumulator[string]{}, nil
	case *Int64Column:
		return &nUniqueAccumulator[int64]{}, nil
	case *Float64Column, *Float32Column, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
	}

	return nil, fmt.Errorf("n_unique: unsupported type for %q", src.Name())
}

// nUniqueAccumulator keeps the distinct values of each group.
type nUniqueAccumulator[T comparable] struct {
	sets []map[T]struct{} // a nil set is created at the first value
}

func (a *nUniqueAccumulator[T]) resize(nGroups int) {
	a.sets = resizeSlice(a.sets, nGroups)
}

func (a *nUniqueAccumulator[T]) add(col Column, groupID []int) {
	c := col.(typedColumn[T]).typed()
	for i, g := range groupID {
		if c.IsNull(i) {
			continue
		}
		if a.sets[g] == nil {
			a.sets[g] = make(map[T]struct{})
		}
		a.sets[g][c.data[i]] = struct{}{}
	}
}

func (a *nUniqueAccumulator[T]) column(name string) (Column, error) {
	counts := make([]int, len(a.sets))
	for g, set := range a.sets {
		counts[g] = len(set)
	}

	return Float64Col(name, toFloat64s(counts)), nil
}

// toFloat64s converts counts to float64, the type of count results.
func toFloat64s(counts []int) []float64 {
	out := make([]float64, len(counts))
	for i, n := range counts {
		out[i] = float64(n)
	}

	return out
}
