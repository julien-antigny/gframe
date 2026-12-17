package gframe_test

import (
	"testing"
	"time"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type colSuite struct {
	suite.Suite
}

func (s *colSuite) TestFloat64Col() {
	data := []float64{1.1, 2.2, 3.3}
	col := gframe.Float64Col("price", data).(*gframe.Float64Column)

	s.Equal("price", col.Name())
	s.Equal(gframe.Float64, col.Type())
	s.Equal(3, col.Len())
	s.Equal(data, col.Data())
	for i := range data {
		s.False(col.IsNull(i))
	}
}

func (s *colSuite) TestInt64Col() {
	data := []int64{10, 20, 30}
	col := gframe.Int64Col("count", data).(*gframe.Int64Column)

	s.Equal("count", col.Name())
	s.Equal(gframe.Int64, col.Type())
	s.Equal(3, col.Len())
	s.Equal(data, col.Data())
	for i := range data {
		s.False(col.IsNull(i))
	}
}

func (s *colSuite) TestStringCol() {
	data := []string{"a", "b", "c"}
	col := gframe.StringCol("label", data).(*gframe.StringColumn)

	s.Equal("label", col.Name())
	s.Equal(gframe.String, col.Type())
	s.Equal(3, col.Len())
	s.Equal(data, col.Data())
	for i := range data {
		s.False(col.IsNull(i))
	}
}

func (s *colSuite) TestBoolCol() {
	data := []bool{true, false, true}
	col := gframe.BoolCol("active", data).(*gframe.BoolColumn)

	s.Equal("active", col.Name())
	s.Equal(gframe.Bool, col.Type())
	s.Equal(3, col.Len())
	s.Equal(data, col.Data())
	for i := range data {
		s.False(col.IsNull(i))
	}
}

func (s *colSuite) TestDateCol() {
	t0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	t1 := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)
	data := []time.Time{t0, t1}
	col := gframe.DateCol("ts", data).(*gframe.DateColumn)

	s.Equal("ts", col.Name())
	s.Equal(gframe.Date, col.Type())
	s.Equal(2, col.Len())
	s.Equal(data, col.Data())
	for i := range data {
		s.False(col.IsNull(i))
	}
}

func (s *colSuite) TestListInt64Col() {
	data := [][]int64{{1, 2}, {3}, {}}
	col := gframe.ListInt64Col("tags", data).(*gframe.ListInt64Column)

	s.Equal("tags", col.Name())
	s.Equal(gframe.ListInt64, col.Type())
	s.Equal(3, col.Len())
	s.Equal(data, col.Data())
	for i := range data {
		s.False(col.IsNull(i))
	}
}

func (s *colSuite) TestListInt64ColNullable_IsNull() {
	data := [][]int64{{1, 2}, nil, {3}}
	valid := []bool{true, false, true}
	col := gframe.Must(
		gframe.ListInt64ColNullable("tags", data, valid),
	).(*gframe.ListInt64Column)

	s.False(col.IsNull(0))
	s.True(col.IsNull(1))
	s.False(col.IsNull(2))
}

func (s *colSuite) TestListInt64ColNullable_LengthMismatch() {
	_, err := gframe.ListInt64ColNullable(
		"tags", [][]int64{{1}, {2}}, []bool{true},
	)
	s.Error(err)
}

func (s *colSuite) TestListFloat64Col() {
	data := [][]float64{{1.5, 2.5}, {3.5}, {}}
	col := gframe.ListFloat64Col("scores", data).(*gframe.ListFloat64Column)

	s.Equal("scores", col.Name())
	s.Equal(gframe.ListFloat64, col.Type())
	s.Equal(3, col.Len())
	s.Equal(data, col.Data())
	for i := range data {
		s.False(col.IsNull(i))
	}
}

func (s *colSuite) TestListFloat64ColNullable_IsNull() {
	col := gframe.Must(gframe.ListFloat64ColNullable(
		"scores", [][]float64{{1.5}, nil}, []bool{true, false},
	)).(*gframe.ListFloat64Column)

	s.False(col.IsNull(0))
	s.True(col.IsNull(1))
}

func (s *colSuite) TestListFloat32Col() {
	data := [][]float32{{1.5, 2.5}, {3.5}}
	col := gframe.ListFloat32Col("ratios", data).(*gframe.ListFloat32Column)

	s.Equal("ratios", col.Name())
	s.Equal(gframe.ListFloat32, col.Type())
	s.Equal(2, col.Len())
	s.Equal(data, col.Data())
}

func (s *colSuite) TestListFloat32ColNullable_IsNull() {
	col := gframe.Must(gframe.ListFloat32ColNullable(
		"ratios", [][]float32{{1.5}, nil}, []bool{true, false},
	)).(*gframe.ListFloat32Column)

	s.False(col.IsNull(0))
	s.True(col.IsNull(1))
}

func (s *colSuite) TestListStringCol() {
	data := [][]string{{"a", "b"}, {"c"}}
	col := gframe.ListStringCol("tags", data).(*gframe.ListStringColumn)

	s.Equal("tags", col.Name())
	s.Equal(gframe.ListString, col.Type())
	s.Equal(2, col.Len())
	s.Equal(data, col.Data())
}

func (s *colSuite) TestListStringColNullable_IsNull() {
	col := gframe.Must(gframe.ListStringColNullable(
		"tags", [][]string{{"a"}, nil}, []bool{true, false},
	)).(*gframe.ListStringColumn)

	s.False(col.IsNull(0))
	s.True(col.IsNull(1))
}

func (s *colSuite) TestListBoolCol() {
	data := [][]bool{{true, false}, {true}}
	col := gframe.ListBoolCol("flags", data).(*gframe.ListBoolColumn)

	s.Equal("flags", col.Name())
	s.Equal(gframe.ListBool, col.Type())
	s.Equal(2, col.Len())
	s.Equal(data, col.Data())
}

func (s *colSuite) TestListBoolColNullable_IsNull() {
	col := gframe.Must(gframe.ListBoolColNullable(
		"flags", [][]bool{{true}, nil}, []bool{true, false},
	)).(*gframe.ListBoolColumn)

	s.False(col.IsNull(0))
	s.True(col.IsNull(1))
}

func (s *colSuite) TestListDateCol() {
	t0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	data := [][]time.Time{{t0}, {}}
	col := gframe.ListDateCol("dates", data).(*gframe.ListDateColumn)

	s.Equal("dates", col.Name())
	s.Equal(gframe.ListDate, col.Type())
	s.Equal(2, col.Len())
	s.Equal(data, col.Data())
}

func (s *colSuite) TestListDateColNullable_IsNull() {
	t0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	col := gframe.Must(gframe.ListDateColNullable(
		"dates", [][]time.Time{{t0}, nil}, []bool{true, false},
	)).(*gframe.ListDateColumn)

	s.False(col.IsNull(0))
	s.True(col.IsNull(1))
}

func (suite *colSuite) TestFloat64ColNullable_IsNull() {
	data := []float64{1.0, 0, 3.0}
	valid := []bool{true, false, true}
	col, err := gframe.Float64ColNullable(
		"v", data, valid,
	)
	suite.Require().NoError(err)

	colCollect := col.(*gframe.Float64Column)

	suite.False(colCollect.IsNull(0))
	suite.True(colCollect.IsNull(1))
	suite.False(colCollect.IsNull(2))

	// null position carries the zero value
	suite.Equal(float64(0), colCollect.Data()[1])
}

func (suite *colSuite) TestInt64ColNullable_IsNull() {
	data := []int64{0, 42, 0}
	valid := []bool{false, true, false}
	col := gframe.Must(
		gframe.Int64ColNullable("v", data, valid),
	).(*gframe.Int64Column)

	suite.True(col.IsNull(0))
	suite.False(col.IsNull(1))
	suite.True(col.IsNull(2))
	suite.Equal(int64(42), col.Data()[1])
}

func (s *colSuite) TestStringColNullable_IsNull() {
	data := []string{"hello", "", "world"}
	valid := []bool{true, false, true}
	col := gframe.Must(
		gframe.StringColNullable("v", data, valid),
	).(*gframe.StringColumn)

	s.False(col.IsNull(0))
	s.True(col.IsNull(1))
	s.False(col.IsNull(2))
}

func (s *colSuite) TestBoolColNullable_IsNull() {
	data := []bool{true, false, false}
	valid := []bool{true, false, true}
	col := gframe.Must(
		gframe.BoolColNullable("v", data, valid),
	).(*gframe.BoolColumn)

	s.False(col.IsNull(0))
	s.True(col.IsNull(1))
	s.False(col.IsNull(2))
}

func (s *colSuite) TestDateColNullable_IsNull() {
	t0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	data := []time.Time{t0, {}}
	valid := []bool{true, false}
	col := gframe.Must(
		gframe.DateColNullable("v", data, valid),
	).(*gframe.DateColumn)

	s.False(col.IsNull(0))
	s.True(col.IsNull(1))
}

func (s *colSuite) TestNullable_AllValid_NeverNull() {
	data := []float64{1.0, 2.0, 3.0}
	valid := []bool{true, true, true}
	col := gframe.Must(
		gframe.Float64ColNullable("v", data, valid),
	).(*gframe.Float64Column)

	for i := range data {
		s.False(col.IsNull(i), "row %d should not be null", i)
	}
}

func (s *colSuite) TestCol_Empty() {
	col := gframe.Int64Col("empty", []int64{})
	s.Equal(0, col.Len())
}

func (s *colSuite) TestCol_SingleRow() {
	col := gframe.StringCol("x", []string{"only"}).(*gframe.StringColumn)
	s.Equal(1, col.Len())
	s.Equal("only", col.Data()[0])
	s.False(col.IsNull(0))
}

func (s *colSuite) TestNonNullable_ZeroValueNotNull() {
	col := gframe.Int64Col("v", []int64{0}).(*gframe.Int64Column)
	s.False(col.IsNull(0))
}

func TestCol(t *testing.T) {
	suite.Run(t, &colSuite{})
}
