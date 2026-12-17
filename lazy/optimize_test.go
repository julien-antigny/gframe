package lazy

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type optimizeSuite struct {
	suite.Suite
}

func (suite *optimizeSuite) TestOptimize() {
	type TestCase struct {
		Name     string
		Plan     LogicalPlan
		Expected LogicalPlan
	}

	tests := []TestCase{
		{
			Name:     "scan alone is untouched",
			Plan:     ScanPlan{},
			Expected: ScanPlan{},
		},
		{
			Name: "single filter is untouched",
			Plan: FilterPlan{
				Input:     ScanPlan{},
				Predicate: Col("a").Gt(3),
			},
			Expected: FilterPlan{
				Input:     ScanPlan{},
				Predicate: Col("a").Gt(3).Unwrap(),
			},
		},
		{
			Name: "two chained filters fuse into one",
			Plan: FilterPlan{
				Input: FilterPlan{
					Input:     ScanPlan{},
					Predicate: Col("a").Gt(1),
				},
				Predicate: Col("b").Lt(2),
			},
			Expected: FilterPlan{
				Input: ScanPlan{},
				Predicate: BinaryExpr{
					Left:  Col("a").Gt(1).Unwrap(),
					Right: Col("b").Lt(2).Unwrap(),
					Op:    OpAnd,
				},
			},
		},
		{
			Name: "three chained filters fuse left-associatively",
			Plan: FilterPlan{
				Input: FilterPlan{
					Input: FilterPlan{
						Input:     ScanPlan{},
						Predicate: Col("a").Gt(1),
					},
					Predicate: Col("b").Lt(2),
				},
				Predicate: Col("c").Eq(3),
			},
			Expected: FilterPlan{
				Input: ScanPlan{},
				Predicate: BinaryExpr{
					Left: BinaryExpr{
						Left:  Col("a").Gt(1).Unwrap(),
						Right: Col("b").Lt(2).Unwrap(),
						Op:    OpAnd,
					},
					Right: Col("c").Eq(3).Unwrap(),
					Op:    OpAnd,
				},
			},
		},
		{
			Name: "filter separated by a project is pushed down and fuses",
			Plan: FilterPlan{
				Input: ProjectPlan{
					Input: FilterPlan{
						Input:     ScanPlan{},
						Predicate: Col("a").Gt(1),
					},
					Columns: []string{"a", "b"},
				},
				Predicate: Col("b").Lt(2),
			},
			Expected: ProjectPlan{
				Input: FilterPlan{
					Input: ScanPlan{},
					Predicate: BinaryExpr{
						Left:  Col("a").Gt(1).Unwrap(),
						Right: Col("b").Lt(2).Unwrap(),
						Op:    OpAnd,
					},
				},
				Columns: []string{"a", "b"},
			},
		},
		{
			Name: "filter above a project with no filter beneath is pushed down alone",
			Plan: FilterPlan{
				Input: ProjectPlan{
					Input:   ScanPlan{},
					Columns: []string{"a", "b"},
				},
				Predicate: Col("b").Lt(2),
			},
			Expected: ProjectPlan{
				Input: FilterPlan{
					Input:     ScanPlan{},
					Predicate: Col("b").Lt(2).Unwrap(),
				},
				Columns: []string{"a", "b"},
			},
		},
		{
			Name: "two chained projects fuse, keeping only the outer columns",
			Plan: ProjectPlan{
				Input: ProjectPlan{
					Input:   ScanPlan{},
					Columns: []string{"a", "b", "c"},
				},
				Columns: []string{"b"},
			},
			Expected: ProjectPlan{
				Input:   ScanPlan{},
				Columns: []string{"b"},
			},
		},
		{
			Name: "three chained projects fuse to the outermost columns",
			Plan: ProjectPlan{
				Input: ProjectPlan{
					Input: ProjectPlan{
						Input:   ScanPlan{},
						Columns: []string{"a", "b", "c"},
					},
					Columns: []string{"a", "b"},
				},
				Columns: []string{"b"},
			},
			Expected: ProjectPlan{
				Input:   ScanPlan{},
				Columns: []string{"b"},
			},
		},
		{
			Name: "project directly above a filter does not fuse through it",
			Plan: ProjectPlan{
				Input: FilterPlan{
					Input:     ScanPlan{},
					Predicate: Col("a").Gt(1),
				},
				Columns: []string{"b"},
			},
			Expected: ProjectPlan{
				Input: FilterPlan{
					Input:     ScanPlan{},
					Predicate: Col("a").Gt(1).Unwrap(),
				},
				Columns: []string{"b"},
			},
		},
		{
			Name: "an always-true filter is removed entirely",
			Plan: FilterPlan{
				Input:     ScanPlan{},
				Predicate: Lit(true),
			},
			Expected: ScanPlan{},
		},
		{
			Name: "an always-true filter fused with another leaves just the other predicate",
			Plan: FilterPlan{
				Input: FilterPlan{
					Input:     ScanPlan{},
					Predicate: Lit(true),
				},
				Predicate: Col("a").Gt(1),
			},
			Expected: FilterPlan{
				Input:     ScanPlan{},
				Predicate: Col("a").Gt(1).Unwrap(),
			},
		},
		{
			Name: "identical predicates on separately chained filters dedupe after fusion",
			Plan: FilterPlan{
				Input: FilterPlan{
					Input:     ScanPlan{},
					Predicate: Col("a").Gt(1),
				},
				Predicate: Col("a").Gt(1),
			},
			Expected: FilterPlan{
				Input:     ScanPlan{},
				Predicate: Col("a").Gt(1).Unwrap(),
			},
		},
		{
			Name: "an always-false filter directly above a scan becomes an empty plan",
			Plan: FilterPlan{
				Input:     ScanPlan{Source: "src"},
				Predicate: Lit(false),
			},
			Expected: EmptyPlan{Source: "src"},
		},
		{
			Name: "a contradiction folds to false and becomes an empty plan",
			Plan: FilterPlan{
				Input:     ScanPlan{Source: "src"},
				Predicate: Col("a").Gt(10).And(Col("a").Lt(5)),
			},
			Expected: EmptyPlan{Source: "src"},
		},
		{
			Name: "a filter above an already-empty plan collapses into it",
			Plan: FilterPlan{
				Input: FilterPlan{
					Input:     ScanPlan{Source: "src"},
					Predicate: Lit(false),
				},
				Predicate: Col("a").Gt(1),
			},
			Expected: EmptyPlan{Source: "src"},
		},
		{
			Name:     "empty plan alone is untouched",
			Plan:     EmptyPlan{Source: "src"},
			Expected: EmptyPlan{Source: "src"},
		},
		{
			Name: "group by optimizes its input",
			Plan: GroupByPlan{
				Input: FilterPlan{
					Input: FilterPlan{
						Input:     ScanPlan{},
						Predicate: Col("a").Gt(1),
					},
					Predicate: Col("b").Lt(2),
				},
				By:   []string{"a"},
				Aggs: "aggs",
			},
			Expected: GroupByPlan{
				Input: FilterPlan{
					Input: ScanPlan{},
					Predicate: BinaryExpr{
						Left:  Col("a").Gt(1).Unwrap(),
						Right: Col("b").Lt(2).Unwrap(),
						Op:    OpAnd,
					},
				},
				By:   []string{"a"},
				Aggs: "aggs",
			},
		},
		{
			Name: "filter above a group by is not pushed through it",
			Plan: FilterPlan{
				Input: GroupByPlan{
					Input: ScanPlan{},
					By:    []string{"a"},
					Aggs:  "aggs",
				},
				Predicate: Col("count").Gt(1),
			},
			Expected: FilterPlan{
				Input: GroupByPlan{
					Input: ScanPlan{},
					By:    []string{"a"},
					Aggs:  "aggs",
				},
				Predicate: Col("count").Gt(1).Unwrap(),
			},
		},
		{
			Name: "an always-false filter above a project preserves the project",
			Plan: FilterPlan{
				Input: ProjectPlan{
					Input:   ScanPlan{Source: "src"},
					Columns: []string{"a"},
				},
				Predicate: Lit(false),
			},
			Expected: ProjectPlan{
				Input:   EmptyPlan{Source: "src"},
				Columns: []string{"a"},
			},
		},
		{
			Name: "group by over an always-false-filtered input becomes group by over an empty plan",
			Plan: GroupByPlan{
				Input: FilterPlan{
					Input:     ScanPlan{Source: "src"},
					Predicate: Lit(false),
				},
				By:   []string{"a"},
				Aggs: "aggs",
			},
			Expected: GroupByPlan{
				Input: EmptyPlan{Source: "src"},
				By:    []string{"a"},
				Aggs:  "aggs",
			},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			res, err := Optimize(tt.Plan)
			suite.Require().NoError(err)
			suite.Equal(tt.Expected, res)
		})
	}
}

func (suite *optimizeSuite) TestOptimize_ErrorsOnUnhandledNode() {
	_, err := Optimize(nil)
	suite.Error(err)
}

func (suite *optimizeSuite) TestOptimizeExpr() {
	type TestCase struct {
		Name     string
		Expr     Expr
		Expected Expr
	}

	tests := []TestCase{
		{
			Name:     "column is untouched",
			Expr:     ColumnExpr{Name: "a"},
			Expected: ColumnExpr{Name: "a"},
		},
		{
			Name:     "literal is untouched",
			Expr:     LiteralExpr{Value: 3},
			Expected: LiteralExpr{Value: 3},
		},
		{
			Name:     "expr builder unwraps",
			Expr:     Col("a"),
			Expected: ColumnExpr{Name: "a"},
		},
		{
			Name: "unary descends into its operand",
			Expr: UnaryExpr{
				Expr: BinaryExpr{
					Left:  ColumnExpr{Name: "a"},
					Right: ColumnExpr{Name: "a"},
					Op:    OpAnd,
				},
				Op: OpNot,
			},
			Expected: UnaryExpr{Expr: ColumnExpr{Name: "a"}, Op: OpNot},
		},
		{
			Name: "nested AND collapses bottom-up before combining with outer operand",
			Expr: BinaryExpr{
				Left: BinaryExpr{
					Left:  ColumnExpr{Name: "a"},
					Right: ColumnExpr{Name: "a"},
					Op:    OpAnd,
				},
				Right: ColumnExpr{Name: "b"},
				Op:    OpAnd,
			},
			Expected: BinaryExpr{
				Left:  ColumnExpr{Name: "a"},
				Right: ColumnExpr{Name: "b"},
				Op:    OpAnd,
			},
		},
		{
			Name: "idempotence then identity: (x AND x) AND true -> x",
			Expr: BinaryExpr{
				Left: BinaryExpr{
					Left:  ColumnExpr{Name: "a"},
					Right: ColumnExpr{Name: "a"},
					Op:    OpAnd,
				},
				Right: LiteralExpr{Value: true},
				Op:    OpAnd,
			},
			Expected: ColumnExpr{Name: "a"},
		},
		{
			Name: "arithmetic literal fold: 3 + 4 -> 7",
			Expr: BinaryExpr{
				Left:  LiteralExpr{Value: 3},
				Right: LiteralExpr{Value: 4},
				Op:    OpAdd,
			},
			Expected: LiteralExpr{Value: int64(7)},
		},
		{
			Name: "arithmetic identity: a + 0 -> a",
			Expr: BinaryExpr{
				Left:  ColumnExpr{Name: "a"},
				Right: LiteralExpr{Value: 0},
				Op:    OpAdd,
			},
			Expected: ColumnExpr{Name: "a"},
		},
		{
			Name: "nested arithmetic folds bottom-up: (2 * 3) + a -> 6 + a",
			Expr: BinaryExpr{
				Left: BinaryExpr{
					Left:  LiteralExpr{Value: 2},
					Right: LiteralExpr{Value: 3},
					Op:    OpMul,
				},
				Right: ColumnExpr{Name: "a"},
				Op:    OpAdd,
			},
			Expected: BinaryExpr{
				Left:  LiteralExpr{Value: int64(6)},
				Right: ColumnExpr{Name: "a"},
				Op:    OpAdd,
			},
		},
		{
			Name: "arithmetic division identity is not folded away",
			Expr: BinaryExpr{
				Left:  ColumnExpr{Name: "a"},
				Right: LiteralExpr{Value: 1},
				Op:    OpDiv,
			},
			Expected: BinaryExpr{
				Left:  ColumnExpr{Name: "a"},
				Right: LiteralExpr{Value: 1},
				Op:    OpDiv,
			},
		},
		{
			Name: "literal fold then identity: (2 - 2) + a -> a",
			Expr: BinaryExpr{
				Left: BinaryExpr{
					Left:  LiteralExpr{Value: 2},
					Right: LiteralExpr{Value: 2},
					Op:    OpSub,
				},
				Right: ColumnExpr{Name: "a"},
				Op:    OpAdd,
			},
			Expected: ColumnExpr{Name: "a"},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			res, err := OptimizeExpr(tt.Expr)
			suite.Require().NoError(err)
			suite.Equal(tt.Expected, res)
		})
	}
}

func (suite *optimizeSuite) TestOptimizeExpr_ErrorsOnUnhandledNestedNode() {
	type TestCase struct {
		Name string
		Expr Expr
	}

	tests := []TestCase{
		{
			Name: "unhandled node as unary operand",
			Expr: UnaryExpr{Expr: nil, Op: OpNot},
		},
		{
			Name: "unhandled node as binary left operand",
			Expr: BinaryExpr{
				Left:  nil,
				Right: ColumnExpr{Name: "b"},
				Op:    OpAnd,
			},
		},
		{
			Name: "unhandled node as binary right operand",
			Expr: BinaryExpr{
				Left:  ColumnExpr{Name: "a"},
				Right: nil,
				Op:    OpAnd,
			},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			_, err := OptimizeExpr(tt.Expr)
			suite.Error(err)
		})
	}
}

func (suite *optimizeSuite) TestOptimizeExpr_ErrorsOnUnhandledNode() {
	_, err := OptimizeExpr(nil)
	suite.Error(err)
}

func TestOptimizeSuite(t *testing.T) {
	suite.Run(t, new(optimizeSuite))
}
