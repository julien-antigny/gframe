package gframe_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type jsonExportSuite struct {
	suite.Suite
}

func (suite *jsonExportSuite) Test_WriteSliceAsJSON() {
	{ // With all data types and special characters in string (full df slice)
		t1 := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
		t2 := time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC)

		df, err := gframe.New(
			gframe.Int64Col("int_", []int64{42, 45}),
			gframe.Float64Col("float_", []float64{3.14, 45.45}),
			gframe.StringCol(
				"string_",
				[]string{`entre "guillemets".`, "normal string"},
			),
			gframe.BoolCol("bool_", []bool{true, false}),
			gframe.DateCol("date_", []time.Time{t1, t2}),
		)
		suite.Require().NoError(err)

		buf := bytes.Buffer{}
		err = df.WriteSliceAsJSON(&buf, 0, df.NumRows())
		suite.Require().NoError(err)

		expected1 := `{"int_":42,"float_":3.14,"string_":"entre \"guillemets\"."` +
			`,"bool_":true,"date_":"2026-05-01T12:00:00Z"}`
		expected2 := `{"int_":45,"float_":45.45,"string_":"normal string",` +
			`"bool_":false,"date_":"2026-05-02T12:00:00Z"}`

		suite.Equal(expected1+"\n"+expected2+"\n", buf.String())
	}

	{ // Partial slicing (export only a specific subset)
		df, err := gframe.New(
			gframe.Int64Col("id", []int64{100, 200, 300, 400}),
		)
		suite.Require().NoError(err)

		buf := bytes.Buffer{}
		err = df.WriteSliceAsJSON(&buf, 1, 3)
		suite.Require().NoError(err)

		expected := `{"id":200}` + "\n" + `{"id":300}` + "\n"
		suite.Equal(expected, buf.String())
	}

	{ // Float32 column, nominal and null
		float32Col, err := gframe.Float32ColNullable(
			"float32_", []float32{1.5, 0}, []bool{true, false},
		)
		suite.Require().NoError(err)

		df, err := gframe.New(float32Col)
		suite.Require().NoError(err)

		buf := bytes.Buffer{}
		err = df.WriteSliceAsJSON(&buf, 0, df.NumRows())
		suite.Require().NoError(err)

		expected := `{"float32_":1.5}` + "\n" + `{"float32_":null}` + "\n"
		suite.Equal(expected, buf.String())
	}

	{ // List column: nominal, empty list, and null
		listCol, err := gframe.ListInt64ColNullable(
			"tags_",
			[][]int64{{1, 2, 3}, {}, nil},
			[]bool{true, true, false},
		)
		suite.Require().NoError(err)

		df, err := gframe.New(listCol)
		suite.Require().NoError(err)

		buf := bytes.Buffer{}
		err = df.WriteSliceAsJSON(&buf, 0, df.NumRows())
		suite.Require().NoError(err)

		expected := `{"tags_":[1,2,3]}` + "\n" +
			`{"tags_":[]}` + "\n" +
			`{"tags_":null}` + "\n"
		suite.Equal(expected, buf.String())
	}

	{ // List columns of every other element type, nominal + null
		df, err := gframe.New(
			gframe.Must(gframe.ListFloat64ColNullable(
				"scores", [][]float64{{1.5, 2.5}, nil}, []bool{true, false},
			)),
			gframe.Must(gframe.ListFloat32ColNullable(
				"ratios", [][]float32{{0.5}, nil}, []bool{true, false},
			)),
			gframe.Must(gframe.ListStringColNullable(
				"tags", [][]string{{`a"b`, "c"}, nil}, []bool{true, false},
			)),
			gframe.Must(gframe.ListBoolColNullable(
				"flags", [][]bool{{true, false}, nil}, []bool{true, false},
			)),
			gframe.Must(gframe.ListDateColNullable(
				"dates",
				[][]time.Time{
					{time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)},
					nil,
				},
				[]bool{true, false},
			)),
		)
		suite.Require().NoError(err)

		buf := bytes.Buffer{}
		err = df.WriteSliceAsJSON(&buf, 0, df.NumRows())
		suite.Require().NoError(err)

		expected := `{"scores":[1.5,2.5],"ratios":[0.5],"tags":["a\"b","c"],` +
			`"flags":[true,false],"dates":["2026-05-01T12:00:00Z"]}` + "\n" +
			`{"scores":null,"ratios":null,"tags":null,"flags":null,"dates":null}` +
			"\n"
		suite.Equal(expected, buf.String())
	}

	{ // Null values
		int64Col, err := gframe.Int64ColNullable(
			"int_null", []int64{1, 2}, []bool{false, true},
		)
		suite.Require().NoError(err)

		stringCol, err := gframe.StringColNullable(
			"string_null", []string{"foo", "bar"}, []bool{false, true},
		)
		suite.Require().NoError(err)

		df, err := gframe.New(int64Col, stringCol)
		suite.Require().NoError(err)

		buf := bytes.Buffer{}
		err = df.WriteSliceAsJSON(&buf, 0, 2)
		suite.Require().NoError(err)

		expected := `{"int_null":null,"string_null":null}` +
			"\n" +
			`{"int_null":2,"string_null":"bar"}` +
			"\n"
		suite.Equal(expected, buf.String())
	}

	{ // Out of bounds or invalid ranges
		df, err := gframe.New(
			gframe.Int64Col("int_", []int64{1, 2}),
		)
		suite.Require().NoError(err)

		buf := &bytes.Buffer{}

		// Negative start index
		err = df.WriteSliceAsJSON(buf, -1, 1)
		suite.Error(err)

		// End index exceeds row count
		err = df.WriteSliceAsJSON(buf, 0, df.NumRows()+1)
		suite.Error(err)

		// Start index greater than end index
		err = df.WriteSliceAsJSON(buf, 2, 1)
		suite.Error(err)
	}

	{ // Empty slice range (start == end)
		df, err := gframe.New(
			gframe.Int64Col("int_", []int64{1, 2}),
		)
		suite.Require().NoError(err)

		buf := &bytes.Buffer{}

		err = df.WriteSliceAsJSON(buf, 1, 1)
		suite.NoError(err)
		suite.Equal("", buf.String())
	}
}

func TestJsonExport(t *testing.T) {
	suite.Run(t, &jsonExportSuite{})
}
