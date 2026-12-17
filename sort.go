package gframe

import (
	"fmt"
	"sort"
)

// SortKey is a column to sort by and its direction.
type SortKey struct {
	Column string
	Asc    bool
}

// MultiSort returns a new DataFrame sorted by keys.
// The first key is the most important. The next keys are used for equal rows.
// The sort is stable: rows with equal keys keep their original order.
func (df *DataFrame) MultiSort(keys ...SortKey) (*DataFrame, error) {
	lessFunctions := make([]func(int, int) bool, 0, len(keys))

	for _, key := range keys {
		col, err := df.GetColumn(key.Column)
		if err != nil {
			return nil, fmt.Errorf("sort: column %q not found", key.Column)
		}

		less := lessFunc(col, key.Asc)
		if less == nil {
			return nil, fmt.Errorf(
				"sort: unsupported column type for %q", key.Column,
			)
		}

		lessFunctions = append(lessFunctions, less)
	}

	indices := make([]int, df.nRows)
	for i := range indices {
		indices[i] = i
	}

	sort.SliceStable(indices, func(i, j int) bool {
		for _, less := range lessFunctions {
			if less(indices[i], indices[j]) {
				return true
			}

			if less(indices[j], indices[i]) {
				return false
			}
		}

		return false
	})

	return df.reorder(indices)
}

// Sort returns a new DataFrame sorted by the column col.
// The order is ascending if asc is true, descending otherwise.
// The sort is stable: rows with equal keys keep their original order.
func (df *DataFrame) Sort(col string, asc bool) (*DataFrame, error) {
	return df.MultiSort(SortKey{Column: col, Asc: asc})
}

// lessFunc returns a function that compares two rows of col.
func lessFunc(col Column, asc bool) func(i, j int) bool {
	switch c := col.(type) {
	case *Int64Column:
		if asc {
			return func(i, j int) bool {
				return c.data[i] < c.data[j]
			}
		}
		return func(i, j int) bool {
			return c.data[i] > c.data[j]
		}

	case *Float64Column:
		if asc {
			return func(i, j int) bool {
				return c.data[i] < c.data[j]
			}
		}
		return func(i, j int) bool {
			return c.data[i] > c.data[j]
		}

	case *Float32Column:
		if asc {
			return func(i, j int) bool {
				return c.data[i] < c.data[j]
			}
		}
		return func(i, j int) bool {
			return c.data[i] > c.data[j]
		}

	case *StringColumn:
		if asc {
			return func(i, j int) bool {
				return c.data[i] < c.data[j]
			}
		}
		return func(i, j int) bool {
			return c.data[i] > c.data[j]
		}

	case *DateColumn:
		if asc {
			return func(i, j int) bool {
				return c.data[i].Before(c.data[j])
			}
		}
		return func(i, j int) bool {
			return c.data[i].After(c.data[j])
		}

	case *BoolColumn:
		// false < true
		if asc {
			return func(i, j int) bool {
				return !c.data[i] && c.data[j]
			}
		}
		return func(i, j int) bool {
			return c.data[i] && !c.data[j]
		}

	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil
	}

	panic(fmt.Sprintf("lessFunc: unsupported column type %T", col))
}

// reorder returns a new DataFrame with the rows at indices, in that order.
func (df *DataFrame) reorder(indices []int) (*DataFrame, error) {
	cols := make([]Column, len(df.columns))
	for i, col := range df.columns {
		cols[i] = reorderCol(col, indices)
	}
	return New(cols...)
}

// reorderCol returns a new column with the values at indices, in that order.
// Nulls stay null.
func reorderCol(col Column, indices []int) Column {
	n := len(indices)
	switch c := col.(type) {
	case *Int64Column:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			Int64Col,
			Int64ColNullable,
		)
	case *Float64Column:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			Float64Col,
			Float64ColNullable,
		)
	case *Float32Column:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			Float32Col,
			Float32ColNullable,
		)
	case *StringColumn:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			StringCol,
			StringColNullable,
		)
	case *BoolColumn:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			BoolCol, BoolColNullable,
		)
	case *DateColumn:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			DateCol,
			DateColNullable,
		)
	case *ListInt64Column:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			ListInt64Col,
			ListInt64ColNullable,
		)
	case *ListFloat64Column:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			ListFloat64Col,
			ListFloat64ColNullable,
		)
	case *ListFloat32Column:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			ListFloat32Col,
			ListFloat32ColNullable,
		)
	case *ListStringColumn:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			ListStringCol,
			ListStringColNullable,
		)
	case *ListBoolColumn:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			ListBoolCol,
			ListBoolColNullable,
		)
	case *ListDateColumn:
		return reorderTyped(
			c.name,
			c.data,
			&c.typedCol,
			indices,
			n,
			ListDateCol,
			ListDateColNullable,
		)
	}

	panic(fmt.Sprintf("reorderCol: unsupported column type %T", col))
}

func reorderTyped[T any](
	name string, src []T, tc *typedCol[T], indices []int, n int,
	plain func(string, []T) Column,
	nullable func(string, []T, []bool) (Column, error),
) Column {
	data := make([]T, n)
	for i, idx := range indices {
		data[i] = src[idx]
	}

	if !tc.hasNulls {
		return plain(name, data)
	}

	isValid := make([]bool, n)
	for i, idx := range indices {
		isValid[i] = tc.valid.IsSet(idx)
	}

	return Must(nullable(name, data, isValid))
}
