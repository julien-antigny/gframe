package gframe

import (
	"cmp"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/julien-antigny/gframe/internal/bitmap"
)

// Expr is a condition that selects rows of a DataFrame.
// Build one with Col(...).Equal/Gt/Lt/In/Contains.
type Expr interface {
	eval(df *DataFrame) (bitmap.Bitmap, error)
}

// ColumnExpr is the starting point for building column expressions.
type ColumnExpr struct {
	name string
}

// Col returns a ColumnExpr for the named column.
func Col(name string) ColumnExpr {
	return ColumnExpr{name: name}
}

// CompareOp is the operator used in a CompareExpr.
type CompareOp uint8

const (
	OpEq CompareOp = iota // ==
	OpGt                  // >
	OpLt                  // <
)

// StringOp is the operator used in a StringExpr.
type StringOp uint8

const (
	OpContains StringOp = iota
	OpHasPrefix
	OpHasSuffix
)

// CompareExpr compares a numeric, string or date column to a single value.
type CompareExpr struct {
	col   string
	op    CompareOp
	value any
}

func (c ColumnExpr) Eq(value any) Expr {
	return CompareExpr{col: c.name, op: OpEq, value: value}
}

func (c ColumnExpr) Gt(value any) Expr {
	return CompareExpr{col: c.name, op: OpGt, value: value}
}

func (c ColumnExpr) Lt(value any) Expr {
	return CompareExpr{col: c.name, op: OpLt, value: value}
}

// StringExpr checks if a string column contains, starts with or ends with
// a given text.
type StringExpr struct {
	col   string
	op    StringOp
	value string
}

func (c ColumnExpr) Contains(value string) Expr {
	return StringExpr{col: c.name, op: OpContains, value: value}
}

func (c ColumnExpr) HasPrefix(value string) Expr {
	return StringExpr{col: c.name, op: OpHasPrefix, value: value}
}

func (c ColumnExpr) HasSuffix(value string) Expr {
	return StringExpr{col: c.name, op: OpHasSuffix, value: value}
}

type InExpr struct {
	col    string
	values []any
}

func (c ColumnExpr) In(values ...any) Expr {
	return InExpr{col: c.name, values: values}
}

// eval compares each row using the concrete type of the column.
// Null rows never match.
func (e CompareExpr) eval(df *DataFrame) (bitmap.Bitmap, error) {
	col, err := df.Column(e.col)
	if err != nil {
		return bitmap.Bitmap{}, fmt.Errorf("unknown column %q", e.col)
	}

	switch c := col.(type) {
	case *Float64Column:
		v, ok := e.value.(float64)
		if !ok {
			return bitmap.Bitmap{}, fmt.Errorf(
				"expected float64 value for column %q", e.col,
			)
		}
		return evalCompare(&c.typedCol, e.op, v, cmp.Compare[float64]), nil

	case *Int64Column:
		var v int64
		switch vv := e.value.(type) {
		case int64:
			v = vv
		case int:
			v = int64(vv)
		default:
			return bitmap.Bitmap{}, fmt.Errorf(
				"expected int64 value for column %q", e.col,
			)
		}
		return evalCompare(
			&c.typedCol, e.op, v, cmp.Compare[int64],
		), nil

	case *StringColumn:
		v, ok := e.value.(string)
		if !ok {
			return bitmap.Bitmap{}, fmt.Errorf(
				"expected string value for column %q", e.col,
			)
		}
		return evalStringCompare(c, e.op, v)

	case *DateColumn:
		v, ok := e.value.(time.Time)
		if !ok {
			return bitmap.Bitmap{}, fmt.Errorf(
				"expected date value for column %q", e.col,
			)
		}
		return evalCompare(
			&c.typedCol, e.op, v, time.Time.Compare,
		), nil

	case *Float32Column:
		v, ok := e.value.(float32)
		if !ok {
			return bitmap.Bitmap{}, fmt.Errorf(
				"expected float32 value for column %q", e.col,
			)
		}
		return evalCompare(&c.typedCol, e.op, v, cmp.Compare[float32]), nil

	case *BoolColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return bitmap.Bitmap{}, fmt.Errorf(
			"unsupported column type for comparison on %q", e.col,
		)
	}

	return bitmap.Bitmap{}, fmt.Errorf(
		"unsupported column type for comparison on %q", e.col,
	)
}

// evalCompare selects each non-null row where cmpFn(row, value) matches op.
// cmpFn returns a negative number for less, 0 for equal, positive for greater.
func evalCompare[T any](
	col *typedCol[T], op CompareOp, value T, cmpFn func(a, b T) int,
) bitmap.Bitmap {
	mask := bitmap.New(col.Len())
	for i, v := range col.data {
		if col.hasNulls && !col.valid.IsSet(i) {
			continue
		}
		c := cmpFn(v, value)
		switch op {
		case OpEq:
			if c == 0 {
				mask.Set(i)
			}
		case OpGt:
			if c > 0 {
				mask.Set(i)
			}
		case OpLt:
			if c < 0 {
				mask.Set(i)
			}
		}
	}
	return mask
}

func evalStringCompare(
	col *StringColumn, op CompareOp, value string,
) (bitmap.Bitmap, error) {
	if op != OpEq {
		return bitmap.Bitmap{},
			errors.New(
				"operator Gt/Lt is not supported for string columns",
			)
	}
	mask := bitmap.New(col.Len())
	for i, v := range col.data {
		if col.hasNulls && !col.valid.IsSet(i) {
			continue
		}
		if v == value {
			mask.Set(i)
		}
	}
	return mask, nil
}

// eval tests each non-null row of the column.
func (e StringExpr) eval(df *DataFrame) (bitmap.Bitmap, error) {
	col, err := df.Column(e.col)
	if err != nil {
		return bitmap.Bitmap{}, fmt.Errorf("unknown column %q", e.col)
	}
	c, ok := col.(*StringColumn)
	if !ok {
		return bitmap.Bitmap{}, fmt.Errorf(
			"column %q is not a string column", e.col,
		)
	}

	mask := bitmap.New(c.Len())
	for i, v := range c.data {
		if c.hasNulls && !c.valid.IsSet(i) {
			continue
		}
		var match bool
		switch e.op {
		case OpContains:
			match = strings.Contains(v, e.value)
		case OpHasPrefix:
			match = strings.HasPrefix(v, e.value)
		case OpHasSuffix:
			match = strings.HasSuffix(v, e.value)
		}
		if match {
			mask.Set(i)
		}
	}
	return mask, nil
}

// toSet converts values to a typed set.
// It returns an error if a value is not of type T.
func toSet[T comparable](values []any) (map[T]struct{}, error) {
	set := make(map[T]struct{}, len(values))

	for _, v := range values {
		t, ok := v.(T)
		if !ok {
			return nil, fmt.Errorf(
				"expected %T, got %T", *new(T), v,
			)
		}
		set[t] = struct{}{}
	}

	return set, nil
}

// eval builds a typed set from e.values, then calls evalIn.
func (e InExpr) eval(df *DataFrame) (bitmap.Bitmap, error) {
	col, err := df.Column(e.col)
	if err != nil {
		return bitmap.Bitmap{}, fmt.Errorf(
			"unknown column %q", e.col,
		)
	}

	switch c := col.(type) {
	case *StringColumn:
		set, err := toSet[string](e.values)
		if err != nil {
			return bitmap.Bitmap{}, fmt.Errorf(
				"In on column %q: %w", e.col, err,
			)
		}
		return evalIn(&c.typedCol, set), nil

	case *Int64Column:
		intValues := make([]any, len(e.values))
		for i, v := range e.values {
			if vv, ok := v.(int); ok {
				intValues[i] = int64(vv)
				continue
			}
			intValues[i] = v
		}

		set, err := toSet[int64](intValues)
		if err != nil {
			return bitmap.Bitmap{}, fmt.Errorf(
				"In on column %q: %w", e.col, err,
			)
		}

		return evalIn(&c.typedCol, set), nil

	case *Float64Column:
		set, err := toSet[float64](e.values)
		if err != nil {
			return bitmap.Bitmap{}, fmt.Errorf(
				"In on column %q: %w", e.col, err,
			)
		}
		return evalIn(&c.typedCol, set), nil

	case *DateColumn:
		set, err := toSet[time.Time](e.values)
		if err != nil {
			return bitmap.Bitmap{}, fmt.Errorf(
				"In on column %q: %w", e.col, err,
			)
		}
		return evalIn(&c.typedCol, set), nil

	case *Float32Column:
		set, err := toSet[float32](e.values)
		if err != nil {
			return bitmap.Bitmap{}, fmt.Errorf(
				"In on column %q: %w", e.col, err,
			)
		}
		return evalIn(&c.typedCol, set), nil

	case *BoolColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return bitmap.Bitmap{}, fmt.Errorf(
			"unsupported column type for In on %q", e.col,
		)
	}

	return bitmap.Bitmap{}, fmt.Errorf(
		"unsupported column type for In on %q", e.col,
	)
}

// evalIn selects each non-null row whose value is in set.
func evalIn[T comparable](col *typedCol[T], set map[T]struct{}) bitmap.Bitmap {
	mask := bitmap.New(col.Len())
	for i, v := range col.data {
		if col.hasNulls && !col.valid.IsSet(i) {
			continue
		}
		if _, ok := set[v]; ok {
			mask.Set(i)
		}
	}
	return mask
}
