package csv

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type textSuite struct {
	suite.Suite
}

func (s *textSuite) TestFormatFloat() {
	tests := []struct {
		in   float64
		want string
	}{
		{3.5, "3.5"},
		{-2, "-2"},
		{0, "0"},
		{1e6, "1000000"},
		{1234567.89, "1234567.89"},
		{1e-7, "1e-07"},
		{1e21, "1e+21"},
		{math.NaN(), "NaN"},
		{math.Inf(-1), "-Inf"},
	}

	for _, tt := range tests {
		s.Equal(tt.want, formatFloat(tt.in, 64), "%v", tt.in)
	}
}

func (s *textSuite) TestFormatFloat_Float32KeepsItsShortForm() {
	s.Equal("0.1", formatFloat(float64(float32(0.1)), 32))
}

func (s *textSuite) TestFormatDate() {
	paris := time.FixedZone("Paris", 3600)
	tests := []struct {
		name string
		in   time.Time
		want string
	}{
		{
			"midnight",
			time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC),
			"2026-12-28",
		},
		{
			"with a time",
			time.Date(2026, 12, 28, 10, 30, 0, 0, time.UTC),
			"2026-12-28T10:30:00Z",
		},
		{
			"fraction of a second",
			time.Date(2026, 12, 28, 10, 30, 0, 500_000_000, time.UTC),
			"2026-12-28T10:30:00.5Z",
		},
		{
			"other zone is written in UTC",
			time.Date(2026, 12, 28, 1, 0, 0, 0, paris),
			"2026-12-28",
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Equal(tt.want, formatDate(tt.in))
		})
	}
}

func TestText(t *testing.T) {
	suite.Run(t, &textSuite{})
}
