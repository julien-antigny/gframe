package gframe_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type applySuite struct {
	suite.Suite
}

func (s *applySuite) Test_ConcatStr() {
	first := gframe.StringCol("first", []string{"john", "jane", "bob"})
	last := gframe.StringCol("last", []string{"doe", "smith", "jones"})
	null := gframe.Must(
		gframe.StringColNullable(
			"n", []string{"", "x", ""}, []bool{false, true, false},
		),
	)

	// nominal with separator
	res, err := gframe.ConcatStr("full", " ", first, last)
	s.Require().NoError(err)
	s.Equal(
		[]string{"john doe", "jane smith", "bob jones"},
		res.(*gframe.StringColumn).Data(),
	)

	// without separator
	res, err = gframe.ConcatStr("full", "", first, last)
	s.Require().NoError(err)
	s.Equal(
		[]string{"johndoe", "janesmith", "bobjones"},
		res.(*gframe.StringColumn).Data(),
	)

	// nil propagation
	res, err = gframe.ConcatStr("full", " ", first, null)
	s.Require().NoError(err)
	col := res.(*gframe.StringColumn)
	s.True(col.IsNull(0))
	s.False(col.IsNull(1))
	s.Equal("jane x", col.Data()[1])

	_, err = gframe.ConcatStr(
		"full", " ", first,
		gframe.Int64Col("n", []int64{1, 2, 3}),
	)
	s.Error(err)

	_, err = gframe.ConcatStr("full", " ", first)
	s.Error(err)
}

func (s *applySuite) Test_Apply() {
	col := gframe.StringCol("v", []string{"1", "2", "3"})
	null := gframe.Must(
		gframe.StringColNullable(
			"v", []string{"1", "", "3"}, []bool{true, false, true},
		),
	)

	// string to int64
	res, err := gframe.Apply(col, "n", func(s string) (int64, error) {
		v, err := strconv.ParseInt(s, 10, 64)
		return v, err
	})
	s.Require().NoError(err)
	s.Equal([]int64{1, 2, 3}, res.(*gframe.Int64Column).Data())

	// string to string
	res, err = gframe.Apply(col, "upper", func(s string) (string, error) {
		return strings.ToUpper(s), nil
	})
	s.Require().NoError(err)
	s.Equal([]string{"1", "2", "3"}, res.(*gframe.StringColumn).Data())

	// nil skipped to null
	res, err = gframe.Apply(null, "n", func(s string) (int64, error) {
		return strconv.ParseInt(s, 10, 64)
	})
	s.Require().NoError(err)
	col2 := res.(*gframe.Int64Column)
	s.False(col2.IsNull(0))
	s.True(col2.IsNull(1))
	s.False(col2.IsNull(2))

	// f returns a error and Apply failed
	_, err = gframe.Apply(col, "n", func(s string) (int64, error) {
		return 0, fmt.Errorf("intentional error")
	})
	s.Error(err)
}

func (s *applySuite) Test_ApplyOr() {
	col := gframe.StringCol("v", []string{"1", "bad", "3"})
	null := gframe.Must(gframe.StringColNullable(
		"v", []string{"1", "", "3"},
		[]bool{true, false, true}),
	)

	parse := func(v string) (int64, error) {
		return strconv.ParseInt(v, 10, 64)
	}

	// error with value default and line valided
	res, err := gframe.ApplyOr(col, "n", -1, parse)
	s.Require().NoError(err)
	c := res.(*gframe.Int64Column)
	s.False(c.IsNull(0))
	s.False(c.IsNull(1))
	s.Equal(int64(1), c.Data()[0])
	s.Equal(int64(-1), c.Data()[1])
	s.Equal(int64(3), c.Data()[2])

	// nil in input and nil in ouput
	res, err = gframe.ApplyOr(null, "n", -1, parse)
	s.Require().NoError(err)
	s.True(res.(*gframe.Int64Column).IsNull(1))
}

func (s *applySuite) Test_ApplyOrNull() {
	col := gframe.StringCol("v", []string{"1", "bad", "3"})
	null := gframe.Must(
		gframe.StringColNullable(
			"v", []string{"1", "", "3"}, []bool{true, false, true},
		),
	)

	parse := func(v string) (int64, error) {
		return strconv.ParseInt(v, 10, 64)
	}

	// error and nil output
	res, err := gframe.ApplyOrNull(col, "n", parse)
	s.Require().NoError(err)
	c := res.(*gframe.Int64Column)
	s.False(c.IsNull(0))
	s.True(c.IsNull(1))
	s.False(c.IsNull(2))
	s.Equal(int64(1), c.Data()[0])
	s.Equal(int64(3), c.Data()[2])

	// nil in input → nil in output
	res, err = gframe.ApplyOrNull(null, "n", parse)
	s.Require().NoError(err)
	s.True(res.(*gframe.Int64Column).IsNull(1))
}

func (s *applySuite) Test_Apply2() {
	amounts := gframe.Float64Col("amount", []float64{10.0, 20.0, 30.0})
	rates := gframe.Float64Col("rate", []float64{0.1, 0.2, 0.3})
	nullRates := gframe.Must(
		gframe.Float64ColNullable(
			"rate", []float64{0.1, 0.0, 0.3}, []bool{true, false, true},
		),
	)

	// nominal
	res, err := gframe.Apply2(
		amounts, rates, "tax",
		func(a, r float64) (float64, error) {
			return a * r, nil
		},
	)
	s.Require().NoError(err)
	c := res.(*gframe.Float64Column)
	s.InDelta(1.0, c.Data()[0], 1e-9)
	s.InDelta(4.0, c.Data()[1], 1e-9)
	s.InDelta(9.0, c.Data()[2], 1e-9)

	// nil propagation
	res, err = gframe.Apply2(
		amounts, nullRates, "tax",
		func(a, r float64) (float64, error) {
			return a * r, nil
		},
	)
	s.Require().NoError(err)
	s.False(res.(*gframe.Float64Column).IsNull(0))
	s.True(res.(*gframe.Float64Column).IsNull(1))
	s.False(res.(*gframe.Float64Column).IsNull(2))

	// error -> fail
	_, err = gframe.Apply2(
		amounts, rates, "tax",
		func(a, r float64) (float64, error) {
			return 0, fmt.Errorf("fail")
		},
	)
	s.Error(err)

	// different lengths -> error
	short := gframe.Float64Col("x", []float64{1.0})
	_, err = gframe.Apply2(
		amounts, short, "tax",
		func(a, r float64) (float64, error) {
			return a * r, nil
		},
	)
	s.Error(err)
}

func (s *applySuite) Test_Apply2Or() {
	a := gframe.Float64Col("a", []float64{10.0, 0.0, 30.0})
	b := gframe.Float64Col("b", []float64{2.0, 0.0, 3.0})

	div := func(x, y float64) (float64, error) {
		if y == 0 {
			return 0, fmt.Errorf("div by zero")
		}
		return x / y, nil
	}

	// error -> dafault value and line valided
	res, err := gframe.Apply2Or(a, b, "ratio", -1, div)
	s.Require().NoError(err)
	c := res.(*gframe.Float64Column)
	s.False(c.IsNull(1))
	s.InDelta(-1.0, c.Data()[1], 1e-9)
	s.InDelta(5.0, c.Data()[0], 1e-9)
	s.InDelta(10.0, c.Data()[2], 1e-9)
}

func (s *applySuite) Test_Apply2OrNull() {
	a := gframe.Float64Col("a", []float64{10.0, 0.0, 30.0})
	b := gframe.Float64Col("b", []float64{2.0, 0.0, 3.0})

	div := func(x, y float64) (float64, error) {
		if y == 0 {
			return 0, fmt.Errorf("div by zero")
		}
		return x / y, nil
	}

	// error -> nil
	res, err := gframe.Apply2OrNull(a, b, "ratio", div)
	s.Require().NoError(err)
	c := res.(*gframe.Float64Column)
	s.False(c.IsNull(0))
	s.True(c.IsNull(1))
	s.False(c.IsNull(2))
}

func TestApply(t *testing.T) {
	suite.Run(t, &applySuite{})
}
