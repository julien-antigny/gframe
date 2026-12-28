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

// typedKeyBuilder stores the keys of one column type, with their nulls.
type typedKeyBuilder[T any] struct {
	data  []T
	valid []bool
	// newCol builds the nullable column, like Int64ColNullable.
	newCol func(string, []T, []bool) (Column, error)
}

func (b *typedKeyBuilder[T]) capture(col Column, row int) {
	c := col.(typedColumn[T]).typed()
	b.data = append(b.data, c.data[row])
	b.valid = append(b.valid, !c.IsNull(row))
}

func (b *typedKeyBuilder[T]) build(name string) (Column, error) {
	return b.newCol(name, b.data, b.valid)
}

func newKeyBuilder(col Column) (keyBuilder, error) {
	switch col.(type) {
	case *StringColumn:
		return &typedKeyBuilder[string]{newCol: StringColNullable}, nil
	case *Int64Column:
		return &typedKeyBuilder[int64]{newCol: Int64ColNullable}, nil
	case *Float64Column:
		return &typedKeyBuilder[float64]{newCol: Float64ColNullable}, nil
	case *Float32Column:
		return &typedKeyBuilder[float32]{newCol: Float32ColNullable}, nil
	case *BoolColumn:
		return &typedKeyBuilder[bool]{newCol: BoolColNullable}, nil
	case *DateColumn:
		return &typedKeyBuilder[time.Time]{newCol: DateColNullable}, nil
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
	aggs        []Aggregator
	accs        []accumulator // created with the first chunk
	groups      map[string]int
	keyBuilders []keyBuilder
	nGroups     int
}

// newStreamGroupBy creates a streaming group-by.
func newStreamGroupBy(
	cols []string, aggs ...Aggregator,
) (*streamGroupBy, error) {
	if len(cols) == 0 {
		return nil, fmt.Errorf("groupby: no columns given")
	}

	return &streamGroupBy{
		by:     append([]string(nil), cols...),
		aggs:   append([]Aggregator(nil), aggs...),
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

	for j, a := range g.aggs {
		src, err := sourceOf(a, chunk)
		if err != nil {
			return err
		}

		if len(g.accs) < len(g.aggs) {
			acc, err := a.newAccumulator(src)
			if err != nil {
				return err
			}
			g.accs = append(g.accs, acc)
		}

		g.accs[j].resize(g.nGroups)
		g.accs[j].add(src, groupID)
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

	for j, a := range g.aggs {
		c, err := g.accs[j].column(a.out)
		if err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}

	return New(cols...)
}
