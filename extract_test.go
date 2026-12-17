package gframe_test

import (
	"testing"

	"github.com/julien-antigny/gframe"

	"github.com/stretchr/testify/suite"
)

type extractSuite struct {
	suite.Suite
}

func (suite *extractSuite) TestCollect() {
	col := gframe.Float64Col("v", []float64{1.1, 2.2, 3.3})

	vals, err := gframe.Collect[float64](col)
	suite.Require().NoError(err)
	suite.Equal([]float64{1.1, 2.2, 3.3}, vals)

	// wrong type
	_, err = gframe.Collect[int64](col)
	suite.Error(err)
}

func TestExtract(t *testing.T) {
	suite.Run(t, &extractSuite{})
}
