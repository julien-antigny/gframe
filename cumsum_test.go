package gframe_test

import (
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type cumsumSuite struct {
	suite.Suite
}

func (s *cumsumSuite) Test_CumSum() {
	col := gframe.Int64Col("v", []int64{1, 2, 3, 4})
	null := gframe.Must(
		gframe.Int64ColNullable(
			"v", []int64{1, 0, 3, 4}, []bool{true, false, true, true},
		),
	)

	// nominal
	res, err := gframe.CumSum(col, "cs")
	s.Require().NoError(err)
	s.Equal([]int64{1, 3, 6, 10}, res.(*gframe.Int64Column).Data())

	// nil -> output nil, accumulator continues
	res, err = gframe.CumSum(null, "cs")
	s.Require().NoError(err)
	c := res.(*gframe.Int64Column)
	s.False(c.IsNull(0))
	s.True(c.IsNull(1))
	s.False(c.IsNull(2))
	// position 1 ignored, acc: 1, _, 1+3=4, 4+4=8
	s.Equal([]int64{1, 0, 4, 8}, c.Data())
}

func (s *cumsumSuite) Test_CumSum_Float64() {
	col := gframe.Float64Col("v", []float64{1.5, 2.5, 1.0})

	res, err := gframe.CumSum(col, "cs")
	s.Require().NoError(err)
	c := res.(*gframe.Float64Column)
	s.InDelta(1.5, c.Data()[0], 1e-9)
	s.InDelta(4.0, c.Data()[1], 1e-9)
	s.InDelta(5.0, c.Data()[2], 1e-9)
}

func (s *cumsumSuite) Test_CumSum_Float32() {
	col := gframe.Float32Col("v", []float32{1.5, 2.5, 1.0})

	res, err := gframe.CumSum(col, "cs")
	s.Require().NoError(err)
	c := res.(*gframe.Float32Column)
	s.InDelta(1.5, c.Data()[0], 1e-6)
	s.InDelta(4.0, c.Data()[1], 1e-6)
	s.InDelta(5.0, c.Data()[2], 1e-6)
}

func (s *cumsumSuite) Test_CumSum_ListColumnUnsupported() {
	col := gframe.ListInt64Col("v", [][]int64{{1, 2}, {3}})

	_, err := gframe.CumSum(col, "cs")
	s.Error(err)
}

func (s *cumsumSuite) Test_CumSum_Bool() {
	col := gframe.BoolCol("v", []bool{true, false, true, true})

	res, err := gframe.CumSum(col, "cs")
	s.Require().NoError(err)
	s.Equal([]int64{1, 1, 2, 3}, res.(*gframe.Int64Column).Data())
}

func (s *cumsumSuite) Test_CumSumOver_ResetsPerGroup() {
	col := gframe.Int64Col("v", []int64{1, 2, 3, 10, 20})
	groupCol := gframe.StringCol("g", []string{"A", "A", "A", "B", "B"})

	res, err := gframe.CumSumOver(col, "cs", groupCol)
	s.Require().NoError(err)
	s.Equal([]int64{1, 3, 6, 10, 30}, res.(*gframe.Int64Column).Data())
}

func (s *cumsumSuite) Test_CumSumOver_NullAtGroupBoundary() {
	col := gframe.Must(gframe.Int64ColNullable("v",
		[]int64{1, 0, 3, 10, 20},
		[]bool{true, false, true, true, true},
	))
	groupCol := gframe.StringCol("g", []string{"A", "A", "A", "B", "B"})

	res, err := gframe.CumSumOver(col, "cs", groupCol)
	s.Require().NoError(err)
	c := res.(*gframe.Int64Column)

	// group A: 1, null (skipped), 1+3=4
	s.False(c.IsNull(0))
	s.True(c.IsNull(1))
	s.False(c.IsNull(2))
	s.Equal(int64(1), c.Data()[0])
	s.Equal(int64(4), c.Data()[2])

	// group B: 10, 30 (the sum restarts)
	s.Equal(int64(10), c.Data()[3])
	s.Equal(int64(30), c.Data()[4])
}

func (s *cumsumSuite) Test_CumSumOver_LengthMismatch() {
	col := gframe.Int64Col("v", []int64{1, 2, 3})
	groupCol := gframe.StringCol("g", []string{"A", "B"})

	_, err := gframe.CumSumOver(col, "cs", groupCol)
	s.Error(err)
}

func TestCumSum(t *testing.T) {
	suite.Run(t, &cumsumSuite{})
}
