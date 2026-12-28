package lazy

import "fmt"

func exprColumns(e Expr, set map[string]struct{}) error {
	switch node := e.(type) {
	case ExprBuilder:
		if err := exprColumns(node.Unwrap(), set); err != nil {
			return err
		}
	case ColumnExpr:
		set[node.Name] = struct{}{}
	case LiteralExpr:
		// nothing to do
	case BinaryExpr:
		if err := exprColumns(node.Left, set); err != nil {
			return err
		}

		if err := exprColumns(node.Right, set); err != nil {
			return err
		}
	case UnaryExpr:
		if err := exprColumns(node.Expr, set); err != nil {
			return err
		}
	default:
		return fmt.Errorf("lazy: exprColumns: unhandled expr %T", e)
	}

	return nil
}

func HasProjection(plan LogicalPlan) bool {
	switch node := plan.(type) {
	case ProjectPlan:
		return true
	case FilterPlan:
		return HasProjection(node.Input)
	case LimitPlan:
		return HasProjection(node.Input)
	default:
		return false
	}
}

func RequiredColumns(plan LogicalPlan) (map[string]struct{}, error) {
	set := map[string]struct{}{}

	if err := collectRequiredColumns(plan, set); err != nil {
		return nil, err
	}

	return set, nil
}

func collectRequiredColumns(plan LogicalPlan, set map[string]struct{}) error {
	switch node := plan.(type) {
	case ScanPlan:
	// nothing to do

	case EmptyPlan:
	// nothing to do

	case FilterPlan:
		if err := exprColumns(node.Predicate, set); err != nil {
			return err
		}

		if err := collectRequiredColumns(node.Input, set); err != nil {
			return err
		}

	case ProjectPlan:
		for _, c := range node.Columns {
			set[c] = struct{}{}
		}

		if err := collectRequiredColumns(node.Input, set); err != nil {
			return err
		}

	case LimitPlan:
		if err := collectRequiredColumns(node.Input, set); err != nil {
			return err
		}

	default:
		return fmt.Errorf("lazy: requiredColumns: unhandled plan node %T", plan)
	}

	return nil
}
