package parquet

import (
	"bytes"
	"testing"
	"time"

	"github.com/julien-antigny/gframe"

	pq "github.com/parquet-go/parquet-go"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type readerSuite struct {
	suite.Suite
}

func writeParquet[T any](t *testing.T, rows []T) (*bytes.Reader, int64) {
	t.Helper()
	buf := new(bytes.Buffer)

	w := pq.NewGenericWriter[T](buf)
	_, err := w.Write(rows)

	require.NoError(t, err)
	require.NoError(t, w.Close())

	b := buf.Bytes()
	return bytes.NewReader(b), int64(len(b))
}

func getCol[C gframe.Column](t *testing.T, df *gframe.DataFrame, name string) C {
	col, err := df.Column(name)
	require.NoError(t, err, "column %q not found", name)

	c, ok := col.(C)
	require.True(t, ok, "column %q has unexpected type %T", name, col)

	return c
}

type basicRow struct {
	Name  string  `parquet:"name"`
	Count int64   `parquet:"count"`
	Score float64 `parquet:"score"`
	Flag  bool    `parquet:"flag"`
}

func (suite *readerSuite) TestReadFrom_BasicTypes() {
	rows := []basicRow{
		{"alice", 1, 1.5, true},
		{"bob", 2, 2.5, false},
		{"carol", 3, 3.5, true},
	}

	r, size := writeParquet(suite.T(), rows)

	df, err := ReadFrom(r, size, 100)
	suite.NoError(err)
	suite.Equal(3, df.NumRows())

	suite.Equal(
		[]string{"alice", "bob", "carol"},
		getCol[*gframe.StringColumn](suite.T(), df, "name").Data(),
	)
	suite.Equal(
		[]int64{1, 2, 3},
		getCol[*gframe.Int64Column](suite.T(), df, "count").Data(),
	)
	suite.Equal(
		[]float64{1.5, 2.5, 3.5},
		getCol[*gframe.Float64Column](suite.T(), df, "score").Data(),
	)
	suite.Equal(
		[]bool{true, false, true},
		getCol[*gframe.BoolColumn](suite.T(), df, "flag").Data(),
	)
}

type nullableRow struct {
	Name  string   `parquet:"name,optional"`
	Score *float64 `parquet:"score,optional"`
	Flag  *bool    `parquet:"flag,optional"`
	Count *int64   `parquet:"count,optional"`
}

func (suite *readerSuite) TestReadFrom_NullableColumns() {
	score := 9.9
	flag := true
	count := int64(42)
	rows := []nullableRow{
		{"alice", &score, &flag, &count},
		{"", nil, nil, nil},
	}
	r, size := writeParquet(suite.T(), rows)

	df, err := ReadFrom(r, size, 100)
	suite.NoError(err)
	suite.Equal(2, df.NumRows())

	scores := getCol[*gframe.Float64Column](suite.T(), df, "score")
	suite.False(scores.IsNull(0))
	suite.True(scores.IsNull(1))
	suite.InDelta(9.9, scores.Data()[0], 1e-9)

	flags := getCol[*gframe.BoolColumn](suite.T(), df, "flag")
	suite.False(flags.IsNull(0))
	suite.True(flags.IsNull(1))
	suite.Equal(true, flags.Data()[0])

	counts := getCol[*gframe.Int64Column](suite.T(), df, "count")
	suite.False(counts.IsNull(0))
	suite.True(counts.IsNull(1))
	suite.Equal(int64(42), counts.Data()[0])
}

func (suite *readerSuite) TestReadFrom_Limit() {
	rows := []basicRow{
		{"a", 1, 1.0, true},
		{"b", 2, 2.0, false},
		{"c", 3, 3.0, true},
		{"d", 4, 4.0, false},
	}
	r, size := writeParquet(suite.T(), rows)

	df, err := ReadFrom(r, size, 2)
	suite.Require().NoError(err)
	suite.Equal(2, df.NumRows())
	suite.Equal(
		[]string{"a", "b"},
		getCol[*gframe.StringColumn](suite.T(), df, "name").Data(),
	)
}

type timestampRow struct {
	Name string    `parquet:"name"`
	Ts   time.Time `parquet:"ts"`
}

type timestampMillisRow struct {
	Name string    `parquet:"name"`
	Ts   time.Time `parquet:"ts,timestamp(millisecond)"`
}

type timestampMicrosRow struct {
	Name string    `parquet:"name"`
	Ts   time.Time `parquet:"ts,timestamp(microsecond)"`
}

// TestReadFrom_Date exercises the tsNanos path: parquet-go writes time.Time
// as TIMESTAMP(unit=NANOS), so this also validates nanosecond round-tripping.
func (suite *readerSuite) TestReadFrom_Date() {
	ts := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	rows := []timestampRow{
		{"event", ts},
	}
	r, size := writeParquet(suite.T(), rows)

	df, err := ReadFrom(r, size, 100)
	suite.Require().NoError(err)
	suite.Equal(1, df.NumRows())
	suite.Equal(ts, getCol[*gframe.DateColumn](suite.T(), df, "ts").Data()[0])
}

func (suite *readerSuite) TestReadFrom_DateMillis() {
	ts := time.Date(2024, 1, 15, 12, 0, 0, 123_000_000, time.UTC)
	rows := []timestampMillisRow{
		{"event", ts},
	}
	r, size := writeParquet(suite.T(), rows)

	df, err := ReadFrom(r, size, 100)
	suite.Require().NoError(err)
	suite.Equal(1, df.NumRows())
	suite.Equal(ts, getCol[*gframe.DateColumn](suite.T(), df, "ts").Data()[0])
}

func (suite *readerSuite) TestReadFrom_DateMicros() {
	ts := time.Date(2024, 1, 15, 12, 0, 0, 123_456_000, time.UTC)
	rows := []timestampMicrosRow{
		{"event", ts},
	}
	r, size := writeParquet(suite.T(), rows)

	df, err := ReadFrom(r, size, 100)
	suite.Require().NoError(err)
	suite.Equal(1, df.NumRows())
	suite.Equal(ts, getCol[*gframe.DateColumn](suite.T(), df, "ts").Data()[0])
}

func (suite *readerSuite) TestReadFrom_LimitZero() {
	rows := []basicRow{{"a", 1, 1.0, true}}
	r, size := writeParquet(suite.T(), rows)

	df, err := ReadFrom(r, size, 0)
	suite.Require().NoError(err)
	suite.Equal(0, df.NumRows())
	suite.Equal([]string{"name", "count", "score", "flag"}, df.Columns())
}

func (suite *readerSuite) TestReadFrom_EmptyFile() {
	buf := &bytes.Buffer{}

	w := pq.NewGenericWriter[basicRow](buf)
	suite.Require().NoError(w.Close())

	b := buf.Bytes()

	df, err := ReadFrom(bytes.NewReader(b), int64(len(b)), 100)
	suite.Require().NoError(err)
	suite.Equal(0, df.NumRows())
	suite.Equal([]string{"name", "count", "score", "flag"}, df.Columns())
}

func (suite *readerSuite) TestReadFrom_LimitExceedsRows() {
	rows := []basicRow{
		{"a", 1, 1.0, true},
		{"b", 2, 2.0, false},
	}
	r, size := writeParquet(suite.T(), rows)

	df, err := ReadFrom(r, size, 1_000_000)
	suite.Require().NoError(err)
	suite.Equal(2, df.NumRows())
	suite.Equal(
		[]string{"a", "b"},
		getCol[*gframe.StringColumn](suite.T(), df, "name").Data(),
	)
}

type nestedRow struct {
	Name   string `parquet:"name"`
	Nested struct {
		Value int64 `parquet:"value"`
	} `parquet:"nested"`
}

func (suite *readerSuite) TestReadFrom_NestedFieldsSkipped() {
	row := nestedRow{Name: "x"}
	row.Nested.Value = 99
	r, size := writeParquet(suite.T(), []nestedRow{row})

	df, err := ReadFrom(r, size, 100)
	suite.Require().NoError(err)
	suite.Equal(1, df.NumRows())
	suite.True(df.HasColumn("name"))
	suite.False(df.HasColumn("nested"))
}

func TestReader(t *testing.T) {
	suite.Run(t, &readerSuite{})
}
