package parquet

import (
	"errors"
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/lazy"

	"github.com/stretchr/testify/suite"
)

type collectChunksSuite struct {
	suite.Suite
}

func (suite *collectChunksSuite) TestCollectChunks_FilterSelect_OnePerRowGroup() {
	path := groupByFixture(suite.T())

	var calls int
	var totalRows int
	err := ScanParquet(path, 100).
		Filter(lazy.Col("value").Gt(1.0)).
		Select("kind").
		CollectChunks(func(chunk *gframe.DataFrame) error {
			calls++
			totalRows += chunk.NumRows()
			suite.Equal([]string{"kind"}, chunk.Cols())
			return nil
		})

	suite.Require().NoError(err)
	// The file has 3 row groups, and value > 1 only drops one row
	// of the first. There must still be one call per row group.
	suite.Equal(3, calls)
	suite.Equal(6, totalRows)
}

func (suite *collectChunksSuite) TestCollectChunks_GroupBy_SingleCall() {
	path := groupByFixture(suite.T())

	var calls int
	err := ScanParquet(path, 100).
		GroupBy("kind").
		Agg(gframe.SumAgg("value", "sum")).
		CollectChunks(func(chunk *gframe.DataFrame) error {
			calls++
			suite.Equal(3, chunk.NumRows())
			return nil
		})

	suite.Require().NoError(err)
	suite.Equal(1, calls)
}

func (suite *collectChunksSuite) TestCollectChunks_NonChunkedSource_SingleCall() {
	kind := gframe.StringCol("kind", []string{"a", "b", "a"})
	value := gframe.Float64Col("value", []float64{1, 2, 3})
	src := gframe.Must(gframe.New(kind, value))

	var calls int
	err := src.Lazy().
		Filter(lazy.Col("value").Gt(0.0)).
		CollectChunks(func(chunk *gframe.DataFrame) error {
			calls++
			suite.Equal(3, chunk.NumRows())
			return nil
		})

	suite.Require().NoError(err)
	suite.Equal(1, calls)
}

func (suite *collectChunksSuite) TestCollectChunks_ErrorStopsImmediately() {
	path := groupByFixture(suite.T())

	sentinel := errors.New("stop here")
	var calls int
	err := ScanParquet(path, 100).
		Select("kind").
		CollectChunks(func(chunk *gframe.DataFrame) error {
			calls++
			return sentinel
		})

	suite.Require().ErrorIs(err, sentinel)
	suite.Equal(1, calls)
}

func (suite *collectChunksSuite) TestCollectChunks_EmptyFile_CallsFnOnceWithEmptySchema() {
	// The file has no row groups, so ScanChunks never calls fn.
	// CollectChunks must still call its own fn once, with an empty DataFrame
	// that has the correct schema.
	path := writeParquetFileRowGroups(suite.T(), [][]groupRow{})

	var calls int
	var got *gframe.DataFrame
	err := ScanParquet(path, 100).
		Filter(lazy.Col("value").Gt(1.0)).
		Select("kind").
		CollectChunks(func(chunk *gframe.DataFrame) error {
			calls++
			got = chunk
			return nil
		})

	suite.Require().NoError(err)
	suite.Equal(1, calls)
	suite.Equal(0, got.NumRows())
	suite.Equal([]string{"kind"}, got.Cols())
}

func TestCollectChunks(t *testing.T) {
	suite.Run(t, &collectChunksSuite{})
}
