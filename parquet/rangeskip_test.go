package parquet

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/lazy"

	pq "github.com/parquet-go/parquet-go"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type rangeSkipSuite struct {
	suite.Suite
}

func writeParquetRowGroups[T any](
	t *testing.T, groups [][]T,
) (*bytes.Reader, int64) {
	t.Helper()
	buf := new(bytes.Buffer)

	w := pq.NewGenericWriter[T](buf)
	for _, g := range groups {
		_, err := w.Write(g)
		require.NoError(t, err)
		require.NoError(t, w.Flush())
	}
	require.NoError(t, w.Close())

	b := buf.Bytes()
	return bytes.NewReader(b), int64(len(b))
}

func (suite *rangeSkipSuite) TestRowGroupSkippable() {
	r, size := writeParquetRowGroups(suite.T(), [][]basicRow{
		{{"a", 1, 1.0, true}, {"b", 2, 2.0, false}},     // count: [1,2]
		{{"c", 10, 10.0, true}, {"d", 20, 20.0, false}}, // count: [10,20]
	})

	pf, err := pq.OpenFile(r, size)
	suite.Require().NoError(err)
	suite.Require().Len(pf.RowGroups(), 2, "expected two distinct row groups")

	leaves := buildLeafMeta(pf.Schema().Fields(), false)

	type TestCase struct {
		Name     string
		Ranges   map[string]lazy.Range
		Expected []bool
	}

	tests := []TestCase{
		{
			Name: "count > 5 skips only the first row group",
			Ranges: map[string]lazy.Range{
				"count": {Low: int64(5), LowIncl: false},
			},
			Expected: []bool{true, false},
		},
		{
			Name: "count < 5 skips only the second row group",
			Ranges: map[string]lazy.Range{
				"count": {High: int64(5), HighIncl: false},
			},
			Expected: []bool{false, true},
		},
		{
			Name: "count > 100 skips both",
			Ranges: map[string]lazy.Range{
				"count": {Low: int64(100), LowIncl: false},
			},
			Expected: []bool{true, true},
		},
		{
			Name:     "no constraint on count skips nothing",
			Ranges:   map[string]lazy.Range{},
			Expected: []bool{false, false},
		},
		{
			Name: "range overlapping both row groups skips nothing",
			Ranges: map[string]lazy.Range{
				"count": {
					Low:      int64(0),
					LowIncl:  true,
					High:     int64(100),
					HighIncl: true,
				},
			},
			Expected: []bool{false, false},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			for i, rg := range pf.RowGroups() {
				suite.Equal(
					tt.Expected[i], rowGroupSkippable(rg, leaves, tt.Ranges),
					"row group %d", i,
				)
			}
		})
	}

	suite.Run("string column bounds skip correctly", func() {
		r, size := writeParquetRowGroups(suite.T(), [][]basicRow{
			{{"alice", 1, 1.0, true}},
			{{"zack", 2, 2.0, false}},
		})

		pf, err := pq.OpenFile(r, size)
		suite.Require().NoError(err)
		leaves := buildLeafMeta(pf.Schema().Fields(), false)

		ranges := map[string]lazy.Range{"name": {Low: "m", LowIncl: true}}
		rgs := pf.RowGroups()
		suite.True(rowGroupSkippable(rgs[0], leaves, ranges))
		suite.False(rowGroupSkippable(rgs[1], leaves, ranges))
	})

	suite.Run("mismatched literal type does not skip", func() {
		r, size := writeParquetRowGroups(suite.T(), [][]basicRow{
			{{"a", 1, 1.0, true}},
		})

		pf, err := pq.OpenFile(r, size)
		suite.Require().NoError(err)
		leaves := buildLeafMeta(pf.Schema().Fields(), false)

		// count is INT64, but the literal here is a string: coerce fails, so
		// the column must be treated as inconclusive rather than skipped.
		ranges := map[string]lazy.Range{"count": {Low: "5", LowIncl: false}}
		suite.False(rowGroupSkippable(pf.RowGroups()[0], leaves, ranges))
	})
}

func (suite *rangeSkipSuite) TestScanParquet_FilterAcrossRowGroups_StillCorrect() {
	r, _ := writeParquetRowGroups(suite.T(), [][]basicRow{
		{{"a", 1, 1.0, true}, {"b", 2, 2.0, false}},
		{{"c", 10, 10.0, true}, {"d", 20, 20.0, false}},
	})
	data, err := io.ReadAll(r)
	suite.Require().NoError(err)
	path := filepath.Join(suite.T().TempDir(), "data.parquet")
	suite.Require().NoError(os.WriteFile(path, data, 0o600))

	df, err := ScanParquet(path, 100).
		Filter(lazy.Col("count").Gt(5)).
		Select("name", "count").
		Collect()

	suite.Require().NoError(err)
	suite.Equal([]string{"name", "count"}, df.Cols())
	suite.Equal(
		[]string{"c", "d"},
		getCol[*gframe.StringColumn](suite.T(), df, "name").Data(),
	)
	suite.Equal(
		[]int64{10, 20},
		getCol[*gframe.Int64Column](suite.T(), df, "count").Data(),
	)
}

func TestRangeSkip(t *testing.T) {
	suite.Run(t, &rangeSkipSuite{})
}
