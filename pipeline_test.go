package gframe_test

import (
	"fmt"
	"testing"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type pipelineSuite struct {
	suite.Suite
}

func (s *pipelineSuite) mustDF(cols ...gframe.Column) *gframe.DataFrame {
	df, err := gframe.New(cols...)
	s.Require().NoError(err)
	return df
}

func (s *pipelineSuite) int64s(df *gframe.DataFrame, col string) []int64 {
	return gframe.Must(df.GetColumn(col)).(*gframe.Int64Column).Data()
}

func (s *pipelineSuite) strings(df *gframe.DataFrame, col string) []string {
	return gframe.Must(df.GetColumn(col)).(*gframe.StringColumn).Data()
}

func (s *pipelineSuite) float64s(df *gframe.DataFrame, col string) []float64 {
	return gframe.Must(df.GetColumn(col)).(*gframe.Float64Column).Data()
}

func (s *pipelineSuite) TestResult_NoOps() {
	df := s.mustDF(gframe.Int64Col("id", []int64{1, 2, 3}))

	res, err := df.Pipe().Result()
	s.Require().NoError(err)
	s.Same(df, res)
}

func (s *pipelineSuite) TestFilterThenSelect() {
	df := s.mustDF(
		gframe.Int64Col("id", []int64{1, 2, 3, 4}),
		gframe.StringCol("status", []string{"paid", "pending", "paid", "paid"}),
	)

	res, err := df.Pipe().
		Filter(gframe.Col("status").Equal("paid")).
		Select("id").
		Result()
	s.Require().NoError(err)

	s.Equal(3, res.NumRows())
	s.Equal([]int64{1, 3, 4}, s.int64s(res, "id"))

	// original DataFrame must be untouched
	s.Equal(4, df.NumRows())
	s.True(df.HasColumn("status"))
}

func (s *pipelineSuite) TestAddColumn_ApplyCol() {
	df := s.mustDF(gframe.Int64Col("qty", []int64{1, 2, 3}))

	res, err := df.Pipe().
		AddColumn(gframe.ApplyCol("qty", "doubled", func(x int64) (int64, error) {
			return x * 2, nil
		})).
		Result()
	s.Require().NoError(err)

	s.Equal([]int64{2, 4, 6}, s.int64s(res, "doubled"))
	s.False(df.HasColumn("doubled"))
}

func (s *pipelineSuite) TestAddColumn_CustomColBuilder() {
	// A ColBuilder can be written by hand, without ApplyCol.
	df := s.mustDF(gframe.Int64Col("id", []int64{1, 2, 3}))

	res, err := df.Pipe().
		AddColumn(func(df *gframe.DataFrame) (gframe.Column, error) {
			data := make([]string, df.NumRows())
			for i := range data {
				data[i] = "row"
			}
			return gframe.StringCol("tag", data), nil
		}).
		Result()
	s.Require().NoError(err)

	s.Equal([]string{"row", "row", "row"}, s.strings(res, "tag"))
}

func (s *pipelineSuite) TestAddColumn_FuncError() {
	df := s.mustDF(gframe.Int64Col("qty", []int64{1, 2, 3}))

	_, err := df.Pipe().
		AddColumn(gframe.ApplyCol("qty", "bad", func(x int64) (int64, error) {
			return 0, fmt.Errorf("boom")
		})).
		Result()
	s.Error(err)
}

func (s *pipelineSuite) TestAddColumn_UnknownColumn() {
	df := s.mustDF(gframe.Int64Col("qty", []int64{1, 2, 3}))

	_, err := df.Pipe().
		AddColumn(gframe.ApplyCol("missing", "x", func(x int64) (int64, error) {
			return x, nil
		})).
		Result()
	s.Error(err)
}

func (s *pipelineSuite) TestErrorShortCircuits() {
	df := s.mustDF(gframe.Int64Col("id", []int64{1, 2, 3}))

	_, err := df.Pipe().
		Filter(gframe.Col("missing").Equal(int64(1))). // fails here
		Select("id").
		Sort("id", true).
		AddColumn(gframe.ApplyCol("id", "x", func(v int64) (int64, error) {
			s.Fail("step ran after the pipeline had already failed")
			return v, nil
		})).
		GroupByAgg([]string{"id"}, gframe.CountAgg("n")).
		Result()

	s.Error(err)
}

func (s *pipelineSuite) TestGroupByAgg() {
	df := s.mustDF(
		gframe.StringCol("customer_id", []string{"a", "b", "a", "a", "b"}),
		gframe.Float64Col("amount", []float64{10, 20, 5, 15, 30}),
	)

	res, err := df.Pipe().
		GroupByAgg(
			[]string{"customer_id"},
			gframe.CountAgg("nb"),
			gframe.SumAgg("amount", "total"),
		).
		Sort("total", false).
		Result()
	s.Require().NoError(err)

	s.Equal([]string{"b", "a"}, s.strings(res, "customer_id"))
	s.Equal([]float64{50, 30}, s.float64s(res, "total"))
}

func (s *pipelineSuite) TestDropNulls() {
	df := s.mustDF(
		gframe.Must(gframe.Int64ColNullable(
			"id", []int64{1, 0, 3}, []bool{true, false, true},
		)),
	)

	res, err := df.Pipe().DropNulls().Result()
	s.Require().NoError(err)
	s.Equal(2, res.NumRows())
}

func (s *pipelineSuite) TestSortAndHead() {
	df := s.mustDF(gframe.Int64Col("v", []int64{3, 1, 2}))

	res, err := df.Pipe().
		Sort("v", true).
		Head(2).
		Result()
	s.Require().NoError(err)

	s.Equal([]int64{1, 2}, s.int64s(res, "v"))
}

func (s *pipelineSuite) TestMultiSort() {
	df := s.mustDF(
		gframe.StringCol("status", []string{"paid", "paid", "pending"}),
		gframe.Int64Col("amount", []int64{20, 10, 5}),
	)

	res, err := df.Pipe().
		MultiSort(
			gframe.SortKey{Column: "status", Asc: true},
			gframe.SortKey{Column: "amount", Asc: true},
		).
		Result()
	s.Require().NoError(err)

	s.Equal([]int64{10, 20, 5}, s.int64s(res, "amount"))
}

func (s *pipelineSuite) TestRename() {
	df := s.mustDF(gframe.Int64Col("id", []int64{1, 2}))

	res, err := df.Pipe().Rename("id", "identifier").Result()
	s.Require().NoError(err)

	s.True(res.HasColumn("identifier"))
	s.True(df.HasColumn("id"))
}

func (s *pipelineSuite) TestRowAndSlice() {
	df := s.mustDF(gframe.Int64Col("v", []int64{10, 20, 30, 40}))

	row, err := df.Pipe().Row(1).Result()
	s.Require().NoError(err)
	s.Equal([]int64{20}, s.int64s(row, "v"))

	sliced, err := df.Pipe().Slice(1, 3).Result()
	s.Require().NoError(err)
	s.Equal([]int64{20, 30}, s.int64s(sliced, "v"))
}

func (s *pipelineSuite) TestUnique() {
	df := s.mustDF(gframe.StringCol("kind", []string{"a", "b", "a", "c", "b"}))

	res, err := df.Pipe().Unique("kind").Result()
	s.Require().NoError(err)
	s.Equal([]string{"a", "b", "c"}, s.strings(res, "kind"))
}

func (s *pipelineSuite) TestConcat() {
	df1 := s.mustDF(gframe.Int64Col("v", []int64{1, 2}))
	df2 := s.mustDF(gframe.Int64Col("v", []int64{3, 4}))

	res, err := df1.Pipe().Concat(df2).Result()
	s.Require().NoError(err)
	s.Equal([]int64{1, 2, 3, 4}, s.int64s(res, "v"))
}

func (s *pipelineSuite) TestJoin() {
	left := s.mustDF(
		gframe.Int64Col("customer_id", []int64{1, 2}),
		gframe.StringCol("status", []string{"paid", "pending"}),
	)
	right := s.mustDF(
		gframe.Int64Col("customer_id", []int64{1, 2}),
		gframe.StringCol("name", []string{"alice", "bob"}),
	)

	res, err := left.Pipe().
		Join(right, "customer_id", gframe.InnerJoin).
		Result()
	s.Require().NoError(err)

	s.Equal(2, res.NumRows())
	s.Equal([]string{"alice", "bob"}, s.strings(res, "name"))
}

func TestPipeline(t *testing.T) {
	suite.Run(t, &pipelineSuite{})
}
