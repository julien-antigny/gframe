package lazy

func isArithmeticOperator(op Operator) bool {
	switch op {
	case OpAdd, OpSub, OpMul, OpDiv:
		return true
	}
	return false
}

func isZeroLiteral(e Expr) bool {
	lit, ok := e.(LiteralExpr)
	if !ok {
		return false
	}

	switch v := lit.Value.(type) {
	case int:
		return v == 0
	case int64:
		return v == 0
	case float64:
		return v == 0
	}

	return false
}

func isOneLiteral(e Expr) bool {
	lit, ok := e.(LiteralExpr)
	if !ok {
		return false
	}

	switch v := lit.Value.(type) {
	case int:
		return v == 1
	case int64:
		return v == 1
	case float64:
		return v == 1
	}

	return false
}

// applyArithIdentityLaw simplifies operations that do not change the value:
// a+0, 0+a, a-0, a*1 and 1*a all become a.
//
// a/1 is not simplified because dividing an int64 returns a float64.
// a*0 is not simplified because null * 0 is null, and a may be null.
func applyArithIdentityLaw(left, right Expr, op Operator) Expr {
	switch op {
	case OpAdd:
		if isZeroLiteral(right) {
			return left
		}
		if isZeroLiteral(left) {
			return right
		}
	case OpSub:
		if isZeroLiteral(right) {
			return left
		}
	case OpMul:
		if isOneLiteral(right) {
			return left
		}
		if isOneLiteral(left) {
			return right
		}
	}

	return nil
}

func asInt64Literal(v any) (int64, bool) {
	switch x := v.(type) {
	case int:
		return int64(x), true
	case int64:
		return x, true
	}

	return 0, false
}

// applyIntOp computes a op b for OpAdd, OpSub and OpMul.
// Divisions use applyFloatOp instead.
func applyIntOp(op Operator, a, b int64) int64 {
	switch op {
	case OpAdd:
		return a + b
	case OpSub:
		return a - b
	case OpMul:
		return a * b
	default:
		panic("lazy: applyIntOp called with a non-int64-safe operator")
	}
}

func applyFloatOp(op Operator, a, b float64) float64 {
	switch op {
	case OpAdd:
		return a + b
	case OpSub:
		return a - b
	case OpMul:
		return a * b
	case OpDiv:
		return a / b
	default:
		panic("lazy: applyFloatOp called with an unsupported operator")
	}
}

// applyArithLiteralFold computes operations between two literals.
// It follows the same rules as execution: integers give an int64, except
// division, which gives a float64. Floats give a float64.
// Mixed integer and float pairs are not changed, so they still fail at runtime.
func applyArithLiteralFold(left, right Expr, op Operator) Expr {
	if !isArithmeticOperator(op) {
		return nil
	}

	l, lok := left.(LiteralExpr)
	r, rok := right.(LiteralExpr)
	if !lok || !rok {
		return nil
	}

	if li, liok := asInt64Literal(l.Value); liok {
		if ri, riok := asInt64Literal(r.Value); riok {
			if op == OpDiv {
				return LiteralExpr{
					Value: applyFloatOp(op, float64(li), float64(ri)),
				}
			}
			return LiteralExpr{
				Value: applyIntOp(op, li, ri),
			}
		}
	}

	if lf, lfok := l.Value.(float64); lfok {
		if rf, rfok := r.Value.(float64); rfok {
			return LiteralExpr{
				Value: applyFloatOp(op, lf, rf),
			}
		}
	}

	return nil
}
