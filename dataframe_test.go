package gframe_test

import (
	"testing"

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
	suite.Equal(0, df.NumCols())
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
	suite.Equal(2, df.NumCols())
}

func (suite *dataframeSuite) Test_Cols() {
	df, _ := suite.newDataFrame()
	suite.Equal([]string{"colA", "colB"}, df.Cols())
}

func (suite *dataframeSuite) Test_GetColumn() {
	{ // with true column
		df, cols := suite.newDataFrame()
		col, err := df.GetColumn("colA")

		suite.Require().NoError(err)

		suite.Equal(cols[0], col)
	}
	{ // with false column
		df, _ := suite.newDataFrame()

		_, err := df.GetColumn("foo")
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

	df, err := df.AddCol(col)
	suite.Require().NoError(err)
	suite.Equal(3, df.NumCols())
	suite.True(df.HasColumn("colC"))
	suite.Equal(col, gframe.Must(df.GetColumn("colC")))
}

func (suite *dataframeSuite) Test_AddCol_DuplicateName() {
	df, _ := suite.newDataFrame()

	_, err := df.AddCol(gframe.Int64Col("colA", []int64{5, 6, 7, 8}))
	suite.Error(err)
}

func (suite *dataframeSuite) Test_AddCol_WrongLength() {
	df, _ := suite.newDataFrame()

	_, err := df.AddCol(gframe.Int64Col("colC", []int64{1, 2}))
	suite.Error(err)
}

func (suite *dataframeSuite) Test_AddCol_EmptyDataFrame() {
	df, err := gframe.New()
	suite.Require().NoError(err)

	df, err = df.AddCol(gframe.Int64Col("a", []int64{1, 2, 3}))
	suite.NoError(err)

	suite.Equal(1, df.NumCols())
	suite.Equal(3, df.NumRows())
}

func (suite *dataframeSuite) Test_Select() {
	df, _ := suite.newDataFrame()

	res, err := df.Select("colB", "colA")
	suite.Require().NoError(err)

	suite.Equal(2, res.NumCols())
	suite.Equal([]string{"colB", "colA"}, res.Cols())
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

	suite.Equal(1, res.NumCols())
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
			res.GetColumn("colA"),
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
	suite.Equal(df.NumCols(), res.NumCols())
}

func (suite *dataframeSuite) Test_Row() {
	df, _ := suite.newDataFrame()
	res, err := df.Row(1)
	suite.Require().NoError(err)

	suite.Equal([]string{"colA", "colB"}, df.Cols())
	suite.Equal(1, res.NumRows())

	colAData := gframe.Must(res.GetColumn("colA")).(*gframe.Int64Column).Data()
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
	colAData := gframe.Must(res.GetColumn("colA")).(*gframe.Int64Column).Data()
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
		gframe.Must(res.GetColumn("tags")).(*gframe.ListInt64Column).Data(),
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

	col := gframe.Must(res.GetColumn("tags")).(*gframe.ListInt64Column)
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
			df.GetColumn("renamed"),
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
			df.GetColumn("renamed"),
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
			res.GetColumn("id"),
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
		res.GetColumn("a"),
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
	suite.Equal(2, res.NumCols())
	suite.Equal(
		[]int64{1, 2, 3, 4},
		gframe.Must(res.GetColumn("id")).(*gframe.Int64Column).Data(),
	)
	suite.InDeltaSlice(
		[]float64{1.0, 2.0, 3.0, 4.0},
		gframe.Must(res.GetColumn("v")).(*gframe.Float64Column).Data(),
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

	col := gframe.Must(res.GetColumn("v")).(*gframe.Float64Column)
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
		gframe.Must(res.GetColumn("tags")).(*gframe.ListInt64Column).Data(),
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

	col := gframe.Must(res.GetColumn("tags")).(*gframe.ListInt64Column)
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
		gframe.Must(res.GetColumn("a")).(*gframe.Int64Column).Data(),
	)
}

func TestDataFrame(t *testing.T) {
	suite.Run(t, &dataframeSuite{})
}
