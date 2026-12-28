package csv

import (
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
	case allMatch(values, isBool):
		return gframe.Bool
	case allMatch(values, isInt64):
		return gframe.Int64
	case allMatch(values, isFloat64):
		return gframe.Float64
	case allMatch(values, isDate):
		return gframe.Date
	default:
		return gframe.String
	}
}

// allMatch reports whether every value matches ok.
func allMatch(values []string, ok func(string) bool) bool {
	for _, v := range values {
		if !ok(v) {
			return false
		}
	}
	return true
}

// isBool accepts true and false, in any case.
// It refuses 0 and 1, so that a column of 0 and 1 stays an int64 column.
func isBool(s string) bool {
	return strings.EqualFold(s, "true") || strings.EqualFold(s, "false")
}

func isInt64(s string) bool {
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil
}

func isFloat64(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// isDate accepts a date (2006-01-02) or a date and time in RFC 3339.
func isDate(s string) bool {
	if _, err := time.Parse(time.DateOnly, s); err == nil {
		return true
	}
	_, err := time.Parse(time.RFC3339, s)
	return err == nil
}
