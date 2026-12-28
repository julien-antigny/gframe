package lazy

type LogicalPlan interface {
	isPlan()
}

type ScanPlan struct {
	Source any
}

type FilterPlan struct {
	Input     LogicalPlan
	Predicate Expr
}

type ProjectPlan struct {
	Input   LogicalPlan
	Columns []string
}

// EmptyPlan is a plan that is known to return no rows.
// It keeps Source so that execution can find the original schema.
type EmptyPlan struct {
	Source any
}

// GroupByPlan groups Input by By and computes Aggs for each group.
//
// Its output columns are not the columns of Input,
// so RequiredColumns stops here.
type GroupByPlan struct {
	Input LogicalPlan
	By    []string
	Aggs  any
}

// LimitPlan keeps the first N rows of Input.
type LimitPlan struct {
	Input LogicalPlan
	N     int
}

func (ScanPlan) isPlan()    {}
func (FilterPlan) isPlan()  {}
func (ProjectPlan) isPlan() {}
func (EmptyPlan) isPlan()   {}
func (GroupByPlan) isPlan() {}
func (LimitPlan) isPlan()   {}
