package gframe

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

func checkSameLen(cols []Column) error {
	for i := 1; i < len(cols); i++ {
		if cols[i].Len() != cols[0].Len() {
			return fmt.Errorf(
				"column %q has length %d, expected %d",
				cols[i].Name(), cols[i].Len(), cols[0].Len())
		}
	}
	return nil
}

func checkSameTypeAndLen(a, b Column) error {
	if a.Type() != b.Type() {
		return fmt.Errorf(
			"columns %q and %q have different types (%v vs %v)",
			a.Name(), b.Name(), a.Type(), b.Type())
	}
	if a.Len() != b.Len() {
		return fmt.Errorf(
			"columns %q and %q have different lengths (%d vs %d)",
			a.Name(), b.Name(), a.Len(), b.Len())
	}
	return nil
}

// Add returns a new column with the sum of all cols for each row.
// If any value in a row is null, the result is null.
func Add(name string, cols ...Column) (Column, error) {
	if len(cols) < 2 {
		return nil, fmt.Errorf("add: need at least 2 columns")
	}

	if err := checkSameLen(cols); err != nil {
		return nil, fmt.Errorf("add: %w", err)
	}

	switch cols[0].(type) {
	case *Int64Column:
		typed := make([]*typedCol[int64], len(cols))
		for i, col := range cols {
			c, ok := col.(*Int64Column)
			if !ok {
				return nil, fmt.Errorf("add: column %q is not int64", col.Name())
			}
			typed[i] = &c.typedCol
		}
		return naryOp(
			name,
			typed,
			func(a, b int64) int64 { return a + b },
			Int64ColNullable,
		)

	case *Float64Column:
		typed := make([]*typedCol[float64], len(cols))
		for i, col := range cols {
			c, ok := col.(*Float64Column)
			if !ok {
				return nil, fmt.Errorf(
					"add: column %q is not float64", col.Name(),
				)
			}
			typed[i] = &c.typedCol
		}
		return naryOp(
			name,
			typed,
			func(a, b float64) float64 { return a + b },
			Float64ColNullable,
		)

	case *Float32Column:
		typed := make([]*typedCol[float32], len(cols))
		for i, col := range cols {
			c, ok := col.(*Float32Column)
			if !ok {
				return nil, fmt.Errorf(
					"add: column %q is not float32", col.Name(),
				)
			}
			typed[i] = &c.typedCol
		}
		return naryOp(
			name,
			typed,
			func(a, b float32) float32 { return a + b },
			Float32ColNullable,
		)

	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("add: unsupported column type %T", cols[0])
	}
	return nil, fmt.Errorf("add: unsupported column type %T", cols[0])
}

// Mul returns a new column with the product of all cols for each row.
// If any value in a row is null, the result is null.
func Mul(name string, cols ...Column) (Column, error) {
	if len(cols) < 2 {
		return nil, fmt.Errorf("mul: need at least 2 columns")
	}

	if err := checkSameLen(cols); err != nil {
		return nil, fmt.Errorf("mul: %w", err)
	}

	switch cols[0].(type) {
	case *Int64Column:
		typed := make([]*typedCol[int64], len(cols))
		for i, col := range cols {
			c, ok := col.(*Int64Column)
			if !ok {
				return nil, fmt.Errorf(
					"mul: column %q is not int64",
					col.Name(),
				)
			}
			typed[i] = &c.typedCol
		}
		return naryOp(
			name,
			typed,
			func(a, b int64) int64 { return a * b },
			Int64ColNullable,
		)

	case *Float64Column:
		typed := make([]*typedCol[float64], len(cols))
		for i, col := range cols {
			c, ok := col.(*Float64Column)
			if !ok {
				return nil, fmt.Errorf(
					"mul: column %q is not float64", col.Name(),
				)
			}
			typed[i] = &c.typedCol
		}
		return naryOp(
			name,
			typed,
			func(a, b float64) float64 { return a * b },
			Float64ColNullable,
		)

	case *Float32Column:
		typed := make([]*typedCol[float32], len(cols))
		for i, col := range cols {
			c, ok := col.(*Float32Column)
			if !ok {
				return nil, fmt.Errorf(
					"mul: column %q is not float32", col.Name(),
				)
			}
			typed[i] = &c.typedCol
		}
		return naryOp(
			name,
			typed,
			func(a, b float32) float32 { return a * b },
			Float32ColNullable,
		)

	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("mul: unsupported column type %T", cols[0])
	}
	return nil, fmt.Errorf("mul: unsupported column type %T", cols[0])
}

// Sub returns a new column with a - b for each row.
// If either value is null, the result is null.
func Sub(a, b Column, name string) (Column, error) {
	if err := checkSameTypeAndLen(a, b); err != nil {
		return nil, fmt.Errorf("sub: %w", err)
	}

	switch ca := a.(type) {
	case *Int64Column:
		return binaryOp(
			&ca.typedCol,
			&b.(*Int64Column).typedCol,
			name,
			func(x, y int64) (int64, bool) { return x - y, true },
			Int64ColNullable,
		)
	case *Float64Column:
		return binaryOp(
			&ca.typedCol,
			&b.(*Float64Column).typedCol,
			name,
			func(x, y float64) (float64, bool) { return x - y, true },
			Float64ColNullable,
		)
	case *Float32Column:
		return binaryOp(
			&ca.typedCol,
			&b.(*Float32Column).typedCol,
			name,
			func(x, y float32) (float32, bool) { return x - y, true },
			Float32ColNullable,
		)
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("sub: unsupported column type %T", a)
	}
	return nil, fmt.Errorf("sub: unsupported column type %T", a)
}

// Div returns a new column with a / b for each row.
// If either value is null or b is zero, the result is null.
func Div(a, b Column, name string) (Column, error) {
	if err := checkSameTypeAndLen(a, b); err != nil {
		return nil, fmt.Errorf("div: %w", err)
	}

	switch ca := a.(type) {
	case *Int64Column:
		return binaryOp(
			&ca.typedCol,
			&b.(*Int64Column).typedCol,
			name,
			func(x, y int64) (int64, bool) {
				if y == 0 {
					return 0, false
				}
				return x / y, true
			},
			Int64ColNullable,
		)

	case *Float64Column:
		return binaryOp(
			&ca.typedCol,
			&b.(*Float64Column).typedCol,
			name,
			func(x, y float64) (float64, bool) {
				if y == 0 {
					return 0, false
				}
				return x / y, true
			},
			Float64ColNullable,
		)

	case *Float32Column:
		return binaryOp(
			&ca.typedCol,
			&b.(*Float32Column).typedCol,
			name,
			func(x, y float32) (float32, bool) {
				if y == 0 {
					return 0, false
				}
				return x / y, true
			},
			Float32ColNullable,
		)

	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("div: unsupported column type %T", a)
	}
	return nil, fmt.Errorf("div: unsupported column type %T", a)
}

func naryOp[T Numeric](
	name string, cols []*typedCol[T],
	op func(T, T) T,
	nullable func(string, []T, []bool) (Column, error),
) (Column, error) {
	n := cols[0].Len()
	out := make([]T, n)
	valid := make([]bool, n)
	for i := range n {
		allValid := true
		var v T
		for j, tc := range cols {
			if tc.IsNull(i) {
				allValid = false
				break
			}
			if j == 0 {
				v = tc.data[i]
			} else {
				v = op(v, tc.data[i])
			}
		}
		out[i] = v
		valid[i] = allValid
	}
	return nullable(name, out, valid)
}

func binaryOp[T any](
	a, b *typedCol[T], name string,
	op func(T, T) (T, bool),
	nullable func(string, []T, []bool) (Column, error),
) (Column, error) {
	n := len(a.data)
	out := make([]T, n)
	valid := make([]bool, n)
	for i := range n {
		if a.IsNull(i) || b.IsNull(i) {
			continue
		}
		v, ok := op(a.data[i], b.data[i])
		out[i] = v
		valid[i] = ok
	}
	return nullable(name, out, valid)
}

// RowMax returns a new float64 column with the maximum of cols for each row.
// Nulls are skipped. A row is null only if all its values are null.
func RowMax(name string, cols ...Column) (Column, error) {
	if len(cols) < 2 {
		return nil, errors.New("row_max: need at least 2 columns")
	}

	if err := checkSameLen(cols); err != nil {
		return nil, fmt.Errorf("row_max: %w", err)
	}

	return rowReduce(name, cols, math.Inf(-1), func(acc, v float64) float64 {
		if v > acc {
			return v
		}
		return acc
	})
}

// RowMin returns a new float64 column with the minimum of cols for each row.
// Nulls are skipped. A row is null only if all its values are null.
func RowMin(name string, cols ...Column) (Column, error) {
	if len(cols) < 2 {
		return nil, errors.New("row_min: need at least 2 columns")
	}

	if err := checkSameLen(cols); err != nil {
		return nil, fmt.Errorf("row_min: %w", err)
	}

	return rowReduce(name, cols, math.Inf(1), func(acc, v float64) float64 {
		if v < acc {
			return v
		}
		return acc
	})
}

// RowMean returns a new float64 column with the mean of cols for each row.
// Nulls are skipped. A row is null only if all its values are null.
func RowMean(name string, cols ...Column) (Column, error) {
	if len(cols) < 2 {
		return nil, errors.New("row_mean: need at least 2 columns")
	}

	if err := checkSameLen(cols); err != nil {
		return nil, fmt.Errorf("row_mean: %w", err)
	}

	n := cols[0].Len()
	out := make([]float64, n)
	valid := make([]bool, n)
	for i := range n {
		var sum float64
		count := 0
		for _, col := range cols {
			v, ok := toFloat64At(col, i)
			if ok {
				sum += v
				count++
			}
		}
		if count > 0 {
			out[i] = sum / float64(count)
			valid[i] = true
		}
	}
	return Float64ColNullable(name, out, valid)
}

func rowReduce(
	name string, cols []Column, identity float64,
	acc func(float64, float64) float64,
) (Column, error) {
	n := cols[0].Len()
	out := make([]float64, n)
	valid := make([]bool, n)
	for i := range n {
		v := identity
		hasValue := false
		for _, col := range cols {
			fv, ok := toFloat64At(col, i)
			if !ok {
				continue
			}
			v = acc(v, fv)
			hasValue = true
		}
		out[i] = v
		valid[i] = hasValue
	}

	return Float64ColNullable(name, out, valid)
}

func toFloat64At(col Column, i int) (float64, bool) {
	switch c := col.(type) {
	case *Float64Column:
		v := c.data[i]
		return v, !c.IsNull(i) && !isNaN(v)
	case *Int64Column:
		return float64(c.data[i]), !c.IsNull(i)
	case *Float32Column:
		v := c.data[i]
		return float64(v), !c.IsNull(i) && !isNaN(v)
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return 0, false
	}
	return 0, false
}

// Cast converts col to a column of type To (int64 or float64).
// Casting float64 to int64 drops the fractional part.
func Cast[To int64 | float64](col Column, name string) (Column, error) {
	n := col.Len()
	out := make([]To, n)
	valid := make([]bool, n)

	switch c := col.(type) {
	case *Int64Column:
		for i, v := range c.data {
			out[i] = To(v)
			valid[i] = !c.IsNull(i)
		}
	case *Float64Column:
		for i, v := range c.data {
			out[i] = To(v)
			valid[i] = !c.IsNull(i)
		}
	case *Float32Column:
		for i, v := range c.data {
			out[i] = To(v)
			valid[i] = !c.IsNull(i)
		}
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("cast: unsupported source type %T", col)
	}

	switch any(out).(type) {
	case []int64:
		return Int64ColNullable(name, any(out).([]int64), valid)
	case []float64:
		return Float64ColNullable(name, any(out).([]float64), valid)
	default:
		return nil, errors.New("cast: unsupported target type")
	}
}

// Equal returns a BoolColumn where result[i] = a[i] == b[i].
// If either value is null, the result is null.
func Equal(a, b Column, name string) (Column, error) {
	if err := checkSameTypeAndLen(a, b); err != nil {
		return nil, fmt.Errorf("equal: %w", err)
	}
	switch ca := a.(type) {
	case *Int64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Int64Column).typedCol,
			name, func(x, y int64) bool { return x == y },
		)
	case *Float64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float64Column).typedCol,
			name, func(x, y float64) bool { return x == y },
		)
	case *StringColumn:
		return cmpTyped(
			&ca.typedCol,
			&b.(*StringColumn).typedCol,
			name, func(x, y string) bool { return x == y },
		)
	case *BoolColumn:
		return cmpTyped(
			&ca.typedCol,
			&b.(*BoolColumn).typedCol,
			name, func(x, y bool) bool { return x == y },
		)
	case *Float32Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float32Column).typedCol,
			name, func(x, y float32) bool { return x == y },
		)
	case *DateColumn, *ListInt64Column,
		*ListFloat64Column, *ListFloat32Column, *ListStringColumn,
		*ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("equal: unsupported column type %T", a)
	}
	return nil, fmt.Errorf("equal: unsupported column type %T", a)
}

// Gt returns a BoolColumn where result[i] = a[i] > b[i].
// If either value is null, the result is null.
func Gt(a, b Column, name string) (Column, error) {
	if err := checkSameTypeAndLen(a, b); err != nil {
		return nil, fmt.Errorf("gt: %w", err)
	}
	switch ca := a.(type) {
	case *Int64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Int64Column).typedCol,
			name,
			func(x, y int64) bool { return x > y },
		)
	case *Float64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float64Column).typedCol,
			name,
			func(x, y float64) bool { return x > y },
		)
	case *StringColumn:
		return cmpTyped(
			&ca.typedCol,
			&b.(*StringColumn).typedCol,
			name,
			func(x, y string) bool { return x > y },
		)
	case *Float32Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float32Column).typedCol,
			name,
			func(x, y float32) bool { return x > y },
		)
	case *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("gt: unsupported column type %T", a)
	}
	return nil, fmt.Errorf("gt: unsupported column type %T", a)
}

// Lt returns a BoolColumn where result[i] = a[i] < b[i].
// If either value is null, the result is null.
func Lt(a, b Column, name string) (Column, error) {
	if err := checkSameTypeAndLen(a, b); err != nil {
		return nil, fmt.Errorf("lt: %w", err)
	}
	switch ca := a.(type) {
	case *Int64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Int64Column).typedCol,
			name, func(x, y int64) bool { return x < y },
		)
	case *Float64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float64Column).typedCol,
			name, func(x, y float64) bool { return x < y },
		)
	case *StringColumn:
		return cmpTyped(
			&ca.typedCol,
			&b.(*StringColumn).typedCol,
			name, func(x, y string) bool { return x < y },
		)
	case *Float32Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float32Column).typedCol,
			name, func(x, y float32) bool { return x < y },
		)
	case *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("lt: unsupported column type %T", a)
	}
	return nil, fmt.Errorf("lt: unsupported column type %T", a)
}

// Gte returns a BoolColumn where result[i] = a[i] >= b[i].
// If either value is null, the result is null.
func Gte(a, b Column, name string) (Column, error) {
	if err := checkSameTypeAndLen(a, b); err != nil {
		return nil, fmt.Errorf("gte: %w", err)
	}
	switch ca := a.(type) {
	case *Int64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Int64Column).typedCol,
			name, func(x, y int64) bool { return x >= y },
		)
	case *Float64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float64Column).typedCol,
			name, func(x, y float64) bool { return x >= y },
		)
	case *StringColumn:
		return cmpTyped(
			&ca.typedCol,
			&b.(*StringColumn).typedCol,
			name, func(x, y string) bool { return x >= y },
		)
	case *Float32Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float32Column).typedCol,
			name, func(x, y float32) bool { return x >= y },
		)
	case *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("gte: unsupported column type %T", a)
	}
	return nil, fmt.Errorf("gte: unsupported column type %T", a)
}

// Lte returns a BoolColumn where result[i] = a[i] <= b[i].
// If either value is null, the result is null.
func Lte(a, b Column, name string) (Column, error) {
	if err := checkSameTypeAndLen(a, b); err != nil {
		return nil, fmt.Errorf("lte: %w", err)
	}
	switch ca := a.(type) {
	case *Int64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Int64Column).typedCol,
			name, func(x, y int64) bool { return x <= y },
		)
	case *Float64Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float64Column).typedCol,
			name, func(x, y float64) bool { return x <= y },
		)
	case *StringColumn:
		return cmpTyped(
			&ca.typedCol,
			&b.(*StringColumn).typedCol,
			name, func(x, y string) bool { return x <= y },
		)
	case *Float32Column:
		return cmpTyped(
			&ca.typedCol,
			&b.(*Float32Column).typedCol,
			name, func(x, y float32) bool { return x <= y },
		)
	case *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("lte: unsupported column type %T", a)
	}
	return nil, fmt.Errorf("lte: unsupported column type %T", a)
}

// ConcatStr returns a new StringColumn that joins the values of cols with sep
// for each row. If any value in a row is null, the result is null.
func ConcatStr(name string, sep string, cols ...Column) (Column, error) {
	if len(cols) < 2 {
		return nil, errors.New("concat_str: need at least 2 columns")
	}
	if err := checkSameLen(cols); err != nil {
		return nil, fmt.Errorf("concat_str: %w", err)
	}
	typed := make([]*typedCol[string], len(cols))
	for i, col := range cols {
		c, ok := col.(*StringColumn)
		if !ok {
			return nil, fmt.Errorf(
				"concat_str: column %q is not a string column", col.Name(),
			)
		}
		typed[i] = &c.typedCol
	}

	n := cols[0].Len()
	outData := make([]string, n)
	outValid := make([]bool, n)
	parts := make([]string, len(typed))

	for i := range n {
		allValid := true
		for j, tc := range typed {
			if tc.IsNull(i) {
				allValid = false
				break
			}
			parts[j] = tc.data[i]
		}
		if allValid {
			outData[i] = strings.Join(parts, sep)
			outValid[i] = true
		}
	}

	return StringColNullable(name, outData, outValid)
}

func cmpTyped[T any](
	a, b *typedCol[T], name string, op func(T, T) bool,
) (Column, error) {
	n := len(a.data)
	out := make([]bool, n)
	valid := make([]bool, n)
	for i := range n {
		if a.IsNull(i) || b.IsNull(i) {
			continue
		}
		out[i] = op(a.data[i], b.data[i])
		valid[i] = true
	}
	return BoolColNullable(name, out, valid)
}
