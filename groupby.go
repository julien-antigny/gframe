package gframe

import (
	"fmt"

	"github.com/julien-antigny/gframe/internal/bitmap"
)

// GroupedDataFrame is the result of GroupBy.
// Agg does all the aggregation work.
type GroupedDataFrame struct {
	df      *DataFrame
	by      []string
	keys    []int // first row index per group (insertion order)
	counts  []int // number of rows per group
	groupID []int // groupID[i] = group index for row i
	err     error
}

// GroupBy groups rows by the distinct combinations of values in cols.
// Groups keep their order of first appearance.
// Errors are returned by the first call to Agg.
func (df *DataFrame) GroupBy(cols ...string) *GroupedDataFrame {
	if len(cols) == 0 {
		return &GroupedDataFrame{
			err: fmt.Errorf("groupby: no columns given"),
		}
	}

	if len(cols) == 1 {
		return df.groupBySingle(cols[0])
	}

	return df.groupByMulti(cols)
}

// groupBySingle handles the common case of one column.
// It uses native map keys to avoid string conversions and extra allocations.
func (df *DataFrame) groupBySingle(col string) *GroupedDataFrame {
	c, err := df.GetColumn(col)
	if err != nil {
		return &GroupedDataFrame{
			err: fmt.Errorf("groupby: unknown column %q", col),
		}
	}

	N := df.nRows
	groupID := make([]int, N)
	hint := min(N/4+1, 1<<20)

	keys, counts := []int{}, []int{}

	// newGroup creates a group whose key is the key of row i.
	newGroup := func(i int) int {
		keys = append(keys, i)
		counts = append(counts, 0)
		return len(keys) - 1
	}

	// A null key forms its own group. It never joins the group of a value,
	// even the zero value stored under the null.
	nullGroup := -1
	nullGroupOf := func(i int) int {
		if nullGroup < 0 {
			nullGroup = newGroup(i)
		}
		return nullGroup
	}

	switch tc := c.(type) {
	case *StringColumn:
		gm := make(map[string]int, hint)
		for i := range N {
			var g int
			if tc.IsNull(i) {
				g = nullGroupOf(i)
			} else {
				k := tc.data[i]
				var ok bool
				if g, ok = gm[k]; !ok {
					g = newGroup(i)
					gm[k] = g
				}
			}
			groupID[i] = g
			counts[g]++
		}
	case *Int64Column:
		gm := make(map[int64]int, hint)
		for i := range N {
			var g int
			if tc.IsNull(i) {
				g = nullGroupOf(i)
			} else {
				k := tc.data[i]
				var ok bool
				if g, ok = gm[k]; !ok {
					g = newGroup(i)
					gm[k] = g
				}
			}
			groupID[i] = g
			counts[g]++
		}
	case *Float64Column, *Float32Column, *BoolColumn, *DateColumn:
		gm := make(map[string]int, hint)
		for i := range N {
			var g int
			if c.IsNull(i) {
				g = nullGroupOf(i)
			} else {
				k := keyOf(c, i)
				var ok bool
				if g, ok = gm[k]; !ok {
					g = newGroup(i)
					gm[k] = g
				}
			}
			groupID[i] = g
			counts[g]++
		}
	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return &GroupedDataFrame{
			err: fmt.Errorf("groupby: unsupported key column type %T", c),
		}
	}

	return &GroupedDataFrame{
		df:      df,
		by:      []string{col},
		keys:    keys,
		counts:  counts,
		groupID: groupID,
	}
}

// groupByMulti groups by several columns.
// It encodes keys into a reused buffer, so it only allocates memory
// for new groups.
func (df *DataFrame) groupByMulti(cols []string) *GroupedDataFrame {
	columns := make([]Column, len(cols))
	for i, name := range cols {
		c, err := df.GetColumn(name)
		if err != nil {
			return &GroupedDataFrame{
				err: fmt.Errorf("groupby: unknown column %q", name),
			}
		}
		if isListColumn(c) {
			return &GroupedDataFrame{
				err: fmt.Errorf("groupby: unsupported key column type %T", c),
			}
		}
		columns[i] = c
	}

	N := df.nRows
	groupID := make([]int, N)
	hint := min(N/4+1, 1<<20)
	gm := make(map[string]int, hint)

	keys, counts := []int{}, []int{}
	buf := []byte{}

	for i := range N {
		buf = buf[:0]
		for j, c := range columns {
			if j > 0 {
				buf = append(buf, 0)
			}
			buf = appendKeyBytes(buf, c, i)
		}
		g, ok := gm[string(buf)]
		if !ok {
			g = len(keys)
			gm[string(buf)] = g
			keys = append(keys, i)
			counts = append(counts, 0)
		}
		groupID[i] = g
		counts[g]++
	}

	return &GroupedDataFrame{
		df:      df,
		by:      append([]string(nil), cols...),
		keys:    keys,
		counts:  counts,
		groupID: groupID,
	}
}

// Agg applies the aggregations to each group and returns a new DataFrame.
func (g *GroupedDataFrame) Agg(aggs ...Aggregator) (*DataFrame, error) {
	if g.err != nil {
		return nil, g.err
	}

	keyCols, err := g.buildKeyCols()
	if err != nil {
		return nil, err
	}

	cols := make([]Column, 0, len(keyCols)+len(aggs))
	cols = append(cols, keyCols...)

	for _, a := range aggs {
		src, err := sourceOf(a, g.df)
		if err != nil {
			return nil, err
		}

		acc, err := a.newAccumulator(src)
		if err != nil {
			return nil, err
		}

		acc.resize(len(g.keys))
		acc.add(src, g.groupID)

		c, err := acc.column(a.out)
		if err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}

	return New(cols...)
}

// buildKeyCols builds the key columns, in the same order as g.by.
// Each column has one value per group.
func (g *GroupedDataFrame) buildKeyCols() ([]Column, error) {
	out := make([]Column, len(g.by))
	for k, name := range g.by {
		c, err := g.buildKeyCol(name)
		if err != nil {
			return nil, err
		}
		out[k] = c
	}
	return out, nil
}

// buildKeyCol builds the key column name, with one value per group.
// g.keys holds the first row of each group, in increasing order.
// So the key column is the source column restricted to these rows,
// with its nulls.
func (g *GroupedDataFrame) buildKeyCol(name string) (Column, error) {
	src, err := g.df.GetColumn(name)
	if err != nil {
		return nil, fmt.Errorf("groupby: key column %q not found", name)
	}

	mask := bitmap.New(g.df.nRows)
	for _, row := range g.keys {
		mask.Set(row)
	}

	return src.(internalColumn).slice(mask), nil
}
