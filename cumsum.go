package gframe

import "fmt"

// CumSum returns a new nullable column with the cumulative sum of col.
// Nulls stay null and do not change the running sum.
// Supported types: int64, float64, float32, bool (true counts as 1).
func CumSum(col Column, name string) (Column, error) {
	indices := make([]int, col.Len())
	for i := range indices {
		indices[i] = i
	}
	return cumSumByGroups(col, name, [][]int{indices}, col.Len())
}

// CumSumOver returns a new nullable column with the cumulative sum of col
// within each group of groupCol. The sum restarts at zero for each group.
// The row order does not change.
func CumSumOver(col Column, name string, groupCol Column) (Column, error) {
	if col.Len() != groupCol.Len() {
		return nil, fmt.Errorf(
			"cumsum: col and groupCol must have the same length (%d vs %d)",
			col.Len(), groupCol.Len(),
		)
	}
	groups := buildShiftGroups(groupCol)
	return cumSumByGroups(col, name, groups, col.Len())
}

func cumSumByGroups(
	col Column, name string, groups [][]int, totalRows int,
) (Column, error) {
	switch c := col.(type) {
	case *Int64Column:
		return cumSumTyped(
			&c.typedCol, name, groups, totalRows, Int64ColNullable,
		)
	case *Float64Column:
		return cumSumTyped(
			&c.typedCol, name, groups, totalRows, Float64ColNullable,
		)
	case *Float32Column:
		return cumSumTyped(
			&c.typedCol, name, groups, totalRows, Float32ColNullable,
		)
	case *BoolColumn:
		return cumSumBool(
			&c.typedCol, name, groups, totalRows,
		)
	case *StringColumn, *DateColumn,
		*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
		*ListStringColumn, *ListBoolColumn, *ListDateColumn:
		return nil, fmt.Errorf("cumsum: unsupported column type %T", col)
	}
	return nil, fmt.Errorf("cumsum: unsupported column type %T", col)
}

func cumSumTyped[T Numeric](
	src *typedCol[T], name string, groups [][]int, totalRows int,
	nullable func(string, []T, []bool) (Column, error),
) (Column, error) {
	outData := make([]T, totalRows)
	outValid := make([]bool, totalRows)

	for _, indices := range groups {
		var acc T
		for _, origIdx := range indices {
			if src.IsNull(origIdx) {
				continue
			}
			acc += src.data[origIdx]
			outData[origIdx] = acc
			outValid[origIdx] = true
		}
	}

	return nullable(name, outData, outValid)
}

func cumSumBool(
	src *typedCol[bool], name string, groups [][]int, totalRows int,
) (Column, error) {
	outData := make([]int64, totalRows)
	outValid := make([]bool, totalRows)

	for _, indices := range groups {
		var acc int64
		for _, origIdx := range indices {
			if src.IsNull(origIdx) {
				continue
			}
			if src.data[origIdx] {
				acc++
			}
			outData[origIdx] = acc
			outValid[origIdx] = true
		}
	}

	return Int64ColNullable(name, outData, outValid)
}
