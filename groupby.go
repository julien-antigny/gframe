package gframe

import (
	"fmt"
	"time"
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

	switch tc := c.(type) {
	case *StringColumn:
		gm := make(map[string]int, hint)
		for i := range N {
			k := tc.data[i]
			g, ok := gm[k]
			if !ok {
				g = len(keys)
				gm[k] = g
				keys = append(keys, i)
				counts = append(counts, 0)
			}
			groupID[i] = g
			counts[g]++
		}
	case *Int64Column:
		gm := make(map[int64]int, hint)
		for i := range N {
			k := tc.data[i]
			g, ok := gm[k]
			if !ok {
				g = len(keys)
				gm[k] = g
				keys = append(keys, i)
				counts = append(counts, 0)
			}
			groupID[i] = g
			counts[g]++
		}
	case *Float64Column, *Float32Column, *BoolColumn, *DateColumn:
		gm := make(map[string]int, hint)
		for i := range N {
			k := keyOf(c, i)
			g, ok := gm[k]
			if !ok {
				g = len(keys)
				gm[k] = g
				keys = append(keys, i)
				counts = append(counts, 0)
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

// aggUpdateFunc adds row i to the state of group gid.
type aggUpdateFunc = func(gid, i int)

// aggResultFunc builds the result column from the group states.
type aggResultFunc = func() (Column, error)

// aggregator is the internal interface for GroupBy aggregations.
type aggregator interface {
	// stream binds the aggregation to a DataFrame and group state.
	stream(
		df *DataFrame, nGroups int, counts []int,
	) (upd aggUpdateFunc, result aggResultFunc, err error)

	// sourceColumn returns the input column read by the aggregation,
	// or "" if none is required.
	sourceColumn() string
}

// Aggregation describes a grouped aggregation and how it manages its state
// in eager and streaming modes.
type Aggregation[T any] struct {
	col    string
	out    string
	bindFn func(
		srcCol Column, state []T, counts []int,
	) (aggUpdateFunc, aggResultFunc, error)

	// growFn extends state to nGroups with the aggregation's starting value.
	// nil means the zero value of T is a valid starting value.
	growFn func(state []T, nGroups int) []T

	// streamBindFn binds one chunk in streaming mode.
	// nil means bindFn also works in streaming mode.
	streamBindFn func(
		srcCol Column, state []T,
	) (aggUpdateFunc, aggResultFunc, error)
}

func (a Aggregation[T]) stream(
	df *DataFrame, nGroups int, counts []int,
) (aggUpdateFunc, aggResultFunc, error) {
	var srcCol Column

	if a.col != "" {
		c, err := df.GetColumn(a.col)
		if err != nil {
			return nil, nil, fmt.Errorf("agg: unknown column %q", a.col)
		}
		srcCol = c
	}
	state := make([]T, nGroups)
	return a.bindFn(srcCol, state, counts)
}

func (a Aggregation[T]) sourceColumn() string {
	return a.col
}

// Agg applies the aggregations to each group and returns a new DataFrame.
// It reads the rows once for all aggregations.
// It skips this read if the group sizes are enough (e.g. CountAgg).
func (g *GroupedDataFrame) Agg(aggs ...aggregator) (*DataFrame, error) {
	if g.err != nil {
		return nil, g.err
	}

	G := len(g.keys)
	upds := make([]aggUpdateFunc, 0, len(aggs))
	results := make([]aggResultFunc, len(aggs))

	for j, a := range aggs {
		upd, res, err := a.stream(g.df, G, g.counts)
		if err != nil {
			return nil, err
		}
		if upd != nil {
			upds = append(upds, upd)
		}
		results[j] = res
	}

	// Read the rows only if at least one aggregation needs them.
	if len(upds) > 0 {
		for i, gid := range g.groupID {
			for _, upd := range upds {
				upd(gid, i)
			}
		}
	}

	keyCols, err := g.buildKeyCols()
	if err != nil {
		return nil, err
	}

	cols := make([]Column, 0, len(keyCols)+len(aggs))
	cols = append(cols, keyCols...)
	for _, res := range results {
		c, err := res()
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
func (g *GroupedDataFrame) buildKeyCol(name string) (Column, error) {
	src, err := g.df.GetColumn(name)
	if err != nil {
		return nil, fmt.Errorf("groupby: key column %q not found", name)
	}

	n := len(g.keys)

	switch c := src.(type) {
	case *StringColumn:
		data := make([]string, n)
		for i, row := range g.keys {
			data[i] = c.data[row]
		}
		return StringCol(name, data), nil
	case *Int64Column:
		data := make([]int64, n)
		for i, row := range g.keys {
			data[i] = c.data[row]
		}
		return Int64Col(name, data), nil
	case *Float64Column:
		data := make([]float64, n)
		for i, row := range g.keys {
			data[i] = c.data[row]
		}
		return Float64Col(name, data), nil
	case *Float32Column:
		data := make([]float32, n)
		for i, row := range g.keys {
			data[i] = c.data[row]
		}
		return Float32Col(name, data), nil
	case *DateColumn:
		data := make([]time.Time, n)
		for i, row := range g.keys {
			data[i] = c.data[row]
		}
		return DateCol(name, data), nil
	case *BoolColumn:
		data := make([]bool, n)
		for i, row := range g.keys {
			data[i] = c.data[row]
		}
		return BoolCol(name, data), nil
	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		// unreachable: groupBySingle and groupByMulti already reject
		// list columns as group keys.
	}

	panic(fmt.Sprintf("groupby: unsupported key column type %T", src))
}
