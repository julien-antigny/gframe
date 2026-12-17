package gframe

import "fmt"

// Shift returns a new nullable column where result[i] = col[i-n].
// If n > 0 (lag), the first n rows are null.
// If n < 0 (lead), the last abs(n) rows are null.
// If n = 0, it returns a nullable copy of col.
func Shift(col Column, n int, newColName string) (Column, error) {
	indices := make([]int, col.Len())
	for i := range indices {
		indices[i] = i
	}
	return shiftByGroups(col, n, newColName, [][]int{indices}, col.Len())
}

// ShiftOver is like Shift but works within each group of groupCol.
// Values never move from one group to another.
// The row order does not change.
func ShiftOver(
	col Column, n int, newColName string, groupCol Column,
) (Column, error) {
	if col.Len() != groupCol.Len() {
		return nil, fmt.Errorf(
			"shift: col and groupCol must have the same length (%d vs %d)",
			col.Len(), groupCol.Len(),
		)
	}
	groups := buildShiftGroups(groupCol)
	return shiftByGroups(col, n, newColName, groups, col.Len())
}

// buildShiftGroups returns the row indices of each group of groupCol.
// Groups keep their order of first appearance.
func buildShiftGroups(groupCol Column) [][]int {
	N := groupCol.Len()
	gm := make(map[string]int, N)
	groups := [][]int{}

	for i := range N {
		k := keyOf(groupCol, i)
		g, ok := gm[k]
		if !ok {
			g = len(groups)
			gm[k] = g
			groups = append(groups, nil)
		}
		groups[g] = append(groups[g], i)
	}

	return groups
}

func shiftByGroups(
	col Column, n int, name string, groups [][]int, totalRows int,
) (Column, error) {
	switch c := col.(type) {
	case *Int64Column:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, Int64ColNullable,
		)
	case *Float64Column:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, Float64ColNullable,
		)
	case *Float32Column:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, Float32ColNullable,
		)
	case *StringColumn:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, StringColNullable,
		)
	case *BoolColumn:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, BoolColNullable,
		)
	case *DateColumn:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, DateColNullable,
		)
	case *ListInt64Column:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, ListInt64ColNullable,
		)
	case *ListFloat64Column:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, ListFloat64ColNullable,
		)
	case *ListFloat32Column:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, ListFloat32ColNullable,
		)
	case *ListStringColumn:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, ListStringColNullable,
		)
	case *ListBoolColumn:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, ListBoolColNullable,
		)
	case *ListDateColumn:
		return shiftTyped(
			&c.typedCol, n, name, groups, totalRows, ListDateColNullable,
		)
	}

	panic(fmt.Sprintf("shiftByGroups: unsupported column type %T", col))
}

func shiftTyped[T any](
	src *typedCol[T],
	n int,
	name string,
	groups [][]int,
	totalRows int,
	nullable func(string, []T, []bool) (Column, error),
) (Column, error) {
	outData := make([]T, totalRows)
	outValid := make([]bool, totalRows)

	for _, indices := range groups {
		m := len(indices)

		for pos := range m {
			srcPos := pos - n
			origIdx := indices[pos]
			if srcPos < 0 || srcPos >= m {
				continue
			}

			srcOrigIdx := indices[srcPos]
			if src.hasNulls && !src.valid.IsSet(srcOrigIdx) {
				continue
			}

			outData[origIdx] = src.data[srcOrigIdx]
			outValid[origIdx] = true
		}
	}

	return nullable(name, outData, outValid)
}
