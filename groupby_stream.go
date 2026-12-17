package gframe

import "fmt"

// streamAggregator aggregates chunks one by one and keeps its state between calls.
type streamAggregator interface {
	// bindChunk extends the state to nGroups and returns the function
	// that updates it for each row of chunk.
	bindChunk(chunk *DataFrame, nGroups int) (func(gid, i int), error)
	// finish returns the result column.
	finish() (Column, error)
}

// streamable is implemented by aggregators that support streaming.
type streamable interface {
	newStream() streamAggregator
}

// defaultGrow extends state to nGroups with zero values.
// Aggregations that need another starting value (e.g. +Inf for MinAgg)
// provide their own growFn.
func defaultGrow[T any](state []T, nGroups int) []T {
	if nGroups <= len(state) {
		return state
	}
	grown := make([]T, nGroups)
	copy(grown, state)
	return grown
}

// streamAgg runs an Aggregation[T] chunk by chunk.
type streamAgg[T any] struct {
	spec   Aggregation[T]
	state  []T
	result func() (Column, error)
}

func (s *streamAgg[T]) bindChunk(
	chunk *DataFrame, nGroups int,
) (func(gid, i int), error) {
	grow := s.spec.growFn
	if grow == nil {
		grow = defaultGrow[T]
	}
	s.state = grow(s.state, nGroups)

	var srcCol Column
	if s.spec.col != "" {
		c, err := chunk.GetColumn(s.spec.col)
		if err != nil {
			return nil, err
		}
		srcCol = c
	}

	bind := s.spec.streamBindFn
	if bind == nil {
		bindFn := s.spec.bindFn
		bind = func(
			srcCol Column, state []T,
		) (func(gid, i int), func() (Column, error), error) {
			return bindFn(srcCol, state, nil)
		}
	}

	upd, result, err := bind(srcCol, s.state)
	if err != nil {
		return nil, err
	}
	s.result = result
	return upd, nil
}

func (s *streamAgg[T]) finish() (Column, error) {
	if s.result == nil {
		return nil, fmt.Errorf(
			"agg: finish called before any chunk was processed",
		)
	}
	return s.result()
}

// newStream implements streamable for every Aggregation[T].
func (a Aggregation[T]) newStream() streamAggregator {
	return &streamAgg[T]{spec: a}
}
