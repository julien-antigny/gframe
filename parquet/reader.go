// Package parquet reads and writes gframe DataFrames as Parquet files.
// It can read from a file path or any [io.ReaderAt],
// with an optional row limit for large files.
//
// Supported column types: STRING, INT64, DOUBLE, FLOAT, BOOLEAN, TIMESTAMP.
// Nested columns are skipped.
package parquet

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/lazy"
	"github.com/julien-antigny/gframe/parquet/internal"

	pq "github.com/parquet-go/parquet-go"
)

// timestampUnit is the precision of a Parquet TIMESTAMP column.
type timestampUnit uint8

const (
	tsUnitMicros timestampUnit = iota
	tsUnitMillis
	tsUnitNanos
)

type leafMeta struct {
	name   string
	dt     internal.Dtype
	tsUnit timestampUnit
}

// Read reads at most limit rows of the Parquet file at path.
//
// Example:
//
//	df, err := parquet.Read("data.parquet", 3_000_000)
func Read(path string, limit int) (*gframe.DataFrame, error) {
	return ReadColumns(path, limit)
}

// ReadColumns is like Read but only reads the given columns.
// Other columns are not read from disk.
// If columns is empty, it reads all columns.
//
// Example:
//
//	df, err := parquet.ReadColumns(
//		"data.parquet", 1_000_000, "id", "kind", "created_at",
//	)
func ReadColumns(
	path string, limit int, columns ...string,
) (*gframe.DataFrame, error) {
	return readColumns(path, limit, nil, columns...)
}

// wantSet converts columns to a set.
// nil stays nil and means all columns. An empty slice means no columns.
func wantSet(columns []string) map[string]struct{} {
	if columns == nil {
		return nil
	}
	want := make(map[string]struct{}, len(columns))
	for _, c := range columns {
		want[c] = struct{}{}
	}
	return want
}

// readColumns implements ReadColumns.
// It can use ranges to skip row groups that have no matching row.
func readColumns(
	path string, limit int, ranges map[string]lazy.Range, columns ...string,
) (*gframe.DataFrame, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	// The file is only read, so a Close error cannot lose data.
	defer func() { _ = f.Close() }()

	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}

	pf, err := pq.OpenFile(f, stat.Size())
	if err != nil {
		return nil, err
	}

	return fromFile(pf, limit, wantSet(columns), ranges)
}

// ReadFrom reads at most limit rows of a Parquet file from r.
// size is the total size of the file in bytes.
//
// Example:
//
//	f, _ := os.Open("data.parquet")
//	stat, _ := f.Stat()
//	df, err := parquet.ReadFrom(f, stat.Size(), 1_000_000)
func ReadFrom(
	r io.ReaderAt, size int64, limit int,
) (*gframe.DataFrame, error) {
	pf, err := pq.OpenFile(r, size)
	if err != nil {
		return nil, err
	}
	return fromFile(pf, limit, nil, nil)
}

func buildLeafMeta(fields []pq.Field, nested bool) []leafMeta {
	out := []leafMeta{}
	for _, f := range fields {
		children := f.Fields()
		if len(children) == 0 {
			if nested {
				out = append(out, leafMeta{dt: internal.DtSkip})
			} else {
				out = append(out, leafMeta{
					name:   f.Name(),
					dt:     internal.DetectType(f),
					tsUnit: timestampUnitOf(f),
				})
			}
		} else {
			out = append(out, buildLeafMeta(children, true)...)
		}
	}
	return out
}

// timestampUnitOf returns the precision of a TIMESTAMP column:
// milliseconds, microseconds or nanoseconds.
// It returns tsUnitMicros if the field has no timestamp logical type.
func timestampUnitOf(f pq.Field) timestampUnit {
	lt := f.Type().LogicalType()
	if lt == nil || lt.Timestamp == nil {
		return tsUnitMicros
	}
	switch {
	case lt.Timestamp.Unit.Millis != nil:
		return tsUnitMillis
	case lt.Timestamp.Unit.Nanos != nil:
		return tsUnitNanos
	default:
		return tsUnitMicros
	}
}

// decodeDate converts a raw TIMESTAMP value to a time.Time,
// using the precision of the column.
func decodeDate(v pq.Value, tsUnit timestampUnit) time.Time {
	switch tsUnit {
	case tsUnitNanos:
		return time.Unix(0, v.Int64()).UTC()
	case tsUnitMillis:
		return time.UnixMilli(v.Int64()).UTC()
	default:
		return time.UnixMicro(v.Int64()).UTC()
	}
}

// stringInternMaxSize is the maximum number of distinct strings to cache
// per column. Above it, caching stops (e.g. for UUID columns).
const stringInternMaxSize = 512

// stringIntern reuses equal strings within a column to save memory.
// It has a fast path for consecutive repeats.
// It stops caching after stringInternMaxSize distinct values.
type stringIntern struct {
	m       map[string]string
	last    string
	hasLast bool
}

func newStringIntern() *stringIntern {
	return &stringIntern{m: make(map[string]string)}
}

func (s *stringIntern) get(b []byte) string {
	if s.m == nil {
		return string(b) // interning disabled for this column
	}

	if s.hasLast && string(b) == s.last {
		return s.last
	}

	if v, ok := s.m[string(b)]; ok { // compiler elides the allocation on lookup
		s.last, s.hasLast = v, true
		return v
	}

	if len(s.m) >= stringInternMaxSize {
		s.m = nil // too many unique values, stop interning
		s.hasLast = false
		return string(b)
	}

	k := string(b)
	s.m[k] = k
	s.last, s.hasLast = k, true
	return k
}

type colBuf struct {
	strs     []string
	ints     []int64
	floats   []float64
	floats32 []float32
	bools    []bool
	dates    []time.Time
	valid    []bool        // nil until the first null, then one entry per row
	rows     int           // capacity in rows, the size of valid
	count    int           // rows appended so far, i.e. the next index into valid
	intern   *stringIntern // non-nil for string columns
}

// setNull marks the current row as null.
// It creates valid at the first null, with every earlier row valid.
func (b *colBuf) setNull() {
	if b.valid == nil {
		b.valid = make([]bool, b.rows)
		for i := range b.valid {
			b.valid[i] = true
		}
	}
	b.valid[b.count] = false
}

// allocBufs creates one colBuf per leaf, with capacity for n rows.
// Leaves marked internal.DtSkip get an empty colBuf that is never used.
func allocBufs(leaves []leafMeta, n int) []colBuf {
	bufs := make([]colBuf, len(leaves))
	for i, leaf := range leaves {
		if leaf.dt == internal.DtSkip {
			continue
		}
		bufs[i].rows = n
		switch leaf.dt {
		case internal.DtString:
			bufs[i].strs = make([]string, 0, n)
			bufs[i].intern = newStringIntern()
		case internal.DtInt64:
			bufs[i].ints = make([]int64, 0, n)
		case internal.DtFloat64:
			bufs[i].floats = make([]float64, 0, n)
		case internal.DtFloat32:
			bufs[i].floats32 = make([]float32, 0, n)
		case internal.DtBool:
			bufs[i].bools = make([]bool, 0, n)
		case internal.DtDate:
			bufs[i].dates = make([]time.Time, 0, n)
		}
	}
	return bufs
}

// readRowGroup reads toRead rows into one buffer per column.
// It reads the columns of large row groups in parallel, with a limited
// number of workers. Small row groups are read sequentially.
//
// Each worker has its own buffer, so no lock is needed.
// If several columns fail, it returns the error of the first one in leaf order.
func readRowGroup(
	rg pq.RowGroup, leaves []leafMeta, bufs []colBuf, toRead int,
) error {
	chunks := rg.ColumnChunks()

	if toRead < parallelColumnReadThreshold {
		for ci, leaf := range leaves {
			if leaf.dt == internal.DtSkip || ci >= len(chunks) {
				continue
			}
			if err := readColumnChunk(
				chunks[ci], leaf, &bufs[ci], toRead,
			); err != nil {
				return err
			}
		}
		return nil
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, columnWorkerLimit(len(leaves)))
	errs := make([]error, len(leaves))

	for ci, leaf := range leaves {
		if leaf.dt == internal.DtSkip || ci >= len(chunks) {
			continue
		}

		sem <- struct{}{}
		wg.Add(1)
		go func(ci int, leaf leafMeta) {
			defer wg.Done()
			defer func() { <-sem }()
			errs[ci] = readColumnChunk(chunks[ci], leaf, &bufs[ci], toRead)
		}(ci, leaf)
	}

	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// parallelColumnReadThreshold is the minimum number of rows needed to read
// columns in parallel. It matches the batch size of readColumnChunk.
const parallelColumnReadThreshold = 1024

func columnWorkerLimit(nCols int) int {
	return min(nCols, runtime.GOMAXPROCS(0))
}

// readColumnChunk reads exactly toRead rows from chunk and appends them to buf.
// It only changes buf and local state, so columns can be read in parallel
// without locks.
func readColumnChunk(
	chunk pq.ColumnChunk, leaf leafMeta, buf *colBuf, toRead int,
) error {
	vals := make([]pq.Value, 1024)

	pages := chunk.Pages()
	read := 0
	for read < toRead {
		page, err := pages.ReadPage()
		if err != nil {
			if err != io.EOF {
				_ = pages.Close() // the read error matters more
				return fmt.Errorf(
					"parquet: reading page for column %q: %w",
					leaf.name, err,
				)
			}
			break
		}

		vr := page.Values()
		for read < toRead {
			batch := min(toRead-read, len(vals))

			nn, err := vr.ReadValues(vals[:batch])
			if nn == 0 && err != nil {
				if err != io.EOF {
					_ = pages.Close() // the read error matters more
					return fmt.Errorf(
						"parquet: reading values for column %q: %w",
						leaf.name, err,
					)
				}
				break
			}

			for _, v := range vals[:nn] {
				isNull := v.IsNull()
				if isNull {
					buf.setNull()
				}

				switch leaf.dt {
				case internal.DtString:
					if isNull {
						buf.strs = append(buf.strs, "")
					} else {
						buf.strs = append(
							buf.strs, buf.intern.get(v.ByteArray()),
						)
					}

				case internal.DtInt64:
					if isNull {
						buf.ints = append(buf.ints, 0)
					} else {
						buf.ints = append(buf.ints, v.Int64())
					}

				case internal.DtFloat64:
					if isNull {
						buf.floats = append(buf.floats, 0)
					} else {
						buf.floats = append(buf.floats, v.Double())
					}

				case internal.DtFloat32:
					if isNull {
						buf.floats32 = append(buf.floats32, 0)
					} else {
						buf.floats32 = append(buf.floats32, v.Float())
					}

				case internal.DtBool:
					if isNull {
						buf.bools = append(buf.bools, false)
					} else {
						buf.bools = append(buf.bools, v.Boolean())
					}

				case internal.DtDate:
					if isNull {
						buf.dates = append(buf.dates, time.Time{})
					} else {
						buf.dates = append(
							buf.dates, decodeDate(v, leaf.tsUnit),
						)
					}
				}
				read++
				buf.count++
			}
			if err != nil {
				if err != io.EOF {
					_ = pages.Close() // the read error matters more
					return fmt.Errorf(
						"parquet: reading values for column %q: %w",
						leaf.name, err,
					)
				}
				break
			}
		}
	}
	return pages.Close()
}

// buildDataFrame converts bufs into a DataFrame.
// bufs has one entry per leaf, in the same order.
// Leaves marked internal.DtSkip are ignored.
func buildDataFrame(leaves []leafMeta, bufs []colBuf) (*gframe.DataFrame, error) {
	cols := []gframe.Column{}
	for i, leaf := range leaves {
		if leaf.dt == internal.DtSkip {
			continue
		}
		buf := bufs[i]
		var (
			col gframe.Column
			err error
		)
		switch leaf.dt {
		case internal.DtString:
			col, err = newColumn(
				leaf.name, buf.strs, buf.valid,
				gframe.StringCol, gframe.StringColNullable,
			)
		case internal.DtInt64:
			col, err = newColumn(
				leaf.name, buf.ints, buf.valid,
				gframe.Int64Col, gframe.Int64ColNullable,
			)
		case internal.DtFloat64:
			col, err = newColumn(
				leaf.name, buf.floats, buf.valid,
				gframe.Float64Col, gframe.Float64ColNullable,
			)
		case internal.DtFloat32:
			col, err = newColumn(
				leaf.name, buf.floats32, buf.valid,
				gframe.Float32Col, gframe.Float32ColNullable,
			)
		case internal.DtBool:
			col, err = newColumn(
				leaf.name, buf.bools, buf.valid,
				gframe.BoolCol, gframe.BoolColNullable,
			)
		case internal.DtDate:
			col, err = newColumn(
				leaf.name, buf.dates, buf.valid,
				gframe.DateCol, gframe.DateColNullable,
			)
		}
		if err != nil {
			return nil, err
		}
		cols = append(cols, col)
	}

	return gframe.New(cols...)
}

// newColumn builds a column with the public constructors:
// plain if the column has no null, nullable otherwise.
func newColumn[T any](
	name string, data []T, valid []bool,
	plain func(string, []T) gframe.Column,
	nullable func(string, []T, []bool) (gframe.Column, error),
) (gframe.Column, error) {
	if valid == nil {
		return plain(name, data), nil
	}
	return nullable(name, data, valid[:len(data)])
}

// applyProjection marks every leaf that is not in want as internal.DtSkip.
// If want is nil, it keeps all leaves. If want is empty, it skips them all.
func applyProjection(leaves []leafMeta, want map[string]struct{}) {
	if want == nil {
		return
	}
	for i := range leaves {
		if leaves[i].dt != internal.DtSkip {
			if _, ok := want[leaves[i].name]; !ok {
				leaves[i].dt = internal.DtSkip
			}
		}
	}
}

func fromFile(
	pf *pq.File, limit int, want map[string]struct{},
	ranges map[string]lazy.Range,
) (*gframe.DataFrame, error) {
	leaves := buildLeafMeta(pf.Schema().Fields(), false)
	applyProjection(leaves, want)

	n := min(int(pf.NumRows()), limit)
	bufs := allocBufs(leaves, n)

	total := 0

	for _, rg := range pf.RowGroups() {
		if total >= limit {
			break
		}

		if rowGroupSkippable(rg, leaves, ranges) {
			continue
		}

		toRead := min(limit-total, int(rg.NumRows()))
		if err := readRowGroup(rg, leaves, bufs, toRead); err != nil {
			return nil, err
		}
		total += toRead
	}

	return buildDataFrame(leaves, bufs)
}

// scanChunks reads the file at path and calls fn for each row group.
// limit applies to the whole scan. It stops at the first error returned by fn.
// It does not skip row groups by range yet.
func scanChunks(
	path string, limit int, want map[string]struct{},
	fn func(*gframe.DataFrame) error,
) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	// The file is only read, so a Close error cannot lose data.
	defer func() { _ = f.Close() }()

	stat, err := f.Stat()
	if err != nil {
		return err
	}

	pf, err := pq.OpenFile(f, stat.Size())
	if err != nil {
		return err
	}

	leaves := buildLeafMeta(pf.Schema().Fields(), false)
	applyProjection(leaves, want)

	total := 0

	for _, rg := range pf.RowGroups() {
		if total >= limit {
			break
		}

		toRead := min(limit-total, int(rg.NumRows()))
		if toRead == 0 {
			continue
		}

		bufs := allocBufs(leaves, toRead)
		if err := readRowGroup(rg, leaves, bufs, toRead); err != nil {
			return err
		}

		chunk, err := buildDataFrame(leaves, bufs)
		if err != nil {
			return err
		}

		if err := fn(chunk); err != nil {
			return err
		}

		total += toRead
	}

	return nil
}
