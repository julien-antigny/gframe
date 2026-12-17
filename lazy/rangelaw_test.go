package lazy

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type rangeLawSuite struct {
	suite.Suite
}

func (suite *rangeLawSuite) TestExtractComparison() {
	type TestCase struct {
		Name     string
		Expr     Expr
		Expected comparison
		Ok       bool
	}

	tests := []TestCase{
		{
			Name:     "column op literal is extracted as-is",
			Expr:     Col("a").Gt(1).Unwrap(),
			Expected: comparison{column: "a", op: OpGt, value: 1},
			Ok:       true,
		},
		{
			Name:     "literal op column flips Gt to Lt",
			Expr:     Lit(1).Gt(Col("a")).Unwrap(),
			Expected: comparison{column: "a", op: OpLt, value: 1},
			Ok:       true,
		},
		{
			Name:     "literal op column flips Lt to Gt",
			Expr:     Lit(1).Lt(Col("a")).Unwrap(),
			Expected: comparison{column: "a", op: OpGt, value: 1},
			Ok:       true,
		},
		{
			Name:     "literal op column flips Gte to Lte",
			Expr:     Lit(1).Gte(Col("a")).Unwrap(),
			Expected: comparison{column: "a", op: OpLte, value: 1},
			Ok:       true,
		},
		{
			Name:     "literal op column flips Lte to Gte",
			Expr:     Lit(1).Lte(Col("a")).Unwrap(),
			Expected: comparison{column: "a", op: OpGte, value: 1},
			Ok:       true,
		},
		{
			Name:     "literal op column keeps Eq unchanged",
			Expr:     Lit(1).Eq(Col("a")).Unwrap(),
			Expected: comparison{column: "a", op: OpEq, value: 1},
			Ok:       true,
		},
		{
			Name:     "literal op column keeps Ne unchanged",
			Expr:     Lit(1).Ne(Col("a")).Unwrap(),
			Expected: comparison{column: "a", op: OpNe, value: 1},
			Ok:       true,
		},
		{
			Name: "column vs column is not extractable",
			Expr: BinaryExpr{
				Left:  ColumnExpr{Name: "a"},
				Right: ColumnExpr{Name: "b"},
				Op:    OpGt,
			},
			Ok: false,
		},
		{
			Name: "literal vs literal is not extractable",
			Expr: BinaryExpr{
				Left:  LiteralExpr{Value: 1},
				Right: LiteralExpr{Value: 2},
				Op:    OpGt,
			},
			Ok: false,
		},
		{
			Name: "non-binary Expression is not extractable",
			Expr: ColumnExpr{Name: "a"},
			Ok:   false,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			res, ok := extractComparison(tt.Expr)
			suite.Equal(tt.Ok, ok)

			if tt.Ok {
				suite.Equal(tt.Expected, res)
			}
		})
	}
}

func (suite *rangeLawSuite) TestCompareLiterals() {
	date := func(y int) time.Time {
		return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC)
	}

	type TestCase struct {
		Name     string
		Left     any
		Right    any
		Expected comparisonResult
	}

	tests := []TestCase{
		{
			Name:     "int less",
			Left:     1,
			Right:    2,
			Expected: comparisonLess,
		},
		{
			Name:     "int equal",
			Left:     2,
			Right:    2,
			Expected: comparisonEqual,
		},
		{
			Name:     "int greater",
			Left:     3,
			Right:    2,
			Expected: comparisonGreater,
		},
		{
			Name:     "int64 comparison",
			Left:     int64(5),
			Right:    int64(1),
			Expected: comparisonGreater,
		},
		{
			Name:     "float64 comparison",
			Left:     1.5,
			Right:    2.5,
			Expected: comparisonLess,
		},
		{
			Name:     "string comparison",
			Left:     "a",
			Right:    "b",
			Expected: comparisonLess,
		},
		{
			Name:     "bool equal",
			Left:     true,
			Right:    true,
			Expected: comparisonEqual,
		},
		{
			Name:     "bool not equal",
			Left:     true,
			Right:    false,
			Expected: comparisonGreater,
		},
		{
			Name:     "time.Time comparison",
			Left:     date(2020),
			Right:    date(2021),
			Expected: comparisonLess,
		},
		{
			Name:     "mismatched types",
			Left:     1,
			Right:    "1",
			Expected: comparisonIncomparable,
		},
		{
			Name:     "unsupported type",
			Left:     []int{1},
			Right:    []int{1},
			Expected: comparisonIncomparable,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			suite.Equal(tt.Expected, compareLiterals(tt.Left, tt.Right))
		})
	}
}

func (suite *rangeLawSuite) TestApplyRangeLaw() {
	type TestCase struct {
		Name     string
		Left     Expr
		Right    Expr
		Op       Operator
		Expected Expr
	}

	tests := []TestCase{
		{
			Name:     "not an AND: rule does not apply",
			Left:     Col("a").Gt(1).Unwrap(),
			Right:    Col("a").Gt(5).Unwrap(),
			Op:       OpOr,
			Expected: nil,
		},
		{
			Name:     "different columns: rule does not apply",
			Left:     Col("a").Gt(1).Unwrap(),
			Right:    Col("b").Gt(5).Unwrap(),
			Op:       OpAnd,
			Expected: nil,
		},
		{
			Name:     "not comparisons: rule does not apply",
			Left:     ColumnExpr{Name: "a"},
			Right:    ColumnExpr{Name: "b"},
			Op:       OpAnd,
			Expected: nil,
		},
		{
			Name:     "incomparable literal types: rule does not apply",
			Left:     Col("a").Gt(1).Unwrap(),
			Right:    Col("a").Gt("x").Unwrap(),
			Op:       OpAnd,
			Expected: nil,
		},
		{
			Name:     "lower bounds: bigger literal wins",
			Left:     Col("a").Gt(1).Unwrap(),
			Right:    Col("a").Gt(5).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Gt(5).Unwrap(),
		},
		{
			Name:     "lower bounds tie: strict Gt beats inclusive Gte",
			Left:     Col("a").Gte(5).Unwrap(),
			Right:    Col("a").Gt(5).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Gt(5).Unwrap(),
		},
		{
			Name:     "lower bounds tie: both inclusive is a no-op",
			Left:     Col("a").Gte(5).Unwrap(),
			Right:    Col("a").Gte(5).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Gte(5).Unwrap(),
		},
		{
			Name:     "upper bounds: smaller literal wins",
			Left:     Col("a").Lt(10).Unwrap(),
			Right:    Col("a").Lt(3).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Lt(3).Unwrap(),
		},
		{
			Name:     "upper bounds tie: strict Lt beats inclusive Lte",
			Left:     Col("a").Lte(5).Unwrap(),
			Right:    Col("a").Lt(5).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Lt(5).Unwrap(),
		},
		{
			Name:     "lower > upper: contradiction",
			Left:     Col("a").Gt(5).Unwrap(),
			Right:    Col("a").Lt(3).Unwrap(),
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "lower == upper with a strict side: contradiction",
			Left:     Col("a").Gt(5).Unwrap(),
			Right:    Col("a").Lte(5).Unwrap(),
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "lower == upper both inclusive: valid single point, no-op",
			Left:     Col("a").Gte(5).Unwrap(),
			Right:    Col("a").Lte(5).Unwrap(),
			Op:       OpAnd,
			Expected: nil,
		},
		{
			Name:     "lower < upper: valid non-empty range, no-op",
			Left:     Col("a").Gt(1).Unwrap(),
			Right:    Col("a").Lt(10).Unwrap(),
			Op:       OpAnd,
			Expected: nil,
		},
		{
			Name:     "upper then lower (reversed order): contradiction still detected",
			Left:     Col("a").Lt(3).Unwrap(),
			Right:    Col("a").Gt(5).Unwrap(),
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "literal-on-left normalizes before combining with a lower bound",
			Left:     Lit(1).Lt(Col("a")).Unwrap(), // 1 < a  <=>  a > 1
			Right:    Col("a").Gt(5).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Gt(5).Unwrap(),
		},
		{
			Name:     "Eq/Eq with different values: contradiction",
			Left:     Col("a").Eq(1).Unwrap(),
			Right:    Col("a").Eq(2).Unwrap(),
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "Eq/Eq with same value: no-op",
			Left:     Col("a").Eq(1).Unwrap(),
			Right:    Col("a").Eq(1).Unwrap(),
			Op:       OpAnd,
			Expected: nil,
		},
		{
			Name:     "Ne is out of scope: no-op",
			Left:     Col("a").Ne(1).Unwrap(),
			Right:    Col("a").Gt(5).Unwrap(),
			Op:       OpAnd,
			Expected: nil,
		},
		{
			Name:     "Eq satisfies Gt bound: bound is redundant",
			Left:     Col("a").Eq(5).Unwrap(),
			Right:    Col("a").Gt(3).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Eq(5).Unwrap(),
		},
		{
			Name:     "Eq violates Gt bound: contradiction",
			Left:     Col("a").Eq(5).Unwrap(),
			Right:    Col("a").Gt(10).Unwrap(),
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "Eq exactly at a strict Gt boundary: contradiction",
			Left:     Col("a").Eq(5).Unwrap(),
			Right:    Col("a").Gt(5).Unwrap(),
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "Eq exactly at an inclusive Gte boundary: bound is redundant",
			Left:     Col("a").Eq(5).Unwrap(),
			Right:    Col("a").Gte(5).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Eq(5).Unwrap(),
		},
		{
			Name:     "Eq violates Lt bound: contradiction",
			Left:     Col("a").Eq(5).Unwrap(),
			Right:    Col("a").Lt(3).Unwrap(),
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "Eq satisfies Lte bound: bound is redundant",
			Left:     Col("a").Eq(5).Unwrap(),
			Right:    Col("a").Lte(5).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Eq(5).Unwrap(),
		},
		{
			Name:     "bound on the left, Eq on the right, still detected",
			Left:     Col("a").Gt(3).Unwrap(),
			Right:    Col("a").Eq(5).Unwrap(),
			Op:       OpAnd,
			Expected: Col("a").Eq(5).Unwrap(),
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			suite.Equal(tt.Expected, applyRangeLaw(tt.Left, tt.Right, tt.Op))
		})
	}
}

func TestRangeLawSuite(t *testing.T) {
	suite.Run(t, new(rangeLawSuite))
}
