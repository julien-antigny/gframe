package gframe

import "fmt"

// MeanAgg returns the mean of col per group, as a float64 column.
// Nulls are skipped. Agg returns an error if a group has only nulls.
func MeanAgg(col, out string) Aggregator {
	return Aggregator{
		col:            col,
		out:            out,
		newAccumulator: newMeanAccumulator,
	}
}

// newMeanAccumulator returns the mean accumulator for the type of src.
func newMeanAccumulator(src Column) (accumulator, error) {
	switch src.(type) {
	case *Int64Column:
		return &meanAccumulator[int64]{}, nil
	case *Float64Column:
		return &meanAccumulator[float64]{}, nil
	case *Float32Column:
		return &meanAccumulator[float32]{}, nil
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
	}

	return nil, fmt.Errorf("mean: unsupported type for %q", src.Name())
}

// meanAccumulator keeps the sum and the number of values of each group.
type meanAccumulator[T Numeric] struct {
	sums   []float64
	counts []int
}

func (a *meanAccumulator[T]) resize(nGroups int) {
	a.sums = resizeSlice(a.sums, nGroups)
	a.counts = resizeSlice(a.counts, nGroups)
}

func (a *meanAccumulator[T]) add(col Column, groupID []int) {
	c := col.(typedColumn[T]).typed()
	for i, g := range groupID {
		if !c.IsNull(i) {
			a.sums[g] += float64(c.data[i])
			a.counts[g]++
		}
	}
}

func (a *meanAccumulator[T]) column(name string) (Column, error) {
	means := make([]float64, len(a.sums))
	for g := range means {
		if a.counts[g] == 0 {
			return nil, fmt.Errorf("mean: no non-null values in group %d", g)
		}
		means[g] = a.sums[g] / float64(a.counts[g])
	}
	return Float64Col(name, means), nil
}
