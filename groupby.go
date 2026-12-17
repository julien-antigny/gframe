package gframe

import (
	"fmt"
	"math"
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
		return &GroupedDataFrame{err: fmt.Errorf("groupby: no columns given")}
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

// aggregator is the internal interface for GroupBy aggregations.
type aggregator interface {
	// stream binds the aggregation to a DataFrame and group state.
	stream(
		df *DataFrame, nGroups int, counts []int,
	) (upd func(gid, i int), result func() (Column, error), err error)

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
	) (func(gid, i int), func() (Column, error), error)

	// growFn extends state to nGroups with the aggregation's starting value.
	// nil means the zero value of T is a valid starting value.
	growFn func(state []T, nGroups int) []T

	// streamBindFn binds one chunk in streaming mode.
	// nil means bindFn also works in streaming mode.
	streamBindFn func(
		srcCol Column, state []T,
	) (func(gid, i int), func() (Column, error), error)
}

func (a Aggregation[T]) stream(
	df *DataFrame, nGroups int, counts []int,
) (func(gid, i int), func() (Column, error), error) {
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
	upds := make([]func(gid, i int), 0, len(aggs))
	results := make([]func() (Column, error), len(aggs))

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

// SumAgg returns the sum of col as a float64 column.
func SumAgg(col, out string) Aggregation[float64] {
	return Aggregation[float64]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []float64, _ []int,
		) (func(gid, i int), func() (Column, error), error) {
			var upd func(gid, i int)
			switch c := srcCol.(type) {
			case *Int64Column:
				if c.hasNulls {
					upd = func(gid, i int) {
						if !c.valid.IsSet(i) {
							return
						}
						state[gid] += float64(c.data[i])
					}
				} else {
					upd = func(gid, i int) {
						state[gid] += float64(c.data[i])
					}
				}
			case *Float64Column:
				if c.hasNulls {
					upd = func(gid, i int) {
						if !c.valid.IsSet(i) {
							return
						}
						state[gid] += c.data[i]
					}
				} else {
					upd = func(gid, i int) { state[gid] += c.data[i] }
				}
			case *Float32Column:
				if c.hasNulls {
					upd = func(gid, i int) {
						if !c.valid.IsSet(i) {
							return
						}
						state[gid] += float64(c.data[i])
					}
				} else {
					upd = func(gid, i int) {
						state[gid] += float64(c.data[i])
					}
				}
			case *StringColumn, *BoolColumn, *DateColumn,
				*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
				*ListStringColumn, *ListBoolColumn, *ListDateColumn:
				return nil, nil, fmt.Errorf(
					"sum: unsupported type for %q", srcCol.Name(),
				)
			}
			return upd, func() (Column, error) {
				return Float64Col(out, state), nil
			}, nil
		},
	}
}

// meanAccum holds the sum and count used to compute a mean.
type meanAccum struct {
	sum, n float64
}

// MeanAgg returns the mean of col as a float64 column.
// Nulls are skipped.
// It returns an error if a group has only nulls.
func MeanAgg(col, out string) Aggregation[meanAccum] {
	return Aggregation[meanAccum]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []meanAccum, _ []int,
		) (func(gid, i int), func() (Column, error), error) {
			var upd func(gid, i int)
			switch c := srcCol.(type) {
			case *Int64Column:
				if c.hasNulls {
					upd = func(gid, i int) {
						if !c.valid.IsSet(i) {
							return
						}
						state[gid].sum += float64(c.data[i])
						state[gid].n++
					}
				} else {
					upd = func(gid, i int) {
						state[gid].sum += float64(c.data[i])
						state[gid].n++
					}
				}
			case *Float64Column:
				if c.hasNulls {
					upd = func(gid, i int) {
						if !c.valid.IsSet(i) {
							return
						}
						state[gid].sum += c.data[i]
						state[gid].n++
					}
				} else {
					upd = func(gid, i int) {
						state[gid].sum += c.data[i]
						state[gid].n++
					}
				}
			case *Float32Column:
				if c.hasNulls {
					upd = func(gid, i int) {
						if !c.valid.IsSet(i) {
							return
						}
						state[gid].sum += float64(c.data[i])
						state[gid].n++
					}
				} else {
					upd = func(gid, i int) {
						state[gid].sum += float64(c.data[i])
						state[gid].n++
					}
				}
			case *StringColumn, *BoolColumn, *DateColumn,
				*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
				*ListStringColumn, *ListBoolColumn, *ListDateColumn:
				return nil, nil, fmt.Errorf(
					"mean: unsupported type for %q", srcCol.Name(),
				)
			}
			result := func() (Column, error) {
				data := make([]float64, len(state))
				for i, a := range state {
					if a.n == 0 {
						return nil, fmt.Errorf(
							"mean: no non-null values in group %d", i,
						)
					}
					data[i] = a.sum / a.n
				}
				return Float64Col(out, data), nil
			}
			return upd, result, nil
		},
	}
}

// minUpd returns the function that updates the minimum for each row.
// Every slot of state must already hold +Inf or a current minimum.
// Eager and streaming modes both use it.
func minUpd(
	srcCol Column, state []float64,
) (func(gid, i int), error) {
	switch c := srcCol.(type) {
	case *Int64Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				if v := float64(c.data[i]); v < state[gid] {
					state[gid] = v
				}
			}, nil
		}
		return func(gid, i int) {
			if v := float64(c.data[i]); v < state[gid] {
				state[gid] = v
			}
		}, nil
	case *Float64Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				if c.data[i] < state[gid] {
					state[gid] = c.data[i]
				}
			}, nil
		}
		return func(gid, i int) {
			if c.data[i] < state[gid] {
				state[gid] = c.data[i]
			}
		}, nil
	case *Float32Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				if v := float64(c.data[i]); v < state[gid] {
					state[gid] = v
				}
			}, nil
		}
		return func(gid, i int) {
			if v := float64(c.data[i]); v < state[gid] {
				state[gid] = v
			}
		}, nil
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("min: unsupported type for %q", srcCol.Name())
	}
	return nil, fmt.Errorf("min: unsupported type for %q", srcCol.Name())
}

// MinAgg returns the minimum value of col as a float64 column. Nulls are skipped.
func MinAgg(col, out string) Aggregation[float64] {
	result := func(state []float64) func() (Column, error) {
		return func() (Column, error) { return Float64Col(out, state), nil }
	}
	return Aggregation[float64]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []float64, _ []int,
		) (func(gid, i int), func() (Column, error), error) {
			for i := range state {
				state[i] = math.Inf(1)
			}
			upd, err := minUpd(srcCol, state)
			if err != nil {
				return nil, nil, err
			}
			return upd, result(state), nil
		},
		// New groups start at +Inf. Existing groups keep the minimum
		// found in earlier chunks.
		growFn: func(state []float64, nGroups int) []float64 {
			old := len(state)
			state = defaultGrow(state, nGroups)
			for i := old; i < len(state); i++ {
				state[i] = math.Inf(1)
			}
			return state
		},
		streamBindFn: func(
			srcCol Column, state []float64,
		) (func(gid, i int), func() (Column, error), error) {
			upd, err := minUpd(srcCol, state)
			if err != nil {
				return nil, nil, err
			}
			return upd, result(state), nil
		},
	}
}

// maxUpd returns the function that updates the maximum for each row.
// It works like minUpd.
func maxUpd(
	srcCol Column, state []float64,
) (func(gid, i int), error) {
	switch c := srcCol.(type) {
	case *Int64Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				if v := float64(c.data[i]); v > state[gid] {
					state[gid] = v
				}
			}, nil
		}
		return func(gid, i int) {
			if v := float64(c.data[i]); v > state[gid] {
				state[gid] = v
			}
		}, nil
	case *Float64Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				if c.data[i] > state[gid] {
					state[gid] = c.data[i]
				}
			}, nil
		}
		return func(gid, i int) {
			if c.data[i] > state[gid] {
				state[gid] = c.data[i]
			}
		}, nil
	case *Float32Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				if v := float64(c.data[i]); v > state[gid] {
					state[gid] = v
				}
			}, nil
		}
		return func(gid, i int) {
			if v := float64(c.data[i]); v > state[gid] {
				state[gid] = v
			}
		}, nil
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("max: unsupported type for %q", srcCol.Name())
	}
	return nil, fmt.Errorf("max: unsupported type for %q", srcCol.Name())
}

// MaxAgg returns the maximum value of col as a float64 column. Nulls are skipped.
func MaxAgg(col, out string) Aggregation[float64] {
	result := func(state []float64) func() (Column, error) {
		return func() (Column, error) { return Float64Col(out, state), nil }
	}
	return Aggregation[float64]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []float64, _ []int,
		) (func(gid, i int), func() (Column, error), error) {
			for i := range state {
				state[i] = math.Inf(-1)
			}
			upd, err := maxUpd(srcCol, state)
			if err != nil {
				return nil, nil, err
			}
			return upd, result(state), nil
		},
		growFn: func(state []float64, nGroups int) []float64 {
			old := len(state)
			state = defaultGrow(state, nGroups)
			for i := old; i < len(state); i++ {
				state[i] = math.Inf(-1)
			}
			return state
		},
		streamBindFn: func(
			srcCol Column, state []float64,
		) (func(gid, i int), func() (Column, error), error) {
			upd, err := maxUpd(srcCol, state)
			if err != nil {
				return nil, nil, err
			}
			return upd, result(state), nil
		},
	}
}

// CountAgg returns the number of rows per group.
// In eager mode, it copies the precomputed group sizes.
// In streaming mode, group sizes are not known until the last chunk,
// so it counts row by row.
func CountAgg(out string) Aggregation[float64] {
	return Aggregation[float64]{
		out: out,
		bindFn: func(
			_ Column, state []float64, counts []int,
		) (func(gid, i int), func() (Column, error), error) {
			for g, c := range counts {
				state[g] = float64(c)
			}
			return nil, func() (Column, error) {
				return Float64Col(out, state), nil
			}, nil
		},
		streamBindFn: func(
			_ Column, state []float64,
		) (func(gid, i int), func() (Column, error), error) {
			upd := func(gid, i int) { state[gid]++ }
			return upd, func() (Column, error) {
				return Float64Col(out, state), nil
			}, nil
		},
	}
}

// MinDateAgg returns the earliest date per group. Nulls are skipped.
// If a group has only nulls, the result is null.
func MinDateAgg(col, out string) Aggregation[time.Time] {
	return Aggregation[time.Time]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []time.Time, _ []int,
		) (func(gid, i int), func() (Column, error), error) {
			c, ok := srcCol.(*DateColumn)
			if !ok {
				return nil, nil, fmt.Errorf(
					"min_date: expected DateColumn, got %T", srcCol,
				)
			}
			var upd func(gid, i int)
			if c.hasNulls {
				upd = func(gid, i int) {
					if !c.valid.IsSet(i) {
						return
					}
					t := c.data[i]
					if state[gid].IsZero() || t.Before(state[gid]) {
						state[gid] = t
					}
				}
			} else {
				upd = func(gid, i int) {
					t := c.data[i]
					if state[gid].IsZero() || t.Before(state[gid]) {
						state[gid] = t
					}
				}
			}
			result := func() (Column, error) {
				valid := make([]bool, len(state))
				for i, t := range state {
					valid[i] = !t.IsZero()
				}
				return Must(DateColNullable(out, state, valid)), nil
			}
			return upd, result, nil
		},
	}
}

// nUniqueUpd returns the function that records the distinct values of each group.
// Every slot of state must already hold a map.
// Eager and streaming modes both use it.
func nUniqueUpd(
	srcCol Column, state []map[string]struct{},
) (func(gid, i int), error) {
	switch c := srcCol.(type) {
	case *StringColumn:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				state[gid][c.data[i]] = struct{}{}
			}, nil
		}
		return func(gid, i int) {
			state[gid][c.data[i]] = struct{}{}
		}, nil
	case *Int64Column:
		// Store the raw int64 bytes in a string to avoid strconv.
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				state[gid][keyOf(c, i)] = struct{}{}
			}, nil
		}
		return func(gid, i int) {
			state[gid][keyOf(c, i)] = struct{}{}
		}, nil
	case *Float64Column, *Float32Column, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf(
			"n_unique: unsupported type for %q", srcCol.Name(),
		)
	}
	return nil, fmt.Errorf(
		"n_unique: unsupported type for %q", srcCol.Name(),
	)
}

// NUniqueAgg returns the number of distinct non-null values of col per group.
// The result is a float64 column, like CountAgg.
// It supports string and int64 columns.
func NUniqueAgg(col, out string) Aggregation[map[string]struct{}] {
	result := func(state []map[string]struct{}) func() (Column, error) {
		return func() (Column, error) {
			data := make([]float64, len(state))
			for i, m := range state {
				data[i] = float64(len(m))
			}
			return Float64Col(out, data), nil
		}
	}
	return Aggregation[map[string]struct{}]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []map[string]struct{}, counts []int,
		) (func(gid, i int), func() (Column, error), error) {
			// Create one map per group, sized by the group's row count.
			for g, c := range counts {
				state[g] = make(map[string]struct{}, c)
			}
			upd, err := nUniqueUpd(srcCol, state)
			if err != nil {
				return nil, nil, err
			}
			return upd, result(state), nil
		},
		// Create maps only for new groups. Existing groups keep the values
		// found in earlier chunks.
		growFn: func(
			state []map[string]struct{}, nGroups int,
		) []map[string]struct{} {
			old := len(state)
			state = defaultGrow(state, nGroups)
			for i := old; i < len(state); i++ {
				state[i] = make(map[string]struct{})
			}
			return state
		},
		streamBindFn: func(
			srcCol Column, state []map[string]struct{},
		) (func(gid, i int), func() (Column, error), error) {
			upd, err := nUniqueUpd(srcCol, state)
			if err != nil {
				return nil, nil, err
			}
			return upd, result(state), nil
		},
	}
}

// MaxDateAgg returns the latest date per group. Nulls are skipped.
// If a group has only nulls, the result is null.
func MaxDateAgg(col, out string) Aggregation[time.Time] {
	return Aggregation[time.Time]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []time.Time, _ []int,
		) (func(gid, i int), func() (Column, error), error) {
			c, ok := srcCol.(*DateColumn)
			if !ok {
				return nil, nil, fmt.Errorf(
					"max_date: expected DateColumn, got %T", srcCol,
				)
			}
			var upd func(gid, i int)
			if c.hasNulls {
				upd = func(gid, i int) {
					if !c.valid.IsSet(i) {
						return
					}
					t := c.data[i]
					if state[gid].IsZero() || t.After(state[gid]) {
						state[gid] = t
					}
				}
			} else {
				upd = func(gid, i int) {
					t := c.data[i]
					if state[gid].IsZero() || t.After(state[gid]) {
						state[gid] = t
					}
				}
			}
			result := func() (Column, error) {
				valid := make([]bool, len(state))
				for i, t := range state {
					valid[i] = !t.IsZero()
				}
				return Must(DateColNullable(out, state, valid)), nil
			}
			return upd, result, nil
		},
	}
}
