package lazy

type Operator uint8

const (
	// Binary
	OpEq Operator = iota
	OpNe
	OpGt
	OpLt
	OpGte
	OpLte
	// Logic
	OpAnd
	OpOr
	OpXor
	// Arithmetic
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpMod
)

type UnaryOperator uint8

const (
	OpNot UnaryOperator = iota
	OpNeg
)

type Expr interface {
	isExpr()
}

type ColumnExpr struct {
	Name string
}

type LiteralExpr struct {
	Value any
}

type BinaryExpr struct {
	Left  Expr
	Right Expr
	Op    Operator
}

type UnaryExpr struct {
	Expr Expr
	Op   UnaryOperator
}

func (ColumnExpr) isExpr()  {}
func (LiteralExpr) isExpr() {}
func (BinaryExpr) isExpr()  {}
func (UnaryExpr) isExpr()   {}
