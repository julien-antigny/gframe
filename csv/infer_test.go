package csv

import (
	"testing"

	"github.com/julien-antigny/gframe"
	"github.com/stretchr/testify/suite"
)

type inferSuite struct {
	suite.Suite
}

func (s *inferSuite) TestInferType() {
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

func TestInfer(t *testing.T) {
	suite.Run(t, &inferSuite{})
}
