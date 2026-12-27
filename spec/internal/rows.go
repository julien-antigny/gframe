package internal

import (
	"fmt"
	"strings"
	"time"

	"github.com/julien-antigny/gframe"
)

// FromRows builds a DataFrame row by row, to write specs as tables.
//
// header gives each column as "name:type", where type is int64, float64,
// float32, string, bool or date. Each row gives one value per column, and
// nil is a null. An int64 or float column accepts plain Go numbers, like 10
// or 4.5. A date column accepts a time.Time or a "2006-01-02" string.
func (s *Suite) FromRows(header []string, rows ...[]any) *gframe.DataFrame {
	cols := make([]gframe.Column, len(header))
	for c, h := range header {
		name, typ, ok := strings.Cut(h, ":")
		s.Require().True(ok, "header %q must be name:type", h)

		valid := make([]bool, len(rows))
		for r, row := range rows {
			s.Require().Len(row, len(header), "row %d", r)
			valid[r] = row[c] != nil
		}

		var err error
		switch typ {
		case "int64":
			cols[c], err = nullableCol(name, rows, c, valid,
				toInt64, gframe.Int64ColNullable)
		case "float64":
			cols[c], err = nullableCol(name, rows, c, valid,
				toFloat64, gframe.Float64ColNullable)
		case "float32":
			cols[c], err = nullableCol(name, rows, c, valid,
				toFloat32, gframe.Float32ColNullable)
		case "string":
			cols[c], err = nullableCol(name, rows, c, valid,
				toType[string], gframe.StringColNullable)
		case "bool":
			cols[c], err = nullableCol(name, rows, c, valid,
				toType[bool], gframe.BoolColNullable)
		case "date":
			cols[c], err = nullableCol(name, rows, c, valid,
				toDate, gframe.DateColNullable)
		default:
			err = fmt.Errorf("column %q: unknown type %q", name, typ)
		}
		s.Require().NoError(err)
	}

	df, err := gframe.New(cols...)
	s.Require().NoError(err)
	return df
}

// nullableCol converts the values of column c with convert, then builds
// the column with build. A null gives the zero value of T.
// It is a function, not a method, because Go methods cannot be generic.
func nullableCol[T any](
	name string, rows [][]any, c int, valid []bool,
	convert func(any) (T, bool),
	build func(string, []T, []bool) (gframe.Column, error),
) (gframe.Column, error) {
	values := make([]T, len(rows))
	for r, row := range rows {
		if row[c] == nil {
			continue
		}
		v, ok := convert(row[c])
		if !ok {
			return nil, fmt.Errorf("column %q, row %d: unexpected value %#v",
				name, r, row[c])
		}
		values[r] = v
	}
	return build(name, values, valid)
}

// The functions below convert a value given in a FromRows row to the type
// of its column. They report false if the value has another type.

func toType[T any](v any) (T, bool) {
	x, ok := v.(T)
	return x, ok
}

func toInt64(v any) (int64, bool) {
	switch x := v.(type) {
	case int:
		return int64(x), true
	case int64:
		return x, true
	}
	return 0, false
}

func toFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

func toFloat32(v any) (float32, bool) {
	switch x := v.(type) {
	case int:
		return float32(x), true
	case float64:
		return float32(x), true
	case float32:
		return x, true
	}
	return 0, false
}

func toDate(v any) (time.Time, bool) {
	switch x := v.(type) {
	case time.Time:
		return x, true
	case string:
		d, err := time.Parse(time.DateOnly, x)
		return d, err == nil
	}
	return time.Time{}, false
}
