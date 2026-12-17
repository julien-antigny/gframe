package gframe

// Filter returns a new DataFrame with only the rows that match expr.
// Column order and types do not change.
//
// Example:
//
//	filtered, err := df.Filter(gframe.Col("price").Gt(100.0))
func (df *DataFrame) Filter(expr Expr) (*DataFrame, error) {
	mask, err := expr.eval(df)
	if err != nil {
		return nil, err
	}

	return df.sliceByMask(mask)
}
