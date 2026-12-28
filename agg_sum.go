package gframe

import "fmt"

// SumAgg returns the sum of col per group. Nulls are skipped.
// An int64 column gives an int64 column, and Agg returns an error
// if a sum goes out of the int64 range.
// A float64 or float32 column gives a float64 column.
// A group with only nulls gives 0.
func SumAgg(col, out string) Aggregator {
	return Aggregator{
		col:            col,
		out:            out,
		newAccumulator: newSumAccumulator,
	}
}

// newSumAccumulator returns the sum accumulator for the type of src.
func newSumAccumulator(src Column) (accumulator, error) {
	switch src.(type) {
	case *Int64Column:
		return &int64SumAccumulator{col: src.Name()}, nil
	case *Float64Column:
		return &floatSumAccumulator[float64]{}, nil
	case *Float32Column:
		return &floatSumAccumulator[float32]{}, nil
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
	}

	return nil, fmt.Errorf("sum: unsupported type for %q", src.Name())
}

// int64SumAccumulator keeps the sum of each group of an int64 column.
type int64SumAccumulator struct {
	col      string // source column, for the error message
	sums     []int64
	overflow bool // true once a sum went out of the int64 range
}

func (a *int64SumAccumulator) resize(nGroups int) {
	a.sums = resizeSlice(a.sums, nGroups)
}

func (a *int64SumAccumulator) add(col Column, groupID []int) {
	c := col.(*Int64Column)
	for i, g := range groupID {
		if c.IsNull(i) {
			continue
		}

		v := c.data[i]
		sum := a.sums[g] + v
		if (v > 0 && sum < a.sums[g]) || (v < 0 && sum > a.sums[g]) {
			a.overflow = true
		}
		a.sums[g] = sum
	}
}

func (a *int64SumAccumulator) column(name string) (Column, error) {
	if a.overflow {
		return nil, fmt.Errorf("sum: int64 overflow in column %q", a.col)
	}
	return Int64Col(name, a.sums), nil
}

// floatSumAccumulator keeps the sum of each group of a float64 or float32
// column. It sums in float64, so a float32 column gives a float64 column.
type floatSumAccumulator[T float32 | float64] struct {
	sums []float64
}

func (a *floatSumAccumulator[T]) resize(nGroups int) {
	a.sums = resizeSlice(a.sums, nGroups)
}

func (a *floatSumAccumulator[T]) add(col Column, groupID []int) {
	c := col.(typedColumn[T]).typed()
	for i, g := range groupID {
		if !c.IsNull(i) {
			a.sums[g] += float64(c.data[i])
		}
	}
}

func (a *floatSumAccumulator[T]) column(name string) (Column, error) {
	return Float64Col(name, a.sums), nil
}
