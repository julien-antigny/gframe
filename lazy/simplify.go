package lazy

import "reflect"

// applyIdempotentLaw simplifies A AND A to A, and A OR A to A.
func applyIdempotentLaw(left, right Expr, op Operator) Expr {
	if op == OpAnd || op == OpOr {
		if reflect.DeepEqual(left, right) {
			return left
		}
	}

	return nil
}

// applyIdentityLaw simplifies AND and OR with a literal bool:
//
//	x AND true  -> x
//	x AND false -> false
//	x OR true   -> true
//	x OR false  -> x
func applyIdentityLaw(left, right Expr, op Operator) Expr {
	leftLit, leftOk := left.(LiteralExpr)
	rightLit, rightOk := right.(LiteralExpr)

	switch op {
	case OpAnd:
		if leftOk && rightOk {
			lv, lvOk := leftLit.Value.(bool)
			rv, rvOk := rightLit.Value.(bool)

			if lvOk && rvOk {
				return LiteralExpr{Value: lv && rv}
			}
		}

		if leftOk {
			if leftLit.Value == true {
				return right
			}

			if leftLit.Value == false {
				return LiteralExpr{Value: false}
			}
		}

		if rightOk {
			if rightLit.Value == true {
				return left
			}

			if rightLit.Value == false {
				return LiteralExpr{Value: false}
			}
		}
	case OpOr:
		if leftOk && rightOk {
			lv, lvOk := leftLit.Value.(bool)
			rv, rvOk := rightLit.Value.(bool)

			if lvOk && rvOk {
				return LiteralExpr{Value: lv || rv}
			}
		}

		if leftOk {
			if leftLit.Value == true {
				return LiteralExpr{Value: true}
			}

			if leftLit.Value == false {
				return right
			}
		}

		if rightOk {
			if rightLit.Value == true {
				return LiteralExpr{Value: true}
			}

			if rightLit.Value == false {
				return left
			}
		}
	default:
		return nil
	}

	return nil
}
