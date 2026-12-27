package gframe

import (
	"fmt"
	"strings"
)

// String returns the DataFrame as a Unicode table.
// Example output:
//
//	┌───────┬────────┐
//	│ name  │ price  │
//	├───────┼────────┤
//	│ apple │  1.20  │
//	└───────┴────────┘
func (df *DataFrame) String() string {
	newDf := Must(df.Head(10))

	cols := newDf.Cols()
	if len(cols) == 0 {
		return "(empty dataframe)"
	}

	widths := make(map[string]int, len(cols))
	values := make(map[string][]string, len(cols))

	for _, name := range cols {
		vals := formatCol(newDf, name)
		values[name] = vals
		w := len(name)
		for _, v := range vals {
			if len(v) > w {
				w = len(v)
			}
		}
		widths[name] = w
	}

	b := strings.Builder{}

	line := func(left, mid, right, fill string) {
		b.WriteString(left)
		for i, name := range cols {
			b.WriteString(strings.Repeat(fill, widths[name]+2))
			if i < len(cols)-1 {
				b.WriteString(mid)
			}
		}
		b.WriteString(right)
		b.WriteString("\n")
	}

	line("┌", "┬", "┐", "─")

	b.WriteString("│")
	for _, name := range cols {
		fmt.Fprintf(&b, " %-*s │", widths[name], name)
	}
	b.WriteString("\n")

	line("├", "┼", "┤", "─")

	for i := range newDf.nRows {
		b.WriteString("│")
		for _, name := range cols {
			fmt.Fprintf(&b, " %-*s │", widths[name], values[name][i])
		}
		b.WriteString("\n")
	}

	line("└", "┴", "┘", "─")

	return b.String()
}

// formatCol returns each row of the column name as a string.
// Floats have 2 decimal places. Dates use their default format.
// Nulls are shown as "null".
func formatCol(df *DataFrame, name string) []string {
	col := Must(df.GetColumn(name))

	out := make([]string, df.nRows)

	switch c := col.(type) {
	case *Int64Column:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%d", v)
		}

	case *Float64Column:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%.2f", v)
		}

	case *Float32Column:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%.2f", v)
		}

	case *StringColumn:
		copy(out, c.data)

	case *DateColumn:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%s", v)
		}

	case *BoolColumn:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%v", v)
		}

	case *ListInt64Column:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%v", v)
		}

	case *ListFloat64Column:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%v", v)
		}

	case *ListFloat32Column:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%v", v)
		}

	case *ListStringColumn:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%v", v)
		}

	case *ListBoolColumn:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%v", v)
		}

	case *ListDateColumn:
		for i, v := range c.data {
			out[i] = fmt.Sprintf("%v", v)
		}
	}

	for i := range out {
		if col.IsNull(i) {
			out[i] = "null"
		}
	}

	return out
}
