package internal

import (
	"github.com/julien-antigny/gframe"
)

// AssertDataFrameEqual checks that result equals expected.
// title names the API under test in the failure message.
func (s *Suite) AssertDataFrameEqual(
	expected, result *gframe.DataFrame, title string,
) {
	s.True(expected.Equal(result),
		"%s\nexpected:\n%v\ngot:\n%v", title, expected, result,
	)
}
