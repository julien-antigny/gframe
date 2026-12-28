package gframe

import (
	"math"
	"testing"

	"github.com/julien-antigny/gframe/lazy"
	"github.com/stretchr/testify/suite"
)

type lazySuite struct {
	suite.Suite
}

// selectColumns honors ScanSource's nil-means-unrestricted convention:
// nil columns returns df untouched (every column), a non-nil (possibly
// empty) slice narrows to exactly those columns via df.Select.
func selectColumns(df *DataFrame, columns []string) (*DataFrame, error) {
	if columns == nil {
		return df, nil
	}
	return df.Select(columns...)
}

// scanOnlySource implements ScanSource but not LimitedScanSource.
type scanOnlySource struct {
	df         *DataFrame
	scanCalled bool
}

func (s *scanOnlySource) Scan(columns []string) (*DataFrame, error) {
	s.scanCalled = true
	return selectColumns(s.df, columns)
}

// limitedSource implements both ScanSource and LimitedScanSource.
type limitedSource struct {
	df              *DataFrame
	scanCalled      bool
	scanLimitCalled bool
}

func (s *limitedSource) Scan(columns []string) (*DataFrame, error) {
	s.scanCalled = true
	return selectColumns(s.df, columns)
}

func (s *limitedSource) ScanLimit(
	columns []string, limit int,
) (*DataFrame, error) {
	s.scanLimitCalled = true

	sel, err := selectColumns(s.df, columns)
	if err != nil {
		return nil, err
	}
	return sel.Slice(0, limit)
}

// rangeSource implements ScanSource and RangeScanSource.
type rangeSource struct {
	df              *DataFrame
	scanCalled      bool
	scanRangeCalled bool
	gotRanges       map[string]lazy.Range
}

func (s *rangeSource) Scan(columns []string) (*DataFrame, error) {
	s.scanCalled = true
	return selectColumns(s.df, columns)
}

func (s *rangeSource) ScanRange(
	columns []string, ranges map[string]lazy.Range,
) (*DataFrame, error) {
	s.scanRangeCalled = true
	s.gotRanges = ranges
	return selectColumns(s.df, columns)
}

type zeroChunkSource struct {
	df               *DataFrame
	scanCalled       bool
	scanLimitCalled  bool
	scanChunksCalled bool
}

func (s *zeroChunkSource) Scan(columns []string) (*DataFrame, error) {
	s.scanCalled = true
	return selectColumns(s.df, columns)
}

func (s *zeroChunkSource) ScanLimit(
	columns []string, limit int,
) (*DataFrame, error) {
	s.scanLimitCalled = true
	sel, err := selectColumns(s.df, columns)
	if err != nil {
		return nil, err
	}
	return sel.Slice(0, limit)
}

func (s *zeroChunkSource) ScanChunks(
	columns []string, fn func(chunk *DataFrame) error,
) error {
	s.scanChunksCalled = true
	return nil
}

// zeroChunkScanOnlySource is zeroChunkSource without LimitedScanSource, to
// exercise the Scan+Slice(0,0) fallback instead.
type zeroChunkScanOnlySource struct {
	df               *DataFrame
	scanCalled       bool
	scanChunksCalled bool
}

func (s *zeroChunkScanOnlySource) Scan(columns []string) (*DataFrame, error) {
	s.scanCalled = true
	return selectColumns(s.df, columns)
}

func (s *zeroChunkScanOnlySource) ScanChunks(
	columns []string, fn func(chunk *DataFrame) error,
) error {
	s.scanChunksCalled = true
	return nil
}

func (suite *lazySuite) TestCollect() {
	suite.Run("returns an equivalent DataFrame with no operations", func() {
		df, err := New(Int64Col("colA", []int64{1, 2, 3, 4}))
		suite.Require().NoError(err)

		newDf, err := df.Lazy().Collect()
		suite.Require().NoError(err)

		suite.Equal(df, newDf)
	})

	suite.Run("filter", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
			Int64Col("b", []int64{4, 2, 2, 1}),
		)
		suite.Require().NoError(err)

		result, err := df.Lazy().
			Filter(lazy.Col("a").Gt(lazy.Col("b"))).
			Collect()

		suite.Require().NoError(err)
		suite.Equal(2, result.NumRows())
	})

	suite.Run("filter not", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
			Int64Col("b", []int64{4, 2, 2, 1}),
		)
		suite.Require().NoError(err)

		result, err := df.Lazy().
			Filter(lazy.Col("a").Gt(lazy.Col("b")).Not()).
			Collect()

		suite.Require().NoError(err)
		suite.Equal(2, result.NumRows())
	})

	suite.Run("filter and", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
			Int64Col("b", []int64{4, 2, 2, 1}),
		)
		suite.Require().NoError(err)

		result, err := df.Lazy().
			Filter(lazy.Col("a").Gt(1).And(lazy.Col("b").Gt(1))).
			Collect()

		suite.Require().NoError(err)

		suite.Equal(2, result.NumRows())
	})

	suite.Run("filter or", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
			Int64Col("b", []int64{4, 2, 2, 1}),
		)
		suite.Require().NoError(err)

		result, err := df.Lazy().
			Filter(lazy.Col("a").Gt(3).Or(lazy.Col("b").Gt(3))).
			Collect()

		suite.Require().NoError(err)
		suite.Equal(2, result.NumRows())
	})

	suite.Run("filter neg", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
		)
		suite.Require().NoError(err)

		result, err := df.Lazy().
			Filter(lazy.Col("a").Neg().Gt(-3)).
			Collect()

		suite.Require().NoError(err)
		// -a > -3  <=>  a < 3  -> lines 0,1
		suite.Equal(2, result.NumRows())
	})

	suite.Run("select", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
			Int64Col("b", []int64{10, 20, 30, 40}),
			Int64Col("c", []int64{100, 200, 300, 400}),
		)
		suite.Require().NoError(err)

		res, err := df.Lazy().
			Select("b", "a").
			Collect()
		suite.Require().NoError(err)

		suite.Equal([]string{"b", "a"}, res.Columns())
		suite.Equal(
			[]int64{10, 20, 30, 40},
			Must(res.Column("b")).(*Int64Column).Data(),
		)
		suite.Equal(
			[]int64{1, 2, 3, 4},
			Must(res.Column("a")).(*Int64Column).Data(),
		)
	})

	suite.Run("select with filter", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
			Int64Col("b", []int64{10, 20, 30, 40}),
			Int64Col("c", []int64{100, 200, 300, 400}),
		)
		suite.Require().NoError(err)

		res, err := df.Lazy().
			Filter(lazy.Col("a").Gt(2)).
			Select("a", "b").
			Collect()
		suite.Require().NoError(err)

		suite.Equal([]string{"a", "b"}, res.Columns())
		suite.Equal(
			[]int64{3, 4},
			Must(res.Column("a")).(*Int64Column).Data(),
		)
		suite.Equal(
			[]int64{30, 40},
			Must(res.Column("b")).(*Int64Column).Data(),
		)
	})

	suite.Run("select unknown column errors", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
		)
		suite.Require().NoError(err)

		_, err = df.Lazy().
			Select("c").
			Collect()
		suite.Require().Error(err)
	})

	suite.Run("always-false filter skips read via LimitedScanSource", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3}),
			Int64Col("b", []int64{4, 5, 6}),
		)
		suite.Require().NoError(err)

		src := &limitedSource{df: df}

		result, err := NewLazyFrame(src).
			Filter(lazy.Lit(false)).
			Select("a", "b").
			Collect()

		suite.Require().NoError(err)
		suite.Equal(0, result.NumRows())
		suite.ElementsMatch([]string{"a", "b"}, result.Columns())
		suite.True(src.scanLimitCalled)
		suite.False(src.scanCalled)
	})

	suite.Run("always-false filter falls back without LimitedScanSource", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3}),
			Int64Col("b", []int64{4, 5, 6}),
		)
		suite.Require().NoError(err)

		src := &scanOnlySource{df: df}

		result, err := NewLazyFrame(src).
			Filter(lazy.Lit(false)).
			Select("a", "b").
			Collect()

		suite.Require().NoError(err)
		suite.Equal(0, result.NumRows())
		suite.ElementsMatch([]string{"a", "b"}, result.Columns())
		suite.True(src.scanCalled)
	})

	suite.Run("contradiction folds to empty and skips read", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3}),
		)
		suite.Require().NoError(err)

		src := &limitedSource{df: df}

		result, err := NewLazyFrame(src).
			Filter(lazy.Col("a").Gt(10).And(lazy.Col("a").Lt(5))).
			Select("a").
			Collect()

		suite.Require().NoError(err)
		suite.Equal(0, result.NumRows())
		suite.Equal([]string{"a"}, result.Columns())
		suite.True(src.scanLimitCalled)
		suite.False(src.scanCalled)
	})

	suite.Run("filter on scan uses RangeScanSource", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
		)
		suite.Require().NoError(err)

		src := &rangeSource{df: df}

		result, err := NewLazyFrame(src).
			Filter(lazy.Col("a").Gt(2)).
			Collect()

		suite.Require().NoError(err)
		suite.True(src.scanRangeCalled)
		suite.False(src.scanCalled)
		suite.Equal(
			map[string]lazy.Range{"a": {Low: 2, LowIncl: false}},
			src.gotRanges,
		)
		suite.Equal(
			[]int64{3, 4},
			Must(result.Column("a")).(*Int64Column).Data(),
		)
	})

	suite.Run("filter on scan falls back without RangeScanSource", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
		)
		suite.Require().NoError(err)

		src := &scanOnlySource{df: df}

		result, err := NewLazyFrame(src).
			Filter(lazy.Col("a").Gt(2)).
			Collect()

		suite.Require().NoError(err)
		suite.True(src.scanCalled)
		suite.Equal(
			[]int64{3, 4},
			Must(result.Column("a")).(*Int64Column).Data(),
		)
	})

	suite.Run("filter only, no select, returns all columns", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
			Int64Col("b", []int64{10, 20, 30, 40}),
			Int64Col("c", []int64{100, 200, 300, 400}),
		)
		suite.Require().NoError(err)

		src := &scanOnlySource{df: df}

		result, err := NewLazyFrame(src).
			Filter(lazy.Col("a").Gt(2)).
			Collect()

		suite.Require().NoError(err)
		suite.ElementsMatch([]string{"a", "b", "c"}, result.Columns())
		suite.Equal(
			[]int64{3, 4}, Must(result.Column("a")).(*Int64Column).Data(),
		)
	})

	suite.Run("no filter, no select, returns all columns", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3}),
			Int64Col("b", []int64{4, 5, 6}),
		)
		suite.Require().NoError(err)

		src := &scanOnlySource{df: df}

		result, err := NewLazyFrame(src).Collect()

		suite.Require().NoError(err)
		suite.ElementsMatch([]string{"a", "b"}, result.Columns())
	})

	suite.Run("select with no columns returns zero columns", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3}),
		)
		suite.Require().NoError(err)

		src := &scanOnlySource{df: df}

		result, err := NewLazyFrame(src).
			Select().
			Collect()

		suite.Require().NoError(err)
		suite.Empty(result.Columns())
	})

	suite.Run("filter after select still pushes through to scan", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3, 4}),
			Int64Col("b", []int64{10, 20, 30, 40}),
		)
		suite.Require().NoError(err)

		src := &rangeSource{df: df}

		result, err := NewLazyFrame(src).
			Select("a").
			Filter(lazy.Col("a").Gt(2)).
			Collect()

		suite.Require().NoError(err)
		suite.True(src.scanRangeCalled)
		suite.Equal(
			[]int64{3, 4}, Must(result.Column("a")).(*Int64Column).Data(),
		)
	})

	suite.Run("group by zero chunks returns schema-correct empty result", func() {
		df, err := New(
			Int64Col("k", []int64{1, 2, 3}),
			Float64Col("v", []float64{1, 2, 3}),
		)
		suite.Require().NoError(err)

		src := &zeroChunkSource{df: df}

		result, err := NewLazyFrame(src).
			GroupBy("k").
			Agg(SumAgg("v", "sum"), CountAgg("n")).
			Collect()

		suite.Require().NoError(err)
		suite.True(src.scanLimitCalled)
		suite.Equal(0, result.NumRows())
		suite.ElementsMatch([]string{"k", "sum", "n"}, result.Columns())
	})

	suite.Run("group by zero chunks falls back without LimitedScanSource", func() {
		df, err := New(
			Int64Col("k", []int64{1, 2, 3}),
			Float64Col("v", []float64{1, 2, 3}),
		)
		suite.Require().NoError(err)

		src := &zeroChunkScanOnlySource{df: df}

		result, err := NewLazyFrame(src).
			GroupBy("k").
			Agg(SumAgg("v", "sum")).
			Collect()

		suite.Require().NoError(err)
		suite.True(src.scanCalled)
		suite.Equal(0, result.NumRows())
		suite.ElementsMatch([]string{"k", "sum"}, result.Columns())
	})

	suite.Run("group by zero chunks with filter between scan and group by", func() {
		df, err := New(
			Int64Col("k", []int64{1, 2, 3}),
			Float64Col("v", []float64{1, 2, 3}),
		)
		suite.Require().NoError(err)

		src := &zeroChunkSource{df: df}

		result, err := NewLazyFrame(src).
			Filter(lazy.Col("v").Gt(0.0)).
			GroupBy("k").
			Agg(SumAgg("v", "sum")).
			Collect()

		suite.Require().NoError(err)
		suite.Equal(0, result.NumRows())
		suite.ElementsMatch([]string{"k", "sum"}, result.Columns())
	})

	suite.Run("filter arithmetic sub-expression", func() {
		df := Must(New(
			Int64Col("a", []int64{1, 2, 3, 4}),
			Int64Col("b", []int64{1, 1, 1, 1}),
		))

		result, err := df.Lazy().
			Filter(lazy.Col("a").Add(lazy.Col("b")).Gt(4)).
			Collect()
		suite.Require().NoError(err)
		suite.Equal(1, result.NumRows())
	})

	suite.Run("filter arithmetic identity fold still correct", func() {
		df := Must(New(Int64Col("a", []int64{1, 2, 3, 4})))

		result, err := df.Lazy().
			Filter(lazy.Col("a").Add(0).Gt(2)).
			Collect()
		suite.Require().NoError(err)
		suite.Equal(
			[]int64{3, 4}, Must(result.Column("a")).(*Int64Column).Data(),
		)
	})
}

func (suite *lazySuite) TestCollectChunks() {
	suite.Run("zero chunks recovers schema via LimitedScanSource", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3}),
			Int64Col("b", []int64{4, 5, 6}),
		)
		suite.Require().NoError(err)

		src := &zeroChunkSource{df: df}

		var calls int
		var got *DataFrame
		err = NewLazyFrame(src).
			Select("a", "b").
			CollectChunks(func(chunk *DataFrame) error {
				calls++
				got = chunk
				return nil
			})

		suite.Require().NoError(err)
		suite.True(src.scanChunksCalled)
		suite.True(src.scanLimitCalled)
		suite.False(src.scanCalled)
		suite.Equal(1, calls)
		suite.Equal(0, got.NumRows())
		suite.Equal([]string{"a", "b"}, got.Columns())
	})

	suite.Run("zero chunks falls back without LimitedScanSource", func() {
		df, err := New(
			Int64Col("a", []int64{1, 2, 3}),
		)
		suite.Require().NoError(err)

		src := &zeroChunkScanOnlySource{df: df}

		var calls int
		var got *DataFrame
		err = NewLazyFrame(src).
			CollectChunks(func(chunk *DataFrame) error {
				calls++
				got = chunk
				return nil
			})

		suite.Require().NoError(err)
		suite.True(src.scanCalled)
		suite.Equal(1, calls)
		suite.Equal(0, got.NumRows())
		suite.Equal([]string{"a"}, got.Columns())
	})
}

func (suite *lazySuite) TestEvalExprArithmetic() {
	suite.Run("int64 add sub mul, no nulls", func() {
		df := Must(New(
			Int64Col("a", []int64{10, 20, 30}),
			Int64Col("b", []int64{1, 2, 3}),
		))

		add, err := evalExpr(lazy.Col("a").Add(lazy.Col("b")), df)
		suite.Require().NoError(err)
		suite.Equal(Int64, add.Type())
		suite.Equal([]int64{11, 22, 33}, add.(*Int64Column).Data())

		sub, err := evalExpr(lazy.Col("a").Sub(lazy.Col("b")), df)
		suite.Require().NoError(err)
		suite.Equal([]int64{9, 18, 27}, sub.(*Int64Column).Data())

		mul, err := evalExpr(lazy.Col("a").Mul(lazy.Col("b")), df)
		suite.Require().NoError(err)
		suite.Equal([]int64{10, 40, 90}, mul.(*Int64Column).Data())
	})

	suite.Run("int64 div promotes to float64", func() {
		df := Must(New(
			Int64Col("a", []int64{7, 8}),
			Int64Col("b", []int64{2, 4}),
		))

		result, err := evalExpr(lazy.Col("a").Div(lazy.Col("b")), df)
		suite.Require().NoError(err)

		suite.Equal(Float64, result.Type())
		suite.Equal([]float64{3.5, 2}, result.(*Float64Column).Data())
	})

	suite.Run("int64 div by zero produces inf instead of panicking", func() {
		df := Must(New(
			Int64Col("a", []int64{5, -5, 0}),
			Int64Col("b", []int64{0, 0, 0}),
		))

		result, err := evalExpr(lazy.Col("a").Div(lazy.Col("b")), df)
		suite.Require().NoError(err)

		data := result.(*Float64Column).Data()
		suite.True(math.IsInf(data[0], 1))
		suite.True(math.IsInf(data[1], -1))
		suite.True(math.IsNaN(data[2]))
	})

	suite.Run("float64 add sub mul div, no nulls", func() {
		df := Must(New(
			Float64Col("a", []float64{10, 20}),
			Float64Col("b", []float64{4, 5}),
		))

		add, err := evalExpr(lazy.Col("a").Add(lazy.Col("b")), df)
		suite.Require().NoError(err)
		suite.Equal([]float64{14, 25}, add.(*Float64Column).Data())

		div, err := evalExpr(lazy.Col("a").Div(lazy.Col("b")), df)
		suite.Require().NoError(err)
		suite.Equal([]float64{2.5, 4}, div.(*Float64Column).Data())
	})

	suite.Run("int64 add null propagates, not zero", func() {
		a := Must(Int64ColNullable(
			"a", []int64{1, 2, 3}, []bool{true, false, true},
		))
		b := Int64Col("b", []int64{100, 100, 100})
		df := Must(New(a, b))

		result, err := evalExpr(lazy.Col("a").Add(lazy.Col("b")), df)
		suite.Require().NoError(err)

		ic := result.(*Int64Column)
		suite.False(ic.IsNull(0))
		suite.True(ic.IsNull(1))
		suite.False(ic.IsNull(2))
		suite.Equal([]int64{101, 103}, []int64{ic.Data()[0], ic.Data()[2]})
	})

	suite.Run("float64 mul null propagates", func() {
		a := Float64Col("a", []float64{2, 3, 4})
		b := Must(Float64ColNullable(
			"b", []float64{5, 5, 5}, []bool{true, true, false},
		))
		df := Must(New(a, b))

		result, err := evalExpr(lazy.Col("a").Mul(lazy.Col("b")), df)
		suite.Require().NoError(err)

		fc := result.(*Float64Column)
		suite.Equal(10.0, fc.Data()[0])
		suite.Equal(15.0, fc.Data()[1])
		suite.True(fc.IsNull(2))
	})

	suite.Run("type mismatch still errors", func() {
		df := Must(New(
			Int64Col("a", []int64{1, 2}),
			Float64Col("b", []float64{1, 2}),
		))

		_, err := evalExpr(lazy.Col("a").Add(lazy.Col("b")), df)
		suite.Require().Error(err)
	})

	suite.Run("unsupported column type errors", func() {
		df := Must(New(
			StringCol("a", []string{"x", "y"}),
			StringCol("b", []string{"p", "q"}),
		))

		_, err := evalExpr(lazy.Col("a").Add(lazy.Col("b")), df)
		suite.Require().Error(err)
	})

	suite.Run("float32 add sub mul div, no nulls", func() {
		df := Must(New(
			Float32Col("a", []float32{10, 20}),
			Float32Col("b", []float32{4, 5}),
		))

		add, err := evalExpr(lazy.Col("a").Add(lazy.Col("b")), df)
		suite.Require().NoError(err)
		suite.Equal(Float32, add.Type())
		suite.Equal([]float32{14, 25}, add.(*Float32Column).Data())

		sub, err := evalExpr(lazy.Col("a").Sub(lazy.Col("b")), df)
		suite.Require().NoError(err)
		suite.Equal([]float32{6, 15}, sub.(*Float32Column).Data())

		mul, err := evalExpr(lazy.Col("a").Mul(lazy.Col("b")), df)
		suite.Require().NoError(err)
		suite.Equal([]float32{40, 100}, mul.(*Float32Column).Data())

		div, err := evalExpr(lazy.Col("a").Div(lazy.Col("b")), df)
		suite.Require().NoError(err)
		suite.Equal([]float32{2.5, 4}, div.(*Float32Column).Data())
	})

	suite.Run("float32 mul null propagates", func() {
		a := Float32Col("a", []float32{2, 3, 4})
		b := Must(Float32ColNullable(
			"b", []float32{5, 5, 5}, []bool{true, true, false},
		))
		df := Must(New(a, b))

		result, err := evalExpr(lazy.Col("a").Mul(lazy.Col("b")), df)
		suite.Require().NoError(err)

		fc := result.(*Float32Column)
		suite.InEpsilon(float32(10), fc.Data()[0], 0.1)
		suite.InEpsilon(float32(15), fc.Data()[1], 0.1)
		suite.True(fc.IsNull(2))
	})

	suite.Run("float32 compare", func() {
		df := Must(New(
			Float32Col("a", []float32{1, 2, 3}),
			Float32Col("b", []float32{2, 2, 2}),
		))

		result, err := evalExpr(lazy.Col("a").Gt(lazy.Col("b")), df)
		suite.Require().NoError(err)

		bc := result.(*BoolColumn)
		suite.Equal([]bool{false, false, true}, bc.Data())
	})

	suite.Run("float32 neg", func() {
		df := Must(New(
			Float32Col("a", []float32{1, -2}),
		))

		result, err := evalExpr(lazy.Col("a").Neg(), df)
		suite.Require().NoError(err)
		suite.Equal([]float32{-1, 2}, result.(*Float32Column).Data())
	})

	suite.Run("list column binary op not supported", func() {
		df := Must(New(
			ListInt64Col("a", [][]int64{{1}, {2}}),
			ListInt64Col("b", [][]int64{{3}, {4}}),
		))

		_, err := evalExpr(lazy.Col("a").Add(lazy.Col("b")), df)
		suite.Require().Error(err)
	})

	suite.Run("list column neg not supported", func() {
		df := Must(New(
			ListInt64Col("a", [][]int64{{1}, {2}}),
		))

		_, err := evalExpr(lazy.Col("a").Neg(), df)
		suite.Require().Error(err)
	})
}

func (suite *lazySuite) TestLimit() {
	df := Must(New(Int64Col("v", []int64{1, 2, 3, 4})))

	suite.Run("keeps the first n rows", func() {
		got, err := df.Lazy().Limit(2).Collect()
		suite.Require().NoError(err)

		want := Must(New(Int64Col("v", []int64{1, 2})))
		suite.True(want.Equal(got), "got:\n%v", got)
	})

	suite.Run("keeps every row if n is larger", func() {
		got, err := df.Lazy().Limit(10).Collect()
		suite.Require().NoError(err)
		suite.True(df.Equal(got), "got:\n%v", got)
	})

	suite.Run("applies after the filter", func() {
		got, err := df.
			Lazy().
			Filter(lazy.Col("v").Gt(lazy.Lit(int64(1)))).
			Limit(2).
			Collect()
		suite.Require().NoError(err)

		want := Must(New(Int64Col("v", []int64{2, 3})))
		suite.True(want.Equal(got), "got:\n%v", got)
	})

	suite.Run("reads only n rows from a limited source", func() {
		src := &limitedSource{df: df}

		got, err := NewLazyFrame(src).Limit(0).Collect()
		suite.Require().NoError(err)

		suite.True(src.scanLimitCalled)
		suite.False(src.scanCalled)
		suite.Equal(0, got.NumRows())
		suite.Equal([]string{"v"}, got.Columns())
	})

	suite.Run("rejects a negative limit", func() {
		_, err := df.Lazy().Limit(-1).Collect()
		suite.Require().EqualError(err, "lazy: negative limit -1")
	})
}

func TestLazy(t *testing.T) {
	suite.Run(t, &lazySuite{})
}
