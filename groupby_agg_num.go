package gframe

import (
	"fmt"
	"math"
)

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
