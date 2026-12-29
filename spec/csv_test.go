package spec_test

// Spec: CSV reading and writing
//
// csv.Read and csv.ReadFrom read a CSV file into a DataFrame. The first
// line holds the column names, unless Options.NoHeader is set.
// csv.Write and csv.WriteTo write a DataFrame as CSV.
//
// R1. The type of each column is the first of bool, int64, float64, date
//     and string that accepts all its values in the first rows.
//     Options.Types forces the type of a column.
// R2. An empty cell, or a value of Options.NullValues, is null. A null
//     does not count to guess the type. A column with only nulls is a
//     string column.
// R3. A quoted cell can hold the separator, quotes ("") and line ends.
// R4. A file of many blocks gives all its rows, in file order.
// R5. An empty column name becomes column_N, N being its position. Two
//     columns with the same name are an error. Without a header, the
//     columns are column_1, column_2, ...
// R6. A read error gives the line in the file and the column.
// R7. A DataFrame written then read gives the same DataFrame. Options.Types
//     is needed for a float32 column, and for a string column that holds
//     only numbers.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/julien-antigny/gframe"
	"github.com/julien-antigny/gframe/csv"
	"github.com/julien-antigny/gframe/spec/internal"
	"github.com/stretchr/testify/suite"
)

type csvSuite struct {
	internal.Suite
}

// read reads input with opts, and fails the test on an error.
func (s *csvSuite) read(input string, opts *csv.Options) *gframe.DataFrame {
	df, err := csv.ReadFrom(strings.NewReader(input), opts)
	s.Require().NoError(err)
	return df
}

func (s *csvSuite) Test_R1_TypeIsTheFirstThatAcceptsAllValues() {
	input := "b,i,f,d,s\n" +
		"true,1,1.5,2026-12-28,x\n" +
		"false,-2,3,2026-12-29,7\n"

	expected := s.FromRows(
		[]string{"b:bool", "i:int64", "f:float64", "d:date", "s:string"},
		[]any{true, 1, 1.5, "2026-12-28", "x"},
		[]any{false, -2, 3.0, "2026-12-29", "7"},
	)

	s.AssertDataFrameEqual(expected, s.read(input, nil), "csv.ReadFrom")
}

func (s *csvSuite) Test_R1_TypesForcesTheTypeOfAColumn() {
	input := "zip,city\n01000,Bourg\n75001,Paris\n"

	expected := s.FromRows(
		[]string{"zip:string", "city:string"},
		[]any{"01000", "Bourg"},
		[]any{"75001", "Paris"},
	)

	result := s.read(input, &csv.Options{
		Types: map[string]gframe.DType{"zip": gframe.String},
	})
	s.AssertDataFrameEqual(expected, result, "csv.ReadFrom")
}

func (s *csvSuite) Test_R2_EmptyCellsAndNullValuesAreNull() {
	input := "id,name,note\n1,,\n,NA,\n3,c,\n"

	expected := s.FromRows(
		[]string{"id:int64", "name:string", "note:string"},
		[]any{1, nil, nil},
		[]any{nil, nil, nil},
		[]any{3, "c", nil},
	)

	result := s.read(input, &csv.Options{NullValues: []string{"NA"}})
	s.AssertDataFrameEqual(expected, result, "csv.ReadFrom")
}

func (s *csvSuite) Test_R3_QuotedCellsHoldSeparatorQuotesAndLineEnds() {
	input := "id,text\n" +
		"1,\"a,b\"\n" +
		"2,\"say \"\"hi\"\"\"\n" +
		"3,\"two\nlines\"\n"

	expected := s.FromRows(
		[]string{"id:int64", "text:string"},
		[]any{1, "a,b"},
		[]any{2, `say "hi"`},
		[]any{3, "two\nlines"},
	)

	s.AssertDataFrameEqual(expected, s.read(input, nil), "csv.ReadFrom")
}

func (s *csvSuite) Test_R4_ManyBlocksGiveAllRowsInOrder() {
	// About 4 MiB: several blocks. Each text spans two lines, so that
	// some blocks are cut next to a quoted line end.
	const rows = 200_000
	var sb strings.Builder
	sb.WriteString("id,text\n")
	ids := make([]int64, rows)
	texts := make([]string, rows)
	for i := range rows {
		ids[i] = int64(i)
		texts[i] = fmt.Sprintf("row\n%d", i)
		fmt.Fprintf(&sb, "%d,\"%s\"\n", i, texts[i])
	}

	expected, err := gframe.New(
		gframe.Int64Col("id", ids),
		gframe.StringCol("text", texts),
	)
	s.Require().NoError(err)

	s.AssertDataFrameEqual(expected, s.read(sb.String(), nil), "csv.ReadFrom")
}

func (s *csvSuite) Test_R5_EmptyNameBecomesColumnN() {
	// index with an empty name.
	input := ",a\n0,x\n1,y\n"

	expected := s.FromRows(
		[]string{"column_1:int64", "a:string"},
		[]any{0, "x"},
		[]any{1, "y"},
	)

	s.AssertDataFrameEqual(expected, s.read(input, nil), "csv.ReadFrom")
}

func (s *csvSuite) Test_R5_SameNameTwiceIsAnError() {
	_, err := csv.ReadFrom(strings.NewReader("a,a\n1,2\n"), nil)
	s.Require().EqualError(err, `csv: header: column "a" appears twice`)
}

func (s *csvSuite) Test_R5_NoHeaderGivesColumnN() {
	expected := s.FromRows(
		[]string{"column_1:int64", "column_2:string"},
		[]any{1, "x"},
		[]any{2, "y"},
	)

	result := s.read("1,x\n2,y\n", &csv.Options{NoHeader: true})
	s.AssertDataFrameEqual(expected, result, "csv.ReadFrom")
}

func (s *csvSuite) Test_R6_ErrorGivesTheLineInTheFileAndTheColumn() {
	// x is on line 5: the quoted text takes lines 2 and 3.
	input := "id,text\n1,\"a\nb\"\n2,c\nx,d\n"

	_, err := csv.ReadFrom(strings.NewReader(input), &csv.Options{
		Types: map[string]gframe.DType{"id": gframe.Int64},
	})
	s.Require().EqualError(
		err, `csv: line 5, column "id": cannot parse "x" as int64`,
	)
}

func (s *csvSuite) Test_R6_WrongFieldCountGivesTheLine() {
	_, err := csv.ReadFrom(strings.NewReader("a,b\n1,2\n3\n"), nil)
	s.Require().EqualError(
		err, "csv: record on line 3: wrong number of fields",
	)
}

func (s *csvSuite) Test_R7_WrittenThenReadGivesTheSameDataFrame() {
	at := time.Date(2026, 12, 28, 10, 30, 0, 0, time.UTC)
	expected := s.FromRows(
		[]string{
			"b:bool", "i:int64", "f:float64", "f32:float32",
			"d:date", "s:string", "code:string",
		},
		[]any{true, 1, 1.5, 0.1, "2026-12-28", "a,b", "007"},
		[]any{nil, nil, nil, nil, nil, nil, nil},
		[]any{false, -2, 1e21, 2.5, at, "say \"hi\"\nnow", "42"},
	)

	var sb strings.Builder
	s.Require().NoError(csv.WriteTo(&sb, expected, nil))

	result := s.read(sb.String(), &csv.Options{
		Types: map[string]gframe.DType{
			"f32":  gframe.Float32,
			"code": gframe.String,
		},
	})
	s.AssertDataFrameEqual(expected, result, "csv.WriteTo then ReadFrom")
}

func TestCSV(t *testing.T) {
	suite.Run(t, new(csvSuite))
}
