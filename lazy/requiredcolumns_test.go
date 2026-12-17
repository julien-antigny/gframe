package lazy

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

type requiredColumnsSuite struct {
	suite.Suite
}

func (suite *requiredColumnsSuite) Test_exprColumns() {
	type TestCase struct {
		Name           string
		Expr           Expr
		ResultExpected map[string]struct{}
		ErrExpected    error
	}

	tests := []TestCase{
		{
			Name:           "column",
			Expr:           ColumnExpr{Name: "a"},
			ResultExpected: map[string]struct{}{"a": {}},
		},
		{
			Name:           "literal",
			Expr:           LiteralExpr{Value: 3},
			ResultExpected: map[string]struct{}{},
		},
		{
			Name: "binary",
			Expr: BinaryExpr{
				Left:  ColumnExpr{Name: "a"},
				Right: ColumnExpr{Name: "b"},
				Op:    OpGt,
			},
			ResultExpected: map[string]struct{}{"a": {}, "b": {}},
		},
		{
			Name:           "unary",
			Expr:           UnaryExpr{Expr: ColumnExpr{Name: "a"}, Op: OpNot},
			ResultExpected: map[string]struct{}{"a": {}},
		},
		{
			Name:           "expr builder unwraps",
			Expr:           Col("a").Gt(Col("b")),
			ResultExpected: map[string]struct{}{"a": {}, "b": {}},
		},
		{
			Name:           "expr builder against literal",
			Expr:           Col("a").Gt(3),
			ResultExpected: map[string]struct{}{"a": {}},
		},
		{
			Name:           "nested boolean expr",
			Expr:           Col("a").Gt(3).And(Col("b").Eq(Col("c"))),
			ResultExpected: map[string]struct{}{"a": {}, "b": {}, "c": {}},
		},
		{
			Name:           "same column referenced twice deduplicates",
			Expr:           Col("a").Gt(1).And(Col("a").Lt(10)),
			ResultExpected: map[string]struct{}{"a": {}},
		},
		{
			Name:           "error on unhandle node",
			ResultExpected: map[string]struct{}{},
			ErrExpected: fmt.Errorf(
				"lazy: exprColumns: unhandled expr %T", nil,
			),
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			set := map[string]struct{}{}
			err := exprColumns(tt.Expr, set)
			suite.Require().Equal(tt.ErrExpected, err)

			suite.Equal(tt.ResultExpected, set)
		})
	}
}

func (suite *requiredColumnsSuite) Test_HasProjection() {
	type TestCase struct {
		Name           string
		Plan           LogicalPlan
		ResultExpected bool
	}

	tests := []TestCase{
		{
			Name:           "there is one projection",
			Plan:           ProjectPlan{},
			ResultExpected: true,
		},
		{
			Name: "there is projection after filter",
			Plan: FilterPlan{
				Input: ProjectPlan{},
			},
			ResultExpected: true,
		},
		{
			Name:           "there is not projection",
			Plan:           FilterPlan{},
			ResultExpected: false,
		},
		{
			Name:           "there is not projection with default",
			Plan:           ScanPlan{},
			ResultExpected: false,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			res := HasProjection(tt.Plan)
			suite.Equal(tt.ResultExpected, res)
		})
	}
}

func (suite *requiredColumnsSuite) Test_RequiredColumns() {
	type CaseTest struct {
		Name        string
		Plan        LogicalPlan
		ResExpected map[string]struct{}
		ErrExpected error
	}

	tests := []CaseTest{
		{
			Name:        "scan alone needs nothing",
			Plan:        ScanPlan{},
			ResExpected: map[string]struct{}{},
		},
		{
			Name:        "empty plan needs nothing",
			Plan:        EmptyPlan{Source: "src"},
			ResExpected: map[string]struct{}{},
		},
		{
			Name: "filter needs its predicate columns",
			Plan: FilterPlan{
				Input:     ScanPlan{},
				Predicate: Col("a").Gt(3),
			},
			ResExpected: map[string]struct{}{"a": {}},
		},
		{
			Name: "project needs its selected columns",
			Plan: ProjectPlan{
				Input:   ScanPlan{},
				Columns: []string{"a", "b"},
			},
			ResExpected: map[string]struct{}{"a": {}, "b": {}},
		},
		{
			Name: "project over filter unions both",
			Plan: ProjectPlan{
				Input: FilterPlan{
					Input:     ScanPlan{},
					Predicate: Col("c").Gt(3),
				},
				Columns: []string{"a", "b"},
			},
			ResExpected: map[string]struct{}{"a": {}, "b": {}, "c": {}},
		},
		{
			Name: "chained filters union their predicates",
			Plan: FilterPlan{
				Input: FilterPlan{
					Input:     ScanPlan{},
					Predicate: Col("a").Gt(1),
				},
				Predicate: Col("b").Lt(2),
			},
			ResExpected: map[string]struct{}{"a": {}, "b": {}},
		},
		{
			Name: "filter after project still needs both",
			Plan: FilterPlan{
				Input: ProjectPlan{
					Input:   ScanPlan{},
					Columns: []string{"a", "b"},
				},
				Predicate: Col("b").Gt(1),
			},
			ResExpected: map[string]struct{}{"a": {}, "b": {}},
		},
		{
			Name: "error on unhandle node",
			ErrExpected: fmt.Errorf(
				"lazy: requiredColumns: unhandled plan node %T", nil,
			),
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			res, err := RequiredColumns(tt.Plan)

			suite.Require().Equal(tt.ErrExpected, err)
			suite.Equal(tt.ResExpected, res)
		})
	}
}

func TestRequiredColumnsSuite(t *testing.T) {
	suite.Run(t, new(requiredColumnsSuite))
}
