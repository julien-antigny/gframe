package gframe

import (
	"fmt"
)

// JoinType controls which rows appear in the result of a Join.
type JoinType uint8

const (
	InnerJoin JoinType = iota // only matching rows from both sides
	LeftJoin                  // all left rows; unmatched right cells are null
	RightJoin                 // all right rows; unmatched left cells are null
	FullOuter                 // all rows from both sides; unmatched cells are null
)

// pair is one row of the join result, as a left and a right row index.
// An index of -1 means that side has no match.
type pair struct {
	left  int
	right int
}

// BenchBuildHash exposes buildHash for benchmarking.
func BenchBuildHash(col Column) map[string][]int {
	return buildHash(col)
}

// buildHash maps each key of col to the indices of the rows that have it.
// Rows with a null key are left out: a null key matches no row.
func buildHash(col Column) map[string][]int {
	hash := make(map[string][]int, col.Len())

	for i := range col.Len() {
		if col.IsNull(i) {
			continue
		}

		k := keyOf(col, i)
		hash[k] = append(hash[k], i)
	}

	return hash
}

// probe looks up each key of leftCol in hash, which is built from rightCol.
// It returns one pair per match.
// Rows without a match are returned as (-1, r) or (l, -1), depending on jt.
func probe(leftCol, rightCol Column, hash map[string][]int, jt JoinType) []pair {
	pairs := []pair{}

	// Right and full outer joins need to know which right rows matched.
	var matchedRight map[int]bool
	if jt == RightJoin || jt == FullOuter {
		matchedRight = make(map[int]bool, rightCol.Len())
	}

	for i := range leftCol.Len() {
		// A null key matches no row, not even a null key.
		var rightIdxs []int

		found := false
		if !leftCol.IsNull(i) {
			rightIdxs, found = hash[keyOf(leftCol, i)]
		}

		if found {
			for _, r := range rightIdxs {
				pairs = append(pairs, pair{i, r})
				if matchedRight != nil {
					matchedRight[r] = true
				}
			}
		} else if jt == LeftJoin || jt == FullOuter {
			pairs = append(pairs, pair{i, -1})
		}
	}

	// Add the right rows without a match (right and full outer joins only).
	if matchedRight != nil {
		for r := range rightCol.Len() {
			if !matchedRight[r] {
				pairs = append(pairs, pair{-1, r})
			}
		}
	}

	return pairs
}

// Join joins left and right on the column on.
// Other columns must have different names on each side.
// Rename duplicates before calling Join.
func (left *DataFrame) Join(
	right *DataFrame, on string, jt JoinType,
) (*DataFrame, error) {
	leftCol, err := left.GetColumn(on)
	if err != nil {
		return nil, fmt.Errorf("join: column %q not found in left", on)
	}
	rightCol, err := right.GetColumn(on)
	if err != nil {
		return nil, fmt.Errorf("join: column %q not found in right", on)
	}
	if isListColumn(leftCol) {
		return nil, fmt.Errorf("join: unsupported key column type %T", leftCol)
	}

	hash := buildHash(rightCol)
	pairs := probe(leftCol, rightCol, hash, jt)

	return assembleResult(left, right, pairs, on)
}

// assembleResult builds the output DataFrame from pairs.
// The left columns come first, then the right columns without the key.
func assembleResult(
	left, right *DataFrame, pairs []pair, on string,
) (*DataFrame, error) {
	cols := make([]Column, 0, left.NumCols()+right.NumCols()-1)

	for _, name := range left.Cols() {
		src := Must(left.GetColumn(name))
		if name == on {
			// Key column: the left key, or the right key if no left row.
			rightSrc := Must(right.GetColumn(on))
			cols = append(cols, gatherKeyCol(src, rightSrc, pairs))
		} else {
			cols = append(cols, gatherCol(src, pairs, true))
		}
	}

	for _, name := range right.Cols() {
		if name == on {
			continue
		}
		src := Must(right.GetColumn(name))
		cols = append(cols, gatherCol(src, pairs, false))
	}

	return New(cols...)
}

// gatherKeyCol builds the key column.
// It uses the left key, or the right key if there is no left row.
// A null key stays null.
func gatherKeyCol(left, right Column, pairs []pair) Column {
	switch lc := left.(type) {
	case *Int64Column:
		return gatherKeyTyped(
			&lc.typedCol,
			&right.(*Int64Column).typedCol, pairs, Int64ColNullable,
		)
	case *Float64Column:
		return gatherKeyTyped(&lc.typedCol,
			&right.(*Float64Column).typedCol, pairs, Float64ColNullable)
	case *Float32Column:
		return gatherKeyTyped(&lc.typedCol,
			&right.(*Float32Column).typedCol, pairs, Float32ColNullable)
	case *StringColumn:
		return gatherKeyTyped(&lc.typedCol,
			&right.(*StringColumn).typedCol, pairs, StringColNullable)
	case *BoolColumn:
		return gatherKeyTyped(&lc.typedCol,
			&right.(*BoolColumn).typedCol, pairs, BoolColNullable)
	case *DateColumn:
		return gatherKeyTyped(&lc.typedCol,
			&right.(*DateColumn).typedCol, pairs, DateColNullable)
	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		// unreachable: Join already rejects list columns as the join key.
	}

	panic(fmt.Sprintf("gatherKeyCol: unsupported column type %T", left))
}

// gatherKeyTyped implements gatherKeyCol for one column type.
func gatherKeyTyped[T any](
	left, right *typedCol[T], pairs []pair,
	newCol func(string, []T, []bool) (Column, error),
) Column {
	data := make([]T, len(pairs))
	valid := make([]bool, len(pairs))
	for i, p := range pairs {
		src, row := left, p.left
		if row < 0 {
			src, row = right, p.right
		}
		if !src.IsNull(row) {
			data[i] = src.data[row]
			valid[i] = true
		}
	}

	return Must(newCol(left.name, data, valid))
}

// gatherCol builds a column by copying the values of src in pairs order.
// isLeft selects which index of each pair to use.
// A row without a match, or with a null value in src, is null.
func gatherCol(src Column, pairs []pair, isLeft bool) Column {
	pick := func(p pair) int {
		if isLeft {
			return p.left
		}
		return p.right
	}

	switch c := src.(type) {
	case *Int64Column:
		return gatherTyped(&c.typedCol, pairs, pick, Int64ColNullable)
	case *Float64Column:
		return gatherTyped(&c.typedCol, pairs, pick, Float64ColNullable)
	case *Float32Column:
		return gatherTyped(&c.typedCol, pairs, pick, Float32ColNullable)
	case *StringColumn:
		return gatherTyped(&c.typedCol, pairs, pick, StringColNullable)
	case *BoolColumn:
		return gatherTyped(&c.typedCol, pairs, pick, BoolColNullable)
	case *DateColumn:
		return gatherTyped(&c.typedCol, pairs, pick, DateColNullable)
	case *ListInt64Column:
		return gatherTyped(&c.typedCol, pairs, pick, ListInt64ColNullable)
	case *ListFloat64Column:
		return gatherTyped(&c.typedCol, pairs, pick, ListFloat64ColNullable)
	case *ListFloat32Column:
		return gatherTyped(&c.typedCol, pairs, pick, ListFloat32ColNullable)
	case *ListStringColumn:
		return gatherTyped(&c.typedCol, pairs, pick, ListStringColNullable)
	case *ListBoolColumn:
		return gatherTyped(&c.typedCol, pairs, pick, ListBoolColNullable)
	case *ListDateColumn:
		return gatherTyped(&c.typedCol, pairs, pick, ListDateColNullable)
	}

	panic(fmt.Sprintf("gatherCol: unsupported column type %T", src))
}

// gatherTyped implements gatherCol for one column type.
func gatherTyped[T any](
	c *typedCol[T], pairs []pair, pick func(pair) int,
	newCol func(string, []T, []bool) (Column, error),
) Column {
	data := make([]T, len(pairs))
	valid := make([]bool, len(pairs))
	for i, p := range pairs {
		if j := pick(p); j >= 0 && !c.IsNull(j) {
			data[i] = c.data[j]
			valid[i] = true
		}
	}

	return Must(newCol(c.name, data, valid))
}
