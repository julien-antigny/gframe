package csv

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/julien-antigny/gframe"
)

// inferType returns the first type that accepts every value, in the order
// bool, int64, float64, date. Otherwise, it returns String.
// values holds the non-null values of a column. If it is empty,
// inferType returns String.
func inferType(values []string) gframe.DType {
	switch {
	case len(values) == 0:
		return gframe.String
	case allParse(values, parseBool):
		return gframe.Bool
	case allParse(values, parseInt64):
		return gframe.Int64
	case allParse(values, parseFloat64):
		return gframe.Float64
	case allParse(values, parseDate):
		return gframe.Date
	default:
		return gframe.String
	}
}

// allParse reports whether parse accepts every value.
func allParse[T any](values []string, parse func(string) (T, error)) bool {
	for _, v := range values {
		if _, err := parse(v); err != nil {
			return false
		}
	}
	return true
}

// columnBuilder builds a column one cell at a time.
type columnBuilder interface {
	// add converts s and appends it.
	add(s string) error
	// addNull appends a null.
	addNull()
	// build returns the column, named name.
	build(name string) (gframe.Column, error)
}

// newColumnBuilder returns a builder for a column of type dtype,
// with room for about rows cells.
func newColumnBuilder(dtype gframe.DType, rows int) (columnBuilder, error) {
	switch dtype {
	case gframe.Bool:
		return newTypedBuilder(
			rows, parseBool, gframe.BoolCol, gframe.BoolColNullable,
		), nil
	case gframe.Int64:
		return newTypedBuilder(
			rows, parseInt64, gframe.Int64Col, gframe.Int64ColNullable,
		), nil
	case gframe.Float64:
		return newTypedBuilder(
			rows, parseFloat64, gframe.Float64Col, gframe.Float64ColNullable,
		), nil
	case gframe.Float32:
		return newTypedBuilder(
			rows, parseFloat32, gframe.Float32Col, gframe.Float32ColNullable,
		), nil
	case gframe.Date:
		return newTypedBuilder(
			rows, parseDate, gframe.DateCol, gframe.DateColNullable,
		), nil
	case gframe.String:
		return newTypedBuilder(
			rows, parseString, gframe.StringCol, gframe.StringColNullable,
		), nil
	default:
		return nil, fmt.Errorf("unsupported column type %v", dtype)
	}
}

// typedBuilder builds a column of T values.
type typedBuilder[T any] struct {
	data     []T
	valid    []bool // valid[i] is false if row i is null
	hasNulls bool

	parse    func(string) (T, error)
	plain    func(string, []T) gframe.Column
	nullable func(string, []T, []bool) (gframe.Column, error)
}

func newTypedBuilder[T any](
	rows int,
	parse func(string) (T, error),
	plain func(string, []T) gframe.Column,
	nullable func(string, []T, []bool) (gframe.Column, error),
) *typedBuilder[T] {
	return &typedBuilder[T]{
		data:     make([]T, 0, rows),
		valid:    make([]bool, 0, rows),
		parse:    parse,
		plain:    plain,
		nullable: nullable,
	}
}

func (b *typedBuilder[T]) add(s string) error {
	v, err := b.parse(s)
	if err != nil {
		return err
	}
	b.data = append(b.data, v)
	b.valid = append(b.valid, true)
	return nil
}

func (b *typedBuilder[T]) addNull() {
	var zero T
	b.data = append(b.data, zero)
	b.valid = append(b.valid, false)
	b.hasNulls = true
}

func (b *typedBuilder[T]) build(name string) (gframe.Column, error) {
	if !b.hasNulls {
		return b.plain(name, b.data), nil
	}
	return b.nullable(name, b.data, b.valid)
}

func parseString(s string) (string, error) { return s, nil }

// parseBool accepts true and false, in any case.
// It refuses 0 and 1, so that a column of 0 and 1 stays an int64 column.
func parseBool(s string) (bool, error) {
	switch {
	case strings.EqualFold(s, "true"):
		return true, nil
	case strings.EqualFold(s, "false"):
		return false, nil
	default:
		return false, fmt.Errorf("cannot parse %q as bool", s)
	}
}

func parseInt64(s string) (int64, error) {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("cannot parse %q as int64", s)
	}
	return v, nil
}

func parseFloat64(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("cannot parse %q as float64", s)
	}
	return v, nil
}

func parseFloat32(s string) (float32, error) {
	v, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return 0, fmt.Errorf("cannot parse %q as float32", s)
	}
	return float32(v), nil
}

// parseDate accepts a date (2006-01-02) or a date and time in RFC 3339.
// It returns the time in UTC, like every gframe date.
func parseDate(s string) (time.Time, error) {
	if t, err := time.Parse(time.DateOnly, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("cannot parse %q as a date", s)
}
