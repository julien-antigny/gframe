package gframe

import "fmt"

// Unique returns a new DataFrame without duplicate rows.
// Rows are compared on cols, or on all columns if cols is empty.
// The order of the remaining rows is not guaranteed.
func (df *DataFrame) Unique(cols ...string) (*DataFrame, error) {
	targets := cols
	if len(targets) == 0 {
		targets = df.Cols()
	}

	// Check the columns and prepare a key function for each one.
	accessors := make([]func(i int) string, len(targets))
	for k, name := range targets {
		col, err := df.GetColumn(name)
		if err != nil {
			return nil, fmt.Errorf("unique: column %q not found", name)
		}
		accessors[k] = makeKeyAccessor(col)
	}

	// Keep the first row found for each key.
	seen := make(map[string]struct{}, df.nRows)
	kept := make([]int, 0, df.nRows)
	buf := []byte{}

	for i := range df.nRows {
		buf = buf[:0] // reset length while keeping the allocated capacity
		for j, acc := range accessors {
			if j > 0 {
				buf = append(buf, 0) // null byte separator, safe for all types
			}
			buf = append(buf, acc(i)...)
		}
		k := string(buf)
		if _, exists := seen[k]; !exists {
			seen[k] = struct{}{}
			kept = append(kept, i)
		}
	}

	return df.reorder(kept)
}

// makeKeyAccessor returns a function that converts row i of col to a string key.
func makeKeyAccessor(col Column) func(i int) string {
	switch c := col.(type) {
	case *StringColumn:
		return func(i int) string {
			return c.data[i]
		}
	case *Int64Column, *Float64Column, *Float32Column, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return func(i int) string {
			return keyOf(col, i)
		}
	}
	return func(i int) string {
		return keyOf(col, i)
	}
}
