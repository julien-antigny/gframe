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

// numAccum holds the running result of one group
// for SumAgg, MinAgg and MaxAgg.
type numAccum struct {
	i        int64
	f        float64
	set      bool // true once the group has a non-null value
	overflow bool // true when an int64 sum went out of range
}

// addInt64 adds v to the int64 sum of a and records any overflow.
func (a *numAccum) addInt64(v int64) {
	s := a.i + v
	if (v > 0 && s < a.i) || (v < 0 && s > a.i) {
		a.overflow = true
	}
	a.i = s
}

// SumAgg returns the sum of col per group. Nulls are skipped.
// An int64 column gives an int64 column, and Agg returns an error
// if a sum goes out of the int64 range.
// A float64 or float32 column gives a float64 column.
// A group with only nulls gives 0.
func SumAgg(col, out string) Aggregation[numAccum] {
	return Aggregation[numAccum]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []numAccum, _ []int,
		) (aggUpdateFunc, aggResultFunc, error) {
			switch c := srcCol.(type) {
			case *Int64Column:
				var upd aggUpdateFunc
				if c.hasNulls {
					upd = func(gid, i int) {
						if !c.valid.IsSet(i) {
							return
						}
						state[gid].addInt64(c.data[i])
					}
				} else {
					upd = func(gid, i int) {
						state[gid].addInt64(c.data[i])
					}
				}

				return upd, int64SumResult(out, c.name, state), nil
			case *Float64Column:
				var upd aggUpdateFunc
				if c.hasNulls {
					upd = func(gid, i int) {
						if !c.valid.IsSet(i) {
							return
						}
						state[gid].f += c.data[i]
					}
				} else {
					upd = func(gid, i int) { state[gid].f += c.data[i] }
				}

				return upd, floatSumResult(out, state), nil
			case *Float32Column:
				var upd aggUpdateFunc
				if c.hasNulls {
					upd = func(gid, i int) {
						if !c.valid.IsSet(i) {
							return
						}
						state[gid].f += float64(c.data[i])
					}
				} else {
					upd = func(gid, i int) {
						state[gid].f += float64(c.data[i])
					}
				}

				return upd, floatSumResult(out, state), nil
			case *StringColumn, *BoolColumn, *DateColumn,
				*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
				*ListStringColumn, *ListBoolColumn, *ListDateColumn:
			}

			return nil, nil, fmt.Errorf(
				"sum: unsupported type for %q", srcCol.Name(),
			)
		},
	}
}

// int64SumResult returns the function that builds the int64 result
// of SumAgg. It fails if a sum went out of the int64 range.
func int64SumResult(
	out, col string, state []numAccum,
) aggResultFunc {
	return func() (Column, error) {
		data := make([]int64, len(state))
		for g, a := range state {
			if a.overflow {
				return nil, fmt.Errorf(
					"sum: int64 overflow in column %q", col,
				)
			}
			data[g] = a.i
		}

		return Int64Col(out, data), nil
	}
}

// floatSumResult returns the function that builds the float64 result
// of SumAgg.
func floatSumResult(out string, state []numAccum) aggResultFunc {
	return func() (Column, error) {
		data := make([]float64, len(state))
		for g, a := range state {
			data[g] = a.f
		}

		return Float64Col(out, data), nil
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
		) (aggUpdateFunc, aggResultFunc, error) {
			var upd aggUpdateFunc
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
// Nulls and NaN values are skipped.
// Eager and streaming modes both use it.
func minUpd(
	srcCol Column, state []numAccum,
) (aggUpdateFunc, error) {
	switch c := srcCol.(type) {
	case *Int64Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				a := &state[gid]
				if v := c.data[i]; !a.set || v < a.i {
					a.i, a.set = v, true
				}
			}, nil
		}

		return func(gid, i int) {
			a := &state[gid]
			if v := c.data[i]; !a.set || v < a.i {
				a.i, a.set = v, true
			}
		}, nil
	case *Float64Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				a := &state[gid]
				v := c.data[i]
				if !math.IsNaN(v) && (!a.set || v < a.f) {
					a.f, a.set = v, true
				}
			}, nil
		}

		return func(gid, i int) {
			a := &state[gid]
			v := c.data[i]
			if !math.IsNaN(v) && (!a.set || v < a.f) {
				a.f, a.set = v, true
			}
		}, nil
	case *Float32Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				a := &state[gid]
				v := float64(c.data[i])
				if !math.IsNaN(v) && (!a.set || v < a.f) {
					a.f, a.set = v, true
				}
			}, nil
		}

		return func(gid, i int) {
			a := &state[gid]
			v := float64(c.data[i])
			if !math.IsNaN(v) && (!a.set || v < a.f) {
				a.f, a.set = v, true
			}
		}, nil
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
	}

	return nil, fmt.Errorf("min: unsupported type for %q", srcCol.Name())
}

// maxUpd returns the function that updates the maximum for each row.
// It works like minUpd.
func maxUpd(
	srcCol Column, state []numAccum,
) (aggUpdateFunc, error) {
	switch c := srcCol.(type) {
	case *Int64Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				a := &state[gid]
				if v := c.data[i]; !a.set || v > a.i {
					a.i, a.set = v, true
				}
			}, nil
		}

		return func(gid, i int) {
			a := &state[gid]
			if v := c.data[i]; !a.set || v > a.i {
				a.i, a.set = v, true
			}
		}, nil
	case *Float64Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				a := &state[gid]
				v := c.data[i]
				if !math.IsNaN(v) && (!a.set || v > a.f) {
					a.f, a.set = v, true
				}
			}, nil
		}

		return func(gid, i int) {
			a := &state[gid]
			v := c.data[i]
			if !math.IsNaN(v) && (!a.set || v > a.f) {
				a.f, a.set = v, true
			}
		}, nil
	case *Float32Column:
		if c.hasNulls {
			return func(gid, i int) {
				if !c.valid.IsSet(i) {
					return
				}
				a := &state[gid]
				v := float64(c.data[i])
				if !math.IsNaN(v) && (!a.set || v > a.f) {
					a.f, a.set = v, true
				}
			}, nil
		}

		return func(gid, i int) {
			a := &state[gid]
			v := float64(c.data[i])
			if !math.IsNaN(v) && (!a.set || v > a.f) {
				a.f, a.set = v, true
			}
		}, nil
	case *StringColumn, *BoolColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
	}

	return nil, fmt.Errorf("max: unsupported type for %q", srcCol.Name())
}

// minMaxResult returns the function that builds the result of MinAgg
// or MaxAgg. The result has the type of srcCol.
// A group with only nulls gives null.
func minMaxResult(
	out string, srcCol Column, state []numAccum,
) aggResultFunc {
	return func() (Column, error) {
		valid := make([]bool, len(state))
		for g, a := range state {
			valid[g] = a.set
		}

		switch srcCol.(type) {
		case *Int64Column:
			data := make([]int64, len(state))
			for g, a := range state {
				data[g] = a.i
			}

			return Int64ColNullable(out, data, valid)
		case *Float32Column:
			data := make([]float32, len(state))
			for g, a := range state {
				data[g] = float32(a.f)
			}

			return Float32ColNullable(out, data, valid)
		default:
			data := make([]float64, len(state))
			for g, a := range state {
				data[g] = a.f
			}

			return Float64ColNullable(out, data, valid)
		}
	}
}

// MinAgg returns the minimum of col per group. Nulls and NaN are skipped.
// The result has the type of col: int64, float64 or float32.
// A group with only nulls gives null.
func MinAgg(col, out string) Aggregation[numAccum] {
	return Aggregation[numAccum]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []numAccum, _ []int,
		) (aggUpdateFunc, aggResultFunc, error) {
			upd, err := minUpd(srcCol, state)
			if err != nil {
				return nil, nil, err
			}

			return upd, minMaxResult(out, srcCol, state), nil
		},
	}
}

// MaxAgg returns the maximum of col per group. Nulls and NaN are skipped.
// The result has the type of col: int64, float64 or float32.
// A group with only nulls gives null.
func MaxAgg(col, out string) Aggregation[numAccum] {
	return Aggregation[numAccum]{
		col: col,
		out: out,
		bindFn: func(
			srcCol Column, state []numAccum, _ []int,
		) (aggUpdateFunc, aggResultFunc, error) {
			upd, err := maxUpd(srcCol, state)
			if err != nil {
				return nil, nil, err
			}

			return upd, minMaxResult(out, srcCol, state), nil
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
		) (aggUpdateFunc, aggResultFunc, error) {
			for g, c := range counts {
				state[g] = float64(c)
			}
			return nil, func() (Column, error) {
				return Float64Col(out, state), nil
			}, nil
		},
		streamBindFn: func(
			_ Column, state []float64,
		) (aggUpdateFunc, aggResultFunc, error) {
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
		) (aggUpdateFunc, aggResultFunc, error) {
			c, ok := srcCol.(*DateColumn)
			if !ok {
				return nil, nil, fmt.Errorf(
					"min_date: expected DateColumn, got %T", srcCol,
				)
			}
			var upd aggUpdateFunc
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
) (aggUpdateFunc, error) {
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
	result := func(state []map[string]struct{}) aggResultFunc {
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
		) (aggUpdateFunc, aggResultFunc, error) {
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
		) (aggUpdateFunc, aggResultFunc, error) {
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
		) (aggUpdateFunc, aggResultFunc, error) {
			c, ok := srcCol.(*DateColumn)
			if !ok {
				return nil, nil, fmt.Errorf(
					"max_date: expected DateColumn, got %T", srcCol,
				)
			}
			var upd aggUpdateFunc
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
