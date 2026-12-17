package gframe

import (
	"github.com/julien-antigny/gframe/internal/bitmap"
)

// AndExpr matches rows where both left and right are true.
type AndExpr struct {
	left  Expr
	right Expr
}

// And returns an Expr that is true when both left and right are true.
func And(left, right Expr) Expr {
	return AndExpr{left: left, right: right}
}

func (e AndExpr) eval(df *DataFrame) (bitmap.Bitmap, error) {
	leftMask, err := e.left.eval(df)
	if err != nil {
		return bitmap.Bitmap{}, err
	}

	rightMask, err := e.right.eval(df)
	if err != nil {
		return bitmap.Bitmap{}, err
	}

	return leftMask.And(rightMask), nil
}

// OrExpr matches rows where left or right is true.
type OrExpr struct {
	left  Expr
	right Expr
}

// Or returns an Expr that is true when left or right is true.
func Or(left, right Expr) Expr {
	return OrExpr{left: left, right: right}
}

func (e OrExpr) eval(df *DataFrame) (bitmap.Bitmap, error) {
	leftMask, err := e.left.eval(df)
	if err != nil {
		return bitmap.Bitmap{}, err
	}

	rightMask, err := e.right.eval(df)
	if err != nil {
		return bitmap.Bitmap{}, err
	}

	return leftMask.Or(rightMask), nil
}

// NotExpr matches rows where expr is false.
type NotExpr struct {
	expr Expr
}

// Not returns an Expr that is true when expr is false.
func Not(expr Expr) Expr {
	return NotExpr{expr: expr}
}

func (e NotExpr) eval(df *DataFrame) (bitmap.Bitmap, error) {
	mask, err := e.expr.eval(df)
	if err != nil {
		return bitmap.Bitmap{}, err
	}

	return mask.Not(), nil
}
