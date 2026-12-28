package parquet

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type readRowGroupParallelSuite struct {
	suite.Suite
}

// fixtureGroups is the number of int64/float64/string/bool/date column
// groups writeWideFixture generates
const fixtureGroups = 8

var fixtureBaseDate = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func writeWideFixture(t testing.TB, nRows int) (*gframe.DataFrame, string) {
	t.Helper()

	cols := make([]gframe.Column, 0, fixtureGroups*5)

	for g := range fixtureGroups {
		ints := make([]int64, nRows)
		floats := make([]float64, nRows)
		strs := make([]string, nRows)
		bools := make([]bool, nRows)
		dates := make([]time.Time, nRows)

		for i := range nRows {
			ints[i] = int64(g*1000 + i)
			floats[i] = float64(g) + float64(i)*0.5
			strs[i] = []string{"a", "b", "c"}[i%3]
			bools[i] = i%2 == 0
			dates[i] = fixtureBaseDate.AddDate(0, 0, i)
		}

		cols = append(cols,
			gframe.Int64Col(colName(g, "i"), ints),
			gframe.Float64Col(colName(g, "f"), floats),
			gframe.StringCol(colName(g, "s"), strs),
			gframe.BoolCol(colName(g, "b"), bools),
			gframe.DateCol(colName(g, "d"), dates),
		)
	}

	df := gframe.Must(gframe.New(cols...))

	path := filepath.Join(t.TempDir(), "wide.parquet")
	require.NoError(t, Write(path, df))

	return df, path
}

func colName(g int, kind string) string {
	return kind + "_" + string(rune('a'+g))
}

func (suite *readRowGroupParallelSuite) assertMatches(want, got *gframe.DataFrame) {
	suite.ElementsMatch(want.Columns(), got.Columns())

	for g := range fixtureGroups {
		suite.Equal(
			getCol[*gframe.Int64Column](suite.T(), want, colName(g, "i")).Data(),
			getCol[*gframe.Int64Column](suite.T(), got, colName(g, "i")).Data(),
		)
		suite.Equal(
			getCol[*gframe.Float64Column](suite.T(), want, colName(g, "f")).Data(),
			getCol[*gframe.Float64Column](suite.T(), got, colName(g, "f")).Data(),
		)
		suite.Equal(
			getCol[*gframe.StringColumn](suite.T(), want, colName(g, "s")).Data(),
			getCol[*gframe.StringColumn](suite.T(), got, colName(g, "s")).Data(),
		)
		suite.Equal(
			getCol[*gframe.BoolColumn](suite.T(), want, colName(g, "b")).Data(),
			getCol[*gframe.BoolColumn](suite.T(), got, colName(g, "b")).Data(),
		)
		suite.Equal(
			getCol[*gframe.DateColumn](suite.T(), want, colName(g, "d")).Data(),
			getCol[*gframe.DateColumn](suite.T(), got, colName(g, "d")).Data(),
		)
	}
}

func (suite *readRowGroupParallelSuite) TestParallelReadMatchesOriginal() {
	// 2000 rows clears parallelColumnReadThreshold (1024), so readRowGroup
	// takes the goroutine fan-out path, not the sequential fallback.
	const rows = 2000

	suite.Require().Greater(
		fixtureGroups*5, runtime.GOMAXPROCS(0),
		"fixture must have more columns than GOMAXPROCS for this test to mean anything",
	)
	suite.Require().Greater(rows, parallelColumnReadThreshold)

	want, path := writeWideFixture(suite.T(), rows)

	got, err := ReadColumns(path, 10_000)
	suite.Require().NoError(err)

	suite.assertMatches(want, got)
}

func (suite *readRowGroupParallelSuite) TestSequentialReadMatchesOriginal() {
	// One row below parallelColumnReadThreshold: same fixture shape as the
	// parallel test above, but exercises the sequential fallback instead.
	rows := parallelColumnReadThreshold - 1

	want, path := writeWideFixture(suite.T(), rows)

	got, err := ReadColumns(path, 10_000)
	suite.Require().NoError(err)

	suite.assertMatches(want, got)
}

func (suite *readRowGroupParallelSuite) TestReadErrorDoesNotDeadlock() {
	_, path := writeWideFixture(suite.T(), 2000)

	data, err := os.ReadFile(path)
	suite.Require().NoError(err)

	// Cut the file in half. The cut must be inside the page data
	// of at least one column, after the header and before the footer.
	truncated := filepath.Join(suite.T().TempDir(), "truncated.parquet")
	suite.Require().NoError(os.WriteFile(truncated, data[:len(data)/2], 0o600))

	done := make(chan error, 1)
	go func() {
		_, err := ReadColumns(truncated, 10_000)
		done <- err
	}()

	select {
	case err := <-done:
		suite.Error(err)
	case <-time.After(10 * time.Second):
		suite.Fail("ReadColumns deadlocked")
	}
}

func TestReadRowGroupParallel(t *testing.T) {
	suite.Run(t, &readRowGroupParallelSuite{})
}
