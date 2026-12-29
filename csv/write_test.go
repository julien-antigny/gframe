package csv

import (
	"strings"
	"testing"
	"time"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type writeSuite struct {
	suite.Suite
}

// write writes df with opts and returns the text.
func (s *writeSuite) write(df *gframe.DataFrame, opts *WriteOptions) string {
	var sb strings.Builder
	s.Require().NoError(WriteTo(&sb, df, opts))
	return sb.String()
}

func (s *writeSuite) TestWriteTo() {
	day := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	df := gframe.Must(gframe.New(
		gframe.BoolCol("b", []bool{true, false}),
		gframe.Int64Col("i", []int64{1, -2}),
		gframe.Float64Col("f", []float64{1.5, 3}),
		gframe.DateCol("d", []time.Time{day, day.Add(10 * time.Hour)}),
		gframe.StringCol("s", []string{"x", "a,b"}),
	))

	want := "b,i,f,d,s\n" +
		"true,1,1.5,2026-12-28,x\n" +
		"false,-2,3,2026-12-28T10:00:00Z,\"a,b\"\n"
	s.Equal(want, s.write(df, nil))
}

func (s *writeSuite) TestWriteTo_Nulls() {
	df := gframe.Must(gframe.New(
		gframe.Must(gframe.Int64ColNullable(
			"id", []int64{1, 0}, []bool{true, false},
		)),
		gframe.Must(gframe.StringColNullable(
			"name", []string{"", "bob"}, []bool{false, true},
		)),
	))

	s.Equal("id,name\n1,\n,bob\n", s.write(df, nil))
	s.Equal(
		"id,name\n1,NA\nNA,bob\n",
		s.write(df, &WriteOptions{NullValue: "NA"}),
	)
}

func (s *writeSuite) TestWriteTo_Options() {
	df := gframe.Must(gframe.New(
		gframe.Int64Col("id", []int64{1}),
		gframe.StringCol("name", []string{"a;b"}),
	))

	got := s.write(df, &WriteOptions{Separator: ';', NoHeader: true})
	s.Equal("1;\"a;b\"\n", got)
}

func (s *writeSuite) TestWriteTo_ListColumn() {
	df := gframe.Must(gframe.New(
		gframe.ListInt64Col("ids", [][]int64{{1, 2}}),
	))

	var sb strings.Builder
	err := WriteTo(&sb, df, nil)
	s.Require().EqualError(err, `csv: column "ids": cannot write this type`)
}

func (s *writeSuite) TestWrite_File() {
	df := gframe.Must(gframe.New(gframe.Int64Col("id", []int64{1, 2})))
	path := s.T().TempDir() + "/out.csv"

	s.Require().NoError(Write(path, df, nil))

	got, err := Read(path, nil)
	s.Require().NoError(err)
	s.True(df.Equal(got), "expected:\n%v\ngot:\n%v", df, got)
}

func TestWrite(t *testing.T) {
	suite.Run(t, &writeSuite{})
}
