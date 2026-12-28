package gframe_test

import (
	"testing"
	"time"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type joinSuite struct {
	suite.Suite
}

func (suite *joinSuite) ordersDF() *gframe.DataFrame {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2, 3}),
		gframe.Float64Col("total", []float64{100, 200, 150}),
	)
	suite.Require().NoError(err)

	return df
}

func (suite *joinSuite) customersDF() *gframe.DataFrame {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 3, 4}),
		gframe.StringCol(
			"name",
			[]string{"Alice", "Charlie", "Diana"},
		),
	)
	suite.Require().NoError(err)

	return df
}

func (suite *joinSuite) TestJoin_Inner() {
	res, err := suite.ordersDF().Join(
		suite.customersDF(), "id", gframe.InnerJoin,
	)
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())

	ids := gframe.Must(res.GetColumn("id")).(*gframe.Int64Column).Data()
	names := gframe.Must(res.GetColumn("name")).(*gframe.StringColumn).Data()
	suite.Equal([]int64{1, 3}, ids)
	suite.Equal([]string{"Alice", "Charlie"}, names)
}

func (suite *joinSuite) TestJoin_Left() {
	res, err := suite.ordersDF().Join(
		suite.customersDF(), "id", gframe.LeftJoin,
	)
	suite.Require().NoError(err)

	suite.Equal(3, res.NumRows())

	ids := gframe.Must(res.GetColumn("id")).(*gframe.Int64Column).Data()
	suite.Equal([]int64{1, 2, 3}, ids)

	nameCol := gframe.Must(res.GetColumn("name")).(*gframe.StringColumn)
	suite.True(nameCol.IsNull(1))
	suite.False(nameCol.IsNull(0))
	suite.False(nameCol.IsNull(2))
}

func (suite *joinSuite) TestJoin_Right() {
	res, err := suite.ordersDF().Join(
		suite.customersDF(), "id", gframe.RightJoin,
	)
	suite.Require().NoError(err)

	suite.Equal(3, res.NumRows())

	ids := gframe.Must(res.GetColumn("id")).(*gframe.Int64Column).Data()
	suite.Equal([]int64{1, 3, 4}, ids)

	totalCol := gframe.Must(res.GetColumn("total")).(*gframe.Float64Column)
	suite.True(totalCol.IsNull(2))
}

func (suite *joinSuite) TestJoin_FullOuter() {
	res, err := suite.ordersDF().Join(
		suite.customersDF(), "id", gframe.FullOuter,
	)
	suite.Require().NoError(err)

	suite.Equal(4, res.NumRows())
}

func (suite *joinSuite) TestJoin_DuplicateKeys() {
	left, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 1, 2}),
		gframe.Float64Col("total", []float64{100, 200, 150}),
	)
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 1}),
		gframe.StringCol("name", []string{"Alice", "Alicia"}),
	)
	suite.Require().NoError(err)

	res, err := left.Join(right, "id", gframe.InnerJoin)
	suite.Require().NoError(err)

	suite.Equal(4, res.NumRows())

	names := gframe.Must(res.GetColumn("name")).(*gframe.StringColumn).Data()
	suite.Equal([]string{"Alice", "Alicia", "Alice", "Alicia"}, names)
}

func (suite *joinSuite) TestJoin_UnknownColumn() {
	_, err := suite.ordersDF().Join(
		suite.customersDF(), "unknown", gframe.InnerJoin,
	)
	suite.Error(err)
}

func (suite *joinSuite) TestJoin_BoolColumn() {
	left, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
		gframe.BoolCol("active", []bool{true, false}),
	)
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
		gframe.StringCol("name", []string{"alice", "bob"}),
	)
	suite.Require().NoError(err)

	res, err := left.Join(right, "id", gframe.InnerJoin)
	suite.Require().NoError(err)

	suite.Equal(
		[]bool{true, false},
		gframe.Must(
			res.GetColumn("active"),
		).(*gframe.BoolColumn).Data(),
	)
}

func (suite *joinSuite) TestJoin_DateColumn() {
	t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

	left, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
		gframe.DateCol("created_at", []time.Time{t1, t2}),
	)
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
		gframe.StringCol("name", []string{"alice", "bob"}),
	)
	suite.Require().NoError(err)

	res, err := left.Join(right, "id", gframe.InnerJoin)
	suite.Require().NoError(err)

	suite.Equal(
		[]time.Time{t1, t2},
		gframe.Must(
			res.GetColumn("created_at"),
		).(*gframe.DateColumn).Data(),
	)
}

func (suite *joinSuite) TestJoin_Float32Key() {
	left, err := gframe.New(
		gframe.Float32Col("id", []float32{1.5, 2.5}),
		gframe.StringCol("name", []string{"alice", "bob"}),
	)
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.Float32Col("id", []float32{1.5, 2.5}),
		gframe.BoolCol("active", []bool{true, false}),
	)
	suite.Require().NoError(err)

	res, err := left.Join(right, "id", gframe.InnerJoin)
	suite.Require().NoError(err)

	suite.Equal(
		[]float32{1.5, 2.5},
		gframe.Must(res.GetColumn("id")).(*gframe.Float32Column).Data(),
	)
	suite.Equal(
		[]bool{true, false},
		gframe.Must(res.GetColumn("active")).(*gframe.BoolColumn).Data(),
	)
}

func (suite *joinSuite) TestJoin_Right_NullableFloat32() {
	left, err := gframe.New(
		gframe.Int64Col("id", []int64{1}),
		gframe.StringCol("name", []string{"alice"}),
	)
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
		gframe.Float32Col("score", []float32{9.5, 4.5}),
	)
	suite.Require().NoError(err)

	res, err := left.Join(right, "id", gframe.RightJoin)
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())

	score := gframe.Must(res.GetColumn("score")).(*gframe.Float32Column)
	suite.Equal([]float32{9.5, 4.5}, score.Data())

	name := gframe.Must(res.GetColumn("name")).(*gframe.StringColumn)
	suite.False(name.IsNull(0))
	suite.True(name.IsNull(1))
}

func (suite *joinSuite) TestJoin_ListInt64Key_Errors() {
	left, err := gframe.New(
		gframe.ListInt64Col("id", [][]int64{{1}, {2}}),
		gframe.StringCol("name", []string{"alice", "bob"}),
	)
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.ListInt64Col("id", [][]int64{{1}, {2}}),
		gframe.BoolCol("active", []bool{true, false}),
	)
	suite.Require().NoError(err)

	_, err = left.Join(right, "id", gframe.InnerJoin)
	suite.Error(err)
}

func (suite *joinSuite) TestJoin_Right_NullableListColumn() {
	left, err := gframe.New(
		gframe.Int64Col("id", []int64{1}),
		gframe.StringCol("name", []string{"alice"}),
	)
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
		gframe.ListInt64Col("tags", [][]int64{{1, 2}, {3}}),
	)
	suite.Require().NoError(err)

	res, err := left.Join(right, "id", gframe.RightJoin)
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())

	tags := gframe.Must(res.GetColumn("tags")).(*gframe.ListInt64Column)
	suite.Equal([][]int64{{1, 2}, {3}}, tags.Data())

	name := gframe.Must(res.GetColumn("name")).(*gframe.StringColumn)
	suite.False(name.IsNull(0))
	suite.True(name.IsNull(1))
}

func (suite *joinSuite) TestJoin_Left_NullableListColumn_UnmatchedRow() {
	left, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
	)
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.Int64Col("id", []int64{1}),
		gframe.ListInt64Col("tags", [][]int64{{1, 2}}),
	)
	suite.Require().NoError(err)

	res, err := left.Join(right, "id", gframe.LeftJoin)
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())

	tags := gframe.Must(res.GetColumn("tags")).(*gframe.ListInt64Column)
	suite.False(tags.IsNull(0))
	suite.Equal([]int64{1, 2}, tags.Data()[0])
	suite.True(tags.IsNull(1)) // id=2 has no match in right, tags is null
}

// TestJoin_AllListTypes_PayloadColumn checks gatherCol's per-type block for
// every list element type: matched rows carry the value through, unmatched
// rows come back null. Only int64 and date were exercised by the tests
// above; the others (float64, float32, string, bool) were only hand-added
// and never run until now.
func (suite *joinSuite) TestJoin_AllListTypes_PayloadColumn() {
	left, err := gframe.New(gframe.Int64Col("id", []int64{1, 2}))
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.Int64Col("id", []int64{1}),
		gframe.ListFloat64Col("f64", [][]float64{{1.5}}),
		gframe.ListFloat32Col("f32", [][]float32{{1.5}}),
		gframe.ListStringCol("str", [][]string{{"a"}}),
		gframe.ListBoolCol("bl", [][]bool{{true}}),
	)
	suite.Require().NoError(err)

	// id=2 has no match in right, so all right-side list columns are null
	// for that row; id=1 matches and carries the real values through.
	res, err := left.Join(right, "id", gframe.LeftJoin)
	suite.Require().NoError(err)
	suite.Equal(2, res.NumRows())

	f64 := gframe.Must(res.GetColumn("f64")).(*gframe.ListFloat64Column)
	suite.False(f64.IsNull(0))
	suite.Equal([]float64{1.5}, f64.Data()[0])
	suite.True(f64.IsNull(1))

	f32 := gframe.Must(res.GetColumn("f32")).(*gframe.ListFloat32Column)
	suite.False(f32.IsNull(0))
	suite.Equal([]float32{1.5}, f32.Data()[0])
	suite.True(f32.IsNull(1))

	str := gframe.Must(res.GetColumn("str")).(*gframe.ListStringColumn)
	suite.False(str.IsNull(0))
	suite.Equal([]string{"a"}, str.Data()[0])
	suite.True(str.IsNull(1))

	bl := gframe.Must(res.GetColumn("bl")).(*gframe.ListBoolColumn)
	suite.False(bl.IsNull(0))
	suite.Equal([]bool{true}, bl.Data()[0])
	suite.True(bl.IsNull(1))
}

func (suite *joinSuite) TestJoin_Right_NullableBoolDate() {
	t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

	left, err := gframe.New(
		gframe.Int64Col("id", []int64{1}),
		gframe.StringCol("name", []string{"alice"}),
	)
	suite.Require().NoError(err)

	right, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
		gframe.BoolCol("flag", []bool{true, false}),
		gframe.DateCol("ts", []time.Time{t1, t2}),
	)
	suite.Require().NoError(err)

	res, err := left.Join(right, "id", gframe.RightJoin)
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())

	name := gframe.Must(
		res.GetColumn("name"),
	).(*gframe.StringColumn)
	suite.False(name.IsNull(0))
	suite.True(name.IsNull(1))

	flag := gframe.Must(
		res.GetColumn("flag"),
	).(*gframe.BoolColumn)
	suite.Equal([]bool{true, false}, flag.Data())

	ts := gframe.Must(
		res.GetColumn("ts"),
	).(*gframe.DateColumn)
	suite.Equal([]time.Time{t1, t2}, ts.Data())
}

func TestJoin(t *testing.T) {
	suite.Run(t, &joinSuite{})
}
