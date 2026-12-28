package gframe

import (
	"cmp"
	"errors"
	"fmt"
	"time"

	"github.com/julien-antigny/gframe/internal/bitmap"
	"github.com/julien-antigny/gframe/lazy"
)

// ScanSource is a data source for a LazyFrame.
// If columns is nil, it reads all columns.
// Otherwise it reads only the given columns, so an empty slice reads none.
type ScanSource interface {
	Scan(columns []string) (*DataFrame, error)
}

// LimitedScanSource is a source that can read a limited number of rows.
// The optimizer calls ScanLimit(..., 0) to get the schema without reading rows.
type LimitedScanSource interface {
	ScanLimit(columns []string, limit int) (*DataFrame, error)
}

// RangeScanSource is a source that can skip data outside the given ranges.
// ScanRange may return extra rows, so callers must still apply the filter.
type RangeScanSource interface {
	ScanRange(columns []string, ranges map[string]lazy.Range) (*DataFrame, error)
}

// ChunkedScanSource is a source that can be read chunk by chunk.
// ScanChunks stops at the first error returned by the callback.
type ChunkedScanSource interface {
	ScanChunks(columns []string, fn func(chunk *DataFrame) error) error
}

// LazyFrame is a DataFrame computation that runs only when collected.
type LazyFrame struct {
	plan lazy.LogicalPlan
}

// NewLazyFrame creates a LazyFrame backed by source.
func NewLazyFrame(source ScanSource) *LazyFrame {
	return &LazyFrame{
		plan: lazy.ScanPlan{
			Source: source,
		},
	}
}

// Lazy returns a LazyFrame backed by df.
func (df *DataFrame) Lazy() *LazyFrame {
	return &LazyFrame{
		plan: lazy.ScanPlan{Source: df},
	}
}

// Filter adds a filter to the lazy plan.
func (l *LazyFrame) Filter(expr lazy.Expr) *LazyFrame {
	return &LazyFrame{
		plan: lazy.FilterPlan{
			Input:     l.plan,
			Predicate: expr,
		},
	}
}

// Select adds a column selection to the lazy plan.
func (l *LazyFrame) Select(cols ...string) *LazyFrame {
	return &LazyFrame{
		plan: lazy.ProjectPlan{
			Input:   l.plan,
			Columns: cols,
		},
	}
}

// Limit keeps the first n rows.
// Right after a scan, it reads only n rows from the source.
// Limit(0) reads no rows: it is useful to get the schema.
func (l *LazyFrame) Limit(n int) *LazyFrame {
	return &LazyFrame{
		plan: lazy.LimitPlan{
			Input: l.plan,
			N:     n,
		},
	}
}

// LazyGroupedFrame is the result of LazyFrame.GroupBy.
type LazyGroupedFrame struct {
	input lazy.LogicalPlan
	by    []string
}

// GroupBy groups rows by the distinct combinations of values in cols.
// Call Agg on the result to get a *LazyFrame.
func (l *LazyFrame) GroupBy(cols ...string) *LazyGroupedFrame {
	return &LazyGroupedFrame{input: l.plan, by: cols}
}

// Agg adds aggregations to the lazy plan.
// Chunked sources are aggregated chunk by chunk. Others are loaded in full first.
func (g *LazyGroupedFrame) Agg(aggs ...Aggregator) *LazyFrame {
	return &LazyFrame{
		plan: lazy.GroupByPlan{
			Input: g.input,
			By:    g.by,
			Aggs:  aggs,
		},
	}
}

// Collect optimizes and runs the lazy plan, then returns the result.
func (l *LazyFrame) Collect() (*DataFrame, error) {
	plan, err := lazy.Optimize(l.plan)
	if err != nil {
		return nil, err
	}
	return execPlan(plan, plan)
}

// CollectChunks runs the lazy plan and calls fn for each result chunk.
// If the plan cannot be streamed, it calls fn once with the full result.
// If the source is empty, it calls fn once with an empty DataFrame
// that has the correct schema.
// It stops at the first error returned by fn.
func (l *LazyFrame) CollectChunks(fn func(*DataFrame) error) error {
	plan, err := lazy.Optimize(l.plan)
	if err != nil {
		return err
	}

	if src, transform, ok := chunkedPipeline(plan); ok {
		cols, err := requiredColumnsSlice(plan)
		if err != nil {
			return err
		}

		called := false
		err = src.ScanChunks(cols, func(chunk *DataFrame) error {
			chunk, err := transform(chunk)
			if err != nil {
				return err
			}
			called = true
			return fn(chunk)
		})
		if err != nil {
			return err
		}

		if !called {
			empty, err := emptySourceResult(src, cols)
			if err != nil {
				return err
			}
			empty, err = transform(empty)
			if err != nil {
				return err
			}
			return fn(empty)
		}
		return nil
	}

	df, err := execPlan(plan, plan)
	if err != nil {
		return err
	}
	return fn(df)
}

func compareColumns[T any](
	left, right *typedCol[T], op lazy.Operator, cmpFn func(a, b T) int,
) (Column, error) {
	n := left.Len()
	data := make([]bool, n)

	for i := range n {
		if left.IsNull(i) || right.IsNull(i) {
			data[i] = false
			continue
		}

		c := cmpFn(left.data[i], right.data[i])

		switch op {
		case lazy.OpEq:
			data[i] = c == 0
		case lazy.OpNe:
			data[i] = c != 0
		case lazy.OpGt:
			data[i] = c > 0
		case lazy.OpLt:
			data[i] = c < 0
		case lazy.OpGte:
			data[i] = c >= 0
		case lazy.OpLte:
			data[i] = c <= 0
		default:
			return nil, fmt.Errorf("unsupported comparison operator %v", op)
		}
	}

	return BoolCol("", data), nil
}

func isArithOp(op lazy.Operator) bool {
	switch op {
	case lazy.OpAdd, lazy.OpSub, lazy.OpMul, lazy.OpDiv:
		return true
	}

	return false
}

// applyArith computes a op b for one row.
func applyArith[T Numeric](op lazy.Operator, a, b T) (T, error) {
	switch op {
	case lazy.OpAdd:
		return a + b, nil
	case lazy.OpSub:
		return a - b, nil
	case lazy.OpMul:
		return a * b, nil
	case lazy.OpDiv:
		return a / b, nil
	default:
		var zero T
		return zero, fmt.Errorf("lazy: unsupported arithmetic operator %v", op)
	}
}

// arithColumns applies +, -, * or / row by row to two numeric columns
// of the same type.
func arithColumns[T Numeric](
	left, right *typedCol[T], op lazy.Operator,
	col func(string, []T) Column,
	colNullable func(string, []T, []bool) (Column, error),
) (Column, error) {
	n := left.Len()
	data := make([]T, n)

	if !left.hasNulls && !right.hasNulls {
		for i := range n {
			v, err := applyArith(op, left.data[i], right.data[i])
			if err != nil {
				return nil, err
			}
			data[i] = v
		}
		return col("", data), nil
	}

	valid := make([]bool, n)
	for i := range n {
		if left.IsNull(i) || right.IsNull(i) {
			continue
		}
		v, err := applyArith(op, left.data[i], right.data[i])
		if err != nil {
			return nil, err
		}
		data[i] = v
		valid[i] = true
	}
	return colNullable("", data, valid)
}

func int64ColToFloat64(c *typedCol[int64]) *typedCol[float64] {
	data := make([]float64, len(c.data))
	for i, v := range c.data {
		data[i] = float64(v)
	}

	return &typedCol[float64]{
		name:     c.name,
		data:     data,
		valid:    c.valid,
		hasNulls: c.hasNulls,
	}
}

func compareBoolColumns(
	left, right *typedCol[bool], op lazy.Operator,
) (Column, error) {
	n := left.Len()
	data := make([]bool, n)

	for i := range n {
		if left.IsNull(i) || right.IsNull(i) {
			data[i] = false
			continue
		}

		a, b := left.data[i], right.data[i]
		switch op {
		case lazy.OpEq:
			data[i] = a == b
		case lazy.OpNe:
			data[i] = a != b
		case lazy.OpAnd:
			data[i] = a && b
		case lazy.OpOr:
			data[i] = a || b
		case lazy.OpXor:
			data[i] = a != b
		default:
			return nil, fmt.Errorf(
				"unsupported operator %v for bool columns", op,
			)
		}
	}

	return BoolCol("", data), nil
}

func broadcastColumn[T any](
	value T, n int, colConstructor func(name string, data []T) Column,
) Column {
	data := make([]T, n)
	for i := range data {
		data[i] = value
	}

	return colConstructor("", data)
}

func literalToColumn(value any, n int) (Column, error) {
	switch v := value.(type) {
	case int:
		return broadcastColumn(int64(v), n, Int64Col), nil
	case int64:
		return broadcastColumn(v, n, Int64Col), nil
	case float64:
		return broadcastColumn(v, n, Float64Col), nil
	case string:
		return broadcastColumn(v, n, StringCol), nil
	case bool:
		return broadcastColumn(v, n, BoolCol), nil
	case time.Time:
		return broadcastColumn(v, n, DateCol), nil
	default:
		return nil, fmt.Errorf("lazy: unsupported literal type %T", value)
	}
}

func notBoolColumn(col *typedCol[bool]) Column {
	data := make([]bool, len(col.data))

	for i, value := range col.data {
		if col.IsNull(i) {
			continue
		}

		data[i] = !value
	}

	return BoolCol("", data)
}

func negColumn[T Numeric](
	col *typedCol[T], colConstructor func(string, []T) Column,
) Column {
	data := make([]T, col.Len())
	for i := range data {
		if !col.IsNull(i) {
			data[i] = -col.data[i]
		}
	}
	return colConstructor("", data)
}

func evalExpr(e lazy.Expr, df *DataFrame) (Column, error) {
	switch node := e.(type) {
	case lazy.ExprBuilder:
		return evalExpr(node.Unwrap(), df)
	case lazy.ColumnExpr:
		return df.Column(node.Name)
	case lazy.BinaryExpr:
		left, err := evalExpr(node.Left, df)
		if err != nil {
			return nil, err
		}

		right, err := evalExpr(node.Right, df)
		if err != nil {
			return nil, err
		}

		if left.Type() != right.Type() {
			return nil, fmt.Errorf(
				"lazy: type mismatch: %v vs %v", left.Type(), right.Type(),
			)
		}

		switch l := left.(type) {
		case *Float64Column:
			r := right.(*Float64Column)
			if isArithOp(node.Op) {
				return arithColumns(
					&l.typedCol, &r.typedCol, node.Op,
					Float64Col, Float64ColNullable,
				)
			}
			return compareColumns(
				&l.typedCol, &r.typedCol, node.Op, cmp.Compare[float64],
			)

		case *Int64Column:
			r := right.(*Int64Column)
			if node.Op == lazy.OpDiv {
				return arithColumns(
					int64ColToFloat64(&l.typedCol),
					int64ColToFloat64(&r.typedCol),
					node.Op, Float64Col, Float64ColNullable,
				)
			}
			if isArithOp(node.Op) {
				return arithColumns(
					&l.typedCol, &r.typedCol, node.Op,
					Int64Col, Int64ColNullable,
				)
			}
			return compareColumns(
				&l.typedCol, &r.typedCol, node.Op, cmp.Compare[int64],
			)

		case *StringColumn:
			switch node.Op {
			case lazy.OpGt, lazy.OpLt, lazy.OpGte, lazy.OpLte:
				return nil, errors.New(
					"operator Gt/Lt is not supported for string columns",
				)
			}

			r := right.(*StringColumn)
			return compareColumns(
				&l.typedCol, &r.typedCol, node.Op, cmp.Compare[string],
			)

		case *BoolColumn:
			switch node.Op {
			case lazy.OpGt, lazy.OpLt, lazy.OpGte, lazy.OpLte:
				return nil, errors.New(
					"operator Gt/Lt is not supported for boolean columns",
				)
			}

			r := right.(*BoolColumn)
			return compareBoolColumns(
				&l.typedCol, &r.typedCol, node.Op,
			)

		case *DateColumn:
			r := right.(*DateColumn)
			return compareColumns(
				&l.typedCol, &r.typedCol, node.Op, time.Time.Compare,
			)

		case *Float32Column:
			r := right.(*Float32Column)
			if isArithOp(node.Op) {
				return arithColumns(
					&l.typedCol, &r.typedCol, node.Op,
					Float32Col, Float32ColNullable,
				)
			}
			return compareColumns(
				&l.typedCol, &r.typedCol, node.Op, cmp.Compare[float32],
			)

		case *ListInt64Column, *ListFloat64Column, *ListFloat32Column,
			*ListStringColumn, *ListBoolColumn, *ListDateColumn:
			return nil, fmt.Errorf(
				"lazy: unsupported column type %T for binary op", left,
			)
		}
		return nil, fmt.Errorf(
			"lazy: unsupported column type %T for binary op", left,
		)

	case lazy.LiteralExpr:
		return literalToColumn(node.Value, df.NumRows())

	case lazy.UnaryExpr:
		operand, err := evalExpr(node.Expr, df)
		if err != nil {
			return nil, err
		}

		switch node.Op {

		case lazy.OpNot:
			boolCol, ok := operand.(*BoolColumn)
			if !ok {
				return nil, fmt.Errorf(
					"lazy: operator Not requires a bool column, got %T", operand,
				)
			}
			return notBoolColumn(&boolCol.typedCol), nil

		case lazy.OpNeg:
			switch c := operand.(type) {
			case *Float64Column:
				return negColumn(&c.typedCol, Float64Col), nil
			case *Int64Column:
				return negColumn(&c.typedCol, Int64Col), nil
			case *Float32Column:
				return negColumn(&c.typedCol, Float32Col), nil
			case *StringColumn, *BoolColumn, *DateColumn,
				*ListInt64Column, *ListFloat64Column, *ListFloat32Column,
				*ListStringColumn, *ListBoolColumn, *ListDateColumn:
				return nil, fmt.Errorf(
					"lazy: operator Neg does not support column type %T", operand,
				)
			}

			panic(fmt.Sprintf("evalExpr: unsupported column type %T", operand))

		default:
			return nil, fmt.Errorf(
				"lazy: unsupported operator type %T", node.Op,
			)
		}

	default:
		return nil, fmt.Errorf("lazy: evalExpr not implemented yet (%T)", e)
	}
}

func boolColumnToBitmap(col *BoolColumn) bitmap.Bitmap {
	bitMap := bitmap.New(col.Len())

	for i, value := range col.data {
		if value {
			bitMap.Set(i)
		}
	}

	return bitMap
}

// requiredColumnsSlice returns the columns required by root as a slice,
// ready to pass to a scan source.
func requiredColumnsSlice(root lazy.LogicalPlan) ([]string, error) {
	if !lazy.HasProjection(root) {
		return nil, nil
	}

	requiredCols, err := lazy.RequiredColumns(root)
	if err != nil {
		return nil, err
	}

	cols := make([]string, 0, len(requiredCols))
	for col := range requiredCols {
		cols = append(cols, col)
	}
	return cols, nil
}

// execLimit runs a LimitPlan. Right after a scan, it asks the source
// for n rows only. Otherwise, it runs the input and keeps n rows.
func execLimit(node lazy.LimitPlan, root lazy.LogicalPlan) (*DataFrame, error) {
	if node.N < 0 {
		return nil, fmt.Errorf("lazy: negative limit %d", node.N)
	}

	if scan, ok := node.Input.(lazy.ScanPlan); ok {
		if src, ok := scan.Source.(LimitedScanSource); ok {
			cols, err := requiredColumnsSlice(root)
			if err != nil {
				return nil, err
			}
			return src.ScanLimit(cols, node.N)
		}
	}

	input, err := execPlan(node.Input, root)
	if err != nil {
		return nil, err
	}
	return input.Slice(0, min(node.N, input.NumRows()))
}

// execFilterInput runs the input of a FilterPlan.
func execFilterInput(
	node lazy.FilterPlan, root lazy.LogicalPlan,
) (*DataFrame, error) {
	scan, ok := node.Input.(lazy.ScanPlan)
	if !ok {
		return execPlan(node.Input, root)
	}

	src, ok := scan.Source.(RangeScanSource)
	if !ok {
		return execPlan(node.Input, root)
	}

	cols, err := requiredColumnsSlice(root)
	if err != nil {
		return nil, err
	}

	return src.ScanRange(cols, lazy.RequiredRanges(node.Predicate))
}

func applyFilter(df *DataFrame, predicate lazy.Expr) (*DataFrame, error) {
	result, err := evalExpr(predicate, df)
	if err != nil {
		return nil, err
	}

	boolCol, ok := result.(*BoolColumn)
	if !ok {
		return nil, fmt.Errorf(
			"lazy: filter predicate must produce a bool column, got %T",
			result,
		)
	}

	mask := boolColumnToBitmap(boolCol)
	return df.sliceByMask(mask)
}

// chunkedPipeline returns the chunked source of a Scan/Filter/Project plan
// and the function to apply to each chunk.
func chunkedPipeline(
	plan lazy.LogicalPlan,
) (src ChunkedScanSource, transform func(*DataFrame) (*DataFrame, error), ok bool) {
	switch node := plan.(type) {
	case lazy.ScanPlan:
		src, ok := node.Source.(ChunkedScanSource)
		if !ok {
			return nil, nil, false
		}
		return src, func(df *DataFrame) (*DataFrame, error) {
			return df, nil
		}, true

	case lazy.FilterPlan:
		src, inner, ok := chunkedPipeline(node.Input)
		if !ok {
			return nil, nil, false
		}
		return src, func(df *DataFrame) (*DataFrame, error) {
			df, err := inner(df)
			if err != nil {
				return nil, err
			}
			return applyFilter(df, node.Predicate)
		}, true

	case lazy.ProjectPlan:
		src, inner, ok := chunkedPipeline(node.Input)
		if !ok {
			return nil, nil, false
		}
		return src, func(df *DataFrame) (*DataFrame, error) {
			df, err := inner(df)
			if err != nil {
				return nil, err
			}
			return df.Select(node.Columns...)
		}, true

	default:
		return nil, nil, false
	}
}

// emptySourceResult returns an empty DataFrame with the correct schema for cols.
// It uses a scan limited to zero rows if possible, or Scan and Slice otherwise.
func emptySourceResult(
	src ChunkedScanSource, cols []string,
) (*DataFrame, error) {
	switch s := src.(type) {
	case LimitedScanSource:
		return s.ScanLimit(cols, 0)

	case ScanSource:
		full, err := s.Scan(cols)
		if err != nil {
			return nil, err
		}
		return full.Slice(0, 0)

	default:
		return nil, fmt.Errorf(
			"lazy: chunked source %T implements neither LimitedScanSource "+
				"nor ScanSource, cannot recover a schema with zero chunks",
			src,
		)
	}
}

// groupByScanColumns returns the source columns needed by a GroupBy:
// group keys, aggregation inputs and columns used by nested plans.
func groupByScanColumns(
	input lazy.LogicalPlan, by []string, aggs []Aggregator,
) ([]string, error) {
	groupCols := append([]string(nil), by...)
	for _, a := range aggs {
		if c := a.col; c != "" {
			groupCols = append(groupCols, c)
		}
	}

	return requiredColumnsSlice(
		lazy.ProjectPlan{
			Columns: groupCols,
			Input:   input,
		},
	)
}

// execChunkedGroupBy aggregates chunks one at a time.
// It keeps only the group states and the current chunk in memory.
// If the source is empty, it aggregates an empty DataFrame
// with the correct schema.
func execChunkedGroupBy(
	src ChunkedScanSource, cols []string,
	transform func(*DataFrame) (*DataFrame, error),
	by []string, aggs []Aggregator,
) (*DataFrame, error) {
	sg, err := newStreamGroupBy(by, aggs...)
	if err != nil {
		return nil, err
	}

	folded := false
	err = src.ScanChunks(cols, func(chunk *DataFrame) error {
		chunk, err := transform(chunk)
		if err != nil {
			return err
		}
		folded = true
		return sg.foldChunk(chunk)
	})
	if err != nil {
		return nil, err
	}

	if !folded {
		empty, err := emptySourceResult(src, cols)
		if err != nil {
			return nil, err
		}
		empty, err = transform(empty)
		if err != nil {
			return nil, err
		}
		return empty.GroupBy(by...).Agg(aggs...)
	}

	return sg.finish()
}

func execPlan(plan, root lazy.LogicalPlan) (*DataFrame, error) {
	switch node := plan.(type) {
	case lazy.ScanPlan:
		switch src := node.Source.(type) {
		case *DataFrame:
			return src, nil
		case ScanSource:
			cols, err := requiredColumnsSlice(root)
			if err != nil {
				return nil, err
			}
			return src.Scan(cols)

		default:
			return nil, fmt.Errorf(
				"lazy: unsupported scan source %T", node.Source,
			)
		}

	case lazy.EmptyPlan:
		cols, err := requiredColumnsSlice(root)
		if err != nil {
			return nil, err
		}

		switch src := node.Source.(type) {
		case *DataFrame:
			return src.Slice(0, 0)

		case LimitedScanSource:
			return src.ScanLimit(cols, 0)

		case ScanSource:
			full, err := src.Scan(cols)
			if err != nil {
				return nil, err
			}
			return full.Slice(0, 0)

		default:
			return nil, fmt.Errorf(
				"lazy: unsupported scan source %T", node.Source,
			)
		}

	case lazy.FilterPlan:
		input, err := execFilterInput(node, root)
		if err != nil {
			return nil, err
		}
		return applyFilter(input, node.Predicate)

	case lazy.ProjectPlan:
		input, err := execPlan(node.Input, root)
		if err != nil {
			return nil, err
		}
		return input.Select(node.Columns...)

	case lazy.GroupByPlan:
		aggs, ok := node.Aggs.([]Aggregator)
		if !ok {
			return nil, fmt.Errorf(
				"lazy: GroupByPlan.Aggs has unexpected type %T", node.Aggs,
			)
		}

		if src, transform, ok := chunkedPipeline(node.Input); ok {
			cols, err := groupByScanColumns(node.Input, node.By, aggs)
			if err != nil {
				return nil, err
			}
			return execChunkedGroupBy(src, cols, transform, node.By, aggs)
		}

		input, err := execPlan(node.Input, node.Input)
		if err != nil {
			return nil, err
		}
		return input.GroupBy(node.By...).Agg(aggs...)

	case lazy.LimitPlan:
		return execLimit(node, root)

	default:
		return nil, fmt.Errorf("lazy: unsupported plan node %T", plan)
	}

}
