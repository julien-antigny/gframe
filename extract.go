package gframe

import "fmt"

// Unique returns the distinct values of col, in order of first appearance.
// T must match the column type
// (int64, float64, float32, string, time.Time or bool).
func Unique[T comparable](col Column) ([]T, error) {
	switch c := col.(type) {
	case *Int64Column:
		values, ok := any(c.data).([]T)
		if !ok {
			return nil, fmt.Errorf(
				"unique: expected []int64 for column %q", col.Name(),
			)
		}

		return unique(values), nil

	case *Float64Column:
		values, ok := any(c.data).([]T)
		if !ok {
			return nil, fmt.Errorf(
				"unique: expected []float64 for column %q", col.Name(),
			)
		}

		return unique(values), nil

	case *Float32Column:
		values, ok := any(c.data).([]T)
		if !ok {
			return nil, fmt.Errorf(
				"unique: expected []float32 for column %q", col.Name(),
			)
		}

		return unique(values), nil

	case *StringColumn:
		values, ok := any(c.data).([]T)
		if !ok {
			return nil, fmt.Errorf(
				"unique: expected []string for column %q", col.Name(),
			)
		}

		return unique(values), nil

	case *DateColumn:
		values, ok := any(c.data).([]T)
		if !ok {
			return nil, fmt.Errorf(
				"unique: expected []time.Time for column %q", col.Name(),
			)
		}

		return unique(values), nil

	case *BoolColumn:
		values, ok := any(c.data).([]T)
		if !ok {
			return nil, fmt.Errorf(
				"unique: expected []bool for column %q", col.Name(),
			)
		}

		return unique(values), nil

	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf(
			"unique: unsupported column type for %q", col.Name(),
		)
	}

	panic(fmt.Sprintf("Unique: unsupported column type %T", col))
}

// unique returns data without duplicates, in order of first appearance.
func unique[T comparable](data []T) []T {
	seen := make(map[T]struct{}, len(data))
	out := make([]T, 0)
	for _, v := range data {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// Collect returns the data of col as a []T.
// It works with any column type that has a Data() []T method.
func Collect[T any](col Column) ([]T, error) {
	c, ok := col.(interface{ Data() []T })
	if !ok {
		return nil, fmt.Errorf(
			"collect: column %q has incompatible type", col.Name(),
		)
	}

	return c.Data(), nil
}
