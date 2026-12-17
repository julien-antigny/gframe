package lazy

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type simplifySuite struct {
	suite.Suite
}

func (suite *simplifySuite) TestApplyIdempotentLaw() {
	type TestCase struct {
		Name     string
		Left     Expr
		Right    Expr
		Op       Operator
		Expected Expr
	}

	tests := []TestCase{
		{
			Name:     "AND with identical operands collapses",
			Left:     ColumnExpr{Name: "a"},
			Right:    ColumnExpr{Name: "a"},
			Op:       OpAnd,
			Expected: ColumnExpr{Name: "a"},
		},
		{
			Name:     "OR with identical operands collapses",
			Left:     ColumnExpr{Name: "a"},
			Right:    ColumnExpr{Name: "a"},
			Op:       OpOr,
			Expected: ColumnExpr{Name: "a"},
		},
		{
			Name:     "XOR with identical operands does not collapse",
			Left:     ColumnExpr{Name: "a"},
			Right:    ColumnExpr{Name: "a"},
			Op:       OpXor,
			Expected: nil,
		},
		{
			Name:     "AND with different operands does not collapse",
			Left:     ColumnExpr{Name: "a"},
			Right:    ColumnExpr{Name: "b"},
			Op:       OpAnd,
			Expected: nil,
		},
		{
			Name:     "Eq with identical operands does not collapse (not And/Or)",
			Left:     ColumnExpr{Name: "a"},
			Right:    ColumnExpr{Name: "a"},
			Op:       OpEq,
			Expected: nil,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			suite.Equal(
				tt.Expected, applyIdempotentLaw(tt.Left, tt.Right, tt.Op),
			)
		})
	}
}

func (suite *simplifySuite) TestApplyIdentityLaw() {
	x := ColumnExpr{Name: "a"}

	type TestCase struct {
		Name     string
		Left     Expr
		Right    Expr
		Op       Operator
		Expected Expr
	}

	tests := []TestCase{
		{
			Name:     "AND: x AND true -> x",
			Left:     x,
			Right:    LiteralExpr{Value: true},
			Op:       OpAnd,
			Expected: x,
		},
		{
			Name:     "AND: true AND x -> x",
			Left:     LiteralExpr{Value: true},
			Right:    x,
			Op:       OpAnd,
			Expected: x,
		},
		{
			Name:     "AND: x AND false -> false",
			Left:     x,
			Right:    LiteralExpr{Value: false},
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "AND: false AND x -> false",
			Left:     LiteralExpr{Value: false},
			Right:    x,
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "AND: true AND false -> false (constant folding)",
			Left:     LiteralExpr{Value: true},
			Right:    LiteralExpr{Value: false},
			Op:       OpAnd,
			Expected: LiteralExpr{Value: false},
		},
		{
			Name:     "AND: true AND true -> true (constant folding)",
			Left:     LiteralExpr{Value: true},
			Right:    LiteralExpr{Value: true},
			Op:       OpAnd,
			Expected: LiteralExpr{Value: true},
		},
		{
			Name:     "OR: x OR false -> x",
			Left:     x,
			Right:    LiteralExpr{Value: false},
			Op:       OpOr,
			Expected: x,
		},
		{
			Name:     "OR: false OR x -> x",
			Left:     LiteralExpr{Value: false},
			Right:    x,
			Op:       OpOr,
			Expected: x,
		},
		{
			Name:     "OR: x OR true -> true",
			Left:     x,
			Right:    LiteralExpr{Value: true},
			Op:       OpOr,
			Expected: LiteralExpr{Value: true},
		},
		{
			Name:     "OR: true OR x -> true",
			Left:     LiteralExpr{Value: true},
			Right:    x,
			Op:       OpOr,
			Expected: LiteralExpr{Value: true},
		},
		{
			Name:     "OR: true OR false -> true (constant folding)",
			Left:     LiteralExpr{Value: true},
			Right:    LiteralExpr{Value: false},
			Op:       OpOr,
			Expected: LiteralExpr{Value: true},
		},
		{
			Name:     "Eq is not And/Or, law does not apply",
			Left:     LiteralExpr{Value: true},
			Right:    LiteralExpr{Value: false},
			Op:       OpEq,
			Expected: nil,
		},
		{
			Name:     "non-bool literals on both sides do not fold",
			Left:     LiteralExpr{Value: 1},
			Right:    LiteralExpr{Value: 2},
			Op:       OpAnd,
			Expected: nil,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			suite.Equal(tt.Expected, applyIdentityLaw(tt.Left, tt.Right, tt.Op))
		})
	}
}

func TestSimplifySuite(t *testing.T) {
	suite.Run(t, new(simplifySuite))
}
