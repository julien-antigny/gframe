package gframe_test

import (
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type shiftSuite struct {
	suite.Suite
}

func (s *shiftSuite) Test_Shift_Lag() {
	col := gframe.Int64Col("v", []int64{10, 20, 30, 40})

	res, err := gframe.Shift(col, 1, col.Name())
	s.Require().NoError(err)

	c := res.(*gframe.Int64Column)
	s.True(c.IsNull(0))
	s.Equal([]int64{0, 10, 20, 30}, c.Data())
}

func (s *shiftSuite) Test_Shift_Lead() {
	col := gframe.Int64Col("v", []int64{10, 20, 30, 40})

	res, err := gframe.Shift(col, -1, col.Name())
	s.Require().NoError(err)

	c := res.(*gframe.Int64Column)
	s.Equal([]int64{20, 30, 40, 0}, c.Data())
	s.True(c.IsNull(3))
}

func (s *shiftSuite) Test_Shift_Zero() {
	col := gframe.Int64Col("v", []int64{10, 20, 30})

	res, err := gframe.Shift(col, 0, col.Name())
	s.Require().NoError(err)

	c := res.(*gframe.Int64Column)
	s.False(c.IsNull(0))
	s.False(c.IsNull(1))
	s.False(c.IsNull(2))
	s.Equal([]int64{10, 20, 30}, c.Data())
}

func (s *shiftSuite) Test_Shift_ExceedsLength() {
	col := gframe.Int64Col("v", []int64{10, 20, 30})

	res, err := gframe.Shift(col, 5, col.Name())
	s.Require().NoError(err)

	c := res.(*gframe.Int64Column)
	s.True(c.IsNull(0))
	s.True(c.IsNull(1))
	s.True(c.IsNull(2))
}

func (s *shiftSuite) Test_Shift_PreservesNullSource() {
	col := gframe.Must(gframe.Int64ColNullable("v",
		[]int64{10, 0, 30},
		[]bool{true, false, true},
	))

	res, err := gframe.Shift(col, 1, col.Name())
	s.Require().NoError(err)

	c := res.(*gframe.Int64Column)
	s.True(c.IsNull(0))  // shifted boundary
	s.False(c.IsNull(1)) // result[1] = col[0] = 10, valid
	s.True(c.IsNull(2))  // result[2] = col[1] = null source
	s.Equal(int64(10), c.Data()[1])
}

func (s *shiftSuite) Test_Shift_Float64() {
	col := gframe.Float64Col("v", []float64{1.0, 2.0, 3.0})

	res, err := gframe.Shift(col, 1, col.Name())
	s.Require().NoError(err)

	c := res.(*gframe.Float64Column)
	s.True(c.IsNull(0))
	s.InDelta(1.0, c.Data()[1], 1e-9)
	s.InDelta(2.0, c.Data()[2], 1e-9)
}

func (s *shiftSuite) Test_Shift_Float32() {
	col := gframe.Float32Col("v", []float32{1.0, 2.0, 3.0})

	res, err := gframe.Shift(col, 1, col.Name())
	s.Require().NoError(err)

	c := res.(*gframe.Float32Column)
	s.True(c.IsNull(0))
	s.InEpsilon(float32(1.0), c.Data()[1], 0.1)
	s.InEpsilon(float32(2.0), c.Data()[2], 0.1)
}

func (s *shiftSuite) Test_Shift_ListInt64() {
	col := gframe.ListInt64Col("v", [][]int64{{1}, {2, 3}, {4}})

	res, err := gframe.Shift(col, 1, col.Name())
	s.Require().NoError(err)

	c := res.(*gframe.ListInt64Column)
	s.True(c.IsNull(0))
	s.Equal([]int64{1}, c.Data()[1])
	s.Equal([]int64{2, 3}, c.Data()[2])
}

func (s *shiftSuite) Test_Shift_ListString() {
	col := gframe.ListStringCol("v", [][]string{{"a"}, {"b", "c"}, {"d"}})

	res, err := gframe.Shift(col, 1, col.Name())
	s.Require().NoError(err)

	c := res.(*gframe.ListStringColumn)
	s.True(c.IsNull(0))
	s.Equal([]string{"a"}, c.Data()[1])
	s.Equal([]string{"b", "c"}, c.Data()[2])
}

func (s *shiftSuite) Test_ShiftOver_ListInt64_ResetsPerGroup() {
	col := gframe.ListInt64Col("v", [][]int64{{1}, {2}, {3}, {4}, {5}})
	groupCol := gframe.StringCol("g", []string{"A", "A", "A", "B", "B"})

	res, err := gframe.ShiftOver(col, 1, col.Name(), groupCol)
	s.Require().NoError(err)

	c := res.(*gframe.ListInt64Column)
	s.True(c.IsNull(0))  // group A boundary
	s.False(c.IsNull(1)) // = v[0]
	s.False(c.IsNull(2)) // = v[1]
	s.True(c.IsNull(3))  // group B boundary
	s.False(c.IsNull(4)) // = v[3]

	s.Equal([]int64{1}, c.Data()[1])
	s.Equal([]int64{2}, c.Data()[2])
	s.Equal([]int64{4}, c.Data()[4])
}

func (s *shiftSuite) Test_ShiftOver_GroupBoundariesAreNull() {
	col := gframe.Int64Col("v", []int64{10, 20, 30, 40, 50})
	groupCol := gframe.StringCol("g", []string{"A", "A", "A", "B", "B"})

	res, err := gframe.ShiftOver(col, 1, col.Name(), groupCol)
	s.Require().NoError(err)

	c := res.(*gframe.Int64Column)
	s.True(c.IsNull(0))
	s.False(c.IsNull(1))
	s.False(c.IsNull(2))
	s.True(c.IsNull(3))
	s.False(c.IsNull(4))

	s.Equal([]int64{0, 10, 20, 0, 40}, c.Data())
}

func (s *shiftSuite) Test_ShiftOver_PreservesOriginalOrder() {
	// Lines are not sorted by group and order must be respected
	col := gframe.Int64Col("v", []int64{1, 2, 3, 4, 5, 6})
	groupCol := gframe.StringCol("g", []string{"A", "B", "A", "B", "A", "B"})

	res, err := gframe.ShiftOver(col, 1, col.Name(), groupCol)
	s.Require().NoError(err)

	c := res.(*gframe.Int64Column)
	// group A : indices [0,2,4], values [1,3,5] → shift [null,1,3]
	// group B : indices [1,3,5], values [2,4,6] → shift [null,2,4]
	s.True(c.IsNull(0))
	s.True(c.IsNull(1))
	s.Equal(int64(1), c.Data()[2])
	s.Equal(int64(2), c.Data()[3])
	s.Equal(int64(3), c.Data()[4])
	s.Equal(int64(4), c.Data()[5])
}

func (s *shiftSuite) Test_ShiftOver_LengthMismatch() {
	col := gframe.Int64Col("v", []int64{1, 2, 3})
	groupCol := gframe.StringCol("g", []string{"A", "B"})

	_, err := gframe.ShiftOver(col, 1, col.Name(), groupCol)
	s.Error(err)
}

func TestShift(t *testing.T) {
	suite.Run(t, &shiftSuite{})
}
