package csv

import (
	"testing"
	"time"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type parseSuite struct {
	suite.Suite
}

// assertColumn checks that got equals want, nulls included.
func (s *parseSuite) assertColumn(want, got gframe.Column) {
	s.T().Helper()

	wantDF := gframe.Must(gframe.New(want))
	gotDF := gframe.Must(gframe.New(got))
	s.True(wantDF.Equal(gotDF), "expected:\n%v\ngot:\n%v", wantDF, gotDF)
}

func (s *parseSuite) TestInferType() {
	tests := []struct {
		name   string
		values []string
		want   gframe.DType
	}{
		{"bool", []string{"true", "False", "TRUE"}, gframe.Bool},
		{"0 and 1 are int64", []string{"0", "1", "1"}, gframe.Int64},
		{"int64", []string{"-42", "7", "007"}, gframe.Int64},
		{"int64 and float64", []string{"1", "2.5"}, gframe.Float64},
		{"float64", []string{"3.5", "1e6", "NaN"}, gframe.Float64},
		{"date", []string{"2026-12-28", "2026-01-01"}, gframe.Date},
		{"date and time", []string{"2026-12-28T10:00:00Z"}, gframe.Date},
		{"date and int64", []string{"2026-12-28", "3"}, gframe.String},
		{"string", []string{"abc", "1"}, gframe.String},
		{"no value", nil, gframe.String},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Equal(tt.want, inferType(tt.values))
		})
	}
}

func (s *parseSuite) TestColumnBuilder() {
	day := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	valid := []bool{true, false, true}

	tests := []struct {
		name   string
		dtype  gframe.DType
		values []string
		want   gframe.Column
	}{
		{
			"bool", gframe.Bool, []string{"true", "", "FALSE"},
			gframe.Must(gframe.BoolColNullable(
				"c", []bool{true, false, false}, valid,
			)),
		},
		{
			"int64", gframe.Int64, []string{"-42", "", "007"},
			gframe.Must(gframe.Int64ColNullable(
				"c", []int64{-42, 0, 7}, valid,
			)),
		},
		{
			"float64", gframe.Float64, []string{"3.5", "", "1e6"},
			gframe.Must(gframe.Float64ColNullable(
				"c", []float64{3.5, 0, 1e6}, valid,
			)),
		},
		{
			"float32", gframe.Float32, []string{"3.5", "", "2"},
			gframe.Must(gframe.Float32ColNullable(
				"c", []float32{3.5, 0, 2}, valid,
			)),
		},
		{
			"date", gframe.Date,
			[]string{"2026-12-28", "", "2026-12-28T11:00:00+01:00"},
			gframe.Must(gframe.DateColNullable(
				"c", []time.Time{day, {}, day.Add(10 * time.Hour)}, valid,
			)),
		},
		{
			"string", gframe.String, []string{"a", "", "b"},
			gframe.Must(gframe.StringColNullable(
				"c", []string{"a", "", "b"}, valid,
			)),
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			got, err := s.buildColumn(tt.dtype, tt.values)
			s.Require().NoError(err)
			s.assertColumn(tt.want, got)
		})
	}
}

func (s *parseSuite) TestColumnBuilder_NoNull() {
	got, err := s.buildColumn(gframe.Int64, []string{"1", "2"})
	s.Require().NoError(err)
	s.assertColumn(gframe.Int64Col("c", []int64{1, 2}), got)
}

func (s *parseSuite) TestColumnBuilder_BadValue() {
	_, err := s.buildColumn(gframe.Float64, []string{"1.5", "12,5"})
	s.Require().EqualError(err, `cannot parse "12,5" as float64`)
}

// buildColumn builds a column named c from values. An empty value is null.
func (s *parseSuite) buildColumn(
	dtype gframe.DType, values []string,
) (gframe.Column, error) {
	b, err := newColumnBuilder(dtype, len(values))
	s.Require().NoError(err)

	for _, v := range values {
		if v == "" {
			b.addNull()
			continue
		}
		if err := b.add(v); err != nil {
			return nil, err
		}
	}
	return b.build("c")
}

func TestParse(t *testing.T) {
	suite.Run(t, &parseSuite{})
}
