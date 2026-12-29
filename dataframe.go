// Package gframe provides an in-memory, column-oriented DataFrame.
package gframe

import (
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/julien-antigny/gframe/internal/bitmap"
)

// DataFrame is an ordered set of named columns with the same number of rows.
type DataFrame struct {
	columns []Column
	index   map[string]int
	nRows   int
}

// New creates a DataFrame from the given columns.
// Columns must be non-nil and have the same length.
// Their names must be unique and not empty.
func New(columns ...Column) (*DataFrame, error) {
	cols := make([]Column, len(columns))
	copy(cols, columns)

	index := make(map[string]int, len(cols))

	if len(cols) == 0 {
		return &DataFrame{
			columns: []Column{},
			index:   index,
			nRows:   0,
		}, nil
	}

	for i, col := range cols {
		if col == nil {
			return nil, fmt.Errorf("column at index %d is nil", i)
		}
		if col.Name() == "" {
			return nil, fmt.Errorf("column at index %d has empty name", i)
		}
	}

	nRows := cols[0].Len()

	for i, col := range cols {
		if col.Len() != nRows {
			return nil, fmt.Errorf(
				"column %q has %d rows, expected %d",
				col.Name(),
				col.Len(),
				nRows,
			)
		}

		if _, exists := index[col.Name()]; exists {
			return nil, fmt.Errorf("duplicate column %q", col.Name())
		}

		index[col.Name()] = i
	}

	return &DataFrame{
		columns: cols,
		index:   index,
		nRows:   nRows,
	}, nil
}

// NumRows returns the number of rows in the DataFrame.
func (df *DataFrame) NumRows() int {
	return df.nRows
}

// NumColumns returns the number of columns in the DataFrame.
func (df *DataFrame) NumColumns() int {
	return len(df.columns)
}

// Columns returns the column names in order.
func (df *DataFrame) Columns() []string {
	cols := make([]string, len(df.columns))

	for i, col := range df.columns {
		cols[i] = col.Name()
	}

	return cols
}

// Column returns the column with the given name, or an error if not found.
func (df *DataFrame) Column(name string) (Column, error) {
	i, ok := df.index[name]
	if !ok {
		return nil, fmt.Errorf("column %q not found", name)
	}

	return df.columns[i], nil
}

// HasColumn reports whether a column with the given name exists.
func (df *DataFrame) HasColumn(name string) bool {
	_, ok := df.index[name]
	return ok
}

// AddColumn returns a new DataFrame with col added at the end.
// The original DataFrame does not change.
// The name of col must be unique and its length must match the other columns.
func (df *DataFrame) AddColumn(col Column) (*DataFrame, error) {
	if _, exists := df.index[col.Name()]; exists {
		return nil, fmt.Errorf("duplicate column %q", col.Name())
	}

	if len(df.columns) > 0 && col.Len() != df.columns[0].Len() {
		return nil, fmt.Errorf(
			"new column has %d rows, expected %d",
			col.Len(), df.columns[0].Len(),
		)
	}

	cols := make([]Column, len(df.columns)+1)
	copy(cols, df.columns)
	cols[len(df.columns)] = col

	return New(cols...)
}

// Concat returns a new DataFrame with the rows of df, then those of other.
// Both DataFrames must have the same column names and types.
func (df *DataFrame) Concat(other *DataFrame) (*DataFrame, error) {
	return Concat(df, other)
}

// Concat returns a new DataFrame with the rows of each DataFrame of dfs,
// in order. They must all have the same column names and types.
// The columns keep the order of the first DataFrame.
// It copies each value once, so it is faster than calling
// DataFrame.Concat in a loop.
func Concat(dfs ...*DataFrame) (*DataFrame, error) {
	if len(dfs) == 0 {
		return nil, fmt.Errorf("concat: no DataFrame given")
	}

	first := dfs[0]
	for _, df := range dfs[1:] {
		if err := checkSameColumns(first, df); err != nil {
			return nil, err
		}
	}

	// Each column is concatenated in its own goroutine.
	result := make([]Column, len(first.columns))
	var wg sync.WaitGroup
	for i, col := range first.columns {
		others := make([]Column, len(dfs)-1)
		for j, df := range dfs[1:] {
			others[j] = Must(df.Column(col.Name()))
		}
		wg.Go(func() {
			result[i] = col.(internalColumn).concat(others...)
		})
	}
	wg.Wait()

	return New(result...)
}

// checkSameColumns returns an error if other does not have the same
// column names and types as df.
func checkSameColumns(df, other *DataFrame) error {
	if df.NumColumns() != other.NumColumns() {
		return fmt.Errorf(
			"concat: column count mismatch (%d vs %d)",
			df.NumColumns(),
			other.NumColumns(),
		)
	}

	for _, col := range other.Columns() {
		otherCol := Must(other.Column(col))
		dfCol, err := df.Column(col)
		if err != nil {
			return fmt.Errorf(
				"concat: column %q not found in left dataframe",
				col,
			)
		}
		if dfCol.Type() != otherCol.Type() {
			return fmt.Errorf(
				"concat: column %q type mismatch (%v vs %v)",
				col,
				dfCol.Type(),
				otherCol.Type(),
			)
		}
	}
	return nil
}

// Select returns a new DataFrame with only the given columns, in that order.
func (df *DataFrame) Select(names ...string) (*DataFrame, error) {
	cols := make([]Column, 0, len(names))

	for _, name := range names {
		col, err := df.Column(name)
		if err != nil {
			return nil, fmt.Errorf("select: column %q not found", name)
		}
		cols = append(cols, col)
	}

	return New(cols...)
}

// Head returns a new DataFrame with the first size rows.
// If size is larger than the row count, it returns all rows.
func (df *DataFrame) Head(size int) (*DataFrame, error) {
	if size > df.nRows {
		size = df.nRows
	}

	indices := make([]int, size)
	for i := range size {
		indices[i] = i
	}

	return df.reorder(indices)
}

// Row returns a new DataFrame with only the row at index.
// It returns an error if index is out of bounds.
func (df *DataFrame) Row(index int) (*DataFrame, error) {
	if index < 0 || index >= df.nRows {
		return nil, fmt.Errorf("row: index %d out of bounds", index)
	}

	indices := []int{index}
	return df.reorder(indices)
}

// Slice returns a new DataFrame with the rows from start (included)
// to end (excluded).
// It returns an error if the range is invalid.
func (df *DataFrame) Slice(start, end int) (*DataFrame, error) {
	if start < 0 || end > df.nRows || start > end {
		return nil, fmt.Errorf("slice: invalid range [%d:%d]", start, end)
	}

	indices := make([]int, end-start)
	for i := range indices {
		indices[i] = start + i
	}

	return df.reorder(indices)
}

// Rename returns a new DataFrame with the column name renamed to newName.
// The original DataFrame does not change.
// It returns an error if name does not exist or newName is already used.
func (df *DataFrame) Rename(name, newName string) (*DataFrame, error) {
	idx, ok := df.index[name]
	if !ok {
		return nil, fmt.Errorf("rename: column %q not found", name)
	}
	if _, exists := df.index[newName]; exists {
		return nil, fmt.Errorf("rename: column %q already exists", newName)
	}

	cols := make([]Column, len(df.columns))
	copy(cols, df.columns)
	cols[idx] = withName(cols[idx], newName)

	return New(cols...)
}

// DropNulls returns a new DataFrame without the rows that contain a null.
func (df *DataFrame) DropNulls() (*DataFrame, error) {
	targets := df.Columns()

	mask := bitmap.Full(df.nRows)

	for _, name := range targets {
		col := Must(df.Column(name))
		mask = mask.And(col.(internalColumn).validMask())
	}

	result := make([]Column, 0, len(df.columns))
	for _, col := range df.columns {
		result = append(result, col.(internalColumn).slice(mask))
	}

	return New(result...)
}

func (df *DataFrame) sliceByMask(mask bitmap.Bitmap) (*DataFrame, error) {
	cols := make([]Column, 0, len(df.columns))

	for _, col := range df.columns {
		internal, ok := col.(internalColumn)
		if !ok {
			return nil, fmt.Errorf("column %q is not sliceable", col.Name())
		}

		cols = append(cols, internal.slice(mask))
	}

	return New(cols...)
}

// Equal reports whether df and other have the same columns, in the same
// order, with the same names, types and values, row by row.
//
// Two nulls are equal, and the value stored under a null is ignored.
// Two NaN values are equal. Floats are compared exactly, without tolerance.
// Two dates are equal when they are the same instant, as with time.Time.Equal.
// Two nil DataFrames are equal.
func (df *DataFrame) Equal(other *DataFrame) bool {
	if df == nil || other == nil {
		return df == other
	}

	if df.nRows != other.nRows || len(df.columns) != len(other.columns) {
		return false
	}

	// Compare the names first: it does not read the data.
	for i, col := range df.columns {
		if col.Name() != other.columns[i].Name() {
			return false
		}
	}

	for i, col := range df.columns {
		if !columnsEqual(col, other.columns[i]) {
			return false
		}
	}

	return true
}

// columnsEqual reports whether a and b have the same type and the same
// values, row by row. Both columns must have the same length.
func columnsEqual(a, b Column) bool {
	switch ca := a.(type) {
	case *Int64Column:
		cb, ok := b.(*Int64Column)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, valueEqual)
	case *Float64Column:
		cb, ok := b.(*Float64Column)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, floatEqual)
	case *Float32Column:
		cb, ok := b.(*Float32Column)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, floatEqual)
	case *StringColumn:
		cb, ok := b.(*StringColumn)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, valueEqual)
	case *BoolColumn:
		cb, ok := b.(*BoolColumn)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, valueEqual)
	case *DateColumn:
		cb, ok := b.(*DateColumn)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, time.Time.Equal)
	case *ListInt64Column:
		cb, ok := b.(*ListInt64Column)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, slices.Equal)
	case *ListFloat64Column:
		cb, ok := b.(*ListFloat64Column)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, floatListEqual)
	case *ListFloat32Column:
		cb, ok := b.(*ListFloat32Column)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, floatListEqual)
	case *ListStringColumn:
		cb, ok := b.(*ListStringColumn)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, slices.Equal)
	case *ListBoolColumn:
		cb, ok := b.(*ListBoolColumn)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, slices.Equal)
	case *ListDateColumn:
		cb, ok := b.(*ListDateColumn)
		return ok && typedColEqual(&ca.typedCol, &cb.typedCol, dateListEqual)
	}

	return false
}

// typedColEqual compares a and b row by row.
// A null row is only equal to a null row. eq compares the other rows.
func typedColEqual[T any](a, b *typedCol[T], eq func(x, y T) bool) bool {
	for i := range a.data {
		aNull, bNull := a.IsNull(i), b.IsNull(i)
		if aNull != bNull {
			return false
		}
		if !aNull && !eq(a.data[i], b.data[i]) {
			return false
		}
	}

	return true
}

// valueEqual compares x and y with ==.
func valueEqual[T comparable](x, y T) bool {
	return x == y
}

// floatEqual compares x and y with ==, but two NaN values are equal.
func floatEqual[T float32 | float64](x, y T) bool {
	return x == y || (x != x && y != y)
}

// floatListEqual compares two float lists with floatEqual.
func floatListEqual[T float32 | float64](x, y []T) bool {
	return slices.EqualFunc(x, y, floatEqual[T])
}

// dateListEqual compares two date lists with time.Time.Equal.
func dateListEqual(x, y []time.Time) bool {
	return slices.EqualFunc(x, y, time.Time.Equal)
}
