package gframe_test

import (
	"testing"
	"time"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type listTypesSuite struct {
	suite.Suite
}

// allListColumns returns one non-nullable instance of every list column
// type, keyed by a short label for failure messages. Extend this table
// when a new list element type is added
func allListColumns() map[string]gframe.Column {
	return map[string]gframe.Column{
		"int64":   gframe.ListInt64Col("v", [][]int64{{1, 2}, {3}}),
		"float64": gframe.ListFloat64Col("v", [][]float64{{1.5}, {2.5}}),
		"float32": gframe.ListFloat32Col("v", [][]float32{{1.5}, {2.5}}),
		"string":  gframe.ListStringCol("v", [][]string{{"a"}, {"b"}}),
		"bool":    gframe.ListBoolCol("v", [][]bool{{true}, {false}}),
		"date": gframe.ListDateCol("v", [][]time.Time{
			{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)}, {},
		}),
	}
}

func (s *listTypesSuite) TestAllListTypes_RejectedAsGroupByKey() {
	for label, col := range allListColumns() {
		df, err := gframe.New(col, gframe.Int64Col("n", []int64{1, 2}))
		s.Require().NoError(err, label)

		_, err = df.GroupBy("v").Agg(gframe.CountAgg("count"))
		s.Error(err, "%s: expected groupby key rejection", label)
	}
}

func (s *listTypesSuite) TestAllListTypes_RejectedAsGroupByAggTarget() {
	for label, col := range allListColumns() {
		df, err := gframe.New(
			gframe.StringCol("cat", []string{"a", "a"}),
			col,
		)
		s.Require().NoError(err, label)

		_, err = df.GroupBy("cat").Agg(gframe.SumAgg("v", "total"))
		s.Error(err, "%s: expected agg target rejection", label)
	}
}

func (s *listTypesSuite) TestAllListTypes_RejectedAsJoinKey() {
	for label, col := range allListColumns() {
		left, err := gframe.New(col)
		s.Require().NoError(err, label)

		right, err := gframe.New(col)
		s.Require().NoError(err, label)

		_, err = left.Join(right, "v", gframe.InnerJoin)
		s.Error(err, "%s: expected join key rejection", label)
	}
}

func (s *listTypesSuite) TestAllListTypes_RejectedAsSortKey() {
	for label, col := range allListColumns() {
		df, err := gframe.New(col)
		s.Require().NoError(err, label)

		_, err = df.Sort("v", true)
		s.Error(err, "%s: expected sort key rejection", label)
	}
}

func (s *listTypesSuite) TestAllListTypes_SupportedAsPayload() {
	// Not a key or an aggregation target: slice/concat/reorder/JSON export
	// must all work, whatever the element type.
	for label, col := range allListColumns() {
		df, err := gframe.New(
			gframe.Int64Col("id", []int64{2, 1}),
			col,
		)
		s.Require().NoError(err, label)

		res, err := df.Sort("id", true)
		s.Require().NoError(err, label)
		s.Equal(2, res.NumRows(), label)

		_, err = df.Slice(0, 1)
		s.Require().NoError(err, label)

		_, err = df.Concat(df)
		s.Require().NoError(err, label)
	}
}

func TestListTypes(t *testing.T) {
	suite.Run(t, &listTypesSuite{})
}
