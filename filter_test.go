package gframe_test

import (
	"testing"
	"time"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type filterSuite struct {
	suite.Suite
}

func (suite *filterSuite) TestSimpleInt64CompareExpr() {
	df, err := gframe.New(
		gframe.Int64Col("col", []int64{1, 2, 3, 4}),
	)
	suite.Require().NoError(err)

	{ // equal
		dfFiltered, err := df.Filter(gframe.Col("col").Equal(int64(3)))
		suite.Require().NoError(err)

		suite.Equal(1, dfFiltered.NumRows())
	}
	{ // lt
		dfFiltered, err := df.Filter(gframe.Col("col").Lt(int64(3)))
		suite.Require().NoError(err)

		suite.Equal(2, dfFiltered.NumRows())
	}
	{ // gt
		dfFiltered, err := df.Filter(gframe.Col("col").Gt(int64(2)))
		suite.Require().NoError(err)

		suite.Equal(2, dfFiltered.NumRows())
	}
}

func (suite *filterSuite) TestSimpleStringExpr() {
	df, err := gframe.New(
		gframe.StringCol("col", []string{"foo", "bar", "foobar", "barfoo"}),
	)
	suite.Require().NoError(err)

	{ // contains
		dfFiltered, err := df.Filter(gframe.Col("col").Contains("foo"))
		suite.Require().NoError(err)

		suite.Equal(3, dfFiltered.NumRows())
	}
	{ // has prefix
		dfFiltered, err := df.Filter(gframe.Col("col").HasPrefix("foo"))
		suite.Require().NoError(err)

		suite.Equal(2, dfFiltered.NumRows())
	}
	{ // has suffix
		dfFiltered, err := df.Filter(gframe.Col("col").HasSuffix("foo"))
		suite.Require().NoError(err)

		suite.Equal(2, dfFiltered.NumRows())
	}
	{ // equal
		dfFiltered, err := df.Filter(gframe.Col("col").Equal("foo"))
		suite.Require().NoError(err)

		suite.Equal(1, dfFiltered.NumRows())
	}
}

func (suite *filterSuite) TestSimpleFloat64CompareExpr() {
	df, err := gframe.New(
		gframe.Float64Col("val", []float64{1.0, 2.5, 3.0, 4.5}),
	)
	suite.Require().NoError(err)

	{ // equal
		got, err := df.Filter(gframe.Col("val").Equal(float64(3.0)))
		suite.Require().NoError(err)

		suite.Equal(1, got.NumRows())
		suite.Equal(
			[]float64{3.0},
			gframe.Must(
				got.GetColumn("val"),
			).(*gframe.Float64Column).Data(),
		)
	}
	{ // lt
		got, err := df.Filter(gframe.Col("val").Lt(float64(3.0)))
		suite.Require().NoError(err)

		suite.Equal(2, got.NumRows())
		suite.Equal(
			[]float64{1.0, 2.5},
			gframe.Must(
				got.GetColumn("val"),
			).(*gframe.Float64Column).Data(),
		)
	}
	{ // gt
		got, err := df.Filter(gframe.Col("val").Gt(float64(2.5)))
		suite.Require().NoError(err)

		suite.Equal(2, got.NumRows())
		suite.Equal(
			[]float64{3.0, 4.5},
			gframe.Must(
				got.GetColumn("val"),
			).(*gframe.Float64Column).Data(),
		)
	}
}

func (suite *filterSuite) TestAndExpr() {
	df, err := gframe.New(
		gframe.Int64Col("colA", []int64{1, 2, 3, 4}),
		gframe.StringCol("colB", []string{"foo", "bar", "foo", "bar"}),
	)
	suite.Require().NoError(err)

	{
		dfFiltered, err := df.Filter(
			gframe.And(
				gframe.Col("colA").Lt(int64(3)),
				gframe.Col("colB").Equal("foo"),
			),
		)
		suite.Require().NoError(err)

		suite.Equal(1, dfFiltered.NumRows())
	}
}

func (suite *filterSuite) TestOrExpr() {
	df, err := gframe.New(
		gframe.Int64Col("col", []int64{1, 2, 3, 4, 5}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(
		gframe.Or(
			gframe.Col("col").Lt(int64(2)),
			gframe.Col("col").Gt(int64(4)),
		),
	)
	suite.Require().NoError(err)

	suite.Equal(2, got.NumRows())
	suite.Equal(
		[]int64{1, 5},
		gframe.Must(
			got.GetColumn("col"),
		).(*gframe.Int64Column).Data(),
	)
}

func (suite *filterSuite) TestNotExpr() {
	df, err := gframe.New(
		gframe.StringCol("col", []string{"foo", "bar", "baz"}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(gframe.Not(gframe.Col("col").Equal("bar")))
	suite.Require().NoError(err)

	suite.Equal(2, got.NumRows())
	suite.Equal(
		[]string{"foo", "baz"},
		gframe.Must(
			got.GetColumn("col"),
		).(*gframe.StringColumn).Data(),
	)
}

func (suite *filterSuite) TestNestedLogicalExpr() {
	df, err := gframe.New(
		gframe.Int64Col("age", []int64{10, 20, 30, 40, 50}),
		gframe.StringCol(
			"name",
			[]string{"alice", "bob", "alice", "bob", "alice"},
		),
	)
	suite.Require().NoError(err)

	// (age > 15 AND age < 45) AND NOT name == "bob"
	got, err := df.Filter(
		gframe.And(
			gframe.And(
				gframe.Col("age").Gt(int64(15)),
				gframe.Col("age").Lt(int64(45)),
			),
			gframe.Not(gframe.Col("name").Equal("bob")),
		),
	)
	suite.Require().NoError(err)

	suite.Equal(1, got.NumRows())
	suite.Equal(
		[]int64{30},
		gframe.Must(
			got.GetColumn("age"),
		).(*gframe.Int64Column).Data(),
	)
	suite.Equal(
		[]string{"alice"},
		gframe.Must(
			got.GetColumn("name"),
		).(*gframe.StringColumn).Data(),
	)
}

func (suite *filterSuite) TestFilterPreservesAllColumns() {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2, 3}),
		gframe.StringCol("name", []string{"alice", "bob", "carol"}),
		gframe.Float64Col("score", []float64{9.5, 7.0, 8.2}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(gframe.Col("id").Gt(int64(1)))
	suite.Require().NoError(err)

	suite.Equal(2, got.NumRows())
	suite.Equal(
		[]int64{2, 3},
		gframe.Must(
			got.GetColumn("id"),
		).(*gframe.Int64Column).Data(),
	)
	suite.Equal(
		[]string{"bob", "carol"},
		gframe.Must(
			got.GetColumn("name"),
		).(*gframe.StringColumn).Data(),
	)
	suite.Equal(
		[]float64{7.0, 8.2},
		gframe.Must(
			got.GetColumn("score"),
		).(*gframe.Float64Column).Data(),
	)
}

func (suite *filterSuite) TestFilterNullableColumn() {
	// null rows must not match even though their zero value would satisfy Gt(0)
	df, err := gframe.New(
		gframe.Must(
			gframe.Int64ColNullable(
				"col",
				[]int64{1, 0, 3, 0, 5},
				[]bool{true, false, true, false, true},
			),
		),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(gframe.Col("col").Gt(int64(0)))
	suite.Require().NoError(err)

	suite.Equal(3, got.NumRows())
	suite.Equal(
		[]int64{1, 3, 5},
		gframe.Must(
			got.GetColumn("col"),
		).(*gframe.Int64Column).Data(),
	)
}

func (suite *filterSuite) TestFilterErrors() {
	df, err := gframe.New(
		gframe.Int64Col("num", []int64{1, 2, 3}),
		gframe.Float64Col("val", []float64{1.0, 2.0, 3.0}),
	)
	suite.Require().NoError(err)

	// unknow column
	_, err = df.Filter(gframe.Col("missing").Equal(int64(1)))
	suite.Require().Error(err)

	// type mismatch : int64 on Float64Column
	_, err = df.Filter(gframe.Col("val").Equal(int64(1)))
	suite.Require().Error(err)

	// type mismatch : string sur une Int64Column
	_, err = df.Filter(gframe.Col("num").Equal("oops"))
	suite.Require().Error(err)
}

func (suite *filterSuite) TestFilterEdgeCases() {
	df, err := gframe.New(
		gframe.Int64Col("col", []int64{1, 2, 3}),
	)
	suite.Require().NoError(err)

	// zero line
	got, err := df.Filter(gframe.Col("col").Gt(int64(100)))
	suite.Require().NoError(err)

	suite.Equal(0, got.NumRows())

	// all lines
	got, err = df.Filter(gframe.Col("col").Gt(int64(0)))
	suite.Require().NoError(err)

	suite.Equal(3, got.NumRows())

	// DataFrame empty
	empty, err := gframe.New(gframe.Int64Col("col", []int64{}))
	suite.Require().NoError(err)

	got, err = empty.Filter(gframe.Col("col").Gt(int64(0)))
	suite.Require().NoError(err)
	suite.Equal(0, got.NumRows())
}

func (suite *filterSuite) TestInString() {
	df, err := gframe.New(
		gframe.StringCol("kind", []string{
			"bot", "agent", "guest", "bot", "agent",
		}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(gframe.Col("kind").In("bot", "agent"))
	suite.Require().NoError(err)

	suite.Equal(4, got.NumRows())
	suite.Equal(
		[]string{"bot", "agent", "bot", "agent"},
		gframe.Must(
			got.GetColumn("kind"),
		).(*gframe.StringColumn).Data(),
	)
}

func (suite *filterSuite) TestInInt64() {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2, 3, 4, 5}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(
		gframe.Col("id").In(int64(1), int64(3), int64(5)),
	)
	suite.Require().NoError(err)

	suite.Equal(3, got.NumRows())
	suite.Equal(
		[]int64{1, 3, 5},
		gframe.Must(
			got.GetColumn("id"),
		).(*gframe.Int64Column).Data(),
	)
}

func (suite *filterSuite) TestInInt64AcceptsInt() {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2, 3, 4, 5}),
	)
	suite.Require().NoError(err)

	// bare int literals, like Equal(3), not int64(3)
	got, err := df.Filter(gframe.Col("id").In(1, 3, 5))
	suite.Require().NoError(err)

	suite.Equal(3, got.NumRows())
	suite.Equal(
		[]int64{1, 3, 5},
		gframe.Must(
			got.GetColumn("id"),
		).(*gframe.Int64Column).Data(),
	)
}

func (suite *filterSuite) TestInFloat64() {
	df, err := gframe.New(
		gframe.Float64Col("score", []float64{1.0, 2.5, 3.0, 4.5}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(
		gframe.Col("score").In(float64(2.5), float64(4.5)),
	)
	suite.Require().NoError(err)

	suite.Equal(2, got.NumRows())
	suite.Equal(
		[]float64{2.5, 4.5},
		gframe.Must(
			got.GetColumn("score"),
		).(*gframe.Float64Column).Data(),
	)
}

func (suite *filterSuite) TestInNoMatch() {
	df, err := gframe.New(
		gframe.StringCol("kind", []string{"bot", "agent", "guest"}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(gframe.Col("kind").In("unknown"))
	suite.Require().NoError(err)
	suite.Equal(0, got.NumRows())
}

func (suite *filterSuite) TestInAllMatch() {
	df, err := gframe.New(
		gframe.StringCol("kind", []string{"bot", "agent"}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(gframe.Col("kind").In("bot", "agent"))
	suite.Require().NoError(err)
	suite.Equal(2, got.NumRows())
}

func (suite *filterSuite) TestInTypeMismatch() {
	df, err := gframe.New(
		gframe.StringCol("kind", []string{"bot", "agent"}),
	)
	suite.Require().NoError(err)

	_, err = df.Filter(gframe.Col("kind").In(int64(1), int64(2)))
	suite.Require().Error(err)
}

func (suite *filterSuite) TestInCombinedWithAnd() {
	df, err := gframe.New(
		gframe.StringCol("kind", []string{"bot", "agent", "guest", "bot"}),
		gframe.Int64Col("score", []int64{10, 20, 30, 40}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(gframe.And(
		gframe.Col("kind").In("bot", "agent"),
		gframe.Col("score").Gt(int64(15)),
	))
	suite.Require().NoError(err)

	suite.Equal(2, got.NumRows())
	suite.Equal(
		[]string{"agent", "bot"},
		gframe.Must(
			got.GetColumn("kind"),
		).(*gframe.StringColumn).Data(),
	)
}

func (suite *filterSuite) TestDateCompare() {
	t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	t3 := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)

	df, err := gframe.New(gframe.DateCol("ts", []time.Time{t1, t2, t3}))
	suite.Require().NoError(err)

	res, err := df.Filter(gframe.Col("ts").Equal(t2))
	suite.Require().NoError(err)

	suite.Equal(1, res.NumRows())

	res, err = df.Filter(gframe.Col("ts").Gt(t1))
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())

	res, err = df.Filter(gframe.Col("ts").Lt(t3))
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())
}

func (suite *filterSuite) TestInDate() {
	t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	t3 := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)

	df, err := gframe.New(gframe.DateCol("ts", []time.Time{t1, t2, t3}))
	suite.Require().NoError(err)

	res, err := df.Filter(gframe.Col("ts").In(t1, t3))
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())
}

func (suite *filterSuite) TestLogical_ErrorPropagation() {
	df, err := gframe.New(gframe.Int64Col("v", []int64{1, 2}))
	suite.Require().NoError(err)

	bad := gframe.Col("missing").Equal(int64(1))
	good := gframe.Col("v").Equal(int64(1))

	_, err = df.Filter(gframe.And(bad, good)) // left fails
	suite.Require().Error(err)

	_, err = df.Filter(gframe.And(good, bad)) // right fails
	suite.Require().Error(err)

	_, err = df.Filter(gframe.Or(bad, good)) // left fails
	suite.Require().Error(err)

	_, err = df.Filter(gframe.Or(good, bad)) // right fails
	suite.Require().Error(err)

	_, err = df.Filter(gframe.Not(bad))
	suite.Require().Error(err)
}

func (suite *filterSuite) TestStringCol_GtLt_ReturnsError() {
	df, err := gframe.New(
		gframe.StringCol("name", []string{"alice", "bob", "carol"}),
	)
	suite.Require().NoError(err)

	_, err = df.Filter(gframe.Col("name").Gt("bob"))
	suite.Require().Error(err, "Gt on string column should return an error")

	_, err = df.Filter(gframe.Col("name").Lt("bob"))
	suite.Require().Error(err, "Lt on string column should return an error")
}

func (suite *filterSuite) TestSimpleFloat32CompareExpr() {
	df, err := gframe.New(
		gframe.Float32Col("val", []float32{1.0, 2.5, 3.0, 4.5}),
	)
	suite.Require().NoError(err)

	{ // equal
		got, err := df.Filter(gframe.Col("val").Equal(float32(3.0)))
		suite.Require().NoError(err)

		suite.Equal(1, got.NumRows())
		suite.Equal(
			[]float32{3.0},
			gframe.Must(
				got.GetColumn("val"),
			).(*gframe.Float32Column).Data(),
		)
	}
	{ // lt
		got, err := df.Filter(gframe.Col("val").Lt(float32(3.0)))
		suite.Require().NoError(err)

		suite.Equal(2, got.NumRows())
		suite.Equal(
			[]float32{1.0, 2.5},
			gframe.Must(
				got.GetColumn("val"),
			).(*gframe.Float32Column).Data(),
		)
	}
	{ // gt
		got, err := df.Filter(gframe.Col("val").Gt(float32(2.5)))
		suite.Require().NoError(err)

		suite.Equal(2, got.NumRows())
		suite.Equal(
			[]float32{3.0, 4.5},
			gframe.Must(
				got.GetColumn("val"),
			).(*gframe.Float32Column).Data(),
		)
	}
}

func (suite *filterSuite) TestInFloat32() {
	df, err := gframe.New(
		gframe.Float32Col("score", []float32{1.0, 2.5, 3.0, 4.5}),
	)
	suite.Require().NoError(err)

	got, err := df.Filter(
		gframe.Col("score").In(float32(2.5), float32(4.5)),
	)
	suite.Require().NoError(err)

	suite.Equal(2, got.NumRows())
	suite.Equal(
		[]float32{2.5, 4.5},
		gframe.Must(
			got.GetColumn("score"),
		).(*gframe.Float32Column).Data(),
	)
}

func (suite *filterSuite) TestListInt64Col_CompareAndIn_ReturnsError() {
	df, err := gframe.New(
		gframe.ListInt64Col("tags", [][]int64{{1}, {2, 3}}),
	)
	suite.Require().NoError(err)

	_, err = df.Filter(gframe.Col("tags").Equal([]int64{1}))
	suite.Require().Error(err, "comparison on list column should return an error")

	_, err = df.Filter(gframe.Col("tags").In([]int64{1}))
	suite.Require().Error(err, "In on list column should return an error")
}

func (suite *filterSuite) TestGroupBy_BoolKey() {
	df, err := gframe.New(
		gframe.BoolCol("active", []bool{true, false, true, false, true}),
		gframe.Int64Col("v", []int64{1, 2, 3, 4, 5}),
	)
	suite.Require().NoError(err)

	res, err := df.GroupBy("active").Agg(gframe.CountAgg("n"))
	suite.Require().NoError(err)
	suite.Equal(2, res.NumRows())

	counts := gframe.Must(res.GetColumn("n")).(*gframe.Float64Column).Data()
	// insertion order: true first (row 0), then false (row 1)
	suite.Equal([]float64{3, 2}, counts)
}

func TestFilter(t *testing.T) {
	suite.Run(t, &filterSuite{})
}
