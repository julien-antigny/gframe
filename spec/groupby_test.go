package spec_test

// Spec: GroupBy
//
// GroupBy splits the rows into groups: one group for each distinct key.
// Agg then gives one row for each group.
//
// R1. Groups keep the order in which their key first appears.
// R2. A null key forms its own group. It never joins the group of a value,
//     even the zero value of its type (0, "" or false).
// R3. In the result, the key of the null group is null.

import (
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/spec/internal"
	"github.com/stretchr/testify/suite"
)

type groupbySuite struct {
	internal.Suite
}

func (s *groupbySuite) Test_R1_GroupsKeepOrderOfFirstAppearance() {
	input := s.FromRows(
		[]string{"city:string", "amount:int64"},
		[]any{"Paris", 10},
		[]any{"Lyon", 20},
		[]any{"Paris", 30},
		[]any{"Nice", 40},
	)

	expected := s.FromRows(
		[]string{"city:string", "total:int64"},
		[]any{"Paris", 40},
		[]any{"Lyon", 20},
		[]any{"Nice", 40},
	)

	sum := gframe.SumAgg("amount", "total")

	classic, err := input.
		GroupBy("city").
		Agg(sum)
	s.Require().NoError(err)

	pipeline, err := input.
		Pipe().
		GroupByAgg([]string{"city"}, sum).
		Result()
	s.Require().NoError(err)

	lazy, err := input.
		Lazy().
		GroupBy("city").
		Agg(sum).
		Collect()
	s.Require().NoError(err)

	parquet, err := s.ParquetFile(input).
		GroupBy("city").
		Agg(sum).
		Collect()
	s.Require().NoError(err)

	s.AssertDataFrameEqual(expected, classic, "classic")
	s.AssertDataFrameEqual(expected, pipeline, "pipeline")
	s.AssertDataFrameEqual(expected, lazy, "lazy")
	s.AssertDataFrameEqual(expected, parquet, "parquet")
}

func (s *groupbySuite) Test_R2_R3_NullInt64KeyIsNotZero() {
	input := s.FromRows(
		[]string{"customer_id:int64", "amount:int64"},
		[]any{0, 10},
		[]any{nil, 20},
		[]any{0, 30},
	)

	expected := s.FromRows(
		[]string{"customer_id:int64", "total:int64"},
		[]any{0, 40},
		[]any{nil, 20},
	)

	sum := gframe.SumAgg("amount", "total")

	classic, err := input.
		GroupBy("customer_id").
		Agg(sum)
	s.Require().NoError(err)

	pipeline, err := input.
		Pipe().
		GroupByAgg([]string{"customer_id"}, sum).
		Result()
	s.Require().NoError(err)

	lazy, err := input.
		Lazy().
		GroupBy("customer_id").
		Agg(sum).
		Collect()
	s.Require().NoError(err)

	parquet, err := s.ParquetFile(input).
		GroupBy("customer_id").
		Agg(sum).
		Collect()
	s.Require().NoError(err)

	s.AssertDataFrameEqual(expected, classic, "classic")
	s.AssertDataFrameEqual(expected, pipeline, "pipeline")
	s.AssertDataFrameEqual(expected, lazy, "lazy")
	s.AssertDataFrameEqual(expected, parquet, "parquet")
}

func (s *groupbySuite) Test_R2_R3_NullStringKeyIsNotEmptyString() {
	input := s.FromRows(
		[]string{"city:string", "amount:int64"},
		[]any{"", 10},
		[]any{nil, 20},
		[]any{"", 30},
	)

	expected := s.FromRows(
		[]string{"city:string", "total:int64"},
		[]any{"", 40},
		[]any{nil, 20},
	)

	sum := gframe.SumAgg("amount", "total")

	classic, err := input.
		GroupBy("city").
		Agg(sum)
	s.Require().NoError(err)

	pipeline, err := input.
		Pipe().
		GroupByAgg([]string{"city"}, sum).
		Result()
	s.Require().NoError(err)

	lazy, err := input.
		Lazy().
		GroupBy("city").
		Agg(sum).
		Collect()
	s.Require().NoError(err)

	parquet, err := s.ParquetFile(input).
		GroupBy("city").
		Agg(sum).
		Collect()
	s.Require().NoError(err)

	s.AssertDataFrameEqual(expected, classic, "classic")
	s.AssertDataFrameEqual(expected, pipeline, "pipeline")
	s.AssertDataFrameEqual(expected, lazy, "lazy")
	s.AssertDataFrameEqual(expected, parquet, "parquet")
}

func TestGroupBy(t *testing.T) {
	suite.Run(t, new(groupbySuite))
}
