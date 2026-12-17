package gframe

import (
	"fmt"
	"io"
	"strconv"
	"time"
)

// WriteSliceAsJSON writes the rows from start (included) to end (excluded)
// to w, as one JSON object per row.
// It allocates little memory, so it suits large DataFrames.
//
// Output format:
//
//	{"col1":value1,"col2":value2,...}
//	{"col1":value1,"col2":value2,...}
//	...
func (df *DataFrame) WriteSliceAsJSON(w io.Writer, start, end int) error {
	if start < 0 || end > df.nRows || start > end {
		return fmt.Errorf("slice: invalid range [%d:%d]", start, end)
	}

	keys := make([][]byte, len(df.columns))
	for j, col := range df.columns {
		if j == 0 {
			keys[j] = fmt.Appendf(nil, `{"%s":`, col.Name())
		} else {
			keys[j] = fmt.Appendf(nil, `,"%s":`, col.Name())
		}
	}

	scratch := []byte{}

	for i := start; i < end; i++ {
		scratch = scratch[:0]

		for j, col := range df.columns {
			scratch = append(scratch, keys[j]...)

			switch c := col.(type) {
			case *Int64Column:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = strconv.AppendInt(scratch, c.data[i], 10)
				}
			case *Float64Column:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = strconv.AppendFloat(scratch, c.data[i], 'g', -1, 64)
				}
			case *Float32Column:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = strconv.AppendFloat(scratch, float64(c.data[i]), 'g', -1, 32)
				}
			case *StringColumn:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = strconv.AppendQuote(scratch, c.data[i])
				}
			case *BoolColumn:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else if c.data[i] {
					scratch = append(scratch, "true"...)
				} else {
					scratch = append(scratch, "false"...)
				}
			case *DateColumn:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = append(scratch, '"')
					scratch = c.data[i].AppendFormat(scratch, time.RFC3339)
					scratch = append(scratch, '"')
				}
			case *ListInt64Column:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = append(scratch, '[')
					for k, v := range c.data[i] {
						if k > 0 {
							scratch = append(scratch, ',')
						}
						scratch = strconv.AppendInt(scratch, v, 10)
					}
					scratch = append(scratch, ']')
				}
			case *ListFloat64Column:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = append(scratch, '[')
					for k, v := range c.data[i] {
						if k > 0 {
							scratch = append(scratch, ',')
						}
						scratch = strconv.AppendFloat(scratch, v, 'g', -1, 64)
					}
					scratch = append(scratch, ']')
				}
			case *ListFloat32Column:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = append(scratch, '[')
					for k, v := range c.data[i] {
						if k > 0 {
							scratch = append(scratch, ',')
						}
						scratch = strconv.AppendFloat(
							scratch, float64(v), 'g', -1, 32,
						)
					}
					scratch = append(scratch, ']')
				}
			case *ListStringColumn:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = append(scratch, '[')
					for k, v := range c.data[i] {
						if k > 0 {
							scratch = append(scratch, ',')
						}
						scratch = strconv.AppendQuote(scratch, v)
					}
					scratch = append(scratch, ']')
				}
			case *ListBoolColumn:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = append(scratch, '[')
					for k, v := range c.data[i] {
						if k > 0 {
							scratch = append(scratch, ',')
						}
						if v {
							scratch = append(scratch, "true"...)
						} else {
							scratch = append(scratch, "false"...)
						}
					}
					scratch = append(scratch, ']')
				}
			case *ListDateColumn:
				if c.IsNull(i) {
					scratch = append(scratch, "null"...)
				} else {
					scratch = append(scratch, '[')
					for k, v := range c.data[i] {
						if k > 0 {
							scratch = append(scratch, ',')
						}
						scratch = append(scratch, '"')
						scratch = v.AppendFormat(scratch, time.RFC3339)
						scratch = append(scratch, '"')
					}
					scratch = append(scratch, ']')
				}
			}
		}

		scratch = append(scratch, '}', '\n')

		if _, err := w.Write(scratch); err != nil {
			return err
		}
	}

	return nil
}
