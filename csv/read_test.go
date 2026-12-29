package csv

import (
	"fmt"
	"strings"
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type readSuite struct {
	suite.Suite
}

// people has quoted fields with a line end and a comma, and nulls.
// Its first row has no null, so that a small first block is enough
// to guess the types.
const people = "id,name,score\n" +
	"1,bob,1.5\n" +
	"2,\"ann\nlee\",2.5\n" +
	"3,,\n" +
	"4,\"x,y\",4.5\n" +
	"5,eve,5.5\n"

func (s *readSuite) TestReadFrom() {
	got, err := ReadFrom(strings.NewReader(people))
	s.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.Int64Col("id", []int64{1, 2, 3, 4, 5}),
		gframe.Must(gframe.StringColNullable(
			"name", []string{"bob", "ann\nlee", "", "x,y", "eve"},
			[]bool{true, true, false, true, true},
		)),
		gframe.Must(gframe.Float64ColNullable(
			"score", []float64{1.5, 2.5, 0, 4.5, 5.5},
			[]bool{true, true, false, true, true},
		)),
	))
	s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func (s *readSuite) TestReadFrom_SameResultForAnyBlockSize() {
	want, err := readFrom(strings.NewReader(people), 1<<20, 1)
	s.Require().NoError(err)

	for _, size := range []int{32, 40, 64} {
		for _, workers := range []int{1, 4} {
			s.Run(fmt.Sprintf("size=%d workers=%d", size, workers), func() {
				got, err := readFrom(strings.NewReader(people), size, workers)
				s.Require().NoError(err)
				s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
			})
		}
	}
}

func (s *readSuite) TestReadFrom_Empty() {
	got, err := ReadFrom(strings.NewReader(""))
	s.Require().NoError(err)
	s.Equal(0, got.NumColumns())
	s.Equal(0, got.NumRows())
}

func (s *readSuite) TestReadFrom_HeaderOnly() {
	got, err := ReadFrom(strings.NewReader("a,b\n"))
	s.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.StringCol("a", []string{}),
		gframe.StringCol("b", []string{}),
	))
	s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func (s *readSuite) TestReadFrom_ErrorGivesTheLineInTheFile() {
	// x is on line 5: the quoted field "a\nb" takes lines 2 and 3.
	input := "id,name\n" +
		"1,\"a\nb\"\n" +
		"2,c\n" +
		"x,d\n"

	// x must not be in the first block: it would make id a string column.
	// With 16 or 20 bytes, x is in the second block.
	for _, size := range []int{16, 20} {
		s.Run(fmt.Sprintf("size=%d", size), func() {
			_, err := readFrom(strings.NewReader(input), size, 2)
			s.Require().EqualError(
				err, `line 5, column "id": cannot parse "x" as int64`,
			)
		})
	}
}

func TestRead(t *testing.T) {
	suite.Run(t, &readSuite{})
}
