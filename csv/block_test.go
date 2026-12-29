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
			got, err := block(tt.block).toDataFrame(idName, tt.skipHeader)
			s.Require().NoError(err)
			s.True(tt.want.Equal(got), "expected:\n%v\ngot:\n%v", tt.want, got)
		})
	}
}

func (s *blockSuite) TestToDataFrame_BadValue() {
	_, err := block("1,bob\nx,ann\n").toDataFrame(idName, false)
	s.Require().EqualError(
		err, `row 1, column "id": cannot parse "x" as int64`,
	)
}

func (s *blockSuite) TestToDataFrame_WrongFieldCount() {
	_, err := block("1,bob,3\n").toDataFrame(idName, false)
	s.Require().Error(err)
}

func TestBlock(t *testing.T) {
	suite.Run(t, &blockSuite{})
}
