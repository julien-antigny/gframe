package gframe

import (
	"errors"
	"math/bits"
	"time"

	"github.com/julien-antigny/gframe/internal/bitmap"
)

// DType represents the data type of a column.
type DType uint8

const (
	Int64   DType = iota // 64-bit signed integer
	Float64              // 64-bit floating point
	String               // UTF-8 string
	Bool                 // boolean
	Date                 // timestamp (UTC)
	Float32              // 32-bit floating point

	ListInt64   // list of 64-bit signed integer
	ListFloat64 // list of 64-bit floating point
	ListFloat32 // list of 32-bit floating point
	ListString  // list of UTF-8 string
	ListBool    // list of boolean
	ListDate    // list of timestamp (UTC)
)

// Column is the interface implemented by all column types.
// Use type assertions to access typed data:
//
//	col, _ := df.GetColumn("price")
//	prices := col.(*gframe.Float64Column).Data()
//
//sumtype:decl
type Column interface {
	Name() string
	Type() DType
	Len() int
	IsNull(i int) bool
	column() // seals Column to this package, for go-check-sumtype
}

type typedCol[T any] struct {
	name     string
	data     []T
	valid    bitmap.Bitmap // bit i is set when row i is not null
	hasNulls bool          // false when all values are not nulls (no bitmap check needed)
}

// Name returns the column name.
func (c *typedCol[T]) Name() string {
	return c.name
}

func (c *typedCol[T]) column() {}

// Len returns the number of rows.
func (c *typedCol[T]) Len() int {
	return len(c.data)
}

// typed returns c itself. It lets generic code reach the typedCol
// inside a column, through the typedColumn interface.
func (c *typedCol[T]) typed() *typedCol[T] {
	return c
}

// typedColumn is a column of T values, like *Int64Column for int64.
// Generic code reads the values with col.(typedColumn[T]).typed().data.
type typedColumn[T any] interface {
	Column
	typed() *typedCol[T]
}

// IsNull reports whether the value at index i is null.
func (c *typedCol[T]) IsNull(i int) bool {
	return c.hasNulls && !c.valid.IsSet(i)
}

// Data returns the underlying slice of values.
// Null positions contain the zero value of T.
func (c *typedCol[T]) Data() []T {
	return c.data
}

func (c *typedCol[T]) validMask() bitmap.Bitmap {
	if !c.hasNulls {
		return bitmap.Full(len(c.data))
	}
	return c.valid
}

// bitmapFromValid converts isValid into a Bitmap.
// It also reports whether there is at least one null.
func bitmapFromValid(isValid []bool) (bitmap.Bitmap, bool) {
	valid := bitmap.New(len(isValid))
	hasNulls := false

	for i, v := range isValid {
		if v {
			valid.Set(i)
		} else {
			hasNulls = true
		}
	}

	return valid, hasNulls
}

// Float64Column is a column of float64 values.
type Float64Column struct{ typedCol[float64] }

// Float64Col creates a non-nullable float64 column.
func Float64Col(name string, data []float64) Column {
	return &Float64Column{
		typedCol[float64]{
			name: name,
			data: data,
		},
	}
}

// Float64ColNullable creates a nullable float64 column.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func Float64ColNullable(
	name string, data []float64, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return Float64ColFromBitmap(name, data, valid, hasNulls), nil
}

// Float64ColFromBitmap creates a nullable float64 column from a validity
// bitmap. It avoids the []bool conversion.
func Float64ColFromBitmap(
	name string, data []float64, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &Float64Column{
		typedCol[float64]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *Float64Column) Type() DType {
	return Float64
}

// Float32Column is a column of float32 values.
type Float32Column struct{ typedCol[float32] }

// Float32Col creates a non-nullable float32 column.
func Float32Col(name string, data []float32) Column {
	return &Float32Column{
		typedCol[float32]{
			name: name,
			data: data,
		},
	}
}

// Float32ColNullable creates a nullable float32 column.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func Float32ColNullable(
	name string, data []float32, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return Float32ColFromBitmap(name, data, valid, hasNulls), nil
}

// Float32ColFromBitmap creates a nullable float32 column from a validity
// bitmap. It avoids the []bool conversion.
func Float32ColFromBitmap(
	name string, data []float32, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &Float32Column{
		typedCol[float32]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *Float32Column) Type() DType {
	return Float32
}

// Int64Column is a column of int64 values.
type Int64Column struct {
	typedCol[int64]
}

// Int64Col creates a non-nullable int64 column.
func Int64Col(name string, data []int64) Column {
	return &Int64Column{
		typedCol[int64]{
			name: name,
			data: data,
		},
	}
}

// Int64ColNullable creates a nullable int64 column.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func Int64ColNullable(
	name string, data []int64, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return Int64ColFromBitmap(name, data, valid, hasNulls), nil
}

// Int64ColFromBitmap creates a nullable int64 column from a validity
// bitmap. See [Float64ColFromBitmap].
func Int64ColFromBitmap(
	name string, data []int64, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &Int64Column{
		typedCol[int64]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *Int64Column) Type() DType {
	return Int64
}

// StringColumn is a column of UTF-8 string values.
type StringColumn struct {
	typedCol[string]
}

// StringCol creates a non-nullable string column.
func StringCol(name string, data []string) Column {
	return &StringColumn{typedCol[string]{name: name, data: data}}
}

// StringColNullable creates a nullable string column.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func StringColNullable(
	name string, data []string, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return StringColFromBitmap(name, data, valid, hasNulls), nil
}

// StringColFromBitmap creates a nullable string column from a validity
// bitmap. See [Float64ColFromBitmap].
func StringColFromBitmap(
	name string, data []string, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &StringColumn{
		typedCol[string]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *StringColumn) Type() DType {
	return String
}

// BoolColumn is a column of boolean values.
type BoolColumn struct {
	typedCol[bool]
}

// BoolCol creates a non-nullable bool column.
func BoolCol(name string, data []bool) Column {
	return &BoolColumn{
		typedCol[bool]{
			name: name,
			data: data,
		},
	}
}

// BoolColNullable creates a nullable bool column.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func BoolColNullable(
	name string, data, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return BoolColFromBitmap(name, data, valid, hasNulls), nil
}

// BoolColFromBitmap creates a nullable bool column from a validity
// bitmap. See [Float64ColFromBitmap].
func BoolColFromBitmap(
	name string, data []bool, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &BoolColumn{
		typedCol[bool]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *BoolColumn) Type() DType {
	return Bool
}

// DateColumn is a column of time.Time values (stored as UTC timestamps).
type DateColumn struct {
	typedCol[time.Time]
}

// DateCol creates a non-nullable date column.
func DateCol(name string, data []time.Time) Column {
	return &DateColumn{
		typedCol[time.Time]{
			name: name,
			data: data,
		},
	}
}

// DateColNullable creates a nullable date column.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func DateColNullable(
	name string, data []time.Time, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return DateColFromBitmap(name, data, valid, hasNulls), nil
}

// DateColFromBitmap creates a nullable date column from a validity
// bitmap. See [Float64ColFromBitmap].
func DateColFromBitmap(
	name string, data []time.Time, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &DateColumn{
		typedCol[time.Time]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *DateColumn) Type() DType {
	return Date
}

// ListInt64Column is a column of int64 lists.
type ListInt64Column struct {
	typedCol[[]int64]
}

// ListInt64Col creates a non-nullable column of int64 lists.
func ListInt64Col(name string, data [][]int64) Column {
	return &ListInt64Column{
		typedCol[[]int64]{
			name: name,
			data: data,
		},
	}
}

// ListInt64ColNullable creates a nullable column of int64 lists.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func ListInt64ColNullable(
	name string, data [][]int64, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return ListInt64ColFromBitmap(name, data, valid, hasNulls), nil
}

// ListInt64ColFromBitmap creates a nullable column of int64 lists from a
// validity bitmap. See [Float64ColFromBitmap].
func ListInt64ColFromBitmap(
	name string, data [][]int64, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &ListInt64Column{
		typedCol[[]int64]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *ListInt64Column) Type() DType {
	return ListInt64
}

// ListFloat64Column is a column of float64 lists.
type ListFloat64Column struct {
	typedCol[[]float64]
}

// ListFloat64Col creates a non-nullable column of float64 lists.
func ListFloat64Col(name string, data [][]float64) Column {
	return &ListFloat64Column{
		typedCol[[]float64]{
			name: name,
			data: data,
		},
	}
}

// ListFloat64ColNullable creates a nullable column of float64 lists.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func ListFloat64ColNullable(
	name string, data [][]float64, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return ListFloat64ColFromBitmap(name, data, valid, hasNulls), nil
}

// ListFloat64ColFromBitmap creates a nullable column of float64 lists from a
// validity bitmap. See [Float64ColFromBitmap].
func ListFloat64ColFromBitmap(
	name string, data [][]float64, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &ListFloat64Column{
		typedCol[[]float64]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *ListFloat64Column) Type() DType {
	return ListFloat64
}

// ListFloat32Column is a column of float32 lists.
type ListFloat32Column struct {
	typedCol[[]float32]
}

// ListFloat32Col creates a non-nullable column of float32 lists.
func ListFloat32Col(name string, data [][]float32) Column {
	return &ListFloat32Column{
		typedCol[[]float32]{
			name: name,
			data: data,
		},
	}
}

// ListFloat32ColNullable creates a nullable column of float32 lists.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func ListFloat32ColNullable(
	name string, data [][]float32, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return ListFloat32ColFromBitmap(name, data, valid, hasNulls), nil
}

// ListFloat32ColFromBitmap creates a nullable column of float32 lists from a
// validity bitmap. See [Float64ColFromBitmap].
func ListFloat32ColFromBitmap(
	name string, data [][]float32, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &ListFloat32Column{
		typedCol[[]float32]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *ListFloat32Column) Type() DType {
	return ListFloat32
}

// ListStringColumn is a column of UTF-8 string lists.
type ListStringColumn struct {
	typedCol[[]string]
}

// ListStringCol creates a non-nullable column of string lists.
func ListStringCol(name string, data [][]string) Column {
	return &ListStringColumn{
		typedCol[[]string]{
			name: name,
			data: data,
		},
	}
}

// ListStringColNullable creates a nullable column of string lists.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func ListStringColNullable(
	name string, data [][]string, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return ListStringColFromBitmap(name, data, valid, hasNulls), nil
}

// ListStringColFromBitmap creates a nullable column of string lists from a
// validity bitmap. See [Float64ColFromBitmap].
func ListStringColFromBitmap(
	name string, data [][]string, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &ListStringColumn{
		typedCol[[]string]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *ListStringColumn) Type() DType {
	return ListString
}

// ListBoolColumn is a column of bool lists.
type ListBoolColumn struct {
	typedCol[[]bool]
}

// ListBoolCol creates a non-nullable column of bool lists.
func ListBoolCol(name string, data [][]bool) Column {
	return &ListBoolColumn{
		typedCol[[]bool]{
			name: name,
			data: data,
		},
	}
}

// ListBoolColNullable creates a nullable column of bool lists.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func ListBoolColNullable(
	name string, data [][]bool, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return ListBoolColFromBitmap(name, data, valid, hasNulls), nil
}

// ListBoolColFromBitmap creates a nullable column of bool lists from a
// validity bitmap. See [Float64ColFromBitmap].
func ListBoolColFromBitmap(
	name string, data [][]bool, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &ListBoolColumn{
		typedCol[[]bool]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *ListBoolColumn) Type() DType {
	return ListBool
}

// ListDateColumn is a column of date lists (stored as UTC timestamps).
type ListDateColumn struct {
	typedCol[[]time.Time]
}

// ListDateCol creates a non-nullable column of date lists.
func ListDateCol(name string, data [][]time.Time) Column {
	return &ListDateColumn{
		typedCol[[]time.Time]{
			name: name,
			data: data,
		},
	}
}

// ListDateColNullable creates a nullable column of date lists.
// isValid[i] must be true when data[i] is a valid value, false when it is null.
func ListDateColNullable(
	name string, data [][]time.Time, isValid []bool,
) (Column, error) {
	if len(data) != len(isValid) {
		return nil, errors.New(
			"data and isValid must have the same size",
		)
	}
	valid, hasNulls := bitmapFromValid(isValid)
	return ListDateColFromBitmap(name, data, valid, hasNulls), nil
}

// ListDateColFromBitmap creates a nullable column of date lists from a
// validity bitmap. See [Float64ColFromBitmap].
func ListDateColFromBitmap(
	name string, data [][]time.Time, valid bitmap.Bitmap, hasNulls bool,
) Column {
	return &ListDateColumn{
		typedCol[[]time.Time]{
			name:     name,
			data:     data,
			valid:    valid,
			hasNulls: hasNulls,
		},
	}
}

func (c *ListDateColumn) Type() DType {
	return ListDate
}

// internalColumn adds the internal operations used by DataFrame to Column.
type internalColumn interface {
	Column
	// slice returns a new column containing only the rows where mask is set.
	slice(mask bitmap.Bitmap) Column
	// validMask returns a bitmap of non-null rows.
	validMask() bitmap.Bitmap
	concat(other Column) Column
}

// slicetypedCol implements slice for all typed columns.
// wrap rebuilds the concrete column type from the sliced typedCol.
func slicetypedCol[T any](
	c *typedCol[T], mask bitmap.Bitmap, wrap func(typedCol[T],
	) Column) Column {
	out := make([]T, 0, mask.Count())

	if !c.hasNulls {
		for wordIdx, word := range mask.Bits() {
			for word != 0 {
				bit := bits.TrailingZeros64(word)
				out = append(out, c.data[wordIdx*64+bit])
				word &= word - 1
			}
		}
		return wrap(typedCol[T]{
			name: c.name,
			data: out,
		})
	}

	outValid := bitmap.New(mask.Count())
	outIdx := 0
	for wordIdx, word := range mask.Bits() {
		for word != 0 {
			bit := bits.TrailingZeros64(word)
			rowIdx := wordIdx*64 + bit
			out = append(out, c.data[rowIdx])
			if c.valid.IsSet(rowIdx) {
				outValid.Set(outIdx)
			}
			outIdx++
			word &= word - 1
		}
	}
	return wrap(
		typedCol[T]{
			name:     c.name,
			data:     out,
			valid:    outValid,
			hasNulls: true,
		},
	)
}

func (c *Float64Column) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[float64],
		) Column {
			return &Float64Column{t}
		})
}

func (c *Float32Column) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[float32],
		) Column {
			return &Float32Column{t}
		})
}

func (c *Int64Column) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[int64],
		) Column {
			return &Int64Column{t}
		})
}

func (c *ListInt64Column) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[[]int64],
		) Column {
			return &ListInt64Column{t}
		})
}

func (c *ListFloat64Column) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[[]float64],
		) Column {
			return &ListFloat64Column{t}
		})
}

func (c *ListFloat32Column) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[[]float32],
		) Column {
			return &ListFloat32Column{t}
		})
}

func (c *ListStringColumn) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[[]string],
		) Column {
			return &ListStringColumn{t}
		})
}

func (c *ListBoolColumn) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[[]bool],
		) Column {
			return &ListBoolColumn{t}
		})
}

func (c *ListDateColumn) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[[]time.Time],
		) Column {
			return &ListDateColumn{t}
		})
}

func (c *StringColumn) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[string],
		) Column {
			return &StringColumn{t}
		})
}

func (c *DateColumn) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[time.Time],
		) Column {
			return &DateColumn{t}
		})
}

func (c *BoolColumn) slice(mask bitmap.Bitmap) Column {
	return slicetypedCol(
		&c.typedCol, mask, func(t typedCol[bool],
		) Column {
			return &BoolColumn{t}
		})
}

// concatTypedCol implements concat for all typed columns.
func concatTypedCol[T any](
	a, b *typedCol[T], wrap func(typedCol[T]) Column,
) Column {
	data := append(
		append(
			make([]T, 0, len(a.data)+len(b.data)),
			a.data...,
		),
		b.data...,
	)

	if !a.hasNulls && !b.hasNulls {
		return wrap(typedCol[T]{
			name: a.name,
			data: data,
		})
	}

	valid := bitmap.New(len(data))
	aMask := a.validMask()
	bMask := b.validMask()

	for i := range a.data {
		if aMask.IsSet(i) {
			valid.Set(i)
		}
	}

	for i := range b.data {
		if bMask.IsSet(i) {
			valid.Set(len(a.data) + i)
		}
	}

	return wrap(typedCol[T]{
		name:     a.name,
		data:     data,
		valid:    valid,
		hasNulls: true,
	})
}

func (c *Float64Column) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*Float64Column).typedCol,
		func(t typedCol[float64],
		) Column {
			return &Float64Column{t}
		},
	)
}

func (c *Float32Column) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*Float32Column).typedCol,
		func(t typedCol[float32],
		) Column {
			return &Float32Column{t}
		},
	)
}

func (c *Int64Column) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*Int64Column).typedCol,
		func(t typedCol[int64],
		) Column {
			return &Int64Column{t}
		},
	)
}

func (c *ListInt64Column) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*ListInt64Column).typedCol,
		func(t typedCol[[]int64],
		) Column {
			return &ListInt64Column{t}
		},
	)
}

func (c *ListFloat64Column) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*ListFloat64Column).typedCol,
		func(t typedCol[[]float64],
		) Column {
			return &ListFloat64Column{t}
		},
	)
}

func (c *ListFloat32Column) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*ListFloat32Column).typedCol,
		func(t typedCol[[]float32],
		) Column {
			return &ListFloat32Column{t}
		},
	)
}

func (c *ListStringColumn) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*ListStringColumn).typedCol,
		func(t typedCol[[]string],
		) Column {
			return &ListStringColumn{t}
		},
	)
}

func (c *ListBoolColumn) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*ListBoolColumn).typedCol,
		func(t typedCol[[]bool],
		) Column {
			return &ListBoolColumn{t}
		},
	)
}

func (c *ListDateColumn) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*ListDateColumn).typedCol,
		func(t typedCol[[]time.Time],
		) Column {
			return &ListDateColumn{t}
		},
	)
}

func (c *StringColumn) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*StringColumn).typedCol,
		func(t typedCol[string],
		) Column {
			return &StringColumn{t}
		},
	)
}

func (c *DateColumn) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*DateColumn).typedCol,
		func(t typedCol[time.Time],
		) Column {
			return &DateColumn{t}
		},
	)
}

func (c *BoolColumn) concat(other Column) Column {
	return concatTypedCol(
		&c.typedCol, &other.(*BoolColumn).typedCol,
		func(t typedCol[bool],
		) Column {
			return &BoolColumn{t}
		},
	)
}

// withName returns a shallow copy of col with a different name.
// Aggregations and joins use it to rename columns.
func withName(col Column, name string) Column {
	switch c := col.(type) {
	case *Int64Column:
		return &Int64Column{
			typedCol[int64]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *Float64Column:
		return &Float64Column{
			typedCol[float64]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *Float32Column:
		return &Float32Column{
			typedCol[float32]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *StringColumn:
		return &StringColumn{
			typedCol[string]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *BoolColumn:
		return &BoolColumn{
			typedCol[bool]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *DateColumn:
		return &DateColumn{
			typedCol[time.Time]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *ListInt64Column:
		return &ListInt64Column{
			typedCol[[]int64]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *ListFloat64Column:
		return &ListFloat64Column{
			typedCol[[]float64]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *ListFloat32Column:
		return &ListFloat32Column{
			typedCol[[]float32]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *ListStringColumn:
		return &ListStringColumn{
			typedCol[[]string]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *ListBoolColumn:
		return &ListBoolColumn{
			typedCol[[]bool]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	case *ListDateColumn:
		return &ListDateColumn{
			typedCol[[]time.Time]{
				name:     name,
				data:     c.data,
				valid:    c.valid,
				hasNulls: c.hasNulls,
			},
		}
	}

	return col
}

// isListColumn reports whether col is a list column.
// List columns cannot be used as group-by or join keys.
func isListColumn(col Column) bool {
	switch col.(type) {
	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return true
	case *Int64Column, *Float64Column, *Float32Column, *StringColumn,
		*BoolColumn, *DateColumn:
		return false
	}
	return false
}
