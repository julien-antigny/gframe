package gframe

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type groupbySuite struct {
	suite.Suite
}

func (s *groupbySuite) mustDF(cols ...Column) *DataFrame {
	df, err := New(cols...)
	s.Require().NoError(err)
	return df
}

func (s *groupbySuite) strings(df *DataFrame, col string) []string {
	return Must(df.GetColumn(col)).(*StringColumn).Data()
}

func (s *groupbySuite) float64s(df *DataFrame, col string) []float64 {
	return Must(df.GetColumn(col)).(*Float64Column).Data()
}

func (s *groupbySuite) float32s(df *DataFrame, col string) []float32 {
	return Must(df.GetColumn(col)).(*Float32Column).Data()
}

func (s *groupbySuite) int64s(df *DataFrame, col string) []int64 {
	return Must(df.GetColumn(col)).(*Int64Column).Data()
}

func (s *groupbySuite) dates(df *DataFrame, col string) []time.Time {
	return Must(df.GetColumn(col)).(*DateColumn).Data()
}

func (s *groupbySuite) TestGroupByAgg() {
	s.Run("count agg", func() {
		df := s.mustDF(
			Must(
				StringColNullable(
					"kind",
					[]string{"a", "b", "a", "a", "b", ""},
					[]bool{true, true, true, true, true, false},
				),
			),
		)

		res, err := df.GroupBy("kind").Agg(CountAgg("n"))
		s.Require().NoError(err)
		s.Equal(3, res.NumRows())

		// insertion order: "a" first, then "b"
		s.Equal([]string{"a", "b", ""}, s.strings(res, "kind"))
		s.Equal([]float64{3, 2, 1}, s.float64s(res, "n"))
	})

	s.Run("sum agg", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "b", "a"}),
			Must(
				Float64ColNullable("float",
					[]float64{1.0, 1.0, 4.0}, // skip null
					[]bool{true, false, true},
				),
			),
			Int64Col("int", []int64{10, 20, 5}),
			StringCol("string", []string{"foo", "bar", "foo"}),
		)

		s.Run("float with null value", func() {
			res, err := df.GroupBy("cat").Agg(SumAgg("float", "total"))
			s.Require().NoError(err)

			s.Require().Equal(2, res.NumRows())
			s.Equal([]string{"a", "b"}, s.strings(res, "cat"))
			s.InDeltaSlice([]float64{5.0, 0.0}, s.float64s(res, "total"), 1e-9)
		})
		s.Run("int", func() {
			res, err := df.GroupBy("cat").Agg(SumAgg("int", "total"))
			s.Require().NoError(err)
			s.Equal([]int64{15, 20}, s.int64s(res, "total"))
		})
		s.Run("wrong type errors", func() {
			_, err := df.GroupBy("cat").Agg(SumAgg("string", "total"))
			s.Require().Error(err)
		})
		s.Run("list column errors", func() {
			listDf := s.mustDF(
				StringCol("cat", []string{"a", "b"}),
				ListInt64Col("tags", [][]int64{{1, 2}, {3}}),
			)
			_, err := listDf.GroupBy("cat").Agg(SumAgg("tags", "total"))
			s.Require().Error(err)
		})
		s.Run("float32 with null value", func() {
			df := s.mustDF(
				StringCol("cat", []string{"a", "b", "a"}),
				Must(
					Float32ColNullable("v",
						[]float32{1.0, 1.0, 4.0}, // skip null
						[]bool{true, false, true},
					),
				),
			)

			res, err := df.GroupBy("cat").Agg(SumAgg("v", "total"))
			s.Require().NoError(err)
			s.Equal([]string{"a", "b"}, s.strings(res, "cat"))
			s.InDeltaSlice([]float64{5.0, 0.0}, s.float64s(res, "total"), 1e-9)
		})
		s.Run("float32 with null value", func() {
			df := s.mustDF(
				StringCol("cat", []string{"a", "b", "a"}),
				Must(
					Float32ColNullable("v",
						[]float32{1.0, 1.0, 4.0}, // skip null
						[]bool{true, false, true},
					),
				),
			)

			res, err := df.GroupBy("cat").Agg(SumAgg("v", "total"))
			s.Require().NoError(err)
			s.Equal([]string{"a", "b"}, s.strings(res, "cat"))
			s.InDeltaSlice([]float64{5.0, 0.0}, s.float64s(res, "total"), 1e-9)
		})
	})

	s.Run("mean agg", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "b", "b"}),
			Must(
				Float64ColNullable("v",
					[]float64{2.0, 4.0, 1.0, 0},
					[]bool{true, true, true, false},
				),
			),
			Must(
				Float64ColNullable("x",
					[]float64{0, 0, 0, 0},
					[]bool{false, false, false, false},
				),
			),
		)

		s.Run("valid values", func() {
			res, err := df.GroupBy("cat").Agg(MeanAgg("v", "avg"))
			s.Require().NoError(err)
			s.InDeltaSlice([]float64{3.0, 1.0}, s.float64s(res, "avg"), 1e-9)
		})
		s.Run("all null errors", func() {
			_, err := df.GroupBy("cat").Agg(MeanAgg("x", "avg"))
			s.Require().Error(err)
		})
		s.Run("float32 valid values", func() {
			df := s.mustDF(
				StringCol("cat", []string{"a", "a", "b", "b"}),
				Must(
					Float32ColNullable("v",
						[]float32{2.0, 4.0, 1.0, 0},
						[]bool{true, true, true, false},
					),
				),
			)

			res, err := df.GroupBy("cat").Agg(MeanAgg("v", "avg"))
			s.Require().NoError(err)
			s.InDeltaSlice([]float64{3.0, 1.0}, s.float64s(res, "avg"), 1e-9)
		})
		s.Run("list column errors", func() {
			listDf := s.mustDF(
				StringCol("cat", []string{"a", "b"}),
				ListInt64Col("tags", [][]int64{{1, 2}, {3}}),
			)
			_, err := listDf.GroupBy("cat").Agg(MeanAgg("tags", "avg"))
			s.Require().Error(err)
		})
		s.Run("float32 valid values", func() {
			df := s.mustDF(
				StringCol("cat", []string{"a", "a", "b", "b"}),
				Must(
					Float32ColNullable("v",
						[]float32{2.0, 4.0, 1.0, 0},
						[]bool{true, true, true, false},
					),
				),
			)

			res, err := df.GroupBy("cat").Agg(MeanAgg("v", "avg"))
			s.Require().NoError(err)
			s.InDeltaSlice([]float64{3.0, 1.0}, s.float64s(res, "avg"), 1e-9)
		})
	})

	s.Run("min and max agg", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "b", "b"}),
			Float64Col("v", []float64{3.0, 1.0, 5.0, 2.0}),
		)

		res, err := df.GroupBy("cat").Agg(
			MinAgg("v", "min"),
			MaxAgg("v", "max"),
		)
		s.Require().NoError(err)
		s.InDeltaSlice([]float64{1.0, 2.0}, s.float64s(res, "min"), 1e-9)
		s.InDeltaSlice([]float64{3.0, 5.0}, s.float64s(res, "max"), 1e-9)
	})

	s.Run("min and max agg, float32 with null", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "b", "b"}),
			Must(
				Float32ColNullable("v",
					[]float32{3.0, 1.0, 5.0, 2.0},
					[]bool{true, true, false, true},
				),
			),
		)

		res, err := df.GroupBy("cat").Agg(
			MinAgg("v", "min"),
			MaxAgg("v", "max"),
		)
		s.Require().NoError(err)
		s.InDeltaSlice([]float32{1.0, 2.0}, s.float32s(res, "min"), 1e-9)
		s.InDeltaSlice([]float32{3.0, 2.0}, s.float32s(res, "max"), 1e-9)
	})

	s.Run("sum agg, int64 overflow errors", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "b", "b"}),
			Int64Col("v", []int64{math.MaxInt64, 1, math.MinInt64, -1}),
		)

		_, err := df.GroupBy("cat").Agg(SumAgg("v", "total"))
		s.Require().EqualError(err, `sum: int64 overflow in column "v"`)
	})

	s.Run("min and max agg, int64 keeps its type", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "b"}),
			Int64Col("v", []int64{7, -2, 4}),
		)

		res, err := df.GroupBy("cat").Agg(
			MinAgg("v", "min"),
			MaxAgg("v", "max"),
		)
		s.Require().NoError(err)
		s.Equal([]int64{-2, 4}, s.int64s(res, "min"))
		s.Equal([]int64{7, 4}, s.int64s(res, "max"))
	})

	s.Run("min and max agg, group with only nulls gives null", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "b", "b"}),
			Must(
				Int64ColNullable("v",
					[]int64{1, 0, 0},
					[]bool{true, false, false},
				),
			),
		)

		res, err := df.GroupBy("cat").Agg(
			MinAgg("v", "min"),
			MaxAgg("v", "max"),
		)
		s.Require().NoError(err)
		for _, name := range []string{"min", "max"} {
			c := Must(res.GetColumn(name)).(*Int64Column)
			s.False(c.IsNull(0), name)
			s.Equal(int64(1), c.Data()[0], name)
			s.True(c.IsNull(1), name)
		}
	})

	s.Run("min and max agg, NaN is skipped", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "b"}),
			Float64Col("v", []float64{math.NaN(), 2.0, math.NaN()}),
		)

		res, err := df.GroupBy("cat").Agg(
			MinAgg("v", "min"),
			MaxAgg("v", "max"),
		)
		s.Require().NoError(err)
		for _, name := range []string{"min", "max"} {
			c := Must(res.GetColumn(name)).(*Float64Column)
			s.False(c.IsNull(0), name)
			s.InDelta(2.0, c.Data()[0], 1e-9, name)
			s.True(c.IsNull(1), name)
		}
	})

	s.Run("min and max agg, list column errors", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "b"}),
			ListInt64Col("tags", [][]int64{{1, 2}, {3}}),
		)

		_, err := df.GroupBy("cat").Agg(MinAgg("tags", "min"))
		s.Require().Error(err)

		_, err = df.GroupBy("cat").Agg(MaxAgg("tags", "max"))
		s.Require().Error(err)
	})

	s.Run("min and max date agg", func() {
		t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		t2 := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
		t3 := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)

		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "a"}),
			DateCol("ts", []time.Time{t2, t1, t3}),
			Float64Col("v", []float64{1.0, 2.0, 1.0}),
		)

		s.Run("valid dates", func() {
			res, err := df.GroupBy("cat").Agg(
				MinDateAgg("ts", "first"),
				MaxDateAgg("ts", "last"),
			)
			s.Require().NoError(err)
			s.Equal([]time.Time{t1}, s.dates(res, "first"))
			s.Equal([]time.Time{t2}, s.dates(res, "last"))
		})
		s.Run("wrong type errors", func() {
			_, err := df.GroupBy("cat").Agg(MinDateAgg("v", "first"))
			s.Require().Error(err)
		})
	})

	s.Run("multiple aggs at once", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "b", "a", "b", "a"}),
			Float64Col("v", []float64{1, 2, 3, 4, 5}),
		)

		res, err := df.GroupBy("cat").Agg(
			CountAgg("n"),
			SumAgg("v", "total"),
			MeanAgg("v", "avg"),
		)
		s.Require().NoError(err)
		s.Equal(2, res.NumRows())
		s.Equal(4, res.NumCols()) // cat + n + total + avg

		s.Equal([]float64{3, 2}, s.float64s(res, "n"))
		s.InDeltaSlice([]float64{9, 6}, s.float64s(res, "total"), 1e-9)
		s.InDeltaSlice([]float64{3, 3}, s.float64s(res, "avg"), 1e-9)
	})

	s.Run("key types", func() {
		df := s.mustDF(
			Int64Col("id", []int64{1, 2, 1}),
			Float64Col("bucket", []float64{0.5, 1.5, 0.5}),
			Float64Col("v", []float64{10, 20, 30}),
		)

		s.Run("int64 key", func() {
			res, err := df.GroupBy("id").Agg(SumAgg("v", "total"))
			s.Require().NoError(err)
			s.Equal([]int64{1, 2}, s.int64s(res, "id"))
			s.InDeltaSlice([]float64{40, 20}, s.float64s(res, "total"), 1e-9)
		})
		s.Run("float64 key", func() {
			res, err := df.GroupBy("bucket").Agg(CountAgg("n"))
			s.Require().NoError(err)
			s.Equal(2, res.NumRows())
		})
	})

	s.Run("float32 key", func() {
		df := s.mustDF(
			Float32Col("bucket", []float32{0.5, 1.5, 0.5}),
			Float64Col("v", []float64{10, 20, 30}),
		)

		res, err := df.GroupBy("bucket").Agg(SumAgg("v", "total"))
		s.Require().NoError(err)
		s.Equal(2, res.NumRows())
		s.Equal([]float32{0.5, 1.5}, s.float32s(res, "bucket"))
		s.InDeltaSlice([]float64{40, 20}, s.float64s(res, "total"), 1e-9)
	})

	s.Run("list column key errors", func() {
		df := s.mustDF(
			ListInt64Col("tags", [][]int64{{1, 2}, {3}}),
			Float64Col("v", []float64{10, 20}),
		)

		_, err := df.GroupBy("tags").Agg(SumAgg("v", "total"))
		s.Require().Error(err)
	})

	s.Run("unknown column errors", func() {
		df := s.mustDF(StringCol("a", []string{"x"}))

		_, err := df.GroupBy("missing").Agg(CountAgg("n"))
		s.Require().Error(err)
	})

	s.Run("no columns errors", func() {
		df := s.mustDF(StringCol("a", []string{"x"}))

		_, err := df.GroupBy().Agg(CountAgg("n"))
		s.Require().Error(err)
	})

	s.Run("multi-column unknown column errors", func() {
		df := s.mustDF(
			StringCol("a", []string{"x"}),
			StringCol("b", []string{"y"}),
		)

		_, err := df.GroupBy("a", "missing").Agg(CountAgg("n"))
		s.Require().Error(err)
	})

	s.Run("multi-column", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "b", "a", "b"}),
			Int64Col("id", []int64{1, 2, 1, 1, 1}),
			Float64Col("v", []float64{10, 20, 30, 40, 50}),
		)

		res, err := df.GroupBy("cat", "id").Agg(
			CountAgg("n"),
			SumAgg("v", "total"),
		)
		s.Require().NoError(err)
		s.Equal(3, res.NumRows())
		s.Equal(4, res.NumCols()) // cat + id + n + total

		// insertion order: (a,1), (a,2), (b,1)
		s.Equal([]string{"a", "a", "b"}, s.strings(res, "cat"))
		s.Equal([]int64{1, 2, 1}, s.int64s(res, "id"))
		s.Equal([]float64{2, 1, 2}, s.float64s(res, "n"))
		s.InDeltaSlice([]float64{50, 20, 80}, s.float64s(res, "total"), 1e-9)
	})

	s.Run("multi-column with float32 key", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "b", "a"}),
			Float32Col("bucket", []float32{0.5, 0.5, 1.5, 0.5}),
			Float64Col("v", []float64{10, 20, 30, 40}),
		)

		res, err := df.GroupBy("cat", "bucket").Agg(
			CountAgg("n"),
			SumAgg("v", "total"),
		)
		s.Require().NoError(err)
		s.Equal(2, res.NumRows())

		s.Equal([]string{"a", "b"}, s.strings(res, "cat"))
		s.Equal([]float32{0.5, 1.5}, s.float32s(res, "bucket"))
		s.Equal([]float64{3, 1}, s.float64s(res, "n"))
		s.InDeltaSlice([]float64{70, 30}, s.float64s(res, "total"), 1e-9)
	})

	s.Run("multi-column with list key errors", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "b"}),
			ListInt64Col("tags", [][]int64{{1, 2}, {3}}),
			Float64Col("v", []float64{10, 20}),
		)

		_, err := df.GroupBy("cat", "tags").Agg(SumAgg("v", "total"))
		s.Require().Error(err)
	})

	s.Run("multi-column mixed types", func() {
		t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		t2 := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

		df := s.mustDF(
			Int64Col("id", []int64{1, 1, 2, 1}),
			Float64Col("bucket", []float64{0.5, 0.5, 0.5, 1.5}),
			BoolCol("flag", []bool{true, true, true, true}),
			DateCol("ts", []time.Time{t1, t1, t2, t1}),
			Float64Col("v", []float64{1, 2, 4, 8}),
		)

		res, err := df.GroupBy("id", "bucket", "flag", "ts").Agg(
			CountAgg("n"),
			SumAgg("v", "total"),
		)
		s.Require().NoError(err)
		s.Equal(3, res.NumRows())

		s.Equal([]int64{1, 2, 1}, s.int64s(res, "id"))
		s.Equal([]float64{2, 1, 1}, s.float64s(res, "n"))
		s.InDeltaSlice([]float64{3, 4, 8}, s.float64s(res, "total"), 1e-9)
	})

	s.Run("multi-column string boundary", func() {
		df := s.mustDF(
			StringCol("a", []string{"foo", "fo", ""}),
			StringCol("b", []string{"o", "oo", "fooo"}),
			Float64Col("v", []float64{1, 2, 3}),
		)

		res, err := df.GroupBy("a", "b").Agg(CountAgg("n"))
		s.Require().NoError(err)
		s.Equal(3, res.NumRows())
	})

	s.Run("agg unknown source column errors", func() {
		df := s.mustDF(StringCol("cat", []string{"a"}))

		_, err := df.GroupBy("cat").Agg(SumAgg("missing", "total"))
		s.Require().Error(err)
	})

	s.Run("nunique agg, string", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "b", "b", "b"}),
			StringCol("tag", []string{"x", "x", "y", "z", "y"}),
		)

		res, err := df.GroupBy("cat").Agg(NUniqueAgg("tag", "n_tags"))
		s.Require().NoError(err)
		s.Equal([]string{"a", "b"}, s.strings(res, "cat"))
		// "a": {x} -> 1 ; "b": {y, z} -> 2
		s.Equal([]float64{1, 2}, s.float64s(res, "n_tags"))
	})

	s.Run("nunique agg, int64", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "a"}),
			Int64Col("v", []int64{1, 2, 1}),
		)

		res, err := df.GroupBy("cat").Agg(NUniqueAgg("v", "n"))
		s.Require().NoError(err)
		s.Equal([]float64{2}, s.float64s(res, "n"))
	})

	s.Run("nunique agg skips nulls", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a", "a", "a"}),
			Must(
				StringColNullable("tag",
					[]string{"x", "", "x"},
					[]bool{true, false, true},
				),
			),
		)

		res, err := df.GroupBy("cat").Agg(NUniqueAgg("tag", "n"))
		s.Require().NoError(err)
		s.Equal([]float64{1}, s.float64s(res, "n"))
	})

	s.Run("nunique agg wrong type errors", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a"}),
			Float64Col("v", []float64{1.0}),
		)

		_, err := df.GroupBy("cat").Agg(NUniqueAgg("v", "n"))
		s.Require().Error(err)
	})

	s.Run("nunique agg list column errors", func() {
		df := s.mustDF(
			StringCol("cat", []string{"a"}),
			ListInt64Col("tags", [][]int64{{1, 2}}),
		)

		_, err := df.GroupBy("cat").Agg(NUniqueAgg("tags", "n"))
		s.Require().Error(err)
	})
}

func TestGroupBy(t *testing.T) {
	suite.Run(t, &groupbySuite{})
}
