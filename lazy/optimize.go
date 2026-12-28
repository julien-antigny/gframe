package lazy

import "fmt"

// Optimize returns an equivalent plan that is cheaper to run.
func Optimize(plan LogicalPlan) (LogicalPlan, error) {
	switch node := plan.(type) {
	case ScanPlan:
		return node, nil

	case EmptyPlan:
		return node, nil

	case FilterPlan:
		input, err := Optimize(node.Input)
		if err != nil {
			return nil, err
		}

		if empty, ok := input.(EmptyPlan); ok {
			return empty, nil
		}

		predicate := node.Predicate

		if inner, ok := input.(FilterPlan); ok {
			input = inner.Input
			predicate = BinaryExpr{
				Left:  inner.Predicate,
				Right: predicate,
				Op:    OpAnd,
			}
		}

		if proj, ok := input.(ProjectPlan); ok {
			pushed, err := Optimize(FilterPlan{
				Input:     proj.Input,
				Predicate: predicate,
			})
			if err != nil {
				return nil, err
			}

			return ProjectPlan{Input: pushed, Columns: proj.Columns}, nil
		}

		predicateOptimized, err := OptimizeExpr(predicate)
		if err != nil {
			return nil, err
		}

		if isLiteralTrue(predicateOptimized) {
			return input, nil
		}

		if isLiteralFalse(predicateOptimized) {
			if scan, ok := input.(ScanPlan); ok {
				return EmptyPlan(scan), nil
			}
		}

		return FilterPlan{
			Input:     input,
			Predicate: predicateOptimized,
		}, nil

	case ProjectPlan:
		inputOptimized, err := Optimize(node.Input)
		if err != nil {
			return nil, err
		}

		if inner, ok := inputOptimized.(ProjectPlan); ok {
			return ProjectPlan{
				Input:   inner.Input,
				Columns: node.Columns,
			}, nil
		}

		return ProjectPlan{
			Input:   inputOptimized,
			Columns: node.Columns,
		}, nil

	case GroupByPlan:
		// GroupByPlan has no specific rewrite yet. Only optimize Input,
		// e.g. to merge or push down filters above the Scan.
		inputOptimized, err := Optimize(node.Input)
		if err != nil {
			return nil, err
		}

		return GroupByPlan{
			Input: inputOptimized,
			By:    node.By,
			Aggs:  node.Aggs,
		}, nil

	case LimitPlan:
		input, err := Optimize(node.Input)
		if err != nil {
			return nil, err
		}

		return LimitPlan{
			Input: input,
			N:     node.N,
		}, nil

	default:
		return nil, fmt.Errorf("lazy: Optimize: unhandled plan node %T", plan)
	}
}

func isLiteralTrue(e Expr) bool {
	lit, ok := e.(LiteralExpr)
	if !ok {
		return false
	}

	b, ok := lit.Value.(bool)
	return ok && b
}

func isLiteralFalse(e Expr) bool {
	lit, ok := e.(LiteralExpr)
	if !ok {
		return false
	}

	b, ok := lit.Value.(bool)
	return ok && !b
}

// OptimizeExpr returns an equivalent expression that is cheaper to evaluate.
func OptimizeExpr(e Expr) (Expr, error) {
	switch node := e.(type) {
	case ExprBuilder:
		return OptimizeExpr(node.Unwrap())

	case ColumnExpr:
		return node, nil

	case LiteralExpr:
		return node, nil

	case UnaryExpr:
		exprOptimized, err := OptimizeExpr(node.Expr)
		if err != nil {
			return nil, err
		}

		return UnaryExpr{
			Expr: exprOptimized,
			Op:   node.Op,
		}, nil

	case BinaryExpr:
		left, err := OptimizeExpr(node.Left)
		if err != nil {
			return nil, err
		}

		right, err := OptimizeExpr(node.Right)
		if err != nil {
			return nil, err
		}

		res := applyIdempotentLaw(left, right, node.Op)
		if res != nil {
			return res, nil
		}

		res = applyIdentityLaw(left, right, node.Op)
		if res != nil {
			return res, nil
		}

		res = applyRangeLaw(left, right, node.Op)
		if res != nil {
			return res, nil
		}

		res = applyArithLiteralFold(left, right, node.Op)
		if res != nil {
			return res, nil
		}

		res = applyArithIdentityLaw(left, right, node.Op)
		if res != nil {
			return res, nil
		}

		return BinaryExpr{
			Left:  left,
			Right: right,
			Op:    node.Op,
		}, nil

	default:
		return nil, fmt.Errorf("lazy: OptimizeExpr: unhandled expr %T", e)
	}
}
