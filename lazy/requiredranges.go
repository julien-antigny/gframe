package lazy

// Range holds the bounds that a predicate sets on one column.
// A nil Low or High means there is no bound on that side.
type Range struct {
	Low      any
	High     any
	LowIncl  bool
	HighIncl bool
}

// RequiredRanges returns the bounds that predicate sets on each column.
// It only uses comparisons between a column and a literal, joined by AND.
// It ignores other expressions.
func RequiredRanges(predicate Expr) map[string]Range {
	ranges := map[string]Range{}
	collectRanges(predicate, ranges)

	return ranges
}

func collectRanges(e Expr, ranges map[string]Range) {
	switch node := e.(type) {
	case ExprBuilder:
		collectRanges(node.Unwrap(), ranges)

	case BinaryExpr:
		if node.Op == OpAnd {
			collectRanges(node.Left, ranges)
			collectRanges(node.Right, ranges)
			return
		}

		if c, ok := extractComparison(node); ok {
			mergeRange(ranges, c)
		}
	}
}

// mergeRange tightens the range of a column with one comparison.
// It ignores OpNe because excluding one value does not give a range.
func mergeRange(ranges map[string]Range, c comparison) {
	r := ranges[c.column]

	switch c.op {
	case OpEq:
		r = intersectLower(r, c.value, true)
		r = intersectUpper(r, c.value, true)
	case OpGt:
		r = intersectLower(r, c.value, false)
	case OpGte:
		r = intersectLower(r, c.value, true)
	case OpLt:
		r = intersectUpper(r, c.value, false)
	case OpLte:
		r = intersectUpper(r, c.value, true)
	default:
		return
	}

	ranges[c.column] = r
}

// intersectLower tightens the lower bound of r.
// It keeps the larger value, or the exclusive bound if they are equal.
// It ignores values that cannot be compared.
func intersectLower(r Range, value any, incl bool) Range {
	if r.Low == nil {
		r.Low, r.LowIncl = value, incl
		return r
	}

	switch compareLiterals(value, r.Low) {
	case comparisonGreater:
		r.Low, r.LowIncl = value, incl
	case comparisonEqual:
		if !incl {
			r.LowIncl = false
		}
	}
	return r
}

func intersectUpper(r Range, value any, incl bool) Range {
	if r.High == nil {
		r.High, r.HighIncl = value, incl
		return r
	}

	switch compareLiterals(value, r.High) {
	case comparisonLess:
		r.High, r.HighIncl = value, incl
	case comparisonEqual:
		if !incl {
			r.HighIncl = false
		}
	}
	return r
}
