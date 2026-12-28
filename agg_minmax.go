package gframe

import (
	"cmp"
	"fmt"
	"time"
)

// MinAgg returns the minimum of col per group. Nulls and NaN are skipped.
// The result has the type of col: int64, float64 or float32.
// A group with only nulls gives null.
func MinAgg(col, out string) Aggregator {
	return Aggregator{
		col:            col,
		out:            out,
		newAccumulator: newMinAccumulator,
	}
}

// MaxAgg returns the maximum of col per group. Nulls and NaN are skipped.
// The result has the type of col: int64, float64 or float32.
// A group with only nulls gives null.
func MaxAgg(col, out string) Aggregator {
	return Aggregator{
		col:            col,
		out:            out,
		newAccumulator: newMaxAccumulator,
	}
}

// MinDateAgg returns the earliest date per group. Nulls are skipped.
// If a group has only nulls, the result is null.
func MinDateAgg(col, out string) Aggregator {
	return Aggregator{
		col:            col,
		out:            out,
		newAccumulator: newMinDateAccumulator,
	}
}

// MaxDateAgg returns the latest date per group. Nulls are skipped.
// If a group has only nulls, the result is null.
func MaxDateAgg(col, out string) Aggregator {
	return Aggregator{
		col:            col,
		out:            out,
		newAccumulator: newMaxDateAccumulator,
	}
}

func newMinAccumulator(src Column) (accumulator, error) {
	switch src.(type) {
	case *Int64Column:
		return newMinMaxAccumulator(less[int64], nil, Int64ColNullable), nil
	case *Float64Column:
		return newMinMaxAccumulator(
			less[float64], isNaN[float64], Float64ColNullable,
		), nil
	case *Float32Column:
		return newMinMaxAccumulator(
			less[float32], isNaN[float32], Float32ColNullable,
		), nil
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
	}

	return nil, fmt.Errorf("min: unsupported type for %q", src.Name())
}

func newMaxAccumulator(src Column) (accumulator, error) {
	switch src.(type) {
	case *Int64Column:
		return newMinMaxAccumulator(greater[int64], nil, Int64ColNullable), nil
	case *Float64Column:
		return newMinMaxAccumulator(
			greater[float64], isNaN[float64], Float64ColNullable,
		), nil
	case *Float32Column:
		return newMinMaxAccumulator(
			greater[float32], isNaN[float32], Float32ColNullable,
		), nil
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
	}

	return nil, fmt.Errorf("max: unsupported type for %q", src.Name())
}

func newMinDateAccumulator(src Column) (accumulator, error) {
	if _, ok := src.(*DateColumn); !ok {
		return nil, fmt.Errorf("min_date: expected DateColumn, got %T", src)
	}
	return newMinMaxAccumulator(time.Time.Before, nil, DateColNullable), nil
}

func newMaxDateAccumulator(src Column) (accumulator, error) {
	if _, ok := src.(*DateColumn); !ok {
		return nil, fmt.Errorf("max_date: expected DateColumn, got %T", src)
	}
	return newMinMaxAccumulator(time.Time.After, nil, DateColNullable), nil
}

// minMaxAccumulator keeps the minimum or the maximum of each group,
// depending on better.
type minMaxAccumulator[T any] struct {
	values []T
	seen   []bool // seen[g] is true once group g has a value

	// better reports whether v must replace current:
	// v < current for a minimum, v > current for a maximum.
	better func(v, current T) bool
	// skip reports whether v must be ignored, like NaN. nil ignores none.
	skip func(v T) bool
	// newCol builds the result, like Int64ColNullable.
	newCol func(name string, data []T, valid []bool) (Column, error)
}

func newMinMaxAccumulator[T any](
	better func(v, current T) bool,
	skip func(v T) bool,
	newCol func(string, []T, []bool) (Column, error),
) *minMaxAccumulator[T] {
	return &minMaxAccumulator[T]{better: better, skip: skip, newCol: newCol}
}

func (a *minMaxAccumulator[T]) resize(nGroups int) {
	a.values = resizeSlice(a.values, nGroups)
	a.seen = resizeSlice(a.seen, nGroups)
}

func (a *minMaxAccumulator[T]) add(col Column, groupID []int) {
	c := col.(typedColumn[T]).typed()
	for i, g := range groupID {
		if c.IsNull(i) {
			continue
		}

		v := c.data[i]
		if a.skip != nil && a.skip(v) {
			continue
		}
		if !a.seen[g] || a.better(v, a.values[g]) {
			a.values[g] = v
			a.seen[g] = true
		}
	}
}

// column returns the values. A group without any value is null.
func (a *minMaxAccumulator[T]) column(name string) (Column, error) {
	return a.newCol(name, a.values, a.seen)
}

func less[T cmp.Ordered](v, current T) bool { return v < current }

func greater[T cmp.Ordered](v, current T) bool { return v > current }
