package gframe

import (
	"math"
	"testing"

	"github.com/stretchr/testify/suite"
)

type utilsSuite struct {
	suite.Suite
}

func (s *utilsSuite) TestIsNaN() {
	s.True(isNaN(math.NaN()))

	s.False(isNaN(0.0))
	s.False(isNaN(1.5))
	s.False(isNaN(math.Inf(1)))
	s.False(isNaN(math.Inf(-1)))

	s.False(isNaN(int64(0)))
	s.False(isNaN(int64(42)))
}

func TestUtils(t *testing.T) {
	suite.Run(t, &utilsSuite{})
}
