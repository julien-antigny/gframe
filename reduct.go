package gframe

import "fmt"

// Numeric lists the types supported by numeric aggregations.
type Numeric interface{ ~int64 | ~float64 | ~float32 }

// sumOf returns the sum of all non-null values in c.
func sumOf[T Numeric](c *typedCol[T]) T {
	var sum T
	for i, v := range c.data {
		if c.hasNulls && !c.valid.IsSet(i) {
			continue
		}
		sum += v
	}

	return sum
}

// meanOf returns the mean of all non-null values in c.
// It also reports whether there is at least one.
func meanOf[T Numeric](c *typedCol[T]) (float64, bool) {
	var sum float64
	var count int
	for i, v := range c.data {
		if c.hasNulls && !c.valid.IsSet(i) {
			continue
		}
		sum += float64(v)
		count++
	}
	if count == 0 {
		return 0, false
	}
	return sum / float64(count), true
}

// minOf returns the minimum non-null value in c and whether there is one.
func minOf[T Numeric](c *typedCol[T]) (T, bool) {
	var min T
	found := false
	for i, v := range c.data {
		if c.hasNulls && !c.valid.IsSet(i) {
			continue
		}

		if isNaN(v) {
			continue
		}

		if !found || v < min {
			min, found = v, true
		}
	}
	return min, found
}

// maxOf returns the maximum non-null value in c and whether there is one.
func maxOf[T Numeric](c *typedCol[T]) (T, bool) {
	var max T
	found := false
	for i, v := range c.data {
		if c.hasNulls && !c.valid.IsSet(i) {
			continue
		}

		if isNaN(v) {
			continue
		}

		if !found || v > max {
			max, found = v, true
		}
	}
	return max, found
}

// Sum returns the sum of all non-null values in col.
// T must match the column type (int64, float64 or float32).
func Sum[T Numeric](col Column) (T, error) {
	var zero T
	switch c := col.(type) {
	case *Int64Column:
		v := sumOf(&c.typedCol)

		if result, ok := any(v).(T); ok {
			return result, nil
		}

		return zero, fmt.Errorf(
			"sum: column %q is float64, not %T", col.Name(), zero,
		)

	case *Float64Column:
		v := sumOf(&c.typedCol)

		if result, ok := any(v).(T); ok {
			return result, nil
		}

		return zero, fmt.Errorf(
			"sum: column %q is float64, not %T", col.Name(), zero,
		)

	case *Float32Column:
		v := sumOf(&c.typedCol)

		if result, ok := any(v).(T); ok {
			return result, nil
		}

		return zero, fmt.Errorf(
			"sum: column %q is float32, not %T", col.Name(), zero,
		)

	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return zero, fmt.Errorf("sum: unsupported column type for %q", col.Name())
	}
	return zero, fmt.Errorf("sum: unsupported column type for %q", col.Name())
}

// Mean returns the mean of all non-null values in col.
// It returns an error if col is not numeric or has only nulls.
func Mean(col Column) (float64, error) {
	switch c := col.(type) {
	case *Int64Column:
		v, ok := meanOf(&c.typedCol)
		if !ok {
			return 0, fmt.Errorf(
				"mean: no non-null values in column %q", col.Name(),
			)

		}
		return v, nil

	case *Float64Column:
		v, ok := meanOf(&c.typedCol)
		if !ok {
			return 0, fmt.Errorf(
				"mean: no non-null values in column %q", col.Name(),
			)
		}

		return v, nil

	case *Float32Column:
		v, ok := meanOf(&c.typedCol)
		if !ok {
			return 0, fmt.Errorf(
				"mean: no non-null values in column %q", col.Name(),
			)
		}

		return v, nil

	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return 0, fmt.Errorf("mean: unsupported column type for %q", col.Name())
	}
	return 0, fmt.Errorf("mean: unsupported column type for %q", col.Name())
}

// Min returns the minimum non-null value in col.
// T must match the column type (int64, float64 or float32).
// It returns an error if the types do not match or col has only nulls.
func Min[T Numeric](col Column) (T, error) {
	var zero T
	switch c := col.(type) {
	case *Int64Column:
		v, ok := minOf(&c.typedCol)
		if !ok {
			return 0, fmt.Errorf(
				"min: no non-null values in column %q", col.Name(),
			)
		}

		if result, ok := any(v).(T); ok {
			return result, nil
		}

		return zero, fmt.Errorf(
			"min: column %q is int64, not %T", col.Name(), zero,
		)

	case *Float64Column:
		v, ok := minOf(&c.typedCol)
		if !ok {
			return 0, fmt.Errorf(
				"min: no non-null values in column %q", col.Name(),
			)
		}

		if result, ok := any(v).(T); ok {
			return result, nil
		}

		return zero, fmt.Errorf(
			"min: column %q is float64, not %T", col.Name(), zero,
		)

	case *Float32Column:
		v, ok := minOf(&c.typedCol)
		if !ok {
			return zero, fmt.Errorf(
				"min: no non-null values in column %q", col.Name(),
			)
		}

		if result, ok := any(v).(T); ok {
			return result, nil
		}

		return zero, fmt.Errorf(
			"min: column %q is float32, not %T", col.Name(), zero,
		)

	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return zero, fmt.Errorf("min: unsupported column type for %q", col.Name())
	}
	return zero, fmt.Errorf("min: unsupported column type for %q", col.Name())
}

// Max returns the maximum non-null value in col.
// T must match the column type (int64, float64 or float32).
// It returns an error if the types do not match or col has only nulls.
func Max[T Numeric](col Column) (T, error) {
	var zero T
	switch c := col.(type) {
	case *Int64Column:
		v, ok := maxOf(&c.typedCol)
		if !ok {
			return zero, fmt.Errorf("max: empty column %q", col.Name())
		}

		if result, ok := any(v).(T); ok {
			return result, nil
		}

		return zero, fmt.Errorf(
			"max: column %q is int64, not %T", col.Name(), zero,
		)

	case *Float64Column:
		v, ok := maxOf(&c.typedCol)
		if !ok {
			return zero, fmt.Errorf("max: empty column %q", col.Name())
		}

		if result, ok := any(v).(T); ok {
			return result, nil
		}

		return zero, fmt.Errorf(
			"max: column %q is float64, not %T", col.Name(), zero,
		)

	case *Float32Column:
		v, ok := maxOf(&c.typedCol)
		if !ok {
			return zero, fmt.Errorf("max: empty column %q", col.Name())
		}

		if result, ok := any(v).(T); ok {
			return result, nil
		}

		return zero, fmt.Errorf(
			"max: column %q is float32, not %T", col.Name(), zero,
		)

	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return zero, fmt.Errorf("max: unsupported type for %q", col.Name())
	}
	return zero, fmt.Errorf("max: unsupported type for %q", col.Name())
}
