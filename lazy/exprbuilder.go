package lazy

type ExprBuilder struct {
	expr Expr
}

func (ExprBuilder) isExpr() {}

func Col(name string) ExprBuilder {
	return ExprBuilder{expr: ColumnExpr{Name: name}}
}

func Lit(value any) ExprBuilder {
	return ExprBuilder{expr: LiteralExpr{Value: value}}
}

func toExprNode(value any) Expr {
	if eb, ok := value.(ExprBuilder); ok {
		return eb.expr
	}
	return LiteralExpr{Value: value}
}

func (e ExprBuilder) Eq(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpEq},
	}
}

func (e ExprBuilder) Ne(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpNe},
	}
}

func (e ExprBuilder) Gt(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpGt},
	}
}

func (e ExprBuilder) Lt(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpLt},
	}
}

func (e ExprBuilder) Gte(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpGte},
	}
}

func (e ExprBuilder) Lte(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpLte},
	}
}

func (e ExprBuilder) And(exp Expr) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: exp, Op: OpAnd},
	}
}

func (e ExprBuilder) Or(exp Expr) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: exp, Op: OpOr},
	}
}

func (e ExprBuilder) Xor(exp Expr) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: exp, Op: OpXor},
	}
}

func (e ExprBuilder) Add(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpAdd},
	}
}

func (e ExprBuilder) Sub(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpSub},
	}
}

func (e ExprBuilder) Mul(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpMul},
	}
}

func (e ExprBuilder) Div(value any) ExprBuilder {
	return ExprBuilder{
		expr: BinaryExpr{Left: e.expr, Right: toExprNode(value), Op: OpDiv},
	}
}

func (e ExprBuilder) Not() ExprBuilder {
	return ExprBuilder{
		expr: UnaryExpr{Expr: e, Op: OpNot},
	}
}

func (e ExprBuilder) Neg() ExprBuilder {
	return ExprBuilder{
		expr: UnaryExpr{Expr: e, Op: OpNeg},
	}
}

func (e ExprBuilder) Unwrap() Expr {
	return e.expr
}
