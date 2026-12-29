package csv

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/julien-antigny/gframe"
)

// textOf returns a function that gives the text of row i of col.
func textOf(col gframe.Column) (func(i int) string, error) {
	switch c := col.(type) {
	case *gframe.BoolColumn:
		data := c.Data()
		return func(i int) string { return strconv.FormatBool(data[i]) }, nil
	case *gframe.Int64Column:
		data := c.Data()
		return func(i int) string { return strconv.FormatInt(data[i], 10) }, nil
	case *gframe.Float64Column:
		data := c.Data()
		return func(i int) string { return formatFloat(data[i], 64) }, nil
	case *gframe.Float32Column:
		data := c.Data()
		return func(i int) string {
			return formatFloat(float64(data[i]), 32)
		}, nil
	case *gframe.DateColumn:
		data := c.Data()
		return func(i int) string { return formatDate(data[i]) }, nil
	case *gframe.StringColumn:
		data := c.Data()
		return func(i int) string { return data[i] }, nil
	default:
		return nil, fmt.Errorf("column %q: cannot write this type", col.Name())
	}
}

// formatFloat writes f in its shortest form, without an exponent for
// common values: 3.5 or 1000000. Like encoding/json, it uses an exponent
// for very small or very large values: 1e-07 or 1e+21.
func formatFloat(f float64, bits int) string {
	format := byte('f')
	if abs := math.Abs(f); abs != 0 && (abs < 1e-6 || abs >= 1e21) {
		format = 'e'
	}
	return strconv.FormatFloat(f, format, -1, bits)
}

// formatDate writes t in UTC: 2006-01-02 at midnight, otherwise RFC 3339
// with the fraction of a second if there is one.
func formatDate(t time.Time) string {
	t = t.UTC()
	if t.Equal(t.Truncate(24 * time.Hour)) {
		return t.Format(time.DateOnly)
	}
	return t.Format(time.RFC3339Nano)
}
