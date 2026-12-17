package parquet

import (
	"cmp"
	"time"

	"github.com/julien-antigny/gframe/lazy"
	"github.com/julien-antigny/gframe/parquet/internal"

	pq "github.com/parquet-go/parquet-go"
)

// rowGroupSkippable reports whether a row group has no row within the ranges.
// It uses the min/max values of the page index.
// If they are missing or not comparable, the row group is not skipped.
func rowGroupSkippable(
	rg pq.RowGroup, leaves []leafMeta, ranges map[string]lazy.Range,
) bool {
	if len(ranges) == 0 {
		return false
	}

	chunks := rg.ColumnChunks()
	for ci, leaf := range leaves {
		if leaf.dt == internal.DtSkip || ci >= len(chunks) {
			continue
		}

		r, ok := ranges[leaf.name]
		if !ok {
			continue
		}

		if columnDisjoint(chunks[ci], leaf, r) {
			return true
		}
	}
	return false
}

// columnDisjoint reports whether no value of chunk can be within r,
// according to its page index.
func columnDisjoint(chunk pq.ColumnChunk, leaf leafMeta, r lazy.Range) bool {
	idx, err := chunk.ColumnIndex()
	if err != nil {
		return false
	}

	switch leaf.dt {
	case internal.DtInt64:
		lo, hi, ok := orderedBounds(
			idx, func(v pq.Value) int64 { return v.Int64() },
		)
		return ok && disjoint(lo, hi, r, toInt64, cmp.Compare[int64])

	case internal.DtFloat64:
		lo, hi, ok := orderedBounds(
			idx, func(v pq.Value) float64 { return v.Double() },
		)
		return ok && disjoint(lo, hi, r, toFloat64, cmp.Compare[float64])

	case internal.DtString:
		lo, hi, ok := orderedBounds(
			idx, func(v pq.Value) string { return string(v.ByteArray()) },
		)
		return ok && disjoint(lo, hi, r, toString, cmp.Compare[string])

	case internal.DtDate:
		lo, hi, ok := dateBounds(idx, leaf.tsUnit)
		return ok && disjoint(lo, hi, r, toTime, time.Time.Compare)

	default:
		return false
	}
}

// orderedBounds returns the min and max of a chunk from its page index.
// It ignores pages that contain only nulls.
// ok is false if there is no usable page.
func orderedBounds[T cmp.Ordered](
	idx pq.ColumnIndex, decode func(pq.Value) T,
) (lo, hi T, ok bool) {
	for i := 0; i < idx.NumPages(); i++ {
		if idx.NullPage(i) {
			continue
		}

		pmin, pmax := decode(idx.MinValue(i)), decode(idx.MaxValue(i))
		if !ok {
			lo, hi, ok = pmin, pmax, true
			continue
		}
		lo, hi = min(lo, pmin), max(hi, pmax)
	}
	return
}

// dateBounds is orderedBounds for TIMESTAMP columns.
// It is separate because time.Time does not satisfy cmp.Ordered.
func dateBounds(
	idx pq.ColumnIndex, tsUnit timestampUnit,
) (lo, hi time.Time, ok bool) {
	for i := 0; i < idx.NumPages(); i++ {
		if idx.NullPage(i) {
			continue
		}

		pmin := decodeDate(idx.MinValue(i), tsUnit)
		pmax := decodeDate(idx.MaxValue(i), tsUnit)
		if !ok {
			lo, hi, ok = pmin, pmax, true
			continue
		}
		if pmin.Before(lo) {
			lo = pmin
		}
		if pmax.After(hi) {
			hi = pmax
		}
	}
	return
}

// disjoint reports whether the chunk bounds do not overlap r.
// It ignores bounds that are missing or not comparable.
// cmpFn returns a negative number for less, 0 for equal, positive for greater.
func disjoint[T any](
	chunkLow, chunkHigh T, r lazy.Range,
	coerce func(any) (T, bool), cmpFn func(a, b T) int,
) bool {
	if low, ok := coerce(r.Low); ok {
		c := cmpFn(chunkHigh, low)
		if c < 0 || (c == 0 && !r.LowIncl) {
			return true
		}
	}
	if high, ok := coerce(r.High); ok {
		c := cmpFn(chunkLow, high)
		if c > 0 || (c == 0 && !r.HighIncl) {
			return true
		}
	}
	return false
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	default:
		return 0, false
	}
}

func toFloat64(v any) (float64, bool) {
	f, ok := v.(float64)
	return f, ok
}

func toString(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

func toTime(v any) (time.Time, bool) {
	t, ok := v.(time.Time)
	return t, ok
}
