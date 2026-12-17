package parquet

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type writerSuite struct {
	suite.Suite
}

func (suite *writerSuite) mustDF(cols ...gframe.Column) *gframe.DataFrame {
	df, err := gframe.New(cols...)
	suite.Require().NoError(err)
	return df
}

func (suite *writerSuite) TestWrite_RoundTrip_AllTypesWithNulls() {
	name := gframe.Must(gframe.StringColNullable(
		"name", []string{"alice", "", "carol"}, []bool{true, false, true},
	))
	count := gframe.Must(gframe.Int64ColNullable(
		"count", []int64{1, 2, 0}, []bool{true, true, false},
	))
	score := gframe.Float64Col("score", []float64{1.5, 2.5, 3.5})
	weight := gframe.Must(gframe.Float32ColNullable(
		"weight", []float32{10.5, 20.5, 0}, []bool{true, true, false},
	))
	flag := gframe.BoolCol("flag", []bool{true, false, true})
	when := gframe.Must(gframe.DateColNullable(
		"when",
		[]time.Time{
			time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
			time.Time{},
		},
		[]bool{true, true, false},
	))

	df := suite.mustDF(name, count, score, weight, flag, when)

	path := filepath.Join(suite.T().TempDir(), "out.parquet")
	suite.Require().NoError(Write(path, df))

	got, err := Read(path, 100)
	suite.Require().NoError(err)

	suite.ElementsMatch(df.Cols(), got.Cols())
	suite.Equal(3, got.NumRows())

	wantName := name.(*gframe.StringColumn)
	gotName := getCol[*gframe.StringColumn](suite.T(), got, "name")
	suite.Equal(wantName.Data(), gotName.Data())
	for i := range 3 {
		suite.Equal(wantName.IsNull(i), gotName.IsNull(i), "name[%d]", i)
	}

	wantCount := count.(*gframe.Int64Column)
	gotCount := getCol[*gframe.Int64Column](suite.T(), got, "count")
	suite.Equal(wantCount.Data(), gotCount.Data())
	for i := range 3 {
		suite.Equal(wantCount.IsNull(i), gotCount.IsNull(i), "count[%d]", i)
	}

	suite.Equal(
		[]float64{1.5, 2.5, 3.5},
		getCol[*gframe.Float64Column](suite.T(), got, "score").Data(),
	)
	wantWeight := weight.(*gframe.Float32Column)
	gotWeight := getCol[*gframe.Float32Column](suite.T(), got, "weight")
	suite.Equal(wantWeight.Data(), gotWeight.Data())
	for i := range 3 {
		suite.Equal(wantWeight.IsNull(i), gotWeight.IsNull(i), "weight[%d]", i)
	}

	suite.Equal(
		[]bool{true, false, true},
		getCol[*gframe.BoolColumn](suite.T(), got, "flag").Data(),
	)

	wantWhen := when.(*gframe.DateColumn)
	gotWhen := getCol[*gframe.DateColumn](suite.T(), got, "when")
	suite.Equal(wantWhen.Data(), gotWhen.Data())
	for i := range 3 {
		suite.Equal(wantWhen.IsNull(i), gotWhen.IsNull(i), "when[%d]", i)
	}
}

func (suite *writerSuite) TestWrite_EmptyDataFrame() {
	df := suite.mustDF(gframe.Int64Col("n", nil))

	path := filepath.Join(suite.T().TempDir(), "empty.parquet")
	suite.Require().NoError(Write(path, df))

	got, err := Read(path, 100)
	suite.Require().NoError(err)
	suite.Equal(0, got.NumRows())
	suite.Equal([]string{"n"}, got.Cols())
}

func (suite *writerSuite) TestWrite_ListColumn_Unsupported() {
	cols := []gframe.Column{
		gframe.ListInt64Col("tags", [][]int64{{1, 2}, {3}}),
		gframe.ListStringCol("tags", [][]string{{"a"}, {"b"}}),
		gframe.ListDateCol("tags", [][]time.Time{
			{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)}, {},
		}),
	}

	for _, col := range cols {
		df := suite.mustDF(col)

		path := filepath.Join(suite.T().TempDir(), "list.parquet")
		err := Write(path, df)
		suite.Require().Error(err, col.Type())
	}
}

func TestWriter(t *testing.T) {
	suite.Run(t, &writerSuite{})
}
