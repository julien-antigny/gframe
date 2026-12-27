package internal

import (
	"maps"
	"slices"

	"github.com/julien-antigny/gframe"
)

// AssertAllEqual checks that each result equals expected.
// results maps the name of each API to its result.
// It reports every API that differs, in name order.
func (s *Suite) AssertAllEqual(
	expected *gframe.DataFrame, results map[string]*gframe.DataFrame,
) {
	for _, api := range slices.Sorted(maps.Keys(results)) {
		got := results[api]
		s.True(expected.Equal(got),
			"%s\nexpected:\n%v\ngot:\n%v", api, expected, got)
	}
}
