package gframe

import (
	"fmt"
	"time"
)

// keyBuilder stores the group keys while chunks are read.
// Streaming needs it because chunks are not kept in memory.
type keyBuilder interface {
	capture(col Column, row int)
	build(name string) (Column, error)
}

type stringKeyBuilder struct {
	data []string
}

func (b *stringKeyBuilder) capture(col Column, row int) {
	b.data = append(b.data, col.(*StringColumn).data[row])
}

func (b *stringKeyBuilder) build(name string) (Column, error) {
	return StringCol(name, b.data), nil
}

type int64KeyBuilder struct {
	data []int64
}

func (b *int64KeyBuilder) capture(col Column, row int) {
	b.data = append(b.data, col.(*Int64Column).data[row])
}

func (b *int64KeyBuilder) build(name string) (Column, error) {
	return Int64Col(name, b.data), nil
}

type float64KeyBuilder struct {
	data []float64
}

func (b *float64KeyBuilder) capture(col Column, row int) {
	b.data = append(b.data, col.(*Float64Column).data[row])
}

func (b *float64KeyBuilder) build(name string) (Column, error) {
	return Float64Col(name, b.data), nil
}

type float32KeyBuilder struct {
	data []float32
}

func (b *float32KeyBuilder) capture(col Column, row int) {
	b.data = append(b.data, col.(*Float32Column).data[row])
}

func (b *float32KeyBuilder) build(name string) (Column, error) {
	return Float32Col(name, b.data), nil
}

type boolKeyBuilder struct {
	data []bool
}

func (b *boolKeyBuilder) capture(col Column, row int) {
	b.data = append(b.data, col.(*BoolColumn).data[row])
}

func (b *boolKeyBuilder) build(name string) (Column, error) {
	return BoolCol(name, b.data), nil
}

type dateKeyBuilder struct {
	data []time.Time
}

func (b *dateKeyBuilder) capture(col Column, row int) {
	b.data = append(b.data, col.(*DateColumn).data[row])
}

func (b *dateKeyBuilder) build(name string) (Column, error) {
	return DateCol(name, b.data), nil
}

func newKeyBuilder(col Column) (keyBuilder, error) {
	switch col.(type) {
	case *StringColumn:
		return &stringKeyBuilder{}, nil
	case *Int64Column:
		return &int64KeyBuilder{}, nil
	case *Float64Column:
		return &float64KeyBuilder{}, nil
	case *Float32Column:
		return &float32KeyBuilder{}, nil
	case *BoolColumn:
		return &boolKeyBuilder{}, nil
	case *DateColumn:
		return &dateKeyBuilder{}, nil
	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf(
			"groupby: unsupported key column type %T", col,
		)
	}

	panic(fmt.Sprintf("newKeyBuilder: unsupported column type %T", col))
}

// streamGroupBy aggregates chunks by group, one at a time.
// It keeps only the state of each group, not the input rows.
type streamGroupBy struct {
	by          []string
	aggs        []streamAggregator
	groups      map[string]int
	keyBuilders []keyBuilder
	nGroups     int
}

// newStreamGroupBy creates a streaming group-by.
// It returns an error if an aggregation does not support streaming.
func newStreamGroupBy(
	cols []string, aggs ...aggregator,
) (*streamGroupBy, error) {
	if len(cols) == 0 {
		return nil, fmt.Errorf("groupby: no columns given")
	}

	streamAggs := make([]streamAggregator, len(aggs))
	for i, a := range aggs {
		sa, ok := a.(streamable)
		if !ok {
			return nil, fmt.Errorf(
				"groupby: aggregation %T has no streaming implementation", a,
			)
		}
		streamAggs[i] = sa.newStream()
	}

	return &streamGroupBy{
		by:     append([]string(nil), cols...),
		aggs:   streamAggs,
		groups: make(map[string]int),
	}, nil
}

// foldChunk adds the groups and rows of chunk to the current state.
// It does not keep chunk.
func (g *streamGroupBy) foldChunk(chunk *DataFrame) error {
	byCols := make([]Column, len(g.by))
	for i, name := range g.by {
		c, err := chunk.GetColumn(name)
		if err != nil {
			return fmt.Errorf("groupby: unknown column %q", name)
		}
		byCols[i] = c
	}

	if g.keyBuilders == nil {
		g.keyBuilders = make([]keyBuilder, len(byCols))
		for i, c := range byCols {
			kb, err := newKeyBuilder(c)
			if err != nil {
				return err
			}
			g.keyBuilders[i] = kb
		}
	}

	n := chunk.NumRows()
	groupID := make([]int, n)
	buf := []byte{}

	for i := range n {
		buf = buf[:0]
		for _, c := range byCols {
			buf = appendKeyBytes(buf, c, i)
		}
		key := string(buf)

		gid, ok := g.groups[key]
		if !ok {
			gid = g.nGroups
			g.groups[key] = gid
			g.nGroups++
			for k, kb := range g.keyBuilders {
				kb.capture(byCols[k], i)
			}
		}
		groupID[i] = gid
	}

	upds := make([]func(gid, i int), len(g.aggs))
	for j, a := range g.aggs {
		upd, err := a.bindChunk(chunk, g.nGroups)
		if err != nil {
			return err
		}
		upds[j] = upd
	}

	for i, gid := range groupID {
		for _, upd := range upds {
			upd(gid, i)
		}
	}

	return nil
}

// finish builds the final result once all chunks are folded.
// It returns an error if there was no chunk, because the output schema is unknown.
func (g *streamGroupBy) finish() (*DataFrame, error) {
	if g.keyBuilders == nil {
		return nil, fmt.Errorf(
			"groupby: finish called before any chunk was processed",
		)
	}

	cols := make([]Column, 0, len(g.by)+len(g.aggs))

	for i, name := range g.by {
		c, err := g.keyBuilders[i].build(name)
		if err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}

	for _, a := range g.aggs {
		c, err := a.finish()
		if err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}

	return New(cols...)
}
