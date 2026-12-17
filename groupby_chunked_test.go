package gframe

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type groupbyChunkedSuite struct {
	suite.Suite
}

type fakeEagerOnlyAgg struct{}

func (fakeEagerOnlyAgg) stream(
	_ *DataFrame, _ int, _ []int,
) (func(gid, i int), func() (Column, error), error) {
	return nil, nil, nil
}

func (fakeEagerOnlyAgg) sourceColumn() string { return "" }

func (s *groupbyChunkedSuite) TestNewStreamGroupBy_RejectsNonStreamable() {
	_, err := newStreamGroupBy([]string{"region"}, fakeEagerOnlyAgg{})
	s.Require().Error(err)
}

func (s *groupbyChunkedSuite) TestNewStreamGroupBy_NoColumns() {
	_, err := newStreamGroupBy(nil, CountAgg("n"))
	s.Require().Error(err)
}

// foldInChunks splits df into chunks of the given sizes and folds them
// one at a time, like a real ScanChunks caller.
func (s *groupbyChunkedSuite) foldInChunks(
	df *DataFrame, sizes []int, by []string, aggs ...aggregator,
) *DataFrame {
	sg, err := newStreamGroupBy(by, aggs...)
	s.Require().NoError(err)

	start := 0
	for _, n := range sizes {
		chunk, err := df.Slice(start, start+n)
		s.Require().NoError(err)
		s.Require().NoError(sg.foldChunk(chunk))
		start += n
	}
	s.Require().Equal(
		df.NumRows(), start, "chunk sizes must cover every row exactly once",
	)

	got, err := sg.finish()
	s.Require().NoError(err)
	return got
}

func (s *groupbyChunkedSuite) TestFoldChunk_MatchesEagerGroupBy_AllAggregations() {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	day := func(i int) time.Time { return base.AddDate(0, 0, i) }

	region := StringCol(
		"region", []string{"a", "b", "a", "c", "b", "a", "c", "b"},
	)
	value := Float64Col("value", []float64{1, 2, 3, 4, 5, 6, 7, 8})
	// tag repeats within some groups, so NUniqueAgg has duplicates to ignore.
	// It is an int64 column because NUniqueAgg does not support float64.
	tag := Int64Col("tag", []int64{1, 1, 2, 3, 1, 1, 3, 2})
	when := DateCol("when", []time.Time{
		day(0), day(1), day(2), day(3), day(4), day(5), day(6), day(7),
	})

	df, err := New(region, value, tag, when)
	s.Require().NoError(err)

	aggs := func() []aggregator {
		return []aggregator{
			SumAgg("value", "sum"),
			MeanAgg("value", "mean"),
			MinAgg("value", "min"),
			MaxAgg("value", "max"),
			CountAgg("count"),
			NUniqueAgg("tag", "nuniq"),
			MinDateAgg("when", "min_date"),
			MaxDateAgg("when", "max_date"),
		}
	}

	want, err := df.GroupBy("region").Agg(aggs()...)
	s.Require().NoError(err)

	// Chunk sizes 3,3,2: each of "a","b","c" reappears across at least two
	// chunks, so this exercises accumulation across chunks, not just
	// distinct groups landing in distinct chunks.
	got := s.foldInChunks(df, []int{3, 3, 2}, []string{"region"}, aggs()...)

	s.Equal(want.Cols(), got.Cols())
	s.Equal(want.NumRows(), got.NumRows())
	for _, col := range want.Cols() {
		s.Equal(
			Must(want.GetColumn(col)), Must(got.GetColumn(col)),
			"column %q", col,
		)
	}
}

func (s *groupbyChunkedSuite) TestFoldChunk_CompositeKey() {
	region := StringCol("region", []string{"a", "a", "b", "a", "b"})
	tier := Int64Col("tier", []int64{1, 2, 1, 1, 1})
	value := Float64Col("value", []float64{10, 20, 30, 40, 50})

	df, err := New(region, tier, value)
	s.Require().NoError(err)

	aggs := func() []aggregator { return []aggregator{SumAgg("value", "sum")} }

	want, err := df.GroupBy("region", "tier").Agg(aggs()...)
	s.Require().NoError(err)

	got := s.foldInChunks(
		df, []int{2, 2, 1}, []string{"region", "tier"}, aggs()...,
	)

	for _, col := range want.Cols() {
		s.Equal(
			Must(want.GetColumn(col)), Must(got.GetColumn(col)), "column %q", col,
		)
	}
}

func (s *groupbyChunkedSuite) TestFoldChunk_SingleChunk() {
	region := StringCol("region", []string{"a", "b", "a"})
	value := Float64Col("value", []float64{1, 2, 3})

	df, err := New(region, value)
	s.Require().NoError(err)

	aggs := func() []aggregator { return []aggregator{SumAgg("value", "sum")} }

	want, err := df.GroupBy("region").Agg(aggs()...)
	s.Require().NoError(err)

	got := s.foldInChunks(df, []int{3}, []string{"region"}, aggs()...)

	for _, col := range want.Cols() {
		s.Equal(
			Must(want.GetColumn(col)), Must(got.GetColumn(col)), "column %q", col,
		)
	}
}

func (s *groupbyChunkedSuite) TestFoldChunk_Float32Key() {
	bucket := Float32Col("bucket", []float32{0.5, 1.5, 0.5, 1.5, 0.5})
	value := Float64Col("value", []float64{10, 20, 30, 40, 50})

	df, err := New(bucket, value)
	s.Require().NoError(err)

	aggs := func() []aggregator { return []aggregator{SumAgg("value", "sum")} }

	want, err := df.GroupBy("bucket").Agg(aggs()...)
	s.Require().NoError(err)

	got := s.foldInChunks(df, []int{2, 2, 1}, []string{"bucket"}, aggs()...)

	for _, col := range want.Cols() {
		s.Equal(
			Must(want.GetColumn(col)), Must(got.GetColumn(col)), "column %q", col,
		)
	}
}

func (s *groupbyChunkedSuite) TestFoldChunk_ListColumnKey_Errors() {
	bucket := ListInt64Col("bucket", [][]int64{{1}, {2}})
	value := Float64Col("value", []float64{10, 20})

	df, err := New(bucket, value)
	s.Require().NoError(err)

	sg, err := newStreamGroupBy([]string{"bucket"}, SumAgg("value", "sum"))
	s.Require().NoError(err)

	err = sg.foldChunk(df)
	s.Require().Error(err)
}

func (s *groupbyChunkedSuite) TestFinish_BeforeAnyChunk_Errors() {
	sg, err := newStreamGroupBy([]string{"region"}, CountAgg("n"))
	s.Require().NoError(err)

	_, err = sg.finish()
	s.Require().Error(err)
}

func TestGroupByChunked(t *testing.T) {
	suite.Run(t, &groupbyChunkedSuite{})
}
