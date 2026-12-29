package csv

import (
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type blockSuite struct {
	suite.Suite
}

var idName = schema{{"id", gframe.Int64}, {"name", gframe.String}}

// comma is the default format.
var comma = newFormat(Options{})

func (s *blockSuite) TestToDataFrame() {
	tests := []struct {
		name       string
		block      string
		skipHeader bool
		want       *gframe.DataFrame
	}{
		{
			name:       "first block, with header",
			block:      "id,name\n1,bob\n2,ann\n",
			skipHeader: true,
			want: gframe.Must(gframe.New(
				gframe.Int64Col("id", []int64{1, 2}),
				gframe.StringCol("name", []string{"bob", "ann"}),
			)),
		},
		{
			name:  "other block, without header",
			block: "3,eve\n",
			want: gframe.Must(gframe.New(
				gframe.Int64Col("id", []int64{3}),
				gframe.StringCol("name", []string{"eve"}),
			)),
		},
		{
			name:  "empty cells are null",
			block: ",bob\n2,\n",
			want: gframe.Must(gframe.New(
				gframe.Must(gframe.Int64ColNullable(
					"id", []int64{0, 2}, []bool{false, true},
				)),
				gframe.Must(gframe.StringColNullable(
					"name", []string{"bob", ""}, []bool{true, false},
				)),
			)),
		},
		{
			name:  "quoted field with a comma and a line end",
			block: "1,\"bob, \nsmith\"\n",
			want: gframe.Must(gframe.New(
				gframe.Int64Col("id", []int64{1}),
				gframe.StringCol("name", []string{"bob, \nsmith"}),
			)),
		},
		{
			name:       "header only",
			block:      "id,name\n",
			skipHeader: true,
			want: gframe.Must(gframe.New(
				gframe.Int64Col("id", []int64{}),
				gframe.StringCol("name", []string{}),
			)),
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			got, err := block(tt.block).toDataFrame(
				idName, comma, tt.skipHeader, 1,
			)
			s.Require().NoError(err)
			s.True(tt.want.Equal(got), "expected:\n%v\ngot:\n%v", tt.want, got)
		})
	}
}

func (s *blockSuite) TestToDataFrame_BadValue() {
	// The block starts at line 10 of the file: x is on line 11.
	_, err := block("1,bob\nx,ann\n").toDataFrame(idName, comma, false, 10)
	s.Require().EqualError(
		err, `line 11, column "id": cannot parse "x" as int64`,
	)
}

func (s *blockSuite) TestToDataFrame_WrongFieldCount() {
	// The block starts at line 3 of the file.
	_, err := block("1,bob\n2,ann,3\n").toDataFrame(idName, comma, false, 3)
	s.Require().EqualError(err, "record on line 4: wrong number of fields")
}

func (s *blockSuite) TestToDataFrame_NullValues() {
	got, err := block("NA,bob\n2,NULL\n3,\n").toDataFrame(
		idName, format{sep: ',', nulls: []string{"NA", "NULL"}}, false, 1,
	)
	s.Require().NoError(err)

	want := gframe.Must(gframe.New(
		gframe.Must(gframe.Int64ColNullable(
			"id", []int64{0, 2, 3}, []bool{false, true, true},
		)),
		gframe.Must(gframe.StringColNullable(
			"name", []string{"bob", "", ""}, []bool{true, false, false},
		)),
	))
	s.True(want.Equal(got), "expected:\n%v\ngot:\n%v", want, got)
}

func TestBlock(t *testing.T) {
	suite.Run(t, &blockSuite{})
}
