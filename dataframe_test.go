package gframe_test

import (
	"math"
	"testing"
	"time"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type dataframeSuite struct {
	suite.Suite
}

func (suite *dataframeSuite) newDataFrame() (
	*gframe.DataFrame, []gframe.Column,
) {
	colA := gframe.Int64Col("colA", []int64{1, 2, 3, 4})
	colB := gframe.Int64Col("colB", []int64{1, 2, 3, 4})

	df, err := gframe.New(colA, colB)

	suite.Require().NoError(err)

	return df, []gframe.Column{colA, colB}
}

func (suite *dataframeSuite) Test_New_Empty() {
	df, err := gframe.New()
	suite.Require().NoError(err)

	suite.Equal(0, df.NumRows())
	suite.Equal(0, df.NumColumns())
}

func (suite *dataframeSuite) Test_New_NilColumn() {
	_, err := gframe.New(nil)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_New_EmptyName() {
	_, err := gframe.New(gframe.Int64Col("", []int64{1}))
	suite.Error(err)
}

func (suite *dataframeSuite) Test_New_MismatchedLengths() {
	_, err := gframe.New(
		gframe.Int64Col("a", []int64{1, 2}),
		gframe.Int64Col("b", []int64{1}),
	)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_New_DuplicateNames() {
	_, err := gframe.New(
		gframe.Int64Col("a", []int64{1}),
		gframe.Int64Col("a", []int64{2}),
	)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_NumRows() {
	df, _ := suite.newDataFrame()
	suite.Equal(4, df.NumRows())
}

func (suite *dataframeSuite) Test_NumCols() {
	df, _ := suite.newDataFrame()
	suite.Equal(2, df.NumColumns())
}

func (suite *dataframeSuite) Test_Cols() {
	df, _ := suite.newDataFrame()
	suite.Equal([]string{"colA", "colB"}, df.Columns())
}

func (suite *dataframeSuite) Test_Column() {
	{ // with true column
		df, cols := suite.newDataFrame()
		col, err := df.Column("colA")

		suite.Require().NoError(err)

		suite.Equal(cols[0], col)
	}
	{ // with false column
		df, _ := suite.newDataFrame()

		_, err := df.Column("foo")
		suite.Error(err)
	}
}

func (suite *dataframeSuite) Test_HasColumn() {
	{ // with true column
		df, _ := suite.newDataFrame()
		ok := df.HasColumn("colA")

		suite.True(ok)
	}
	{ // with false column
		df, _ := suite.newDataFrame()
		ok := df.HasColumn("foo")

		suite.False(ok)
	}
}

func (suite *dataframeSuite) Test_AddCol() {
	df, _ := suite.newDataFrame()
	col := gframe.Int64Col("colC", []int64{5, 6, 7, 8})

	df, err := df.AddColumn(col)
	suite.Require().NoError(err)
	suite.Equal(3, df.NumColumns())
	suite.True(df.HasColumn("colC"))
	suite.Equal(col, gframe.Must(df.Column("colC")))
}

func (suite *dataframeSuite) Test_AddCol_DuplicateName() {
	df, _ := suite.newDataFrame()

	_, err := df.AddColumn(gframe.Int64Col("colA", []int64{5, 6, 7, 8}))
	suite.Error(err)
}

func (suite *dataframeSuite) Test_AddCol_WrongLength() {
	df, _ := suite.newDataFrame()

	_, err := df.AddColumn(gframe.Int64Col("colC", []int64{1, 2}))
	suite.Error(err)
}

func (suite *dataframeSuite) Test_AddCol_EmptyDataFrame() {
	df, err := gframe.New()
	suite.Require().NoError(err)

	df, err = df.AddColumn(gframe.Int64Col("a", []int64{1, 2, 3}))
	suite.NoError(err)

	suite.Equal(1, df.NumColumns())
	suite.Equal(3, df.NumRows())
}

func (suite *dataframeSuite) Test_Select() {
	df, _ := suite.newDataFrame()

	res, err := df.Select("colB", "colA")
	suite.Require().NoError(err)

	suite.Equal(2, res.NumColumns())
	suite.Equal([]string{"colB", "colA"}, res.Columns())
}

func (suite *dataframeSuite) Test_Select_UnknownColumn() {
	df, _ := suite.newDataFrame()

	_, err := df.Select("colA", "missing")
	suite.Error(err)
}

func (suite *dataframeSuite) Test_Select_SingleColumn() {
	df, _ := suite.newDataFrame()

	res, err := df.Select("colA")
	suite.Require().NoError(err)

	suite.Equal(1, res.NumColumns())
	suite.Equal(4, res.NumRows())
}

func (suite *dataframeSuite) Test_Head() {
	df, _ := suite.newDataFrame()

	res, err := df.Head(2)
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())
	suite.Equal(
		[]int64{1, 2},
		gframe.Must(
			res.Column("colA"),
		).(*gframe.Int64Column).Data(),
	)
}

func (suite *dataframeSuite) Test_Head_ExceedsRows() {
	df, _ := suite.newDataFrame()

	res, err := df.Head(100)
	suite.Require().NoError(err)

	suite.Equal(df.NumRows(), res.NumRows())
}

func (suite *dataframeSuite) Test_Head_Zero() {
	df, _ := suite.newDataFrame()

	res, err := df.Head(0)
	suite.Require().NoError(err)

	suite.Equal(0, res.NumRows())
	suite.Equal(df.NumColumns(), res.NumColumns())
}

func (suite *dataframeSuite) Test_Row() {
	df, _ := suite.newDataFrame()
	res, err := df.Row(1)
	suite.Require().NoError(err)

	suite.Equal([]string{"colA", "colB"}, df.Columns())
	suite.Equal(1, res.NumRows())

	colAData := gframe.Must(res.Column("colA")).(*gframe.Int64Column).Data()
	suite.Equal([]int64{2}, colAData)
}

func (suite *dataframeSuite) Test_RowNegIndex() {
	df, _ := suite.newDataFrame()
	_, err := df.Row(-1)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_RowExceedRows() {
	df, _ := suite.newDataFrame()
	_, err := df.Row(4)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_Slice() {
	df, _ := suite.newDataFrame()
	res, err := df.Slice(1, 3)
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())
	colAData := gframe.Must(res.Column("colA")).(*gframe.Int64Column).Data()
	suite.Equal([]int64{2, 3}, colAData)
}

func (suite *dataframeSuite) Test_Slice_ListColumn() {
	df, err := gframe.New(
		gframe.ListInt64Col("tags", [][]int64{{1}, {2, 3}, {4}, {5, 6}}),
	)
	suite.Require().NoError(err)

	res, err := df.Slice(1, 3)
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())
	suite.Equal(
		[][]int64{{2, 3}, {4}},
		gframe.Must(res.Column("tags")).(*gframe.ListInt64Column).Data(),
	)
}

func (suite *dataframeSuite) Test_Slice_ListColumn_Nullable() {
	df, err := gframe.New(
		gframe.Must(gframe.ListInt64ColNullable(
			"tags",
			[][]int64{{1}, nil, {4}, nil},
			[]bool{true, false, true, false},
		)),
	)
	suite.Require().NoError(err)

	res, err := df.Slice(1, 3)
	suite.Require().NoError(err)

	col := gframe.Must(res.Column("tags")).(*gframe.ListInt64Column)
	suite.Equal(2, res.NumRows())
	suite.True(col.IsNull(0))
	suite.False(col.IsNull(1))
	suite.Equal([]int64{4}, col.Data()[1])
}

func (suite *dataframeSuite) Test_SliceFullRange() {
	df, _ := suite.newDataFrame()
	res, err := df.Slice(0, 4)
	suite.Require().NoError(err)

	suite.Equal(4, res.NumRows())
}

func (suite *dataframeSuite) Test_SliceEmptyRange() {
	df, _ := suite.newDataFrame()
	res, err := df.Slice(2, 2)
	suite.Require().NoError(err)

	suite.Equal(0, res.NumRows())
}

func (suite *dataframeSuite) Test_SliceInvertedRange() {
	df, _ := suite.newDataFrame()
	_, err := df.Slice(3, 1)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_SliceNegStart() {
	df, _ := suite.newDataFrame()
	_, err := df.Slice(-1, 2)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_SliceExceedRows() {
	df, _ := suite.newDataFrame()
	_, err := df.Slice(1, 5)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_Rename() {
	df, _ := suite.newDataFrame()

	df, err := df.Rename("colA", "renamed")
	suite.Require().NoError(err)

	suite.True(df.HasColumn("renamed"))
	suite.False(df.HasColumn("colA"))

	suite.Equal(
		[]int64{1, 2, 3, 4},
		gframe.Must(
			df.Column("renamed"),
		).(*gframe.Int64Column).Data(),
	)
}

func (suite *dataframeSuite) Test_Rename_ListColumn() {
	df, err := gframe.New(
		gframe.ListInt64Col("tags", [][]int64{{1, 2}, {3}}),
	)
	suite.Require().NoError(err)

	df, err = df.Rename("tags", "renamed")
	suite.Require().NoError(err)

	suite.True(df.HasColumn("renamed"))
	suite.False(df.HasColumn("tags"))
	suite.Equal(
		[][]int64{{1, 2}, {3}},
		gframe.Must(
			df.Column("renamed"),
		).(*gframe.ListInt64Column).Data(),
	)
}

func (suite *dataframeSuite) Test_Rename_UnknownColumn() {
	df, _ := suite.newDataFrame()

	_, err := df.Rename("missing", "x")
	suite.Error(err)
}

func (suite *dataframeSuite) Test_Rename_TargetExists() {
	df, _ := suite.newDataFrame()

	_, err := df.Rename("colA", "colB")
	suite.Error(err)
}

func (suite *dataframeSuite) Test_DropNulls_RemovesNullRows() {
	df, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2, 3}),
		gframe.Must(
			gframe.Float64ColNullable("v",
				[]float64{1.0, 0, 3.0},
				[]bool{true, false, true},
			),
		),
	)
	suite.Require().NoError(err)

	res, err := df.DropNulls()
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())
	suite.Equal(
		[]int64{1, 3},
		gframe.Must(
			res.Column("id"),
		).(*gframe.Int64Column).Data(),
	)
}

func (suite *dataframeSuite) Test_DropNulls_NoNulls() {
	df, _ := suite.newDataFrame()

	res, err := df.DropNulls()
	suite.Require().NoError(err)

	suite.Equal(df.NumRows(), res.NumRows())
}

func (suite *dataframeSuite) Test_DropNulls_AllNull() {
	df, err := gframe.New(
		gframe.Must(
			gframe.Float64ColNullable("v",
				[]float64{0, 0, 0},
				[]bool{false, false, false},
			),
		),
	)
	suite.Require().NoError(err)

	res, err := df.DropNulls()
	suite.Require().NoError(err)

	suite.Equal(0, res.NumRows())
}

func (suite *dataframeSuite) Test_DropNulls_MultipleColumns_IntersectsRows() {
	df, err := gframe.New(
		gframe.Must(
			gframe.Float64ColNullable("a",
				[]float64{1, 0, 3},
				[]bool{true, false, true},
			),
		),
		gframe.Must(
			gframe.Float64ColNullable("b",
				[]float64{0, 2, 3},
				[]bool{false, true, true},
			),
		),
	)
	suite.Require().NoError(err)

	res, err := df.DropNulls()
	suite.Require().NoError(err)

	suite.Equal(1, res.NumRows())
	suite.InDelta(3.0, gframe.Must(
		res.Column("a"),
	).(*gframe.Float64Column).Data()[0], 1e-9)
}

func (suite *dataframeSuite) Test_Concat() {
	df1, err := gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
		gframe.Float64Col("v", []float64{1.0, 2.0}),
	)
	suite.Require().NoError(err)

	df2, err := gframe.New(
		gframe.Int64Col("id", []int64{3, 4}),
		gframe.Float64Col("v", []float64{3.0, 4.0}),
	)
	suite.Require().NoError(err)

	res, err := df1.Concat(df2)
	suite.Require().NoError(err)

	suite.Equal(4, res.NumRows())
	suite.Equal(2, res.NumColumns())
	suite.Equal(
		[]int64{1, 2, 3, 4},
		gframe.Must(res.Column("id")).(*gframe.Int64Column).Data(),
	)
	suite.InDeltaSlice(
		[]float64{1.0, 2.0, 3.0, 4.0},
		gframe.Must(res.Column("v")).(*gframe.Float64Column).Data(),
		1e-9,
	)
}

func (suite *dataframeSuite) Test_Concat_PreservesNulls() {
	df1, err := gframe.New(
		gframe.Must(gframe.Float64ColNullable("v",
			[]float64{1.0, 0},
			[]bool{true, false},
		)),
	)
	suite.Require().NoError(err)

	df2, err := gframe.New(
		gframe.Must(gframe.Float64ColNullable("v",
			[]float64{0, 3.0},
			[]bool{false, true},
		)),
	)
	suite.Require().NoError(err)

	res, err := df1.Concat(df2)
	suite.Require().NoError(err)

	col := gframe.Must(res.Column("v")).(*gframe.Float64Column)
	suite.Equal(4, res.NumRows())
	suite.False(col.IsNull(0))
	suite.True(col.IsNull(1))
	suite.True(col.IsNull(2))
	suite.False(col.IsNull(3))
}

func (suite *dataframeSuite) Test_Concat_ListColumn() {
	df1, err := gframe.New(
		gframe.ListInt64Col("tags", [][]int64{{1}, {2, 3}}),
	)
	suite.Require().NoError(err)

	df2, err := gframe.New(
		gframe.ListInt64Col("tags", [][]int64{{4}}),
	)
	suite.Require().NoError(err)

	res, err := df1.Concat(df2)
	suite.Require().NoError(err)

	suite.Equal(3, res.NumRows())
	suite.Equal(
		[][]int64{{1}, {2, 3}, {4}},
		gframe.Must(res.Column("tags")).(*gframe.ListInt64Column).Data(),
	)
}

func (suite *dataframeSuite) Test_Concat_ListColumn_PreservesNulls() {
	df1, err := gframe.New(
		gframe.Must(gframe.ListInt64ColNullable("tags",
			[][]int64{{1}, nil},
			[]bool{true, false},
		)),
	)
	suite.Require().NoError(err)

	df2, err := gframe.New(
		gframe.Must(gframe.ListInt64ColNullable("tags",
			[][]int64{nil, {4}},
			[]bool{false, true},
		)),
	)
	suite.Require().NoError(err)

	res, err := df1.Concat(df2)
	suite.Require().NoError(err)

	col := gframe.Must(res.Column("tags")).(*gframe.ListInt64Column)
	suite.Equal(4, res.NumRows())
	suite.False(col.IsNull(0))
	suite.True(col.IsNull(1))
	suite.True(col.IsNull(2))
	suite.False(col.IsNull(3))
}

func (suite *dataframeSuite) Test_Concat_ColumnCountMismatch() {
	df1, err := gframe.New(
		gframe.Int64Col("a", []int64{1}),
		gframe.Int64Col("b", []int64{2}),
	)
	suite.Require().NoError(err)

	df2, err := gframe.New(
		gframe.Int64Col("a", []int64{3}),
	)
	suite.Require().NoError(err)

	_, err = df1.Concat(df2)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_Concat_MissingColumn() {
	df1, err := gframe.New(
		gframe.Int64Col("a", []int64{1}),
		gframe.Int64Col("b", []int64{2}),
	)
	suite.Require().NoError(err)

	df2, err := gframe.New(
		gframe.Int64Col("a", []int64{3}),
		gframe.Int64Col("c", []int64{4}),
	)
	suite.Require().NoError(err)

	_, err = df1.Concat(df2)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_Concat_TypeMismatch() {
	df1, err := gframe.New(
		gframe.Int64Col("a", []int64{1}),
	)
	suite.Require().NoError(err)

	df2, err := gframe.New(
		gframe.Float64Col("a", []float64{2.0}),
	)
	suite.Require().NoError(err)

	_, err = df1.Concat(df2)
	suite.Error(err)
}

func (suite *dataframeSuite) Test_Concat_WithEmptyDataFrame() {
	df1, err := gframe.New(
		gframe.Int64Col("a", []int64{1, 2}),
	)
	suite.Require().NoError(err)

	df2, err := gframe.New(
		gframe.Int64Col("a", []int64{}),
	)
	suite.Require().NoError(err)

	res, err := df1.Concat(df2)
	suite.Require().NoError(err)

	suite.Equal(2, res.NumRows())
	suite.Equal(
		[]int64{1, 2},
		gframe.Must(res.Column("a")).(*gframe.Int64Column).Data(),
	)
}

func (suite *dataframeSuite) mustNew(cols ...gframe.Column) *gframe.DataFrame {
	df, err := gframe.New(cols...)
	suite.Require().NoError(err)

	return df
}

func (suite *dataframeSuite) Test_Equal_SameContent() {
	a := suite.mustNew(
		gframe.StringCol("name", []string{"alice", "bob"}),
		gframe.Int64Col("age", []int64{30, 40}),
		gframe.BoolCol("active", []bool{true, false}),
	)
	b := suite.mustNew(
		gframe.StringCol("name", []string{"alice", "bob"}),
		gframe.Int64Col("age", []int64{30, 40}),
		gframe.BoolCol("active", []bool{true, false}),
	)

	suite.True(a.Equal(b))
	suite.True(b.Equal(a))
	suite.True(a.Equal(a))
}

func (suite *dataframeSuite) Test_Equal_Empty() {
	suite.True(suite.mustNew().Equal(suite.mustNew()))
}

func (suite *dataframeSuite) Test_Equal_Nil() {
	var nilDF *gframe.DataFrame
	df := suite.mustNew(gframe.Int64Col("a", []int64{1}))

	suite.True(nilDF.Equal(nil))
	suite.False(nilDF.Equal(df))
	suite.False(df.Equal(nil))
}

func (suite *dataframeSuite) Test_Equal_DifferentRowCount() {
	a := suite.mustNew(gframe.Int64Col("a", []int64{1, 2}))
	b := suite.mustNew(gframe.Int64Col("a", []int64{1, 2, 3}))

	suite.False(a.Equal(b))
}

func (suite *dataframeSuite) Test_Equal_DifferentColumnCount() {
	a := suite.mustNew(gframe.Int64Col("a", []int64{1}))
	b := suite.mustNew(
		gframe.Int64Col("a", []int64{1}),
		gframe.Int64Col("b", []int64{1}),
	)

	suite.False(a.Equal(b))
}

func (suite *dataframeSuite) Test_Equal_DifferentColumnName() {
	a := suite.mustNew(gframe.Int64Col("a", []int64{1}))
	b := suite.mustNew(gframe.Int64Col("b", []int64{1}))

	suite.False(a.Equal(b))
}

func (suite *dataframeSuite) Test_Equal_DifferentColumnOrder() {
	a := suite.mustNew(
		gframe.Int64Col("a", []int64{1}),
		gframe.Int64Col("b", []int64{2}),
	)
	b := suite.mustNew(
		gframe.Int64Col("b", []int64{2}),
		gframe.Int64Col("a", []int64{1}),
	)

	suite.False(a.Equal(b))
}

func (suite *dataframeSuite) Test_Equal_DifferentRowOrder() {
	a := suite.mustNew(gframe.Int64Col("a", []int64{1, 2}))
	b := suite.mustNew(gframe.Int64Col("a", []int64{2, 1}))

	suite.False(a.Equal(b))
}

func (suite *dataframeSuite) Test_Equal_DifferentType() {
	a := suite.mustNew(gframe.Int64Col("a", []int64{1}))
	b := suite.mustNew(gframe.Float64Col("a", []float64{1}))

	suite.False(a.Equal(b))
}

func (suite *dataframeSuite) Test_Equal_DifferentValue() {
	a := suite.mustNew(gframe.StringCol("a", []string{"x", "y"}))
	b := suite.mustNew(gframe.StringCol("a", []string{"x", "z"}))

	suite.False(a.Equal(b))
}

func (suite *dataframeSuite) Test_Equal_Nulls() {
	// The values stored under a null (1 and 2) are ignored.
	a := suite.mustNew(gframe.Must(gframe.Int64ColNullable(
		"a", []int64{1, 5}, []bool{false, true},
	)))
	b := suite.mustNew(gframe.Must(gframe.Int64ColNullable(
		"a", []int64{2, 5}, []bool{false, true},
	)))
	suite.True(a.Equal(b))

	// A null is not equal to a value, even to the zero value.
	c := suite.mustNew(gframe.Int64Col("a", []int64{0, 5}))
	suite.False(a.Equal(c))
	suite.False(c.Equal(a))
}

func (suite *dataframeSuite) Test_Equal_NullableWithoutNulls() {
	a := suite.mustNew(gframe.Must(gframe.Int64ColNullable(
		"a", []int64{1, 2}, []bool{true, true},
	)))
	b := suite.mustNew(gframe.Int64Col("a", []int64{1, 2}))

	suite.True(a.Equal(b))
}

func (suite *dataframeSuite) Test_Equal_NaN() {
	nan := math.NaN()

	a := suite.mustNew(
		gframe.Float64Col("f64", []float64{1.5, nan}),
		gframe.Float32Col("f32", []float32{float32(nan), 2}),
	)
	suite.True(a.Equal(a))

	b := suite.mustNew(
		gframe.Float64Col("f64", []float64{1.5, 0}),
		gframe.Float32Col("f32", []float32{float32(nan), 2}),
	)
	suite.False(a.Equal(b))
}

func (suite *dataframeSuite) Test_Equal_DatesInDifferentTimeZones() {
	utc := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	paris := utc.In(time.FixedZone("CET", 3600))

	a := suite.mustNew(gframe.DateCol("d", []time.Time{utc}))
	b := suite.mustNew(gframe.DateCol("d", []time.Time{paris}))
	suite.True(a.Equal(b))

	c := suite.mustNew(gframe.DateCol("d", []time.Time{utc.Add(time.Second)}))
	suite.False(a.Equal(c))
}

func (suite *dataframeSuite) Test_Equal_Lists() {
	a := suite.mustNew(
		gframe.ListInt64Col("ints", [][]int64{{1, 2}, {}}),
		gframe.ListFloat64Col("floats", [][]float64{{math.NaN()}, nil}),
	)
	// An empty list and a nil list are equal.
	b := suite.mustNew(
		gframe.ListInt64Col("ints", [][]int64{{1, 2}, nil}),
		gframe.ListFloat64Col("floats", [][]float64{{math.NaN()}, {}}),
	)
	suite.True(a.Equal(b))

	c := suite.mustNew(
		gframe.ListInt64Col("ints", [][]int64{{2, 1}, {}}),
		gframe.ListFloat64Col("floats", [][]float64{{math.NaN()}, nil}),
	)
	suite.False(a.Equal(c))
}

func (suite *dataframeSuite) Test_ConcatMany_KeepsOrderAndNulls() {
	df1 := gframe.Must(gframe.New(
		gframe.Int64Col("id", []int64{1}),
		gframe.StringCol("name", []string{"bob"}),
	))
	df2 := gframe.Must(gframe.New(
		gframe.Must(gframe.Int64ColNullable(
			"id", []int64{0}, []bool{false},
		)),
		gframe.StringCol("name", []string{"ann"}),
	))
	// Same columns in another order: the result keeps the order of df1.
	df3 := gframe.Must(gframe.New(
		gframe.StringCol("name", []string{"eve"}),
		gframe.Int64Col("id", []int64{3}),
	))

	got, err := gframe.Concat(df1, df2, df3)
	suite.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.Must(gframe.Int64ColNullable(
			"id", []int64{1, 0, 3}, []bool{true, false, true},
		)),
		gframe.StringCol("name", []string{"bob", "ann", "eve"}),
	))
	suite.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func (suite *dataframeSuite) Test_ConcatMany_OneDataFrame() {
	df := gframe.Must(gframe.New(gframe.Int64Col("id", []int64{1, 2})))

	got, err := gframe.Concat(df)
	suite.Require().NoError(err)
	suite.True(df.Equal(got), "got:\n%v", got)
}

func (suite *dataframeSuite) Test_ConcatMany_NoDataFrame() {
	_, err := gframe.Concat()
	suite.Require().EqualError(err, "concat: no DataFrame given")
}

func (suite *dataframeSuite) Test_ConcatMany_TypeMismatch() {
	df1 := gframe.Must(gframe.New(gframe.Int64Col("id", []int64{1})))
	df2 := gframe.Must(gframe.New(gframe.Int64Col("id", []int64{2})))
	df3 := gframe.Must(gframe.New(gframe.StringCol("id", []string{"x"})))

	_, err := gframe.Concat(df1, df2, df3)
	suite.Require().Error(err)
}

func TestDataFrame(t *testing.T) {
	suite.Run(t, &dataframeSuite{})
}
