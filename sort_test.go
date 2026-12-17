package gframe_test

import (
	"testing"
	"time"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type sortSuite struct {
	suite.Suite
}

func (s *sortSuite) sortDF() *gframe.DataFrame {
	df, err := gframe.New(
		gframe.Int64Col(
			"id",
			[]int64{3, 1, 4, 1, -4, 5, 9, 2, 6},
		),
		gframe.Float64Col(
			"score",
			[]float64{
				-8.0, 3.0, 1.0, 4.0,
				1.0, 5.0, 9.0, 2.0, 6.0,
			},
		),
		gframe.StringCol(
			"name",
			[]string{
				"charlie", "alice", "dave",
				"adam", "eve", "bob",
				"bob", "fred", "ivan",
			},
		),
	)
	s.Require().NoError(err)

	return df
}

func (s *sortSuite) TestInt64() {
	df := s.sortDF()

	{ // asc
		res, err := df.Sort("id", true)
		s.Require().NoError(err)

		s.Equal(
			[]int64{-4, 1, 1, 2, 3, 4, 5, 6, 9},
			gframe.Must(
				res.GetColumn("id"),
			).(*gframe.Int64Column).Data(),
		)
	}
	{ // desc
		res, err := df.Sort("id", false)
		s.Require().NoError(err)

		s.Equal(
			[]int64{9, 6, 5, 4, 3, 2, 1, 1, -4},
			gframe.Must(
				res.GetColumn("id"),
			).(*gframe.Int64Column).Data(),
		)
	}
}

func (s *sortSuite) TestFloat64() {
	df := s.sortDF()

	{ // asc
		res, err := df.Sort("score", true)
		s.Require().NoError(err)
		s.Equal(
			[]float64{-8.0, 1.0, 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 9.0},
			gframe.Must(
				res.GetColumn("score"),
			).(*gframe.Float64Column).Data(),
		)
	}
	{ // desc
		res, err := df.Sort("score", false)
		s.Require().NoError(err)
		s.Equal(
			[]float64{9.0, 6.0, 5.0, 4.0, 3.0, 2.0, 1.0, 1.0, -8.0},
			gframe.Must(
				res.GetColumn("score"),
			).(*gframe.Float64Column).Data(),
		)
	}
}

func (s *sortSuite) TestFloat32() {
	df, err := gframe.New(
		gframe.Float32Col(
			"score", []float32{-8.0, 3.0, 1.0, 4.0, 5.0},
		),
	)
	s.Require().NoError(err)

	{ // asc
		res, err := df.Sort("score", true)
		s.Require().NoError(err)
		s.Equal(
			[]float32{-8.0, 1.0, 3.0, 4.0, 5.0},
			gframe.Must(
				res.GetColumn("score"),
			).(*gframe.Float32Column).Data(),
		)
	}
	{ // desc
		res, err := df.Sort("score", false)
		s.Require().NoError(err)
		s.Equal(
			[]float32{5.0, 4.0, 3.0, 1.0, -8.0},
			gframe.Must(
				res.GetColumn("score"),
			).(*gframe.Float32Column).Data(),
		)
	}
}

func (s *sortSuite) TestString() {
	df := s.sortDF()
	{ // asc
		res, err := df.Sort("name", true)
		s.Require().NoError(err)
		s.Equal(
			[]string{
				"adam", "alice", "bob",
				"bob", "charlie", "dave",
				"eve", "fred", "ivan",
			},
			gframe.Must(
				res.GetColumn("name"),
			).(*gframe.StringColumn).Data(),
		)
	}
	{ // desc
		res, err := df.Sort("name", false)
		s.Require().NoError(err)
		s.Equal(
			[]string{
				"ivan", "fred", "eve",
				"dave", "charlie", "bob",
				"bob", "alice", "adam",
			},
			gframe.Must(
				res.GetColumn("name"),
			).(*gframe.StringColumn).Data(),
		)
	}
}

func (s *sortSuite) TestDate() {
	t1 := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	t3 := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

	df, err := gframe.New(gframe.DateCol("ts", []time.Time{t1, t2, t3}))
	s.Require().NoError(err)

	{ // asc
		res, err := df.Sort("ts", true)
		s.Require().NoError(err)
		s.Equal(
			[]time.Time{t2, t1, t3},
			gframe.Must(
				res.GetColumn("ts"),
			).(*gframe.DateColumn).Data(),
		)
	}
	{ // descs
		res, err := df.Sort("ts", false)
		s.Require().NoError(err)
		s.Equal(
			[]time.Time{t3, t1, t2},
			gframe.Must(
				res.GetColumn("ts"),
			).(*gframe.DateColumn).Data(),
		)
	}
}

func (s *sortSuite) TestBool() {
	df, err := gframe.New(
		gframe.BoolCol("flag", []bool{true, false, true, false}),
	)
	s.Require().NoError(err)

	{ //asc
		res, err := df.Sort("flag", true)
		s.Require().NoError(err)
		s.Equal(
			[]bool{false, false, true, true},
			gframe.Must(
				res.GetColumn("flag"),
			).(*gframe.BoolColumn).Data(),
		)
	}
	{ //desc
		res, err := df.Sort("flag", false)
		s.Require().NoError(err)
		s.Equal(
			[]bool{true, true, false, false},
			gframe.Must(
				res.GetColumn("flag"),
			).(*gframe.BoolColumn).Data(),
		)
	}
}

func (s *sortSuite) TestPreservesNullability() {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{3, 1, 2}),
		gframe.Must(
			gframe.Float64ColNullable(
				"v",
				[]float64{30.0, 0, 20.0},
				[]bool{true, false, true},
			),
		),
	)
	s.Require().NoError(err)
	res, err := df.Sort("id", true)
	s.Require().NoError(err)

	col := gframe.Must(res.GetColumn("v")).(*gframe.Float64Column)

	s.True(col.IsNull(0))
	s.False(col.IsNull(1))
	s.False(col.IsNull(2))
}

func (s *sortSuite) TestPreservesNullability_Float32() {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{3, 1, 2}),
		gframe.Must(
			gframe.Float32ColNullable(
				"v",
				[]float32{30.0, 0, 20.0},
				[]bool{true, false, true},
			),
		),
	)
	s.Require().NoError(err)
	res, err := df.Sort("id", true)
	s.Require().NoError(err)

	col := gframe.Must(res.GetColumn("v")).(*gframe.Float32Column)

	s.True(col.IsNull(0))
	s.False(col.IsNull(1))
	s.False(col.IsNull(2))
}

func (s *sortSuite) TestListColumn_AsSortKey_Unsupported() {
	df, err := gframe.New(
		gframe.ListInt64Col("tags", [][]int64{{2}, {1}, {3}}),
	)
	s.Require().NoError(err)

	_, err = df.Sort("tags", true)
	s.Error(err)
}

func (s *sortSuite) TestListColumn_ReorderedAsBystander() {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{3, 1, 2}),
		gframe.ListInt64Col("tags", [][]int64{{30}, {10}, {20}}),
	)
	s.Require().NoError(err)

	res, err := df.Sort("id", true)
	s.Require().NoError(err)

	s.Equal(
		[][]int64{{10}, {20}, {30}},
		gframe.Must(res.GetColumn("tags")).(*gframe.ListInt64Column).Data(),
	)
}

func (s *sortSuite) TestListColumn_ReorderedAsBystander_PreservesNullability() {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{3, 1, 2}),
		gframe.Must(gframe.ListInt64ColNullable(
			"tags",
			[][]int64{{30}, nil, {20}},
			[]bool{true, false, true},
		)),
	)
	s.Require().NoError(err)

	res, err := df.Sort("id", true)
	s.Require().NoError(err)

	col := gframe.Must(res.GetColumn("tags")).(*gframe.ListInt64Column)
	s.True(col.IsNull(0))
	s.False(col.IsNull(1))
	s.False(col.IsNull(2))
}

func (s *sortSuite) TestUnknownColumn() {
	_, err := s.sortDF().Sort("unknown", true)
	s.Error(err)
}

func (s *sortSuite) TestMultiSort_TieBrokenBySecondKey() {
	// id has two rows with value 1 ("alice" and "adam")
	// and secondary sort on name breaks the tie
	df := s.sortDF()

	res, err := df.MultiSort(
		gframe.SortKey{Column: "id", Asc: true},
		gframe.SortKey{Column: "name", Asc: true},
	)
	s.Require().NoError(err)

	ids := gframe.Must(res.GetColumn("id")).(*gframe.Int64Column).Data()
	names := gframe.Must(res.GetColumn("name")).(*gframe.StringColumn).Data()

	s.Equal([]int64{-4, 1, 1, 2, 3, 4, 5, 6, 9}, ids)
	// "adam" before "alice" for the tied id=1
	s.Equal("adam", names[1])
	s.Equal("alice", names[2])
}

func (s *sortSuite) TestMultiSort_MixedDirections() {
	df := s.sortDF()

	res, err := df.MultiSort(
		gframe.SortKey{Column: "id", Asc: true},
		gframe.SortKey{Column: "name", Asc: false}, // desc tiebreaker
	)
	s.Require().NoError(err)

	names := gframe.Must(res.GetColumn("name")).(*gframe.StringColumn).Data()

	// "alice" before "adam" when tiebreaker is desc
	s.Equal("alice", names[1])
	s.Equal("adam", names[2])
}

func (s *sortSuite) TestMultiSort_SingleKey_EquivalentToSort() {
	df := s.sortDF()

	multi, err := df.MultiSort(gframe.SortKey{Column: "id", Asc: true})
	s.Require().NoError(err)

	single, err := df.Sort("id", true)
	s.Require().NoError(err)

	s.Equal(
		gframe.Must(single.GetColumn("id")).(*gframe.Int64Column).Data(),
		gframe.Must(multi.GetColumn("id")).(*gframe.Int64Column).Data(),
	)
}

func (s *sortSuite) TestMultiSort_UnknownColumn() {
	_, err := s.sortDF().MultiSort(
		gframe.SortKey{Column: "id", Asc: true},
		gframe.SortKey{Column: "unknown", Asc: true},
	)
	s.Error(err)
}

func TestSort(t *testing.T) {
	suite.Run(t, &sortSuite{})
}
