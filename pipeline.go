package gframe

// Pipeline chains DataFrame operations and returns any error in Result.
// Each step returns a new Pipeline. The original Pipeline and DataFrame
// do not change.
type Pipeline struct {
	df  *DataFrame
	err error
}

// Pipe starts a Pipeline from df.
func (df *DataFrame) Pipe() *Pipeline {
	return &Pipeline{df: df}
}

// Result returns the final DataFrame, or the first error of the pipeline.
func (p *Pipeline) Result() (*DataFrame, error) {
	return p.df, p.err
}

// chain creates the next Pipeline step from the result of a DataFrame method.
// Callers must check p.err before calling that method,
// because p.df is nil after an error.
func (p *Pipeline) chain(df *DataFrame, err error) *Pipeline {
	if err != nil {
		return &Pipeline{err: err}
	}
	return &Pipeline{df: df}
}

func (p *Pipeline) Filter(expr Expr) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Filter(expr))
}

func (p *Pipeline) Select(names ...string) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Select(names...))
}

func (p *Pipeline) DropNulls() *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.DropNulls())
}

func (p *Pipeline) Sort(col string, asc bool) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Sort(col, asc))
}

func (p *Pipeline) MultiSort(keys ...SortKey) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.MultiSort(keys...))
}

func (p *Pipeline) Rename(name, newName string) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Rename(name, newName))
}

func (p *Pipeline) Head(size int) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Head(size))
}

func (p *Pipeline) Row(index int) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Row(index))
}

func (p *Pipeline) Slice(start, end int) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Slice(start, end))
}

func (p *Pipeline) Unique(cols ...string) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Unique(cols...))
}

func (p *Pipeline) Concat(other *DataFrame) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Concat(other))
}

func (p *Pipeline) Join(other *DataFrame, on string, jt JoinType) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.Join(other, on, jt))
}

// GroupByAgg groups by cols and applies aggs in a single step.
// It replaces DataFrame.GroupBy followed by GroupedDataFrame.Agg.
func (p *Pipeline) GroupByAgg(cols []string, aggs ...Aggregator) *Pipeline {
	if p.err != nil {
		return p
	}
	return p.chain(p.df.GroupBy(cols...).Agg(aggs...))
}

// ColumnBuilder builds a new Column from the current DataFrame of a pipeline.
// Pipeline methods cannot have type parameters, so generic functions
// like ApplyCol return a ColumnBuilder instead.
type ColumnBuilder func(df *DataFrame) (Column, error)

// AddColumn adds the column built by cb to the DataFrame.
func (p *Pipeline) AddColumn(cb ColumnBuilder) *Pipeline {
	if p.err != nil {
		return p
	}
	col, err := cb(p.df)
	if err != nil {
		return &Pipeline{err: err}
	}
	return p.chain(p.df.AddColumn(col))
}

// ApplyCol returns a ColumnBuilder that applies f to each value of colName.
// The new column is called outName.
// Nulls and errors are handled as in Apply.
func ApplyCol[In, Out any](
	colName, outName string, f func(In) (Out, error),
) ColumnBuilder {
	return func(df *DataFrame) (Column, error) {
		col, err := df.Column(colName)
		if err != nil {
			return nil, err
		}
		return Apply(outName, col, f)
	}
}
