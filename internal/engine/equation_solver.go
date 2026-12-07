package engine

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"tuniversalcalc/internal/render"
)

var (
	errNotUnivariate     = errors.New("la ecuación tiene más de una variable")
	errUnsupportedDegree = errors.New("grado de ecuación no soportado")
)

// exactRoot es una solución real exacta. Rat no es nil cuando la solución es
// un número racional; Expr/Ascii/Unicode permiten representar radicales.
type exactRoot struct {
	Rat     *big.Rat
	Expr    Expr
	Ascii   string
	Unicode string
}

func rootFromRat(r *big.Rat) exactRoot {
	ascii := ratString(r)
	return exactRoot{
		Rat:     ratCopy(r),
		Expr:    Num{Text: ascii},
		Ascii:   ascii,
		Unicode: render.Pretty(ascii),
	}
}

func rootFromExpr(e Expr) exactRoot {
	ascii, unicode := formatEquationValue(e)
	return exactRoot{Expr: e, Ascii: ascii, Unicode: unicode}
}

func formatEquationValue(e Expr) (string, string) {
	if p, err := ExprToPolynomial(e); err == nil {
		p, err = p.canonical()
		if err == nil {
			return FormatPolynomial(p)
		}
	}
	ascii := e.Ascii()
	return ascii, render.Pretty(ascii)
}

func dedupeRoots(roots []exactRoot) []exactRoot {
	seen := map[string]bool{}
	out := make([]exactRoot, 0, len(roots))
	for _, r := range roots {
		if seen[r.Ascii] {
			continue
		}
		seen[r.Ascii] = true
		out = append(out, r)
	}
	return out
}

func evalResolver(decl Decl, variable string) ([]string, error) {
	return Resolver(decl, variable)
}

// Resolver resuelve una ecuación o inecuación declarada. Si variable está
// vacía, se infiere cuando el objeto tiene una sola variable.
func Resolver(decl Decl, variable string) ([]string, error) {
	switch decl.Tipo {
	case DeclEcuacion:
		return resolverEquation(decl, variable)
	case DeclInecuacion:
		return resolverInequality(decl, variable)
	default:
		return nil, errors.New("resolver opera sobre una ecuación o inecuación")
	}
}

func resolverEquation(decl Decl, variable string) ([]string, error) {
	lhs, rhs, err := ParseEquation(decl.Raw)
	if err != nil {
		return nil, err
	}
	vars := VariablesOf(decl)
	v, err := chooseEquationVariable(vars, variable)
	if err != nil {
		return nil, err
	}
	whole := lhs
	if !exprIsZero(rhs) {
		whole = Add{Terms: []Expr{lhs, Neg{X: rhs}}}
	}
	steps := []string{
		"Ecuación normalizada: " + whole.Ascii() + " = 0",
		"Variable: " + v,
	}
	roots, solveSteps, err := solveEquationExpr(whole, v)
	steps = append(steps, solveSteps...)
	if err != nil {
		return nil, err
	}
	if len(roots) > 0 {
		steps = append(steps, "Soluciones reales:")
		for _, r := range roots {
			steps = append(steps, v+" = "+r.Ascii)
		}
		unicode := make([]string, 0, len(roots))
		for _, r := range roots {
			unicode = append(unicode, v+" = "+r.Unicode)
		}
		steps = append(steps, "Unicode: "+strings.Join(unicode, ", "))
	}
	return steps, nil
}

func exprIsZero(e Expr) bool {
	p, err := ExprToPolynomial(e)
	if err != nil {
		return false
	}
	return p.isZero()
}

func chooseEquationVariable(vars []string, requested string) (string, error) {
	requested = strings.TrimSpace(strings.ToLower(requested))
	if requested != "" {
		if !slices.Contains(vars, requested) {
			return "", fmt.Errorf("la variable %q no aparece en la ecuación — variables: %s",
				requested, strings.Join(vars, ", "))
		}
		return requested, nil
	}
	switch len(vars) {
	case 0:
		return "", errors.New("el objeto no contiene variables")
	case 1:
		return vars[0], nil
	default:
		return "", fmt.Errorf("el objeto tiene varias variables (%s): indica cuál resolver, por ejemplo /resolver %s",
			strings.Join(vars, ", "), vars[0])
	}
}

// solveEquationExpr intenta los distintos métodos exactos en orden.
//
//nolint:gocyclo // despacho por familias de ecuaciones
func solveEquationExpr(e Expr, v string) ([]exactRoot, []string, error) {
	if containsAbs(e) {
		if roots, steps, handled, err := solveAbsoluteEquation(e, v); handled {
			return roots, steps, err
		}
	}
	if hasRadicalPower(e, v) {
		if roots, steps, handled, err := solveRadicalCommonFactor(e, v); handled {
			return roots, steps, err
		}
	}

	var lastErr error
	if p, err := ExprToPolynomial(e); err == nil && !hasNegativeExponents(p) {
		roots, steps, polyErr := solvePolynomialEquation(p, v)
		if polyErr == nil {
			return roots, steps, nil
		}
		lastErr = polyErr
		if errors.Is(polyErr, errNotUnivariate) {
			if roots, steps, handled, ferr := solveLinearFormula(p, onePolynomial(), v); handled {
				return roots, steps, ferr
			}
		}
	}

	if r, err := exprToRational(e); err == nil {
		r, err = r.canonical()
		if err != nil {
			return nil, nil, err
		}
		if r.Den.isZero() {
			return nil, nil, errors.New("división por cero")
		}
		if roots, steps, handled, err := solveRationalEquation(r, v); handled {
			return roots, steps, err
		}
		if roots, steps, handled, err := solveLinearFormula(r.Num, r.Den, v); handled {
			return roots, steps, err
		}
	}
	if lastErr != nil {
		return nil, nil, lastErr
	}
	return nil, nil, errors.New("ecuación no soportada por el solver exacto")
}

func hasNegativeExponents(p Polynomial) bool {
	for _, m := range p {
		for _, exp := range m.Factors {
			if exp.Sign() < 0 {
				return true
			}
		}
	}
	return false
}

// solvePolynomialEquation resuelve un polinomio univariado de grado 1 o 2,
// o una bicuadrada de grado 4.
func solvePolynomialEquation(p Polynomial, v string) ([]exactRoot, []string, error) {
	coeffs, degree, err := coefficientsInVariable(p, v)
	if err != nil {
		return nil, nil, err
	}
	switch degree {
	case 0:
		if coeffs[0].Sign() == 0 {
			return nil, []string{"Identidad: cualquier " + v + " es solución."}, nil
		}
		return nil, []string{"Sin solución: la ecuación se reduce a una igualdad falsa."}, nil
	case 1:
		root, err := ratQuo(ratNeg(coeffs[0]), coeffs[1])
		if err != nil {
			return nil, nil, err
		}
		steps := []string{
			"Ecuación lineal: " + formatLinearEquation(v, coeffs[1], coeffs[0]),
			"Despejando: " + v + " = " + ratString(root),
		}
		return []exactRoot{rootFromRat(root)}, steps, nil
	case 2:
		return solveQuadraticCoeffs(coeffs[2], coeffs[1], coeffs[0], v)
	case 4:
		return solveBiquadratic(coeffs, v)
	default:
		return nil, nil, fmt.Errorf("%w: grado %d", errUnsupportedDegree, degree)
	}
}

// coefficientsInVariable exige que todos los términos dependan solo de v y
// devuelve coeficientes racionales por grado.
func coefficientsInVariable(p Polynomial, v string) (map[int]*big.Rat, int, error) {
	coeffs := map[int]*big.Rat{}
	degree := 0
	for _, m := range p {
		if m.Coeff.Sign() == 0 {
			continue
		}
		termDeg := 0
		for base, exp := range m.Factors {
			if base.Kind != BaseVar || base.Var != v {
				return nil, 0, errNotUnivariate
			}
			if !exp.IsInt() {
				return nil, 0, errors.New("el exponente de " + v + " debe ser entero")
			}
			k, ok := ratInt64(exp)
			if !ok || k < 0 {
				return nil, 0, errors.New("grado de " + v + " no soportado")
			}
			termDeg += int(k)
		}
		if termDeg > degree {
			degree = termDeg
		}
		if coeffs[termDeg] == nil {
			coeffs[termDeg] = ratZero()
		}
		coeffs[termDeg] = ratAdd(coeffs[termDeg], m.Coeff)
	}
	for i := 0; i <= degree; i++ {
		if coeffs[i] == nil {
			coeffs[i] = ratZero()
		}
	}
	return coeffs, degree, nil
}

func formatLinearEquation(v string, a, b *big.Rat) string {
	left := formatCoefficientTerm(a, v)
	switch b.Sign() {
	case 1:
		left += " + " + ratString(b)
	case -1:
		left += " - " + ratString(ratAbs(b))
	}
	return left + " = 0"
}

func formatCoefficientTerm(coeff *big.Rat, v string) string {
	if coeff.Cmp(ratOne()) == 0 {
		return v
	}
	if coeff.Cmp(ratNeg(ratOne())) == 0 {
		return "-" + v
	}
	return ratString(coeff) + "*" + v
}

func solveQuadraticCoeffs(a, b, c *big.Rat, v string) ([]exactRoot, []string, error) {
	if a.Sign() == 0 {
		var p Polynomial
		if b.Sign() != 0 {
			m := monomialVar(v)
			m.Coeff = ratCopy(b)
			p = append(p, m)
		}
		if c.Sign() != 0 {
			p = append(p, monomialFromRat(c))
		}
		p, err := p.canonical()
		if err != nil {
			return nil, nil, err
		}
		return solvePolynomialEquation(p, v)
	}
	disc := ratSub(ratMul(b, b), ratMul(ratFromInt64(4), ratMul(a, c)))
	steps := []string{
		fmt.Sprintf("Ecuación cuadrática: a = %s, b = %s, c = %s",
			ratString(a), ratString(b), ratString(c)),
		"Discriminante Δ = b^2 - 4*a*c = " + ratString(disc),
	}
	switch {
	case disc.Sign() < 0:
		steps = append(steps, "Δ < 0: no hay soluciones reales.")
		return nil, steps, nil
	case disc.Sign() == 0:
		root, err := ratQuo(ratNeg(b), ratMul(ratFromInt64(2), a))
		if err != nil {
			return nil, nil, err
		}
		steps = append(steps, "Raíz doble: "+v+" = "+ratString(root))
		return []exactRoot{rootFromRat(root)}, steps, nil
	default:
		if sq, ok := ratSqrt(disc); ok {
			den := ratMul(ratFromInt64(2), a)
			r1, err := ratQuo(ratAdd(ratNeg(b), sq), den)
			if err != nil {
				return nil, nil, err
			}
			r2, err := ratQuo(ratSub(ratNeg(b), sq), den)
			if err != nil {
				return nil, nil, err
			}
			steps = append(steps,
				"Raíces racionales: "+v+" = "+ratString(r1)+", "+v+" = "+ratString(r2))
			return []exactRoot{rootFromRat(r1), rootFromRat(r2)}, steps, nil
		}
		sqrtD := Call{Name: fnSqrt, Arg: Num{Text: ratString(disc)}}
		twoA := Num{Text: ratString(ratMul(ratFromInt64(2), a))}
		negB := Num{Text: ratString(ratNeg(b))}
		r1 := Div{Num: Add{Terms: []Expr{negB, sqrtD}}, Den: twoA}
		r2 := Div{Num: Add{Terms: []Expr{negB, Neg{X: sqrtD}}}, Den: twoA}
		steps = append(steps,
			"Raíces exactas con radicales:",
			"  "+v+" = "+formatEquationValueAscii(r1),
			"  "+v+" = "+formatEquationValueAscii(r2),
		)
		return []exactRoot{rootFromExpr(r1), rootFromExpr(r2)}, steps, nil
	}
}

func formatEquationValueAscii(e Expr) string {
	ascii, _ := formatEquationValue(e)
	return ascii
}

// solveBiquadratic resuelve ax^4 + bx^2 + c = 0 mediante u = x^2.
func solveBiquadratic(coeffs map[int]*big.Rat, v string) ([]exactRoot, []string, error) {
	for deg, coeff := range coeffs {
		if coeff.Sign() != 0 && deg != 0 && deg != 2 && deg != 4 {
			return nil, nil, errors.New("la bicuadrada contiene potencias impares de " + v)
		}
	}
	a, b, c := coeffs[4], coeffs[2], coeffs[0]
	if a.Sign() == 0 {
		return nil, nil, errUnsupportedDegree
	}
	uRoots, uSteps, err := solveQuadraticCoeffs(a, b, c, "u")
	if err != nil {
		return nil, nil, err
	}
	steps := []string{
		"Sustitución: u = " + v + "^2",
		"Ecuación cuadrática en u: " + formatQuadraticEquation("u", a, b, c),
	}
	steps = append(steps, uSteps...)

	var roots []exactRoot
	for _, u := range uRoots {
		if u.Rat == nil {
			return nil, steps, errors.New("bicuadrada con raíz u no racional: no soportada")
		}
		switch u.Rat.Sign() {
		case -1:
			steps = append(steps, "u = "+ratString(u.Rat)+" es negativo: no produce soluciones reales para "+v+".")
		case 0:
			roots = append(roots, rootFromRat(ratZero()))
			steps = append(steps, "u = 0 → "+v+" = 0")
		default:
			sqrtU := Call{Name: fnSqrt, Arg: Num{Text: ratString(u.Rat)}}
			roots = append(roots, rootFromExpr(sqrtU), rootFromExpr(Neg{X: sqrtU}))
			steps = append(steps, "u = "+ratString(u.Rat)+" → "+v+" = ±"+formatEquationValueAscii(sqrtU))
		}
	}
	return dedupeRoots(roots), steps, nil
}

func formatQuadraticEquation(v string, a, b, c *big.Rat) string {
	var p Polynomial
	if a.Sign() != 0 {
		m := monomialVar(v)
		m.Factors[variableBase(v)] = ratFromInt64(2)
		m.Coeff = ratCopy(a)
		p = append(p, m)
	}
	if b.Sign() != 0 {
		m := monomialVar(v)
		m.Coeff = ratCopy(b)
		p = append(p, m)
	}
	if c.Sign() != 0 {
		p = append(p, monomialFromRat(c))
	}
	p, err := p.canonical()
	if err != nil {
		return "0 = 0"
	}
	ascii, _ := FormatPolynomial(p)
	return ascii + " = 0"
}

func containsAbs(e Expr) bool {
	switch n := e.(type) {
	case Call:
		return n.Name == fnAbs || containsAbs(n.Arg)
	case Neg:
		return containsAbs(n.X)
	case Add:
		return slices.ContainsFunc(n.Terms, containsAbs)
	case Mul:
		return slices.ContainsFunc(n.Factors, containsAbs)
	case Div:
		return containsAbs(n.Num) || containsAbs(n.Den)
	case Pow:
		return containsAbs(n.Base) || containsAbs(n.Exp)
	}
	return false
}
