package parquet

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/lazy"

	pq "github.com/parquet-go/parquet-go"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

var _ gframe.ChunkedScanSource = Source{}

type scanSuite struct {
	suite.Suite
}

func writeParquetFile[T any](t *testing.T, rows []T) string {
	t.Helper()
	r, _ := writeParquet(t, rows)

	data, err := io.ReadAll(r)
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "data.parquet")
	require.NoError(t, os.WriteFile(path, data, 0o600))

	return path
}

// writeParquetFileRowGroups writes each element of groups as one row group
// of a file on disk. Source.ScanChunks needs a file path, so the in-memory
// writeParquetRowGroups (rangeskip_test.go) cannot be used here.
func writeParquetFileRowGroups[T any](t *testing.T, groups [][]T) string {
	t.Helper()
	buf := new(bytes.Buffer)

	w := pq.NewGenericWriter[T](buf)
	for _, g := range groups {
		_, err := w.Write(g)
		require.NoError(t, err)
		require.NoError(t, w.Flush())
	}
	require.NoError(t, w.Close())

	data, err := io.ReadAll(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "data.parquet")
	require.NoError(t, os.WriteFile(path, data, 0o600))

	return path
}

type groupRow struct {
	Kind  string  `parquet:"kind"`
	Value float64 `parquet:"value"`
}

// groupByFixture writes a file with 3 row groups.
// Each kind appears in at least two of them, so a chunked GroupBy
// must combine values from several chunks.
//
// Values per kind: a -> [1,3,6], b -> [2,5], c -> [4,7].
func groupByFixture(t *testing.T) string {
	return writeParquetFileRowGroups(t, [][]groupRow{
		{{"a", 1}, {"b", 2}, {"a", 3}},
		{{"c", 4}, {"b", 5}},
		{{"a", 6}, {"c", 7}},
	})
}

func (suite *scanSuite) TestScanParquet() {
	suite.Run("filter and select", func() {
		path := writeParquetFile(suite.T(), []basicRow{
			{"alice", 1, 1.5, true},
			{"bob", 2, 2.5, false},
			{"carol", 3, 3.5, true},
		})

		df, err := ScanParquet(path, 100).
			Filter(lazy.Col("count").Gt(1)).
			Select("name", "count").
			Collect()

		suite.Require().NoError(err)
		suite.Equal([]string{"name", "count"}, df.Cols())
		suite.Equal(2, df.NumRows())
		suite.Equal(
			[]string{"bob", "carol"},
			getCol[*gframe.StringColumn](suite.T(), df, "name").Data(),
		)
		suite.Equal(
			[]int64{2, 3},
			getCol[*gframe.Int64Column](suite.T(), df, "count").Data(),
		)
	})

	suite.Run("filter only, no select, returns all columns", func() {
		path := writeParquetFile(suite.T(), []basicRow{
			{"alice", 1, 1.5, true},
			{"bob", 2, 2.5, false},
		})

		df, err := ScanParquet(path, 100).
			Filter(lazy.Col("count").Gt(1)).
			Collect()

		suite.Require().NoError(err)
		// The filter does not use "name", "score" and "flag", but they must
		// still be returned because there is no Select.
		suite.ElementsMatch([]string{"name", "count", "score", "flag"}, df.Cols())
		suite.Equal(1, df.NumRows())
		suite.Equal(
			[]string{"bob"},
			getCol[*gframe.StringColumn](suite.T(), df, "name").Data(),
		)
	})

	suite.Run("no filter or select", func() {
		path := writeParquetFile(suite.T(), []basicRow{
			{"alice", 1, 1.5, true},
		})

		df, err := ScanParquet(path, 100).Collect()

		suite.Require().NoError(err)
		suite.Equal(1, df.NumRows())
		suite.True(df.HasColumn("score"))
		suite.True(df.HasColumn("flag"))
	})

	suite.Run("contradiction skips read", func() {
		path := writeParquetFile(suite.T(), []basicRow{
			{"alice", 1, 1.5, true},
			{"bob", 2, 2.5, false},
		})

		// count > 10 AND count < 5 is unsatisfiable: the optimizer folds it
		// to Lit(false) and Collect resolves it via Source.ScanLimit(cols, 0)
		// instead of reading the file's rows.
		df, err := ScanParquet(path, 100).
			Filter(lazy.Col("count").Gt(10).And(lazy.Col("count").Lt(5))).
			Select("name", "count").
			Collect()

		suite.Require().NoError(err)
		suite.Equal(0, df.NumRows())
		suite.Equal([]string{"name", "count"}, df.Cols())
	})

	suite.Run("no limit arg reads every row", func() {
		path := writeParquetFile(suite.T(), []basicRow{
			{"alice", 1, 1.5, true},
			{"bob", 2, 2.5, false},
			{"carol", 3, 3.5, true},
		})

		df, err := ScanParquet(path).Collect()

		suite.Require().NoError(err)
		suite.Equal(3, df.NumRows())
		suite.Equal(
			[]string{"alice", "bob", "carol"},
			getCol[*gframe.StringColumn](suite.T(), df, "name").Data(),
		)
	})

	// Omitting limit and passing 0 must not do the same thing.
	// With 0, the result has no rows but the correct schema,
	// like ScanLimit(cols, 0).
	suite.Run("explicit zero still reads schema only", func() {
		path := writeParquetFile(suite.T(), []basicRow{
			{"alice", 1, 1.5, true},
			{"bob", 2, 2.5, false},
		})

		df, err := ScanParquet(path, 0).Collect()

		suite.Require().NoError(err)
		suite.Equal(0, df.NumRows())
		suite.ElementsMatch([]string{"name", "count", "score", "flag"}, df.Cols())
	})
}

func (suite *scanSuite) TestScanChunks() {
	suite.Run("one chunk per row group", func() {
		path := writeParquetFileRowGroups(suite.T(), [][]basicRow{
			{{"a", 1, 1.0, true}, {"b", 2, 2.0, false}},
			{{"c", 3, 3.0, true}, {"d", 4, 4.0, false}, {"e", 5, 5.0, true}},
			{{"f", 6, 6.0, false}},
		})

		src := Source{Path: path, Limit: 1000}

		var chunkSizes []int
		var names []string
		err := src.ScanChunks(nil, func(chunk *gframe.DataFrame) error {
			chunkSizes = append(chunkSizes, chunk.NumRows())
			names = append(
				names,
				getCol[*gframe.StringColumn](suite.T(), chunk, "name").Data()...,
			)
			return nil
		})

		suite.Require().NoError(err)
		suite.Equal([]int{2, 3, 1}, chunkSizes)
		suite.Equal([]string{"a", "b", "c", "d", "e", "f"}, names)
	})

	suite.Run("matches ReadColumns", func() {
		path := writeParquetFileRowGroups(suite.T(), [][]basicRow{
			{{"a", 1, 1.0, true}, {"b", 2, 2.0, false}},
			{{"c", 3, 3.0, true}},
		})

		src := Source{Path: path, Limit: 1000}

		var gotNames []string
		var gotCounts []int64
		err := src.ScanChunks(nil, func(chunk *gframe.DataFrame) error {
			gotNames = append(
				gotNames,
				getCol[*gframe.StringColumn](suite.T(), chunk, "name").Data()...,
			)
			gotCounts = append(
				gotCounts,
				getCol[*gframe.Int64Column](suite.T(), chunk, "count").Data()...,
			)
			return nil
		})
		suite.Require().NoError(err)

		full, err := ReadColumns(path, 1000)
		suite.Require().NoError(err)

		suite.Equal(
			getCol[*gframe.StringColumn](suite.T(), full, "name").Data(), gotNames,
		)
		suite.Equal(
			getCol[*gframe.Int64Column](suite.T(), full, "count").Data(), gotCounts,
		)
	})

	suite.Run("error stops iteration immediately", func() {
		path := writeParquetFileRowGroups(suite.T(), [][]basicRow{
			{{"a", 1, 1.0, true}},
			{{"b", 2, 2.0, false}},
			{{"c", 3, 3.0, true}},
		})

		src := Source{Path: path, Limit: 1000}

		sentinel := errors.New("stop here")
		calls := 0
		err := src.ScanChunks(nil, func(chunk *gframe.DataFrame) error {
			calls++
			return sentinel
		})

		suite.Require().ErrorIs(err, sentinel)
		suite.Equal(1, calls, "must stop at the first error, never read further row groups")
	})

	suite.Run("limit truncates the last chunk", func() {
		path := writeParquetFileRowGroups(suite.T(), [][]basicRow{
			{{"a", 1, 1.0, true}, {"b", 2, 2.0, false}, {"c", 3, 3.0, true}},
			{{"d", 4, 4.0, false}, {"e", 5, 5.0, true}, {"f", 6, 6.0, false}},
		})

		src := Source{Path: path, Limit: 4}

		var chunkSizes []int
		err := src.ScanChunks(nil, func(chunk *gframe.DataFrame) error {
			chunkSizes = append(chunkSizes, chunk.NumRows())
			return nil
		})

		suite.Require().NoError(err)
		suite.Equal([]int{3, 1}, chunkSizes)
	})

	suite.Run("limit exactly one row group skips further row groups", func() {
		path := writeParquetFileRowGroups(suite.T(), [][]basicRow{
			{{"a", 1, 1.0, true}, {"b", 2, 2.0, false}},
			{{"c", 3, 3.0, true}, {"d", 4, 4.0, false}},
		})

		src := Source{Path: path, Limit: 2}

		calls := 0
		err := src.ScanChunks(nil, func(chunk *gframe.DataFrame) error {
			calls++
			return nil
		})

		suite.Require().NoError(err)
		suite.Equal(1, calls, "must not open the second row group once the limit is met")
	})

	suite.Run("column projection", func() {
		path := writeParquetFileRowGroups(suite.T(), [][]basicRow{
			{{"a", 1, 1.0, true}},
			{{"b", 2, 2.0, false}},
		})

		src := Source{Path: path, Limit: 1000}

		err := src.ScanChunks([]string{"name"}, func(chunk *gframe.DataFrame) error {
			suite.Equal([]string{"name"}, chunk.Cols())
			return nil
		})
		suite.Require().NoError(err)
	})
}

func (suite *scanSuite) TestGroupBy() {
	suite.Run("chunked path, directly on scan", func() {
		path := groupByFixture(suite.T())

		df, err := ScanParquet(path, 100).
			GroupBy("kind").
			Agg(gframe.SumAgg("value", "sum"), gframe.CountAgg("n")).
			Collect()

		suite.Require().NoError(err)
		suite.Equal([]string{"kind", "sum", "n"}, df.Cols())
		suite.Equal(3, df.NumRows())
		suite.Equal(
			[]string{"a", "b", "c"},
			getCol[*gframe.StringColumn](suite.T(), df, "kind").Data(),
		)
		suite.Equal(
			[]float64{10, 7, 11},
			getCol[*gframe.Float64Column](suite.T(), df, "sum").Data(),
		)
		suite.Equal(
			[]float64{3, 2, 2},
			getCol[*gframe.Float64Column](suite.T(), df, "n").Data(),
		)
	})

	suite.Run("chunked path, with filter between scan and group by", func() {
		path := groupByFixture(suite.T())

		df, err := ScanParquet(path, 100).
			Filter(lazy.Col("value").Gt(1.0)).
			GroupBy("kind").
			Agg(gframe.SumAgg("value", "sum")).
			Collect()

		suite.Require().NoError(err)
		suite.Equal(3, df.NumRows())
		// insertion order: "b" is now the first kind seen, not "a".
		suite.Equal(
			[]string{"b", "a", "c"},
			getCol[*gframe.StringColumn](suite.T(), df, "kind").Data(),
		)
		suite.Equal(
			[]float64{7, 9, 11},
			getCol[*gframe.Float64Column](suite.T(), df, "sum").Data(),
		)
	})

	suite.Run("select after agg, chunked path, with filter", func() {
		path := groupByFixture(suite.T())

		df, err := ScanParquet(path, 100).
			Filter(lazy.Col("value").Gt(1.0)).
			GroupBy("kind").
			Agg(gframe.SumAgg("value", "sum"), gframe.CountAgg("n")).
			Select("kind", "sum").
			Collect()

		suite.Require().NoError(err)
		suite.Equal([]string{"kind", "sum"}, df.Cols())
		suite.Equal(
			[]float64{7, 9, 11},
			getCol[*gframe.Float64Column](suite.T(), df, "sum").Data(),
		)
	})

	// A *DataFrame source is not a ChunkedScanSource, so this tests the
	// eager GroupBy path of execPlan. With Select after Agg, it also checks
	// that RequiredColumns does not go through GroupByPlan from the outer root.
	suite.Run("select after agg, eager fallback", func() {
		kind := gframe.StringCol("kind", []string{"a", "b", "a", "c", "b", "a", "c"})
		value := gframe.Float64Col("value", []float64{1, 2, 3, 4, 5, 6, 7})
		src := gframe.Must(gframe.New(kind, value))

		df, err := src.Lazy().
			Filter(lazy.Col("value").Gt(1.0)).
			GroupBy("kind").
			Agg(gframe.SumAgg("value", "sum"), gframe.CountAgg("n")).
			Select("kind", "sum").
			Collect()

		suite.Require().NoError(err)
		suite.Equal([]string{"kind", "sum"}, df.Cols())
		suite.Equal(
			[]string{"b", "a", "c"},
			getCol[*gframe.StringColumn](suite.T(), df, "kind").Data(),
		)
		suite.Equal(
			[]float64{7, 9, 11},
			getCol[*gframe.Float64Column](suite.T(), df, "sum").Data(),
		)
	})

	suite.Run("select after agg, chunked path", func() {
		path := groupByFixture(suite.T())

		df, err := ScanParquet(path, 100).
			GroupBy("kind").
			Agg(gframe.SumAgg("value", "sum"), gframe.CountAgg("n")).
			Select("sum").
			Collect()

		suite.Require().NoError(err)
		suite.Equal([]string{"sum"}, df.Cols())
		suite.Equal(
			[]float64{10, 7, 11},
			getCol[*gframe.Float64Column](suite.T(), df, "sum").Data(),
		)
	})

	// The file has no row groups, so ScanChunks never calls fn.
	// execChunkedGroupBy must get the schema from the source
	// instead of returning an error.
	suite.Run("empty file returns schema-correct empty result", func() {
		path := writeParquetFileRowGroups(suite.T(), [][]groupRow{})

		df, err := ScanParquet(path, 100).
			GroupBy("kind").
			Agg(gframe.SumAgg("value", "sum"), gframe.CountAgg("n")).
			Collect()

		suite.Require().NoError(err)
		suite.Equal([]string{"kind", "sum", "n"}, df.Cols())
		suite.Equal(0, df.NumRows())
	})
}

func TestScan(t *testing.T) {
	suite.Run(t, &scanSuite{})
}

// ----- Benchmark -----
var scanBenchResult *gframe.DataFrame

func BenchmarkScanParquet(b *testing.B) {
	sizes := []int{
		100,
		parallelColumnReadThreshold - 1,
		parallelColumnReadThreshold,
		20_000,
	}

	for _, n := range sizes {
		b.Run(fmt.Sprintf("rows=%d", n), func(b *testing.B) {
			_, path := writeWideFixture(b, n)

			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				df, err := ScanParquet(path).Collect()
				if err != nil {
					b.Fatal(err)
				}
				scanBenchResult = df
			}
		})
	}
}
