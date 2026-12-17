package gframe_test

import (
	"math"
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type coltransformSuite struct {
	suite.Suite
}

func (s *coltransformSuite) Test_Add() {
	a := gframe.Int64Col("a", []int64{1, 2, 3})
	b := gframe.Int64Col("b", []int64{10, 20, 30})
	c := gframe.Int64Col("c", []int64{100, 200, 300})

	null := gframe.Must(gframe.Int64ColNullable(
		"n", []int64{0, 0, 0}, []bool{false, true, true}),
	)

	res, err := gframe.Add("sum", a, b, c)
	s.Require().NoError(err)
	s.Equal(
		[]int64{111, 222, 333}, res.(*gframe.Int64Column).Data())

	// nil propagation
	res, err = gframe.Add("sum", a, null)
	s.Require().NoError(err)
	col := res.(*gframe.Int64Column)
	s.True(col.IsNull(0))
	s.False(col.IsNull(1))

	// type mismatch
	_, err = gframe.Add(
		"sum", a, gframe.Float64Col("f", []float64{1.0, 2.0, 3.0}),
	)
	s.Error(err)

	// one column
	_, err = gframe.Add("sum", a)
	s.Error(err)

	// float32
	fa := gframe.Float32Col("a", []float32{1.5, 2.5, 3.5})
	fb := gframe.Float32Col("b", []float32{10, 20, 30})
	res, err = gframe.Add("sum", fa, fb)
	s.Require().NoError(err)
	s.Equal(
		[]float32{11.5, 22.5, 33.5}, res.(*gframe.Float32Column).Data(),
	)
}

func (s *coltransformSuite) Test_Mul() {
	a := gframe.Int64Col("a", []int64{2, 3, 4})
	b := gframe.Int64Col("b", []int64{5, 6, 7})
	c := gframe.Int64Col("c", []int64{10, 10, 10})

	null := gframe.Must(
		gframe.Int64ColNullable(
			"n", []int64{0, 0, 0}, []bool{false, true, true},
		),
	)

	res, err := gframe.Mul("prod", a, b, c)
	s.Require().NoError(err)
	s.Equal(
		[]int64{100, 180, 280}, res.(*gframe.Int64Column).Data(),
	)

	// null propagation
	res, err = gframe.Mul("prod", a, null)
	s.Require().NoError(err)
	col := res.(*gframe.Int64Column)
	s.True(col.IsNull(0))
	s.False(col.IsNull(1))

	// one column
	_, err = gframe.Mul("prod", a)
	s.Error(err)

	// float32
	fa := gframe.Float32Col("a", []float32{2, 3, 4})
	fb := gframe.Float32Col("b", []float32{5, 6, 7})
	res, err = gframe.Mul("prod", fa, fb)
	s.Require().NoError(err)
	s.Equal(
		[]float32{10, 18, 28}, res.(*gframe.Float32Column).Data(),
	)
}

func (s *coltransformSuite) Test_Sub() {
	a := gframe.Int64Col("a", []int64{10, 20, 30})
	b := gframe.Int64Col("b", []int64{1, 2, 3})

	null := gframe.Must(
		gframe.Int64ColNullable(
			"n", []int64{0, 0, 0}, []bool{false, true, true},
		),
	)

	// nominal
	res, err := gframe.Sub(a, b, "diff")
	s.Require().NoError(err)
	s.Equal([]int64{9, 18, 27}, res.(*gframe.Int64Column).Data())

	// null propagation
	res, err = gframe.Sub(a, null, "diff")
	s.Require().NoError(err)
	col := res.(*gframe.Int64Column)
	s.True(col.IsNull(0))
	s.False(col.IsNull(1))

	// type mismatch
	_, err = gframe.Sub(
		a, gframe.Float64Col("f", []float64{1.0, 2.0, 3.0}), "diff",
	)
	s.Error(err)

	// float32
	fa := gframe.Float32Col("fa", []float32{10.5, 20.5, 30.5})
	fb := gframe.Float32Col("fb", []float32{1, 2, 3})
	res, err = gframe.Sub(fa, fb, "diff")
	s.Require().NoError(err)
	s.Equal(
		[]float32{9.5, 18.5, 27.5}, res.(*gframe.Float32Column).Data(),
	)
}

func (s *coltransformSuite) Test_Div() {
	a := gframe.Int64Col("a", []int64{10, 20, 30})
	b := gframe.Int64Col("b", []int64{2, 0, 5})
	null := gframe.Must(
		gframe.Int64ColNullable(
			"n", []int64{0, 2, 0}, []bool{false, true, false},
		),
	)

	// nominal + division by 0 -> nill
	res, err := gframe.Div(a, b, "quot")
	s.Require().NoError(err)
	col := res.(*gframe.Int64Column)
	s.False(col.IsNull(0))
	s.Equal(int64(5), col.Data()[0])
	s.True(col.IsNull(1)) // diviseur == 0
	s.Equal(int64(6), col.Data()[2])

	// division by null -> nil
	res, err = gframe.Div(a, null, "quot")
	s.Require().NoError(err)
	col = res.(*gframe.Int64Column)
	s.True(col.IsNull(0))
	s.False(col.IsNull(1))

	// float32, nominal + division by 0 -> null
	fa := gframe.Float32Col("fa", []float32{10, 20, 30})
	fb := gframe.Float32Col("fb", []float32{2, 0, 5})
	res, err = gframe.Div(fa, fb, "quot")
	s.Require().NoError(err)
	fcol := res.(*gframe.Float32Column)
	s.False(fcol.IsNull(0))
	s.InEpsilon(float32(5), fcol.Data()[0], 0.1)
	s.True(fcol.IsNull(1))
	s.InEpsilon(float32(6), fcol.Data()[2], 0.1)
}

func (s *coltransformSuite) Test_RowMax() {
	a := gframe.Float64Col("a", []float64{1.0, 5.0, 3.0})
	b := gframe.Float64Col("b", []float64{4.0, 2.0, 3.0})
	null := gframe.Must(
		gframe.Float64ColNullable(
			"n", []float64{0, 0, 0}, []bool{false, false, false},
		),
	)

	// nominal
	res, err := gframe.RowMax("max", a, b)
	s.Require().NoError(err)
	col := res.(*gframe.Float64Column)
	s.InDelta(4.0, col.Data()[0], 1e-9)
	s.InDelta(5.0, col.Data()[1], 1e-9)
	s.InDelta(3.0, col.Data()[2], 1e-9)

	// nil ignored if one value is valid
	res, err = gframe.RowMax("max", a, null)
	s.Require().NoError(err)
	col = res.(*gframe.Float64Column)
	s.False(col.IsNull(0))
	s.InDelta(1.0, col.Data()[0], 1e-9)

	// all nil -> nil
	res, err = gframe.RowMax("max", null, null)
	s.Require().NoError(err)
	s.True(res.(*gframe.Float64Column).IsNull(0))

	// NaN ignored like a null, doesn't wedge the max
	c := gframe.Float64Col("c", []float64{math.NaN(), 100.0, math.NaN()})
	res, err = gframe.RowMax("max", a, b, c)
	s.Require().NoError(err)
	col = res.(*gframe.Float64Column)
	s.InDelta(4.0, col.Data()[0], 1e-9)
	s.InDelta(100.0, col.Data()[1], 1e-9)
	s.InDelta(3.0, col.Data()[2], 1e-9)

	// only NaN -> null, same as all nil
	nanCol := gframe.Float64Col(
		"n", []float64{math.NaN(), math.NaN(), math.NaN()},
	)
	res, err = gframe.RowMax("max", nanCol, nanCol)
	s.Require().NoError(err)
	s.True(res.(*gframe.Float64Column).IsNull(0))

	// mixed float64/float32 columns
	f32 := gframe.Float32Col("f32", []float32{9.0, 1.0, 3.0})
	res, err = gframe.RowMax("max", a, f32)
	s.Require().NoError(err)
	col = res.(*gframe.Float64Column)
	s.InDelta(9.0, col.Data()[0], 1e-6)
	s.InDelta(5.0, col.Data()[1], 1e-6)
	s.InDelta(3.0, col.Data()[2], 1e-6)
}

func (s *coltransformSuite) Test_RowMin() {
	a := gframe.Float64Col("a", []float64{1.0, 5.0, 3.0})
	b := gframe.Float64Col("b", []float64{4.0, 2.0, 6.0})

	res, err := gframe.RowMin("min", a, b)
	s.Require().NoError(err)
	col := res.(*gframe.Float64Column)
	s.InDelta(1.0, col.Data()[0], 1e-9)
	s.InDelta(2.0, col.Data()[1], 1e-9)
	s.InDelta(3.0, col.Data()[2], 1e-9)

	// NaN ignored like a null, doesn't wedge the min
	c := gframe.Float64Col("c", []float64{math.NaN(), -100.0, math.NaN()})
	res, err = gframe.RowMin("min", a, b, c)
	s.Require().NoError(err)
	col = res.(*gframe.Float64Column)
	s.InDelta(1.0, col.Data()[0], 1e-9)
	s.InDelta(-100.0, col.Data()[1], 1e-9)
	s.InDelta(3.0, col.Data()[2], 1e-9)
}

func (s *coltransformSuite) Test_RowMean() {
	a := gframe.Float64Col("a", []float64{10.0, 0.0})
	b := gframe.Float64Col("b", []float64{20.0, 0.0})
	null := gframe.Must(
		gframe.Float64ColNullable(
			"n", []float64{0, 0}, []bool{false, false},
		),
	)

	// nominal
	res, err := gframe.RowMean("mean", a, b)
	s.Require().NoError(err)
	col := res.(*gframe.Float64Column)
	s.InDelta(15.0, col.Data()[0], 1e-9)

	// nil ignored to compute average
	res, err = gframe.RowMean("mean", a, null)
	s.Require().NoError(err)
	col = res.(*gframe.Float64Column)
	s.False(col.IsNull(0))
	s.InDelta(10.0, col.Data()[0], 1e-9)

	res, err = gframe.RowMean("mean", null, null)
	s.Require().NoError(err)
	s.True(res.(*gframe.Float64Column).IsNull(0))

	// NaN ignored to compute average, like a null
	nanCol := gframe.Float64Col("n", []float64{math.NaN(), math.NaN()})
	res, err = gframe.RowMean("mean", a, nanCol)
	s.Require().NoError(err)
	col = res.(*gframe.Float64Column)
	s.False(col.IsNull(0))
	s.InDelta(10.0, col.Data()[0], 1e-9)

	// only NaN -> null, same as all nil
	res, err = gframe.RowMean("mean", nanCol, nanCol)
	s.Require().NoError(err)
	s.True(res.(*gframe.Float64Column).IsNull(0))
}

func (s *coltransformSuite) Test_Cast() {
	ints := gframe.Int64Col("v", []int64{1, 2, 3})
	floats := gframe.Float64Col("v", []float64{1.9, 2.1, 3.7})
	nullable := gframe.Must(
		gframe.Int64ColNullable(
			"v", []int64{0, 2, 0}, []bool{false, true, false},
		),
	)

	// int64 to float64
	res, err := gframe.Cast[float64](ints, "v")
	s.Require().NoError(err)
	s.InDeltaSlice([]float64{1.0, 2.0, 3.0}, res.(*gframe.Float64Column).Data(), 1e-9)

	// float64 to int64
	res, err = gframe.Cast[int64](floats, "v")
	s.Require().NoError(err)
	s.Equal([]int64{1, 2, 3}, res.(*gframe.Int64Column).Data())

	// nil
	res, err = gframe.Cast[float64](nullable, "v")
	s.Require().NoError(err)
	col := res.(*gframe.Float64Column)
	s.True(col.IsNull(0))
	s.False(col.IsNull(1))

	// float32 to float64 and int64
	floats32 := gframe.Float32Col("v", []float32{1.9, 2.1, 3.7})

	res, err = gframe.Cast[float64](floats32, "v")
	s.Require().NoError(err)
	s.InDeltaSlice(
		[]float64{1.9, 2.1, 3.7}, res.(*gframe.Float64Column).Data(), 1e-6,
	)

	res, err = gframe.Cast[int64](floats32, "v")
	s.Require().NoError(err)
	s.Equal([]int64{1, 2, 3}, res.(*gframe.Int64Column).Data())
}

func (s *coltransformSuite) Test_Equal() {
	a := gframe.Int64Col("a", []int64{1, 2, 3})
	b := gframe.Int64Col("b", []int64{1, 0, 3})
	null := gframe.Must(
		gframe.Int64ColNullable(
			"n", []int64{0, 0, 0}, []bool{false, true, true},
		),
	)

	res, err := gframe.Equal(a, b, "eq")
	s.Require().NoError(err)
	col := res.(*gframe.BoolColumn)
	s.True(col.Data()[0])
	s.False(col.Data()[1])
	s.True(col.Data()[2])

	// nil propagation
	res, err = gframe.Equal(a, null, "eq")
	s.Require().NoError(err)
	col = res.(*gframe.BoolColumn)
	s.True(col.IsNull(0))
	s.False(col.IsNull(1))

	// type mismatch
	_, err = gframe.Equal(
		a, gframe.Float64Col("f", []float64{1.0, 2.0, 3.0}), "eq",
	)
	s.Require().Error(err)

	// float32
	fa := gframe.Float32Col("fa", []float32{1, 2, 3})
	fb := gframe.Float32Col("fb", []float32{1, 0, 3})
	res, err = gframe.Equal(fa, fb, "eq")
	s.Require().NoError(err)
	col = res.(*gframe.BoolColumn)
	s.True(col.Data()[0])
	s.False(col.Data()[1])
	s.True(col.Data()[2])
}

func (s *coltransformSuite) Test_Gt() {
	a := gframe.Int64Col("a", []int64{5, 2, 3})
	b := gframe.Int64Col("b", []int64{3, 2, 4})
	null := gframe.Must(
		gframe.Int64ColNullable(
			"n", []int64{0, 0, 0}, []bool{false, true, true},
		),
	)

	res, err := gframe.Gt(a, b, "gt")
	s.Require().NoError(err)
	col := res.(*gframe.BoolColumn)
	s.True(col.Data()[0])
	s.False(col.Data()[1])
	s.False(col.Data()[2])

	// nil propagation
	res, err = gframe.Gt(a, null, "gt")
	s.Require().NoError(err)
	s.True(res.(*gframe.BoolColumn).IsNull(0))
	s.False(res.(*gframe.BoolColumn).IsNull(1))

	// float32
	fa := gframe.Float32Col("fa", []float32{5, 2, 3})
	fb := gframe.Float32Col("fb", []float32{3, 2, 4})
	res, err = gframe.Gt(fa, fb, "gt")
	s.Require().NoError(err)
	col = res.(*gframe.BoolColumn)
	s.True(col.Data()[0])
	s.False(col.Data()[1])
	s.False(col.Data()[2])
}

func (s *coltransformSuite) Test_Lt() {
	a := gframe.Int64Col("a", []int64{5, 2, 3})
	b := gframe.Int64Col("b", []int64{3, 2, 4})
	null := gframe.Must(
		gframe.Int64ColNullable(
			"n", []int64{0, 0, 0}, []bool{false, true, true},
		),
	)

	res, err := gframe.Lt(a, b, "lt")
	s.Require().NoError(err)
	col := res.(*gframe.BoolColumn)
	s.False(col.Data()[0])
	s.False(col.Data()[1])
	s.True(col.Data()[2])

	// nil propagation
	res, err = gframe.Lt(a, null, "lt")
	s.Require().NoError(err)
	s.True(res.(*gframe.BoolColumn).IsNull(0))
	s.False(res.(*gframe.BoolColumn).IsNull(1))

	// float32
	fa := gframe.Float32Col("fa", []float32{5, 2, 3})
	fb := gframe.Float32Col("fb", []float32{3, 2, 4})
	res, err = gframe.Lt(fa, fb, "lt")
	s.Require().NoError(err)
	col = res.(*gframe.BoolColumn)
	s.False(col.Data()[0])
	s.False(col.Data()[1])
	s.True(col.Data()[2])
}

func (s *coltransformSuite) Test_Gte() {
	a := gframe.Int64Col("a", []int64{5, 2, 3})
	b := gframe.Int64Col("b", []int64{3, 2, 4})
	null := gframe.Must(
		gframe.Int64ColNullable(
			"n", []int64{0, 0, 0}, []bool{false, true, true},
		),
	)

	res, err := gframe.Gte(a, b, "gte")
	s.Require().NoError(err)
	col := res.(*gframe.BoolColumn)
	s.True(col.Data()[0])
	s.True(col.Data()[1])
	s.False(col.Data()[2])

	// nil propagation
	res, err = gframe.Gte(a, null, "gte")
	s.Require().NoError(err)
	s.True(res.(*gframe.BoolColumn).IsNull(0))
	s.False(res.(*gframe.BoolColumn).IsNull(1))

	// float32
	fa := gframe.Float32Col("fa", []float32{5, 2, 3})
	fb := gframe.Float32Col("fb", []float32{3, 2, 4})
	res, err = gframe.Gte(fa, fb, "gte")
	s.Require().NoError(err)
	col = res.(*gframe.BoolColumn)
	s.True(col.Data()[0])
	s.True(col.Data()[1])
	s.False(col.Data()[2])
}

func (s *coltransformSuite) Test_Lte() {
	a := gframe.Int64Col("a", []int64{5, 2, 3})
	b := gframe.Int64Col("b", []int64{3, 2, 4})
	null := gframe.Must(
		gframe.Int64ColNullable(
			"n", []int64{0, 0, 0}, []bool{false, true, true},
		),
	)

	res, err := gframe.Lte(a, b, "lte")
	s.Require().NoError(err)
	col := res.(*gframe.BoolColumn)
	s.False(col.Data()[0])
	s.True(col.Data()[1])
	s.True(col.Data()[2])

	// nil propagation
	res, err = gframe.Lte(a, null, "lte")
	s.Require().NoError(err)
	s.True(res.(*gframe.BoolColumn).IsNull(0))
	s.False(res.(*gframe.BoolColumn).IsNull(1))

	// float32
	fa := gframe.Float32Col("fa", []float32{5, 2, 3})
	fb := gframe.Float32Col("fb", []float32{3, 2, 4})
	res, err = gframe.Lte(fa, fb, "lte")
	s.Require().NoError(err)
	col = res.(*gframe.BoolColumn)
	s.False(col.Data()[0])
	s.True(col.Data()[1])
	s.True(col.Data()[2])
}

// Test_ListColumn_UnsupportedEverywhere pins that list columns are rejected
// by every arithmetic/comparison/row-reduction op.
func (s *coltransformSuite) Test_ListColumn_UnsupportedEverywhere() {
	la := gframe.ListInt64Col("a", [][]int64{{1, 2}, {3}})
	lb := gframe.ListInt64Col("b", [][]int64{{4}, {5, 6}})
	n := gframe.Int64Col("n", []int64{1, 2})

	_, err := gframe.Add("sum", la, lb)
	s.Require().Error(err)

	_, err = gframe.Mul("prod", la, lb)
	s.Require().Error(err)

	_, err = gframe.Sub(la, lb, "diff")
	s.Require().Error(err)

	_, err = gframe.Div(la, lb, "quot")
	s.Require().Error(err)

	_, err = gframe.Cast[float64](la, "a")
	s.Require().Error(err)

	_, err = gframe.Equal(la, lb, "eq")
	s.Require().Error(err)

	_, err = gframe.Gt(la, lb, "gt")
	s.Require().Error(err)

	_, err = gframe.Lt(la, lb, "lt")
	s.Require().Error(err)

	_, err = gframe.Gte(la, lb, "gte")
	s.Require().Error(err)

	_, err = gframe.Lte(la, lb, "lte")
	s.Require().Error(err)

	// RowMax, RowMin and RowMean skip unsupported columns without an error.
	// The list column is ignored, so the result only depends on n.
	res, err := gframe.RowMax("max", n, la)
	s.Require().NoError(err)
	s.Equal([]float64{1, 2}, res.(*gframe.Float64Column).Data())

	res, err = gframe.RowMin("min", n, la)
	s.Require().NoError(err)
	s.Equal([]float64{1, 2}, res.(*gframe.Float64Column).Data())

	res, err = gframe.RowMean("mean", n, la)
	s.Require().NoError(err)
	s.Equal([]float64{1, 2}, res.(*gframe.Float64Column).Data())
}

func TestColTransform(t *testing.T) {
	suite.Run(t, &coltransformSuite{})
}
