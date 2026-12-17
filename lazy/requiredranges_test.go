package lazy

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type requiredRangesSuite struct {
	suite.Suite
}

func (suite *requiredRangesSuite) Test_RequiredRanges() {
	type TestCase struct {
		Name     string
		Expr     Expr
		Expected map[string]Range
	}

	tests := []TestCase{
		{
			Name:     "single lower bound",
			Expr:     Col("age").Gt(30),
			Expected: map[string]Range{"age": {Low: 30, LowIncl: false}},
		},
		{
			Name:     "single upper bound",
			Expr:     Col("age").Lt(65),
			Expected: map[string]Range{"age": {High: 65, HighIncl: false}},
		},
		{
			Name: "lower and upper bound on the same column",
			Expr: Col("age").Gt(30).And(Col("age").Lt(65)),
			Expected: map[string]Range{
				"age": {Low: 30, LowIncl: false, High: 65, HighIncl: false},
			},
		},
		{
			Name: "two different columns",
			Expr: Col("age").Gte(18).And(Col("country").Eq("FR")),
			Expected: map[string]Range{
				"age":     {Low: 18, LowIncl: true},
				"country": {Low: "FR", LowIncl: true, High: "FR", HighIncl: true},
			},
		},
		{
			Name:     "literal op column still resolves to the right column",
			Expr:     Lit(30).Lt(Col("age")),
			Expected: map[string]Range{"age": {Low: 30, LowIncl: false}},
		},
		{
			Name:     "Ne carries no usable bound",
			Expr:     Col("age").Ne(30),
			Expected: map[string]Range{},
		},
		{
			Name:     "Or prevents extracting anything",
			Expr:     Col("age").Gt(30).Or(Col("name").Eq("Bob")),
			Expected: map[string]Range{},
		},
		{
			Name:     "Not is left out, but the AND sibling still contributes",
			Expr:     Col("active").Not().And(Col("age").Gt(30)),
			Expected: map[string]Range{"age": {Low: 30, LowIncl: false}},
		},
		{
			Name: "AND keeps the tighter of two bounds on the same column",
			Expr: Col("age").Gt(10).And(Col("age").Gt(30)),
			Expected: map[string]Range{
				"age": {Low: 30, LowIncl: false},
			},
		},
		{
			Name:     "equal value: strict beats inclusive",
			Expr:     Col("age").Gt(30).And(Col("age").Gte(30)),
			Expected: map[string]Range{"age": {Low: 30, LowIncl: false}},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			suite.Equal(tt.Expected, RequiredRanges(tt.Expr))
		})
	}
}

func (suite *requiredRangesSuite) Test_mergeRange() {
	type TestCase struct {
		Name           string
		Ranges         map[string]Range
		Comparison     comparison
		RangesExpected map[string]Range
	}

	tests := []TestCase{
		{
			Name:       "eq",
			Ranges:     map[string]Range{},
			Comparison: comparison{column: "a", op: OpEq, value: 3},
			RangesExpected: map[string]Range{
				"a": {
					Low:      3,
					High:     3,
					LowIncl:  true,
					HighIncl: true,
				},
			},
		},
		{
			Name:       "gt",
			Ranges:     map[string]Range{},
			Comparison: comparison{column: "a", op: OpGt, value: 3},
			RangesExpected: map[string]Range{
				"a": {
					Low:     3,
					LowIncl: false,
				},
			},
		},
		{
			Name:       "gte",
			Ranges:     map[string]Range{},
			Comparison: comparison{column: "a", op: OpGte, value: 3},
			RangesExpected: map[string]Range{
				"a": {
					Low:     3,
					LowIncl: true,
				},
			},
		},
		{
			Name:       "lt",
			Ranges:     map[string]Range{},
			Comparison: comparison{column: "a", op: OpLt, value: 3},
			RangesExpected: map[string]Range{
				"a": {
					High:     3,
					HighIncl: false,
				},
			},
		},
		{
			Name:       "lte",
			Ranges:     map[string]Range{},
			Comparison: comparison{column: "a", op: OpLte, value: 3},
			RangesExpected: map[string]Range{
				"a": {
					High:     3,
					HighIncl: true,
				},
			},
		},
		{
			Name:           "default",
			Ranges:         map[string]Range{},
			Comparison:     comparison{column: "a", op: OpNe, value: 3},
			RangesExpected: map[string]Range{},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			mergeRange(tt.Ranges, tt.Comparison)
			suite.Equal(tt.RangesExpected, tt.Ranges)
		})
	}
}

func (suite *requiredRangesSuite) Test_intersectLower() {
	type TestCase struct {
		Name          string
		Range         Range
		Value         any
		Incl          bool
		RangeExpected Range
	}

	tests := []TestCase{
		{
			Name:  "range with low bound is nil",
			Range: Range{},
			Value: 3,
			Incl:  true,
			RangeExpected: Range{
				Low:     3,
				LowIncl: true,
			},
		},
		{
			Name: "comparison greater",
			Range: Range{
				Low:     3,
				LowIncl: false,
			},
			Value: 10,
			Incl:  true,
			RangeExpected: Range{
				Low:     10,
				LowIncl: true,
			},
		},
		{
			Name: "comparison equal",
			Range: Range{
				Low:     3,
				LowIncl: true,
			},
			Value: 3,
			Incl:  false,
			RangeExpected: Range{
				Low:     3,
				LowIncl: false,
			},
		},
		{
			Name: "comparison lower",
			Range: Range{
				Low:     3,
				LowIncl: true,
			},
			Value: 2,
			Incl:  false,
			RangeExpected: Range{
				Low:     3,
				LowIncl: true,
			},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			suite.Equal(
				tt.RangeExpected,
				intersectLower(tt.Range, tt.Value, tt.Incl),
			)
		})
	}
}

func (suite *requiredRangesSuite) Test_intersectUpper() {
	type TestCase struct {
		Name          string
		Range         Range
		Value         any
		Incl          bool
		RangeExpected Range
	}

	tests := []TestCase{
		{
			Name:  "range with high bound is nil",
			Range: Range{},
			Value: 3,
			Incl:  true,
			RangeExpected: Range{
				High:     3,
				HighIncl: true,
			},
		},
		{
			Name: "comparison less",
			Range: Range{
				High:     10,
				HighIncl: false,
			},
			Value: 3,
			Incl:  true,
			RangeExpected: Range{
				High:     3,
				HighIncl: true,
			},
		},
		{
			Name: "comparison equal",
			Range: Range{
				High:     3,
				HighIncl: true,
			},
			Value: 3,
			Incl:  false,
			RangeExpected: Range{
				High:     3,
				HighIncl: false,
			},
		},
		{
			Name: "comparison greater",
			Range: Range{
				High:     3,
				HighIncl: true,
			},
			Value: 10,
			Incl:  false,
			RangeExpected: Range{
				High:     3,
				HighIncl: true,
			},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.Name, func() {
			suite.Equal(
				tt.RangeExpected,
				intersectUpper(tt.Range, tt.Value, tt.Incl),
			)
		})
	}
}
func TestRequiredRangesSuite(t *testing.T) {
	suite.Run(t, new(requiredRangesSuite))
}
