package gframe

import (
	"fmt"
	"time"

	"github.com/julien-antigny/gframe/internal/bitmap"
)

// typedDataSource is implemented by columns that expose their data
// as a []T slice and can check each row for null.
type typedDataSource[T any] interface {
	Data() []T
	IsNull(int) bool
}

// Apply applies f to each non-null value of col and returns a new column
// called name.
// Null values stay null and f is not called for them.
// If f returns an error, Apply stops and returns that error.
//
// In and Out must be one of: int64, float64, string, bool, time.Time.
func Apply[In, Out any](
	col Column, name string, f func(In) (Out, error),
) (Column, error) {
	src, ok := col.(typedDataSource[In])
	if !ok {
		return nil, fmt.Errorf(
			"apply: column %q has incompatible input type", col.Name(),
		)
	}

	n := col.Len()
	outData := make([]Out, n)
	outValid := bitmap.New(n)
	hasNulls := false

	data := src.Data()
	for i := range n {
		if src.IsNull(i) {
			hasNulls = true
			continue
		}
		v, err := f(data[i])
		if err != nil {
			return nil, fmt.Errorf("apply: row %d: %w", i, err)
		}
		outData[i] = v
		outValid.Set(i)
	}

	return buildColumn(name, outData, outValid, hasNulls)
}

// ApplyOr applies f to each non-null value of col.
// If f returns an error, the row gets the value def.
// Null values stay null and f is not called for them.
func ApplyOr[In, Out any](
	col Column, name string, def Out, f func(In) (Out, error),
) (Column, error) {
	src, ok := col.(typedDataSource[In])
	if !ok {
		return nil, fmt.Errorf(
			"apply: column %q has incompatible input type", col.Name(),
		)
	}

	n := col.Len()
	outData := make([]Out, n)
	outValid := bitmap.New(n)
	hasNulls := false

	data := src.Data()
	for i := range n {
		if src.IsNull(i) {
			hasNulls = true
			continue
		}
		v, err := f(data[i])
		if err != nil {
			outData[i] = def
		} else {
			outData[i] = v
		}
		outValid.Set(i)
	}

	return buildColumn(name, outData, outValid, hasNulls)
}

// ApplyOrNull applies f to each non-null value of col.
// If f returns an error, the row is null.
// Null values stay null and f is not called for them.
func ApplyOrNull[In, Out any](
	col Column, name string, f func(In) (Out, error),
) (Column, error) {
	src, ok := col.(typedDataSource[In])
	if !ok {
		return nil, fmt.Errorf(
			"apply: column %q has incompatible input type", col.Name(),
		)
	}

	n := col.Len()
	outData := make([]Out, n)
	outValid := bitmap.New(n)
	hasNulls := false

	data := src.Data()
	for i := range n {
		if src.IsNull(i) {
			hasNulls = true
			continue
		}
		v, err := f(data[i])
		if err != nil {
			hasNulls = true
			continue
		}
		outData[i] = v
		outValid.Set(i)
	}

	return buildColumn(name, outData, outValid, hasNulls)
}

// Apply2 applies f to each pair of values from col1 and col2.
// If either value is null, the result is null.
// If f returns an error, Apply2 stops and returns that error.
func Apply2[In1, In2, Out any](
	col1, col2 Column, name string, f func(In1, In2) (Out, error),
) (Column, error) {
	src1, src2, n, err := setupApply2[In1, In2](col1, col2)
	if err != nil {
		return nil, err
	}
	out, valid := make([]Out, n), bitmap.New(n)
	hasNulls := false

	data1, data2 := src1.Data(), src2.Data()
	for i := range n {
		if src1.IsNull(i) || src2.IsNull(i) {
			hasNulls = true
			continue
		}
		v, err := f(data1[i], data2[i])
		if err != nil {
			return nil, fmt.Errorf("apply2: row %d: %w", i, err)
		}
		out[i] = v
		valid.Set(i)
	}
	return buildColumn(name, out, valid, hasNulls)
}

// Apply2Or applies f to each pair of values from col1 and col2.
// If either value is null, the result is null.
// If f returns an error, the row gets the value def.
func Apply2Or[In1, In2, Out any](
	col1, col2 Column, name string, def Out, f func(In1, In2) (Out, error),
) (Column, error) {
	src1, src2, n, err := setupApply2[In1, In2](col1, col2)
	if err != nil {
		return nil, err
	}

	out, valid := make([]Out, n), bitmap.New(n)
	hasNulls := false

	data1, data2 := src1.Data(), src2.Data()
	for i := range n {
		if src1.IsNull(i) || src2.IsNull(i) {
			hasNulls = true
			continue
		}
		v, ferr := f(data1[i], data2[i])
		if ferr != nil {
			out[i] = def
		} else {
			out[i] = v
		}
		valid.Set(i)
	}
	return buildColumn(name, out, valid, hasNulls)
}

// Apply2OrNull applies f to each pair of values from col1 and col2.
// If either value is null, the result is null.
// If f returns an error, the row is null.
func Apply2OrNull[In1, In2, Out any](
	col1, col2 Column, name string, f func(In1, In2) (Out, error),
) (Column, error) {
	src1, src2, n, err := setupApply2[In1, In2](col1, col2)
	if err != nil {
		return nil, err
	}

	out, valid := make([]Out, n), bitmap.New(n)
	hasNulls := false

	data1, data2 := src1.Data(), src2.Data()
	for i := range n {
		if src1.IsNull(i) || src2.IsNull(i) {
			hasNulls = true
			continue
		}
		v, err := f(data1[i], data2[i])
		if err != nil {
			hasNulls = true
			continue
		}
		out[i] = v
		valid.Set(i)
	}
	return buildColumn(name, out, valid, hasNulls)
}

func setupApply2[In1, In2 any](col1, col2 Column) (
	s1 typedDataSource[In1],
	s2 typedDataSource[In2],
	n int, err error,
) {
	if col1.Len() != col2.Len() {
		return nil, nil, 0, fmt.Errorf(
			"apply2: columns must have the same length (%d vs %d)",
			col1.Len(),
			col2.Len(),
		)
	}
	var ok bool
	s1, ok = col1.(typedDataSource[In1])
	if !ok {
		return nil, nil, 0, fmt.Errorf(
			"apply2: column %q has incompatible type",
			col1.Name(),
		)
	}
	s2, ok = col2.(typedDataSource[In2])
	if !ok {
		return nil, nil, 0, fmt.Errorf(
			"apply2: column %q has incompatible type",
			col2.Name(),
		)
	}
	return s1, s2, col1.Len(), nil
}

// buildColumn creates a nullable column from outData and a validity bitmap.
// T must be one of: int64, float64, string, bool, time.Time.
func buildColumn[T any](
	name string, data []T, valid bitmap.Bitmap, hasNulls bool,
) (Column, error) {
	switch d := any(data).(type) {
	case []int64:
		return Int64ColFromBitmap(name, d, valid, hasNulls), nil
	case []float64:
		return Float64ColFromBitmap(name, d, valid, hasNulls), nil
	case []string:
		return StringColFromBitmap(name, d, valid, hasNulls), nil
	case []bool:
		return BoolColFromBitmap(name, d, valid, hasNulls), nil
	case []time.Time:
		return DateColFromBitmap(name, d, valid, hasNulls), nil
	default:
		return nil, fmt.Errorf("apply: unsupported output type %T", *new(T))
	}
}
