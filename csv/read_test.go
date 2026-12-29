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
	got, err := ReadFrom(strings.NewReader(people), nil)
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
	want, err := readFrom(strings.NewReader(people), 1<<20, 1, nil)
	s.Require().NoError(err)

	for _, size := range []int{32, 40, 64} {
		for _, workers := range []int{1, 4} {
			s.Run(fmt.Sprintf("size=%d workers=%d", size, workers), func() {
				got, err := readFrom(
					strings.NewReader(people), size, workers, nil,
				)
				s.Require().NoError(err)
				s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
			})
		}
	}
}

func (s *readSuite) TestReadFrom_Empty() {
	got, err := ReadFrom(strings.NewReader(""), nil)
	s.Require().NoError(err)
	s.Equal(0, got.NumColumns())
	s.Equal(0, got.NumRows())
}

func (s *readSuite) TestReadFrom_HeaderOnly() {
	got, err := ReadFrom(strings.NewReader("a,b\n"), nil)
	s.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.StringCol("a", []string{}),
		gframe.StringCol("b", []string{}),
	))
	s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func (s *readSuite) TestReadFrom_Types() {
	input := "zip,city\n01000,Bourg\n75001,Paris\n"

	got, err := ReadFrom(
		strings.NewReader(input),
		&Options{
			Types: map[string]gframe.DType{"zip": gframe.String},
		},
	)
	s.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.StringCol("zip", []string{"01000", "75001"}),
		gframe.StringCol("city", []string{"Bourg", "Paris"}),
	))
	s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func (s *readSuite) TestReadFrom_ErrorGivesTheLineInTheFile() {
	// x is on line 5: the quoted field "a\nb" takes lines 2 and 3.
	input := "id,name\n" +
		"1,\"a\nb\"\n" +
		"2,c\n" +
		"x,d\n"
	o := &Options{Types: map[string]gframe.DType{"id": gframe.Int64}}

	// With 16 or 20 bytes, x is in the second block.
	for _, size := range []int{16, 20, 1 << 20} {
		s.Run(fmt.Sprintf("size=%d", size), func() {
			_, err := readFrom(strings.NewReader(input), size, 2, o)
			s.Require().EqualError(
				err, `line 5, column "id": cannot parse "x" as int64`,
			)
		})
	}
}

func (s *readSuite) TestReadFrom_NullValues() {
	input := "id,city\n1,Paris\nNA,NA\n3,\n"

	got, err := ReadFrom(strings.NewReader(input), &Options{
		NullValues: []string{"NA"},
	})
	s.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.Must(gframe.Int64ColNullable(
			"id", []int64{1, 0, 3}, []bool{true, false, true},
		)),
		gframe.Must(gframe.StringColNullable(
			"city", []string{"Paris", "", ""}, []bool{true, false, false},
		)),
	))
	s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func (s *readSuite) TestReadFrom_Separator() {
	// The comma is a plain character when the separator is ';'.
	input := "id;label\n1;a,b\n2;\"c;d\"\n"

	got, err := ReadFrom(strings.NewReader(input), &Options{Separator: ';'})
	s.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.Int64Col("id", []int64{1, 2}),
		gframe.StringCol("label", []string{"a,b", "c;d"}),
	))
	s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func (s *readSuite) TestReadFrom_BadSeparator() {
	_, err := ReadFrom(strings.NewReader("a\n1\n"), &Options{Separator: '"'})
	s.Require().Error(err)
}

func (s *readSuite) TestReadFrom_WrongFieldCountInTheFirstBlock() {
	_, err := ReadFrom(strings.NewReader("a,b\n1,2\n3\n"), nil)
	s.Require().EqualError(err, "csv: record on line 3: wrong number of fields")
}

func (s *readSuite) TestReadFrom_NoHeader() {
	input := "1,bob\n2,ann\n"

	got, err := ReadFrom(strings.NewReader(input), &Options{NoHeader: true})
	s.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.Int64Col("column_1", []int64{1, 2}),
		gframe.StringCol("column_2", []string{"bob", "ann"}),
	))
	s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func (s *readSuite) TestReadFrom_NoHeader_ErrorLine() {
	// Without a header, x is on line 3 of the file.
	input := "1\n2\nx\n"

	_, err := ReadFrom(strings.NewReader(input), &Options{
		NoHeader: true,
		Types:    map[string]gframe.DType{"column_1": gframe.Int64},
	})
	s.Require().EqualError(
		err, `csv: line 3, column "column_1": cannot parse "x" as int64`,
	)
}

func (s *readSuite) TestReadFrom_PandasIndex() {
	// pandas writes its index with an empty name.
	input := ",a\n0,x\n1,y\n"

	got, err := ReadFrom(strings.NewReader(input), nil)
	s.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.Int64Col("column_1", []int64{0, 1}),
		gframe.StringCol("a", []string{"x", "y"}),
	))
	s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func (s *readSuite) TestReadFrom_SameNameTwice() {
	_, err := ReadFrom(strings.NewReader("a,a\n1,2\n"), nil)
	s.Require().EqualError(err, `csv: header: column "a" appears twice`)
}

func (s *readSuite) TestReadFrom_EmptyLinesFirst() {
	// x is on line 5: the two empty lines count.
	input := "\n\nid\n1\nx\n"
	o := &Options{Types: map[string]gframe.DType{"id": gframe.Int64}}

	// With 1 byte, the first two blocks hold only an empty line.
	for _, size := range []int{1, 1 << 20} {
		s.Run(fmt.Sprintf("size=%d", size), func() {
			_, err := readFrom(strings.NewReader(input), size, 2, o)
			s.Require().EqualError(
				err, `line 5, column "id": cannot parse "x" as int64`,
			)
		})
	}
}

func TestRead(t *testing.T) {
	suite.Run(t, &readSuite{})
}
