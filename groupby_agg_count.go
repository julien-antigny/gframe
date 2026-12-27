package gframe

import (
	"fmt"
)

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
