package engine

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Precedencias (binding power) del parser Pratt.
const (
	bpEq      = 1  // '='
	bpAdd     = 10 // + -
	bpMul     = 20 // * / e implícito (2x, x(y+1))
	bpUnary   = 25 // unario -
	bpPow     = 30 // ^ (asociativo a la derecha)
	bpOperand = 21 // operando dentro de un producto implícito
)

// ParseExpr parsea una expresión (o una ecuación completa: devuelve el
// miembro izquierdo y se valida que sea una sola expresión sin '=').
// Se usa para /funcion y /expresion.
func ParseExpr(src string) (Expr, error) {
	if strings.TrimSpace(src) == "" {
		return nil, errors.New("expresión vacía")
	}
	p, err := newParser(src)
	if err != nil {
		return nil, err
	}
	e, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	t := p.peek()
	if t.Kind != TokEOF {
		return nil, fmt.Errorf("sobra %q en la posición %d — usa /ecuacion si quieres '='", t.Text, t.Pos)
	}
	return e, nil
}

// InequalityRelation es una relación izquierda op derecha.
type InequalityRelation struct {
	Left  Expr
	Right Expr
	Op    string
}

// Inequality es una relación o una cadena de relaciones.
type Inequality struct {
	Relations []InequalityRelation
}

// ParseInequality parsea a < b, a <= b, y cadenas como
// -4 < 5-3x <= 14. Las relaciones se resuelven por separado y se
// intersectan.
func ParseInequality(src string) (Inequality, error) {
	p, err := newParser(src)
	if err != nil {
		return Inequality{}, err
	}
	left, err := p.parseExpr(0)
	if err != nil {
		return Inequality{}, err
	}
	var out Inequality
	for p.peek().Kind == TokRel {
		op := p.next().Text
		right, err := p.parseExpr(0)
		if err != nil {
			return Inequality{}, err
		}
		out.Relations = append(out.Relations, InequalityRelation{Left: left, Right: right, Op: op})
		left = right
	}
	if len(out.Relations) == 0 {
		return Inequality{}, fmt.Errorf("se esperaba una relación <, <=, > o >= (posición %d)", p.peek().Pos)
	}
	if t := p.peek(); t.Kind != TokEOF {
		return Inequality{}, fmt.Errorf("sobra %q en la posición %d", t.Text, t.Pos)
	}
	return out, nil
}

// ParseEquation parsea una ecuación lhs=rhs para /ecuacion.
func ParseEquation(src string) (lhs, rhs Expr, err error) {
	p, perr := newParser(src)
	if perr != nil {
		return nil, nil, perr
	}
	lhs, err = p.parseExpr(bpEq - 1)
	if err != nil {
		return nil, nil, err
	}
	t := p.peek()
	if t.Kind != TokEq {
		return nil, nil, fmt.Errorf("se esperaba '=' en la posición %d (una ecuación lleva exactamente un '=')", t.Pos)
	}
	p.next() // consume '='
	rhs, err = p.parseExpr(0)
	if err != nil {
		return nil, nil, err
	}
	if t := p.peek(); t.Kind != TokEOF {
		return nil, nil, fmt.Errorf("sobra %q en la posición %d (una ecuación lleva exactamente un '=')", t.Text, t.Pos)
	}
	return lhs, rhs, nil
}

type parser struct {
	toks     []Token
	i        int
	absDepth int
}

func newParser(src string) (*parser, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	return &parser{toks: toks}, nil
}

func (p *parser) peek() Token { return p.toks[p.i] }

func (p *parser) next() Token {
	t := p.toks[p.i]
	if p.i < len(p.toks)-1 {
		p.i++
	}
	return t
}

// parseExpr es el núcleo Pratt: nud (operandos) + led (operadores binarios
// y multiplicación implícita).
func (p *parser) parseExpr(minBp int) (Expr, error) {
	left, err := p.parseNud()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		switch t.Kind {
		case TokOp:
			bp, right := opBP(t.Text)
			if bp < minBp {
				return left, nil
			}
			p.next()
			rhs, err := p.parseExpr(right)
			if err != nil {
				return nil, err
			}
			left = combine(left, t.Text, rhs)
		case TokNum, TokVar, TokConst, TokFunc, TokLParen:
			// Multiplicación implícita: 2x, x(y+1), 2sin(x)
			if minBp > bpMul {
				return left, nil
			}
			rhs, err := p.parseExpr(bpOperand)
			if err != nil {
				return nil, err
			}
			left = Mul{Factors: []Expr{left, rhs}}
		case TokPipe:
			if p.absDepth > 0 {
				return left, nil
			}
			if minBp > bpMul {
				return left, nil
			}
			rhs, err := p.parseExpr(bpOperand)
			if err != nil {
				return nil, err
			}
			left = Mul{Factors: []Expr{left, rhs}}
		case TokRParen, TokComma, TokEq, TokRel, TokEOF:
			return left, nil
		default:
			return nil, fmt.Errorf("token inesperado %q (posición %d)", t.Text, t.Pos)
		}
	}
}

// parseNud lee un operando: número, variable, constante, función, grupo o
// signo unario.
func (p *parser) parseNud() (Expr, error) {
	t := p.next()
	switch t.Kind {
	case TokNum:
		return Num{Text: t.Text}, nil
	case TokVar:
		return Var{Name: t.Text}, nil
	case TokConst:
		return Const{Name: t.Text}, nil
	case TokFunc:
		return p.parseFuncCall(t)
	case TokOp:
		if t.Text != "-" {
			return nil, fmt.Errorf("operador %q sin operando izquierdo (posición %d)", t.Text, t.Pos)
		}
		operand, err := p.parseExpr(bpUnary)
		if err != nil {
			return nil, err
		}
		return Neg{X: operand}, nil
	case TokLParen:
		return p.parseGroup()
	case TokPipe:
		return p.parseAbs(t)
	case TokRParen:
		return nil, fmt.Errorf("')' sobrante (posición %d)", t.Pos)
	case TokComma:
		return nil, fmt.Errorf("',' inesperada (posición %d)", t.Pos)
	case TokEq:
		return nil, fmt.Errorf("se esperaba una expresión antes de '=' (posición %d)", t.Pos)
	case TokRel:
		return nil, fmt.Errorf("se esperaba una expresión antes de %q (posición %d)", t.Text, t.Pos)
	default:
		return nil, errors.New("expresión vacía o falta un operando")
	}
}

// parseFuncCall consume func(arg) completo tras reconocer el nombre.
func (p *parser) parseFuncCall(t Token) (Expr, error) {
	if p.peek().Kind != TokLParen {
		return nil, fmt.Errorf("se esperaba '(' tras %s (posición %d)", t.Text, t.Pos)
	}
	p.next()
	if t.Text == fnRaiz {
		return p.parseRaizCall(t)
	}
	arg, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	closing := p.peek()
	if closing.Kind != TokRParen {
		return nil, fmt.Errorf("se esperaba ')' tras el argumento de %s (posición %d)", t.Text, closing.Pos)
	}
	p.next()
	return Call{Name: t.Text, Arg: arg}, nil
}

// parseRaizCall interpreta raiz(n, expr) como una potencia con exponente
// racional. Para índice 2 reutiliza sqrt(expr), de modo que el resto del
// motor simbólico no necesita un nodo nuevo.
func (p *parser) parseRaizCall(t Token) (Expr, error) {
	first, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	// raiz(x) es la raíz cuadrada; raiz(n, x) es la raíz n-ésima.
	if p.peek().Kind == TokRParen {
		p.next()
		return makeRoot(first, 2)
	}
	if p.peek().Kind != TokComma {
		return nil, fmt.Errorf("raiz necesita raiz(x) o raiz(n, x) (posición %d)", t.Pos)
	}
	p.next() // consume ','
	rad, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	closing := p.peek()
	if closing.Kind != TokRParen {
		return nil, fmt.Errorf("se esperaba ')' tras el radicando de raiz (posición %d)", closing.Pos)
	}
	p.next()

	n, ok := positiveIntLiteral(first)
	if !ok {
		return nil, fmt.Errorf("el índice de raiz debe ser un entero positivo (posición %d)", t.Pos)
	}
	if n == 1 {
		return rad, nil
	}
	return makeRoot(rad, n)
}

// positiveIntLiteral extrae un entero positivo de un literal Num.
func positiveIntLiteral(e Expr) (int, bool) {
	num, ok := e.(Num)
	if !ok || strings.ContainsAny(num.Text, "./") {
		return 0, false
	}
	n, err := strconv.Atoi(num.Text)
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

// makeRoot convierte raiz(n, x) en sqrt(x) o x^(1/n), sacando el signo
// cuando el índice es impar. Un índice par con radicando negativo se
// rechaza porque el resultado no es real.
func makeRoot(rad Expr, n int) (Expr, error) {
	if neg, ok := rad.(Neg); ok {
		if n%2 == 0 {
			return nil, errors.New("raíz de índice par de una cantidad negativa: los complejos no están soportados")
		}
		inner, err := makeRoot(neg.X, n)
		if err != nil {
			return nil, err
		}
		return Neg{X: inner}, nil
	}
	if n == 2 {
		return Call{Name: fnSqrt, Arg: rad}, nil
	}
	return Pow{Base: rad, Exp: Num{Text: "1/" + strconv.Itoa(n)}}, nil
}

// parseAbs consume |expr| y lo convierte internamente en abs(expr).
func (p *parser) parseAbs(t Token) (Expr, error) {
	p.absDepth++
	inner, err := p.parseExpr(0)
	p.absDepth--
	if err != nil {
		return nil, err
	}
	closing := p.peek()
	if closing.Kind != TokPipe {
		return nil, fmt.Errorf("valor absoluto sin cerrar: se esperaba '|' (posición %d)", t.Pos)
	}
	p.next()
	return Call{Name: fnAbs, Arg: inner}, nil
}

// parseGroup consume (expr) y devuelve la expresión interior.
func (p *parser) parseGroup() (Expr, error) {
	inner, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	closing := p.peek()
	if closing.Kind != TokRParen {
		return nil, fmt.Errorf("paréntesis sin cerrar: se esperaba ')' en la posición %d", closing.Pos)
	}
	p.next()
	return inner, nil
}

// opBP devuelve la precedencia y cómo se lee el lado derecho:
//   - '^' es asociativo a la derecha (consume la misma precedencia)
//   - el resto son asociativos a la izquierda (bp+1)
func opBP(op string) (bp, rhs int) {
	switch op {
	case "+", "-":
		return bpAdd, bpAdd + 1
	case "*", "/":
		return bpMul, bpMul + 1
	case "^":
		return bpPow, bpPow
	}
	return 0, 0
}

func combine(left Expr, op string, right Expr) Expr {
	switch op {
	case "+":
		return Add{Terms: []Expr{left, right}}
	case "-":
		return Add{Terms: []Expr{left, Neg{X: right}}}
	case "*":
		return Mul{Factors: []Expr{left, right}}
	case "/":
		return Div{Num: left, Den: right}
	case "^":
		return Pow{Base: left, Exp: right}
	}
	return left
}
