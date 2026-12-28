package parquet

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/lazy"

	pq "github.com/parquet-go/parquet-go"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type sinkSuite struct {
	suite.Suite
}

// rowGroupCount returns the number of row groups in the file at path.
// It proves that the write was streamed, which correct data alone does not.
func rowGroupCount(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	stat, err := f.Stat()
	require.NoError(t, err)

	pf, err := pq.OpenFile(f, stat.Size())
	require.NoError(t, err)

	return len(pf.RowGroups())
}

func (suite *sinkSuite) TestWriteStream_StreamingWrite_OneRowGroupPerChunk() {
	src := groupByFixture(suite.T())
	dst := filepath.Join(suite.T().TempDir(), "sunk.parquet")

	err := WriteStream(
		ScanParquet(src, 100).
			Filter(lazy.Col("value").Gt(1.0)).
			Select("kind", "value"),
		dst,
	)
	suite.Require().NoError(err)

	// groupByFixture writes 3 row groups, and value > 1 only drops one row
	// of the first. A streamed write must also give 3 row groups.
	suite.Equal(3, rowGroupCount(suite.T(), dst))

	got, err := Read(dst, 100)
	suite.Require().NoError(err)
	suite.Equal([]string{"kind", "value"}, got.Cols())
	suite.Equal(
		[]string{"b", "a", "c", "b", "a", "c"},
		getCol[*gframe.StringColumn](suite.T(), got, "kind").Data(),
	)
	suite.Equal(
		[]float64{2, 3, 4, 5, 6, 7},
		getCol[*gframe.Float64Column](suite.T(), got, "value").Data(),
	)
}

func (suite *sinkSuite) TestWriteStream_GroupBy_SingleRowGroup() {
	src := groupByFixture(suite.T())
	dst := filepath.Join(suite.T().TempDir(), "sunk_grouped.parquet")

	err := WriteStream(
		ScanParquet(src, 100).
			GroupBy("kind").
			Agg(gframe.SumAgg("value", "sum")),
		dst,
	)
	suite.Require().NoError(err)

	// GroupByPlan returns a single DataFrame, even with a chunked source.
	// CollectChunks makes one call, so the file has one row group.
	suite.Equal(1, rowGroupCount(suite.T(), dst))

	got, err := Read(dst, 100)
	suite.Require().NoError(err)
	suite.Equal(3, got.NumRows())
	suite.Equal(
		[]string{"a", "b", "c"},
		getCol[*gframe.StringColumn](suite.T(), got, "kind").Data(),
	)
	suite.Equal(
		[]float64{10, 7, 11},
		getCol[*gframe.Float64Column](suite.T(), got, "sum").Data(),
	)
}

func (suite *sinkSuite) TestWriteStream_ChunkFilteredToZeroRows() {
	src := groupByFixture(suite.T())
	dst := filepath.Join(suite.T().TempDir(), "sunk_empty_chunk.parquet")

	// value > 3 drops all the rows of the first row group
	// ("a",1 / "b",2 / "a",3). WriteChunk must accept this empty chunk.
	err := WriteStream(
		ScanParquet(src, 100).
			Filter(lazy.Col("value").Gt(3.0)).
			Select("kind", "value"),
		dst,
	)
	suite.Require().NoError(err)

	got, err := Read(dst, 100)
	suite.Require().NoError(err)
	suite.Equal(
		[]float64{4, 5, 6, 7},
		getCol[*gframe.Float64Column](suite.T(), got, "value").Data(),
	)
}

func (suite *sinkSuite) TestWriteStream_EmptySource_ProducesSchemaCorrectEmptyFile() {
	// The source has no row groups. CollectChunks must still call WriteChunk
	// once with an empty DataFrame, or the file would have no schema.
	src := writeParquetFileRowGroups(suite.T(), [][]groupRow{})
	dst := filepath.Join(suite.T().TempDir(), "sunk_empty.parquet")

	err := WriteStream(
		ScanParquet(src, 100).Select("kind", "value"),
		dst,
	)
	suite.Require().NoError(err)

	got, err := Read(dst, 100)
	suite.Require().NoError(err)
	suite.Equal([]string{"kind", "value"}, got.Cols())
	suite.Equal(0, got.NumRows())
}

func (suite *sinkSuite) TestWriteParquet() {
	dst := filepath.Join(suite.T().TempDir(), "write_parquet.parquet")

	kind := gframe.StringCol("kind", []string{"a", "b", "a"})
	value := gframe.Float64Col("value", []float64{1, 2, 3})
	src := gframe.Must(gframe.New(kind, value))

	err := WriteParquet(src, dst)
	suite.Require().NoError(err)

	suite.Equal(1, rowGroupCount(suite.T(), dst))

	got, err := Read(dst, 100)
	suite.Require().NoError(err)
	suite.Equal([]string{"kind", "value"}, got.Cols())
	suite.Equal(
		[]string{"a", "b", "a"},
		getCol[*gframe.StringColumn](suite.T(), got, "kind").Data(),
	)
	suite.Equal(
		[]float64{1, 2, 3},
		getCol[*gframe.Float64Column](suite.T(), got, "value").Data(),
	)
}

func TestSink(t *testing.T) {
	suite.Run(t, &sinkSuite{})
}
