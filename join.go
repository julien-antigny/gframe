package gframe

import (
	"fmt"
	"time"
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
func buildHash(col Column) map[string][]int {
	hash := make(map[string][]int, col.Len())

	for i := range col.Len() {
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
		rightIdxs, found := hash[keyOf(leftCol, i)]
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

	return assembleResult(left, right, pairs, on, jt)
}

// assembleResult builds the output DataFrame from pairs.
// The left columns come first, then the right columns without the key.
// Columns that can have unmatched rows are nullable.
func assembleResult(
	left, right *DataFrame, pairs []pair, on string, jt JoinType,
) (*DataFrame, error) {
	leftNullable := jt == RightJoin || jt == FullOuter
	rightNullable := jt == LeftJoin || jt == FullOuter
	n := len(pairs)

	cols := make([]Column, 0, left.NumCols()+right.NumCols()-1)

	for _, name := range left.Cols() {
		src := Must(left.GetColumn(name))
		if name == on {
			// Key column: use the left key, or the right key if there is no left row.
			rightSrc, _ := right.GetColumn(on)
			cols = append(cols, gatherKeyCol(src, rightSrc, pairs, n))
		} else {
			cols = append(cols, gatherCol(src, pairs, true, leftNullable, n))
		}
	}

	for _, name := range right.Cols() {
		if name == on {
			continue
		}
		src := Must(right.GetColumn(name))
		cols = append(cols, gatherCol(src, pairs, false, rightNullable, n))
	}

	return New(cols...)
}

// gatherKeyCol builds the key column.
// It uses the left value, or the right value if there is no left row.
func gatherKeyCol(left, right Column, pairs []pair, n int) Column {
	switch lc := left.(type) {
	case *Int64Column:
		rc := right.(*Int64Column)
		data := make([]int64, n)

		for i, p := range pairs {
			if p.left >= 0 {
				data[i] = lc.data[p.left]
			} else {
				data[i] = rc.data[p.right]
			}
		}

		return Int64Col(lc.name, data)

	case *Float64Column:
		rc := right.(*Float64Column)
		data := make([]float64, n)

		for i, p := range pairs {
			if p.left >= 0 {
				data[i] = lc.data[p.left]
			} else {
				data[i] = rc.data[p.right]
			}
		}

		return Float64Col(lc.name, data)

	case *Float32Column:
		rc := right.(*Float32Column)
		data := make([]float32, n)

		for i, p := range pairs {
			if p.left >= 0 {
				data[i] = lc.data[p.left]
			} else {
				data[i] = rc.data[p.right]
			}
		}

		return Float32Col(lc.name, data)

	case *StringColumn:
		rc := right.(*StringColumn)
		data := make([]string, n)

		for i, p := range pairs {
			if p.left >= 0 {
				data[i] = lc.data[p.left]
			} else {
				data[i] = rc.data[p.right]
			}
		}

		return StringCol(lc.name, data)

	case *BoolColumn:
		rc := right.(*BoolColumn)
		data := make([]bool, n)
		for i, p := range pairs {
			if p.left >= 0 {
				data[i] = lc.data[p.left]
			} else {
				data[i] = rc.data[p.right]
			}
		}
		return BoolCol(lc.name, data)

	case *DateColumn:
		rc := right.(*DateColumn)
		data := make([]time.Time, n)
		for i, p := range pairs {
			if p.left >= 0 {
				data[i] = lc.data[p.left]
			} else {
				data[i] = rc.data[p.right]
			}
		}
		return DateCol(lc.name, data)

	case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		// unreachable: Join already rejects list columns as the join key.
	}

	panic(fmt.Sprintf("gatherKeyCol: unsupported column type %T", left))
}

// gatherCol builds a column of length n by copying values of src in pairs order.
// isLeft selects which index of each pair to use.
// Rows without a match are null if nullable is true, or the zero value otherwise.
func gatherCol(
	src Column, pairs []pair, isLeft bool, nullable bool, n int,
) Column {
	pick := func(p pair) int {
		if isLeft {
			return p.left
		}
		return p.right
	}

	switch c := src.(type) {
	case *Int64Column:
		data := make([]int64, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return Int64Col(c.name, data)
		}

		return Must(Int64ColNullable(c.name, data, valid))

	case *Float64Column:
		data := make([]float64, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return Float64Col(c.name, data)
		}

		return Must(Float64ColNullable(c.name, data, valid))

	case *Float32Column:
		data := make([]float32, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return Float32Col(c.name, data)
		}

		return Must(Float32ColNullable(c.name, data, valid))

	case *StringColumn:
		data := make([]string, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return StringCol(c.name, data)
		}

		return Must(StringColNullable(c.name, data, valid))

	case *BoolColumn:
		data := make([]bool, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return BoolCol(c.name, data)
		}

		return Must(BoolColNullable(c.name, data, valid))

	case *DateColumn:
		data := make([]time.Time, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return DateCol(c.name, data)
		}

		return Must(DateColNullable(c.name, data, valid))

	case *ListInt64Column:
		data := make([][]int64, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return ListInt64Col(c.name, data)
		}

		return Must(ListInt64ColNullable(c.name, data, valid))

	case *ListFloat64Column:
		data := make([][]float64, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return ListFloat64Col(c.name, data)
		}

		return Must(ListFloat64ColNullable(c.name, data, valid))

	case *ListFloat32Column:
		data := make([][]float32, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return ListFloat32Col(c.name, data)
		}

		return Must(ListFloat32ColNullable(c.name, data, valid))

	case *ListStringColumn:
		data := make([][]string, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return ListStringCol(c.name, data)
		}

		return Must(ListStringColNullable(c.name, data, valid))

	case *ListBoolColumn:
		data := make([][]bool, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return ListBoolCol(c.name, data)
		}

		return Must(ListBoolColNullable(c.name, data, valid))

	case *ListDateColumn:
		data := make([][]time.Time, n)
		valid := make([]bool, n)
		for i, p := range pairs {
			if j := pick(p); j >= 0 {
				data[i] = c.data[j]
				valid[i] = true
			}
		}

		if !nullable {
			return ListDateCol(c.name, data)
		}

		return Must(ListDateColNullable(c.name, data, valid))
	}

	panic(fmt.Sprintf("gatherCol: unsupported column type %T", src))
}
