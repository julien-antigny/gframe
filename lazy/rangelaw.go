package lazy

import (
	"cmp"
	"time"
)

type comparisonResult int

const (
	comparisonIncomparable comparisonResult = iota
	comparisonLess
	comparisonEqual
	comparisonGreater
)

type comparison struct {
	column string
	op     Operator
	value  any
}

func applyRangeLaw(left, right Expr, op Operator) Expr {
	if op != OpAnd {
		return nil
	}

	l, lOk := extractComparison(left)
	r, rOk := extractComparison(right)
	if !lOk || !rOk || l.column != r.column {
		return nil
	}

	result := compareLiterals(l.value, r.value)
	if result == comparisonIncomparable {
		return nil
	}

	lLower := l.op == OpGt || l.op == OpGte
	lUpper := l.op == OpLt || l.op == OpLte
	rLower := r.op == OpGt || r.op == OpGte
	rUpper := r.op == OpLt || r.op == OpLte

	switch {
	case lLower && rLower:
		return tighterLowerBound(left, right, l.op, r.op, result)

	case lUpper && rUpper:
		return tighterUpperBound(left, right, l.op, r.op, result)

	case lLower && rUpper:
		return checkContradiction(l.op, r.op, result)

	case lUpper && rLower:
		return checkContradiction(r.op, l.op, invertComparison(result))

	case l.op == OpEq && r.op == OpEq:
		if result != comparisonEqual {
			return LiteralExpr{Value: false}
		}
		return nil

	case l.op == OpEq && (rLower || rUpper):
		return checkEqAgainstBound(left, r.op, result)

	case (lLower || lUpper) && r.op == OpEq:
		return checkEqAgainstBound(right, l.op, invertComparison(result))

	default:
		return nil
	}
}

// checkEqAgainstBound combines Eq(value) with a range bound.
// It returns eqExpr if value is within the bound, or false otherwise.
func checkEqAgainstBound(
	eqExpr Expr, boundOp Operator, result comparisonResult,
) Expr {
	satisfied := false

	switch boundOp {
	case OpGt:
		satisfied = result == comparisonGreater
	case OpGte:
		satisfied = result == comparisonGreater || result == comparisonEqual
	case OpLt:
		satisfied = result == comparisonLess
	case OpLte:
		satisfied = result == comparisonLess || result == comparisonEqual
	}

	if satisfied {
		return eqExpr
	}

	return LiteralExpr{Value: false}
}

func invertComparison(result comparisonResult) comparisonResult {
	switch result {
	case comparisonLess:
		return comparisonGreater
	case comparisonGreater:
		return comparisonLess
	default:
		return result
	}
}

// tighterLowerBound returns the stricter of two lower bounds (Gt/Gte)
// on the same column.
func tighterLowerBound(
	left, right Expr, lOp, rOp Operator, result comparisonResult,
) Expr {
	switch result {
	case comparisonGreater:
		return left // l's literal is bigger: l is the stricter lower bound

	case comparisonLess:
		return right

	default: // equal literal value: strict (Gt) beats inclusive (Gte)
		if lOp == OpGt {
			return left
		}
		if rOp == OpGt {
			return right
		}
		return left // both Gte, equivalent
	}
}

// tighterUpperBound returns the stricter of two upper bounds (Lt/Lte)
// on the same column.
func tighterUpperBound(
	left, right Expr, lOp, rOp Operator, result comparisonResult,
) Expr {
	switch result {
	case comparisonLess:
		return left // l's literal is smaller: l is the stricter upper bound

	case comparisonGreater:
		return right

	default: // equal literal value: strict (Lt) beats inclusive (Lte)
		if lOp == OpLt {
			return left
		}
		if rOp == OpLt {
			return right
		}
		return left // both Lte, equivalent
	}
}

// checkContradiction detects a lower and an upper bound on the same column
// that no value can satisfy (e.g. a>5 AND a<3 becomes false).
func checkContradiction(
	lowerOp, upperOp Operator, result comparisonResult,
) Expr {
	switch result {
	case comparisonGreater:
		return LiteralExpr{Value: false} // lower bound > upper bound: empty range

	case comparisonLess:
		return nil // lower < upper: valid non-empty range, nothing to simplify

	default: // lower == upper: single point, unless one side is strict
		if lowerOp == OpGte && upperOp == OpLte {
			return nil // [v, v] is a valid single point
		}
		return LiteralExpr{Value: false}
	}
}

func extractComparison(e Expr) (comparison, bool) {
	switch node := e.(type) {
	case BinaryExpr:
		leftColumnExpr, okleftColumnExpr := node.Left.(ColumnExpr)
		rightColumnExpr, okrightColumnExpr := node.Right.(ColumnExpr)

		leftLiteralExpr, okleftLiteralExpr := node.Left.(LiteralExpr)
		rightLiteralExpr, okrightLiteralExpr := node.Right.(LiteralExpr)

		if okleftColumnExpr && okrightLiteralExpr {
			return comparison{
				column: leftColumnExpr.Name,
				op:     node.Op,
				value:  rightLiteralExpr.Value,
			}, true
		}

		if okleftLiteralExpr && okrightColumnExpr {
			res := comparison{
				column: rightColumnExpr.Name,
				op:     node.Op,
				value:  leftLiteralExpr.Value,
			}

			switch node.Op {
			case OpGt:
				res.op = OpLt
			case OpLt:
				res.op = OpGt
			case OpGte:
				res.op = OpLte
			case OpLte:
				res.op = OpGte
			}
			return res, true
		}
	}

	return comparison{}, false
}

func fromSign(c int) comparisonResult {
	switch {
	case c < 0:
		return comparisonLess
	case c > 0:
		return comparisonGreater
	default:
		return comparisonEqual
	}
}

func compareLiterals(left, right any) comparisonResult {
	switch l := left.(type) {
	case bool:
		r, ok := right.(bool)
		if !ok {
			return comparisonIncomparable
		}

		if l == r {
			return comparisonEqual
		}
		// Bools have no order. Callers only check if the values are equal,
		// so any other result works.
		return comparisonGreater

	case int:
		r, ok := right.(int)
		if !ok {
			return comparisonIncomparable
		}
		return fromSign(cmp.Compare(l, r))

	case int64:
		r, ok := right.(int64)
		if !ok {
			return comparisonIncomparable
		}
		return fromSign(cmp.Compare(l, r))

	case float64:
		r, ok := right.(float64)
		if !ok {
			return comparisonIncomparable
		}
		return fromSign(cmp.Compare(l, r))

	case string:
		r, ok := right.(string)
		if !ok {
			return comparisonIncomparable
		}
		return fromSign(cmp.Compare(l, r))

	case time.Time:
		r, ok := right.(time.Time)
		if !ok {
			return comparisonIncomparable
		}
		return fromSign(l.Compare(r))

	default:
		return comparisonIncomparable
	}
}
