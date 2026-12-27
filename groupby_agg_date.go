package gframe

import (
	"fmt"
	"time"
)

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
