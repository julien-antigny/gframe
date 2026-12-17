package lazy

import (
	"math"
	"testing"

	"github.com/stretchr/testify/suite"
)

type arithLawSuite struct {
	suite.Suite
}

type ArithLawTestCase struct {
	Name     string
	Left     Expr
	Right    Expr
	Op       Operator
	Expected Expr
}

func (suite *arithLawSuite) TestApplyArithLiteralFold() {
	tests := []ArithLawTestCase{
		{
			Name:     "int + int folds to int64",
			Left:     LiteralExpr{Value: 3},
			Right:    LiteralExpr{Value: 4},
			Op:       OpAdd,
			Expected: LiteralExpr{Value: int64(7)},
		},
		{
			Name:     "int64 - int64 folds",
			Left:     LiteralExpr{Value: int64(10)},
			Right:    LiteralExpr{Value: int64(3)},
			Op:       OpSub,
			Expected: LiteralExpr{Value: int64(7)},
		},
		{
			Name:     "int * int64 (mixed int-like) folds",
			Left:     LiteralExpr{Value: 6},
			Right:    LiteralExpr{Value: int64(7)},
			Op:       OpMul,
			Expected: LiteralExpr{Value: int64(42)},
		},
		{
			Name:     "float64 + float64 folds",
			Left:     LiteralExpr{Value: 1.5},
			Right:    LiteralExpr{Value: 2.5},
			Op:       OpAdd,
			Expected: LiteralExpr{Value: 4.0},
		},
		{
			Name:     "int / int promotes to float64, not truncated",
			Left:     LiteralExpr{Value: 7},
			Right:    LiteralExpr{Value: 2},
			Op:       OpDiv,
			Expected: LiteralExpr{Value: 3.5},
		},
		{
			Name:     "mismatched literal types (int vs float64) does not fold",
			Left:     LiteralExpr{Value: 3},
			Right:    LiteralExpr{Value: 4.0},
			Op:       OpAdd,
			Expected: nil,
		},
		{
			Name:     "non-literal operand does not fold",
			Left:     ColumnExpr{Name: "a"},
			Right:    LiteralExpr{Value: 4},
			Op:       OpAdd,
			Expected: nil,
		},
		{
			Name:     "comparison operator is not touched by this law",
			Left:     LiteralExpr{Value: 3},
			Right:    LiteralExpr{Value: 3},
			Op:       OpEq,
			Expected: nil,
		},
		{
			Name:     "int64 / int64 promotes to float64",
			Left:     LiteralExpr{Value: int64(7)},
			Right:    LiteralExpr{Value: int64(2)},
			Op:       OpDiv,
			Expected: LiteralExpr{Value: 3.5},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			suite.Equal(
				tt.Expected, applyArithLiteralFold(tt.Left, tt.Right, tt.Op),
			)
		})
	}

	suite.Run("int / 0 folds to +Inf", func() {
		res := applyArithLiteralFold(
			LiteralExpr{Value: 5},
			LiteralExpr{Value: 0},
			OpDiv,
		)

		lit, ok := res.(LiteralExpr)
		suite.Require().True(ok)

		value, ok := lit.Value.(float64)
		suite.Require().True(ok)
		suite.True(math.IsInf(value, 1))
	})

	suite.Run("0 / 0 folds to NaN", func() {
		res := applyArithLiteralFold(
			LiteralExpr{Value: 0},
			LiteralExpr{Value: 0},
			OpDiv,
		)

		lit, ok := res.(LiteralExpr)
		suite.Require().True(ok)

		value, ok := lit.Value.(float64)
		suite.Require().True(ok)
		suite.True(math.IsNaN(value))
	})
}

func (suite *arithLawSuite) TestApplyArithIdentityLaw() {
	x := ColumnExpr{Name: "a"}

	tests := []ArithLawTestCase{
		{
			Name:     "a + 0 -> a",
			Left:     x,
			Right:    LiteralExpr{Value: 0},
			Op:       OpAdd,
			Expected: x,
		},
		{
			Name:     "0 + a -> a",
			Left:     LiteralExpr{Value: 0},
			Right:    x,
			Op:       OpAdd,
			Expected: x,
		},
		{
			Name:     "a - 0 -< a",
			Left:     x,
			Right:    LiteralExpr{Value: 0},
			Op:       OpSub,
			Expected: x,
		},
		{
			Name:     "0 - a does not fold (not the same as a)",
			Left:     LiteralExpr{Value: 0},
			Right:    x,
			Op:       OpSub,
			Expected: nil,
		},
		{
			Name:     "a * 1 -> a",
			Left:     x,
			Right:    LiteralExpr{Value: 1},
			Op:       OpMul,
			Expected: x,
		},
		{
			Name:     "1 * a -> a",
			Left:     LiteralExpr{Value: 1},
			Right:    x,
			Op:       OpMul,
			Expected: x,
		},
		{
			Name:     "a * 0 does not fold (unsound on nulls)",
			Left:     x,
			Right:    LiteralExpr{Value: 0},
			Op:       OpMul,
			Expected: nil,
		},
		{
			Name:     "a / 1 does not fold (would drop Int64->Float64 promotion)",
			Left:     x,
			Right:    LiteralExpr{Value: 1},
			Op:       OpDiv,
			Expected: nil,
		},
		{
			Name:     "float64 zero literal also triggers the identity",
			Left:     x,
			Right:    LiteralExpr{Value: 0.0},
			Op:       OpAdd,
			Expected: x,
		},
		{
			Name:     "a + 2 does not fold (not the identity element)",
			Left:     x,
			Right:    LiteralExpr{Value: 2},
			Op:       OpAdd,
			Expected: nil,
		},
		{
			Name:     "int64 zero triggers the identity",
			Left:     x,
			Right:    LiteralExpr{Value: int64(0)},
			Op:       OpAdd,
			Expected: x,
		},
		{
			Name:     "int64 one triggers the identity",
			Left:     x,
			Right:    LiteralExpr{Value: int64(1)},
			Op:       OpMul,
			Expected: x,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			suite.Equal(
				tt.Expected, applyArithIdentityLaw(tt.Left, tt.Right, tt.Op),
			)
		})
	}
}

func TestArithLawSuite(t *testing.T) {
	suite.Run(t, new(arithLawSuite))
}
