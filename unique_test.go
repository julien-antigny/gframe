package gframe_test

import (
	"testing"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type uniqueSuite struct {
	suite.Suite
}

func (s *uniqueSuite) TestSingleColumn_String() {
	df, err := gframe.New(
		gframe.StringCol(
			"name",
			[]string{"bob", "alice", "bob", "charlie", "alice"},
		),
	)
	s.Require().NoError(err)

	res, err := df.Unique("name")
	s.Require().NoError(err)

	s.Equal(3, res.NumRows())
	s.ElementsMatch(
		[]string{"alice", "bob", "charlie"},
		gframe.Must(
			res.GetColumn("name"),
		).(*gframe.StringColumn).Data(),
	)
}

func (s *uniqueSuite) TestSingleColumn_Int64() {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{3, 1, 2, 1, 3, 2}),
	)
	s.Require().NoError(err)

	res, err := df.Unique("id")
	s.Require().NoError(err)

	s.Equal(3, res.NumRows())
	s.ElementsMatch(
		[]int64{1, 2, 3},
		gframe.Must(
			res.GetColumn("id"),
		).(*gframe.Int64Column).Data(),
	)
}

func (s *uniqueSuite) TestSingleColumn_Float32() {
	df, err := gframe.New(
		gframe.Float32Col("score", []float32{3.5, 1.5, 2.5, 1.5, 3.5}),
	)
	s.Require().NoError(err)

	res, err := df.Unique("score")
	s.Require().NoError(err)

	s.Equal(3, res.NumRows())
	s.ElementsMatch(
		[]float32{1.5, 2.5, 3.5},
		gframe.Must(
			res.GetColumn("score"),
		).(*gframe.Float32Column).Data(),
	)
}

// TestSingleColumn_ListInt64_TreatsAllRowsAsDuplicates pins a known
// limitation: a list column contributes an empty key (keyOf has no case for
// it), so df.Unique degrades to "all rows with the same value elsewhere are
// duplicates" rather than distinguishing rows by their list content.
func (s *uniqueSuite) TestSingleColumn_ListInt64_TreatsAllRowsAsDuplicates() {
	df, err := gframe.New(
		gframe.ListInt64Col("tags", [][]int64{{1, 2}, {3, 4}, {1, 2}}),
	)
	s.Require().NoError(err)

	res, err := df.Unique("tags")
	s.Require().NoError(err)

	// {1,2} and {3,4} are different lists, but both collapse to the same
	// empty key, so only the first-seen row survives.
	s.Equal(1, res.NumRows())
}

func (s *uniqueSuite) TestCompositeKey() {
	df, err := gframe.New(
		gframe.StringCol("channel", []string{"web", "web", "rcs", "web", "rcs"}),
		gframe.StringCol("kind", []string{"bot", "bot", "bot", "agent", "bot"}),
		gframe.Int64Col("count", []int64{1, 2, 3, 4, 5}),
	)
	s.Require().NoError(err)

	res, err := df.Unique("channel", "kind")
	s.Require().NoError(err)

	s.Equal(3, res.NumRows())
}

func (s *uniqueSuite) TestAllColumnsPreserved() {
	df, err := gframe.New(
		gframe.StringCol("guest_id", []string{"a", "a", "a", "b"}),
		gframe.StringCol("session_id", []string{"s1", "s1", "s1", "s2"}),
		gframe.Int64Col("count", []int64{10, 20, 30, 40}),
	)
	s.Require().NoError(err)

	res, err := df.Unique("guest_id", "session_id")
	s.Require().NoError(err)

	s.Equal(2, res.NumRows())
	s.Equal(3, res.NumCols())
}

func (s *uniqueSuite) TestNoArgs() {
	df, err := gframe.New(
		gframe.StringCol("a", []string{"x", "x", "y"}),
		gframe.StringCol("b", []string{"1", "1", "2"}),
	)
	s.Require().NoError(err)

	res, err := df.Unique()
	s.Require().NoError(err)

	s.Equal(2, res.NumRows())
}

func (s *uniqueSuite) TestAllDuplicates() {
	df, err := gframe.New(
		gframe.StringCol("name", []string{"alice", "alice", "alice"}),
	)
	s.Require().NoError(err)

	res, err := df.Unique("name")
	s.Require().NoError(err)

	s.Equal(1, res.NumRows())
}

func (s *uniqueSuite) TestAlreadyUnique() {
	df, err := gframe.New(
		gframe.StringCol("name", []string{"alice", "bob", "charlie"}),
	)
	s.Require().NoError(err)

	res, err := df.Unique("name")
	s.Require().NoError(err)
	s.Equal(3, res.NumRows())
}

func (s *uniqueSuite) TestUnknownColumn() {
	df, err := gframe.New(gframe.StringCol("a", []string{"x", "y"}))
	s.Require().NoError(err)

	_, err = df.Unique("missing")
	s.Require().Error(err)
}

func (s *uniqueSuite) TestColUnique_Int64() {
	col := gframe.Int64Col("v", []int64{1, 2, 1, 2, 3})

	vals, err := gframe.Unique[int64](col)
	s.Require().NoError(err)

	s.Equal([]int64{1, 2, 3}, vals)
}

func (s *uniqueSuite) TestColUnique_Float64() {
	col := gframe.Float64Col("v", []float64{1, 2, 1, 2, 3})

	vals, err := gframe.Unique[float64](col)
	s.Require().NoError(err)

	s.Equal([]float64{1, 2, 3}, vals)
}

func (s *uniqueSuite) TestColUnique_Float32() {
	col := gframe.Float32Col("v", []float32{1, 2, 1, 2, 3})

	vals, err := gframe.Unique[float32](col)
	s.Require().NoError(err)

	s.Equal([]float32{1, 2, 3}, vals)
}

func (s *uniqueSuite) TestColUnique_String() {
	col := gframe.StringCol(
		"v",
		[]string{"foo", "bar", "foo", "foo", "bar"},
	)

	vals, err := gframe.Unique[string](col)
	s.Require().NoError(err)

	s.Equal([]string{"foo", "bar"}, vals)
}

func (s *uniqueSuite) TestColUnique_WrongType() {
	col := gframe.StringCol("v", []string{"foo"})
	vals, err := gframe.Unique[byte](col)
	s.Require().Error(err)
	s.Nil(vals)
}

func (s *uniqueSuite) TestColUnique_ListColumnUnsupported() {
	col := gframe.ListInt64Col("v", [][]int64{{1, 2}, {3}})
	vals, err := gframe.Unique[int64](col)
	s.Require().Error(err)
	s.Nil(vals)
}

func TestUnique(t *testing.T) {
	suite.Run(t, &uniqueSuite{})
}
