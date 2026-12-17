package gframe_test

import (
	"math"
	"testing"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type reductSuite struct {
	suite.Suite
}

func (suite *reductSuite) TestMax() {
	{ // int64
		col := gframe.Int64Col("colA", []int64{1, 2})

		value, err := gframe.Max[int64](col)
		suite.Require().NoError(err)
		suite.Equal(int64(2), value)
	}
	{ // float64
		col := gframe.Float64Col("col", []float64{10, 25.4})

		value, err := gframe.Max[float64](col)
		suite.Require().NoError(err)
		suite.InEpsilon(25.4, value, 0.1)
	}
	{ // empty column
		value, err := gframe.Max[int64](gframe.Int64Col("col", []int64{}))
		suite.Require().Error(err)
		suite.Equal(int64(0), value)
	}
	{ // NaN ignored, doesn't wedge max
		col := gframe.Float64Col(
			"col", []float64{math.NaN(), 10, 25.4, math.NaN()},
		)

		value, err := gframe.Max[float64](col)
		suite.Require().NoError(err)
		suite.InEpsilon(25.4, value, 0.1)
	}
	{ // only NaN -> no non-null value found
		col := gframe.Float64Col("col", []float64{math.NaN(), math.NaN()})

		value, err := gframe.Max[float64](col)
		suite.Require().Error(err)
		suite.Equal(0.0, value)
	}
	{ // float32
		col := gframe.Float32Col("col", []float32{10, 25.4})

		value, err := gframe.Max[float32](col)
		suite.Require().NoError(err)
		suite.InEpsilon(float32(25.4), value, 0.1)
	}
	{ // list column, unsupported
		col := gframe.ListInt64Col("col", [][]int64{{1, 2}, {3}})

		value, err := gframe.Max[int64](col)
		suite.Require().Error(err)
		suite.Equal(int64(0), value)
	}
}

func (suite *reductSuite) TestMin() {
	{ // int64
		col := gframe.Int64Col("col", []int64{1, 2})

		value, err := gframe.Min[int64](col)
		suite.Require().NoError(err)
		suite.Equal(int64(1), value)
	}
	{ // float64
		col := gframe.Float64Col("col", []float64{10, 25.4})

		value, err := gframe.Min[float64](col)
		suite.Require().NoError(err)
		suite.InEpsilon(10.0, value, 0.1)
	}
	{ // empty column
		value, err := gframe.Min[int64](gframe.Int64Col("col", []int64{}))
		suite.Require().Error(err)
		suite.Equal(int64(0), value)
	}
	{ // NaN ignored, doesn't wedge min
		col := gframe.Float64Col(
			"col", []float64{math.NaN(), 10, 1.0, math.NaN()},
		)

		value, err := gframe.Min[float64](col)
		suite.Require().NoError(err)
		suite.InEpsilon(1.0, value, 0.1)
	}
	{ // only NaN -> no non-null value found
		col := gframe.Float64Col("col", []float64{math.NaN(), math.NaN()})

		value, err := gframe.Min[float64](col)
		suite.Require().Error(err)
		suite.InDelta(0.0, value, 0.1)
	}
	{ // float32
		col := gframe.Float32Col("col", []float32{10, 1.5})

		value, err := gframe.Min[float32](col)
		suite.Require().NoError(err)
		suite.InEpsilon(float32(1.5), value, 0.1)
	}
	{ // list column, unsupported
		col := gframe.ListInt64Col("col", [][]int64{{1, 2}, {3}})

		value, err := gframe.Min[int64](col)
		suite.Require().Error(err)
		suite.Equal(int64(0), value)
	}
	{ // float32
		col := gframe.Float32Col("col", []float32{10, 1.5})

		value, err := gframe.Min[float32](col)
		suite.Require().NoError(err)
		suite.InEpsilon(float32(1.5), value, 0.1)
	}
}

func (suite *reductSuite) TestSum() {
	{ // int64
		col := gframe.Int64Col("col", []int64{1, 2})

		value, err := gframe.Sum[int64](col)
		suite.Require().NoError(err)
		suite.Equal(int64(3), value)
	}
	{ // float64
		col := gframe.Float64Col("col", []float64{1, 2.5})

		value, err := gframe.Sum[float64](col)
		suite.Require().NoError(err)
		suite.InEpsilon(3.5, value, 0.1)
	}
	{ // type incompatible
		col := gframe.Float64Col("col", []float64{1, 2.5})

		value, err := gframe.Sum[int64](col)
		suite.Require().Error(err)
		suite.Equal(int64(0), value)
	}
	{ // float32
		col := gframe.Float32Col("col", []float32{1, 2.5})

		value, err := gframe.Sum[float32](col)
		suite.Require().NoError(err)
		suite.InEpsilon(float32(3.5), value, 0.1)
	}
	{ // list column, unsupported
		col := gframe.ListInt64Col("col", [][]int64{{1, 2}, {3}})

		value, err := gframe.Sum[int64](col)
		suite.Require().Error(err)
		suite.Equal(int64(0), value)
	}
}

func (suite *reductSuite) TestMean() {
	{ // int64
		col := gframe.Int64Col("col", []int64{1, 2})

		value, err := gframe.Mean(col)
		suite.Require().NoError(err)
		suite.InEpsilon(1.5, value, 0.1)
	}
	{ // float64
		col := gframe.Float64Col("col", []float64{1, 2})

		value, err := gframe.Mean(col)
		suite.Require().NoError(err)
		suite.InEpsilon(1.5, value, 0.1)
	}
	{ // unsupported column
		col := gframe.StringCol("col", []string{"foo"})

		value, err := gframe.Mean(col)
		suite.Require().Error(err)
		suite.Equal(0.0, value)
	}
	{ // float32
		col := gframe.Float32Col("col", []float32{1, 2})

		value, err := gframe.Mean(col)
		suite.Require().NoError(err)
		suite.InEpsilon(1.5, value, 0.1)
	}
	{ // list column, unsupported
		col := gframe.ListInt64Col("col", [][]int64{{1, 2}, {3}})

		value, err := gframe.Mean(col)
		suite.Require().Error(err)
		suite.InDelta(0.0, value, 0.1)
	}
}

func TestReduct(t *testing.T) {
	suite.Run(t, &reductSuite{})
}
