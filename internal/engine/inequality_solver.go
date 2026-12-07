package engine

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"tuniversalcalc/internal/render"
)

// inequalityInterval representa un intervalo con extremos racionales; nil
// significa −∞ o +∞.
type inequalityInterval struct {
	lo, hi             *big.Rat
	loClosed, hiClosed bool
}

type inequalitySet []inequalityInterval

func allRealSet() inequalitySet {
	return inequalitySet{{loClosed: false, hiClosed: false}}
}

func pointSet(r *big.Rat) inequalitySet {
	return inequalitySet{{lo: ratCopy(r), hi: ratCopy(r), loClosed: true, hiClosed: true}}
}

//nolint:gocyclo // fusión de intervalos con distintos tipos de extremos
func normalizeInequalitySet(s inequalitySet) inequalitySet {
	if len(s) == 0 {
		return nil
	}
	sort.Slice(s, func(i, j int) bool {
		if s[i].lo == nil || s[j].lo == nil {
			return s[i].lo == nil && s[j].lo != nil
		}
		c := ratCmp(s[i].lo, s[j].lo)
		if c != 0 {
			return c < 0
		}
		if s[i].loClosed != s[j].loClosed {
			return s[i].loClosed
		}
		return intervalUpperLess(s[i], s[j])
	})
	out := make(inequalitySet, 0, len(s))
	for _, cur := range s {
		if cur.lo != nil && cur.hi != nil {
			c := ratCmp(cur.lo, cur.hi)
			if c > 0 || (c == 0 && (!cur.loClosed || !cur.hiClosed)) {
				continue
			}
		}
		if len(out) == 0 {
			out = append(out, cur)
			continue
		}
		last := &out[len(out)-1]
		if intervalsTouch(*last, cur) {
			if last.hi == nil {
				continue
			}
			if cur.hi == nil {
				last.hi = nil
				last.hiClosed = false
				continue
			}
			c := ratCmp(cur.hi, last.hi)
			if c > 0 {
				last.hi = cur.hi
				last.hiClosed = cur.hiClosed
			} else if c == 0 {
				last.hiClosed = last.hiClosed || cur.hiClosed
			}
			continue
		}
		out = append(out, cur)
	}
	return out
}

func intervalUpperLess(a, b inequalityInterval) bool {
	if a.hi == nil {
		return false
	}
	if b.hi == nil {
		return true
	}
	c := ratCmp(a.hi, b.hi)
	if c != 0 {
		return c < 0
	}
	return !a.hiClosed && b.hiClosed
}

func intervalsTouch(a, b inequalityInterval) bool {
	if a.hi == nil || b.lo == nil {
		return true
	}
	c := ratCmp(a.hi, b.lo)
	return c > 0 || (c == 0 && (a.hiClosed || b.loClosed))
}

func unionInequalitySets(a, b inequalitySet) inequalitySet {
	out := make(inequalitySet, 0, len(a)+len(b))
	out = append(out, a...)
	out = append(out, b...)
	return normalizeInequalitySet(out)
}

func intersectInequalitySets(a, b inequalitySet) inequalitySet {
	var out inequalitySet
	for _, x := range a {
		for _, y := range b {
			if cur, ok := intersectIntervals(x, y); ok {
				out = append(out, cur)
			}
		}
	}
	return normalizeInequalitySet(out)
}

//nolint:gocyclo // cálculo de extremos, infinitos y cierres
func intersectIntervals(a, b inequalityInterval) (inequalityInterval, bool) {
	var out inequalityInterval
	switch {
	case a.lo == nil:
		out.lo, out.loClosed = b.lo, b.loClosed
	case b.lo == nil:
		out.lo, out.loClosed = a.lo, a.loClosed
	default:
		c := ratCmp(a.lo, b.lo)
		switch {
		case c > 0:
			out.lo, out.loClosed = a.lo, a.loClosed
		case c < 0:
			out.lo, out.loClosed = b.lo, b.loClosed
		default:
			out.lo = a.lo
			out.loClosed = a.loClosed && b.loClosed
		}
	}
	switch {
	case a.hi == nil:
		out.hi, out.hiClosed = b.hi, b.hiClosed
	case b.hi == nil:
		out.hi, out.hiClosed = a.hi, a.hiClosed
	default:
		c := ratCmp(a.hi, b.hi)
		switch {
		case c < 0:
			out.hi, out.hiClosed = a.hi, a.hiClosed
		case c > 0:
			out.hi, out.hiClosed = b.hi, b.hiClosed
		default:
			out.hi = a.hi
			out.hiClosed = a.hiClosed && b.hiClosed
		}
	}
	if out.lo != nil && out.hi != nil {
		c := ratCmp(out.lo, out.hi)
		if c > 0 || (c == 0 && (!out.loClosed || !out.hiClosed)) {
			return inequalityInterval{}, false
		}
	}
	return out, true
}

func formatInequalitySet(s inequalitySet, unicode bool) string {
	if len(s) == 0 {
		return "∅"
	}
	parts := make([]string, 0, len(s))
	for _, in := range s {
		parts = append(parts, formatInequalityInterval(in, unicode))
	}
	return strings.Join(parts, " ∪ ")
}

func formatInequalityInterval(in inequalityInterval, unicode bool) string {
	if in.lo != nil && in.hi != nil && ratCmp(in.lo, in.hi) == 0 {
		return "{" + inequalityRat(in.lo, unicode) + "}"
	}
	lo := "-∞"
	if unicode {
		lo = "−∞"
	}
	if in.lo != nil {
		lo = inequalityRat(in.lo, unicode)
	}
	hi := "∞"
	if in.hi != nil {
		hi = inequalityRat(in.hi, unicode)
	}
	left, right := "(", ")"
	if in.loClosed {
		left = "["
	}
	if in.hiClosed {
		right = "]"
	}
	return left + lo + ", " + hi + right
}

func inequalityRat(r *big.Rat, unicode bool) string {
	s := ratString(r)
	if unicode {
		return render.Pretty(s)
	}
	return s
}

// resolverInequality resuelve una inecuación declarada con /inecuacion.
func resolverInequality(decl Decl, variable string) ([]string, error) {
	ineq, err := ParseInequality(decl.Raw)
	if err != nil {
		return nil, err
	}
	vars := VariablesOf(decl)
	v, err := chooseEquationVariable(vars, variable)
	if err != nil {
		return nil, err
	}
	steps := []string{
		"Inecuación: " + decl.Raw,
		"Variable: " + v,
	}
	current := allRealSet()
	for i, rel := range ineq.Relations {
		set, relSteps, err := solveInequalityRelation(rel.Left, rel.Right, rel.Op, v)
		if err != nil {
			return nil, err
		}
		steps = append(steps, fmt.Sprintf("Relación %d: %s", i+1, formatInequalityRelation(rel)))
		steps = append(steps, relSteps...)
		steps = append(steps, "Solución parcial: "+formatInequalitySet(set, false))
		if i == 0 {
			current = set
		} else {
			current = intersectInequalitySets(current, set)
		}
	}
	ascii := formatInequalitySet(current, false)
	unicode := formatInequalitySet(current, true)
	steps = append(steps,
		"Solución: "+ascii,
		"Unicode: "+unicode,
	)
	return steps, nil
}

func formatInequalityRelation(rel InequalityRelation) string {
	return rel.Left.Ascii() + " " + rel.Op + " " + rel.Right.Ascii()
}

func solveInequalityRelation(left, right Expr, op, v string) (inequalitySet, []string, error) {
	if call, ok := left.(Call); ok && call.Name == fnAbs {
		return solveAbsoluteInequality(call.Arg, op, right, v)
	}
	if call, ok := right.(Call); ok && call.Name == fnAbs {
		return solveAbsoluteInequality(call.Arg, reverseInequalityOp(op), left, v)
	}
	if containsAbs(left) || containsAbs(right) {
		return nil, nil, errors.New("solo se admite un valor absoluto aislable en la inecuación")
	}

	f := Expr(Add{Terms: []Expr{left, Neg{X: right}}})
	if p, err := ExprToPolynomial(f); err == nil && !hasNegativeExponents(p) {
		if _, _, ok := univariateCoeffs(p); ok {
			return solvePolynomialInequality(p, op, v)
		}
		if p.isZero() {
			return solvePolynomialInequality(p, op, v)
		}
	}
	if r, err := exprToRational(f); err == nil {
		r, err = r.canonical()
		if err != nil {
			return nil, nil, err
		}
		return solveRationalInequality(r, op, v)
	}
	return nil, nil, errors.New("inecuación no soportada por el solver exacto")
}

func solvePolynomialInequality(p Polynomial, op, v string) (inequalitySet, []string, error) {
	roots, err := rationalRootsOfPolynomial(p, v)
	if err != nil {
		return nil, nil, err
	}
	set, table := buildSignChart(p, onePolynomial(), op, v, roots, nil)
	steps := []string{
		"Polinomio normalizado: " + formatPolynomialDisplay(p, false) + " " + op + " 0",
	}
	if len(roots) > 0 {
		steps = append(steps, "Puntos críticos: "+formatRatList(roots, false))
	}
	steps = append(steps, table...)
	return set, steps, nil
}

func solveRationalInequality(r rationalExpr, op, v string) (inequalitySet, []string, error) {
	numRoots, err := rationalRootsOfPolynomial(r.Num, v)
	if err != nil {
		return nil, nil, err
	}
	denRoots, err := rationalRootsOfPolynomial(r.Den, v)
	if err != nil {
		return nil, nil, err
	}
	set, table := buildSignChart(r.Num, r.Den, op, v, numRoots, denRoots)
	steps := []string{
		"Inecuación racional: se combinan las fracciones.",
		"Numerador: " + formatPolynomialDisplay(r.Num, false),
		"Denominador: " + formatPolynomialDisplay(r.Den, false) + " ≠ 0",
	}
	if len(numRoots) > 0 {
		steps = append(steps, "Ceros del numerador: "+formatRatList(numRoots, false))
	}
	if len(denRoots) > 0 {
		steps = append(steps, "Excluidos por el denominador: "+formatRatList(denRoots, false))
	}
	steps = append(steps, table...)
	return set, steps, nil
}

//nolint:gocyclo // construcción de intervalos y tabla de signos
func buildSignChart(num, den Polynomial, op, v string, numRoots, denRoots []*big.Rat) (inequalitySet, []string) {
	points := append([]*big.Rat{}, numRoots...)
	points = append(points, denRoots...)
	points = uniqueSortedRationals(points)
	numKeys := rationalSet(numRoots)
	denKeys := rationalSet(denRoots)

	var set inequalitySet
	var table []string
	for i := 0; i <= len(points); i++ {
		var lo, hi *big.Rat
		if i > 0 {
			lo = points[i-1]
		}
		if i < len(points) {
			hi = points[i]
		}
		test := testPointForInterval(lo, hi)
		sign := signOfRationalAt(num, den, v, test)
		if signMatches(op, sign) {
			in := inequalityInterval{lo: lo, hi: hi}
			if lo != nil && includesEquality(op) && numKeys[ratString(lo)] && !denKeys[ratString(lo)] {
				in.loClosed = true
			}
			if hi != nil && includesEquality(op) && numKeys[ratString(hi)] && !denKeys[ratString(hi)] {
				in.hiClosed = true
			}
			set = append(set, in)
		}
		table = append(table, formatSignInterval(lo, hi)+": "+signText(sign))
	}
	if includesEquality(op) {
		for _, root := range numRoots {
			if !denKeys[ratString(root)] {
				set = append(set, pointSet(root)...)
			}
		}
	}
	return normalizeInequalitySet(set), table
}

//nolint:gocyclo // casos <, <=, > y >= para valor absoluto
func solveAbsoluteInequality(arg Expr, op string, right Expr, v string) (inequalitySet, []string, error) {
	b, err := constantRational(right)
	if err != nil {
		return nil, nil, fmt.Errorf("el lado derecho de |u| %s r debe ser una constante racional: %w", op, err)
	}
	steps := []string{
		"Valor absoluto: |" + arg.Ascii() + "| " + op + " " + ratString(b),
	}
	zero := ratZero()
	switch op {
	case "<", "<=":
		if b.Cmp(zero) < 0 {
			steps = append(steps, "El lado derecho es negativo: sin solución.")
			return nil, steps, nil
		}
		if b.Sign() == 0 {
			if op == "<" {
				steps = append(steps, "|u| < 0 no tiene solución.")
				return nil, steps, nil
			}
			le, _, err := solveRelationValue(arg, zero, "<=", v)
			if err != nil {
				return nil, steps, err
			}
			ge, _, err := solveRelationValue(arg, zero, ">=", v)
			steps = append(steps, "Caso único: "+arg.Ascii()+" = 0")
			return intersectInequalitySets(le, ge), steps, err
		}
		upperOp := op
		lowerOp := ">"
		if op == "<=" {
			lowerOp = ">="
		}
		upper, upperSteps, err := solveRelationValue(arg, b, upperOp, v)
		if err != nil {
			return nil, steps, err
		}
		lower, lowerSteps, err := solveRelationValue(arg, ratNeg(b), lowerOp, v)
		if err != nil {
			return nil, steps, err
		}
		steps = append(steps, "Caso superior: "+arg.Ascii()+" "+upperOp+" "+ratString(b))
		steps = append(steps, upperSteps...)
		steps = append(steps, "Caso inferior: "+arg.Ascii()+" "+lowerOp+" "+ratString(ratNeg(b)))
		steps = append(steps, lowerSteps...)
		return intersectInequalitySets(lower, upper), steps, nil
	case ">", ">=":
		if b.Cmp(zero) < 0 {
			steps = append(steps, "|u| siempre es mayor que un número negativo: todos los reales.")
			return allRealSet(), steps, nil
		}
		if b.Sign() == 0 {
			if op == ">=" {
				steps = append(steps, "|u| >= 0 siempre: todos los reales.")
				return allRealSet(), steps, nil
			}
			left, leftSteps, err := solveRelationValue(arg, zero, "<", v)
			if err != nil {
				return nil, steps, err
			}
			rightSet, rightSteps, err := solveRelationValue(arg, zero, ">", v)
			if err != nil {
				return nil, steps, err
			}
			steps = append(steps, "Casos: "+arg.Ascii()+" < 0 o "+arg.Ascii()+" > 0")
			steps = append(steps, leftSteps...)
			steps = append(steps, rightSteps...)
			return unionInequalitySets(left, rightSet), steps, nil
		}
		upperOp := ">"
		lowerOp := "<"
		if op == ">=" {
			upperOp = ">="
			lowerOp = "<="
		}
		upper, upperSteps, err := solveRelationValue(arg, b, upperOp, v)
		if err != nil {
			return nil, steps, err
		}
		lower, lowerSteps, err := solveRelationValue(arg, ratNeg(b), lowerOp, v)
		if err != nil {
			return nil, steps, err
		}
		steps = append(steps, "Caso superior: "+arg.Ascii()+" "+upperOp+" "+ratString(b))
		steps = append(steps, upperSteps...)
		steps = append(steps, "Caso inferior: "+arg.Ascii()+" "+lowerOp+" "+ratString(ratNeg(b)))
		steps = append(steps, lowerSteps...)
		return unionInequalitySets(lower, upper), steps, nil
	}
	return nil, nil, fmt.Errorf("operador de desigualdad no soportado: %s", op)
}

func solveRelationValue(left Expr, right *big.Rat, op, v string) (inequalitySet, []string, error) {
	return solveInequalityRelation(left, Num{Text: ratString(right)}, op, v)
}

func reverseInequalityOp(op string) string {
	switch op {
	case "<":
		return ">"
	case "<=":
		return ">="
	case ">":
		return "<"
	case ">=":
		return "<="
	}
	return op
}

func includesEquality(op string) bool { return op == "<=" || op == ">=" }

func signMatches(op string, sign int) bool {
	switch op {
	case "<":
		return sign < 0
	case "<=":
		return sign <= 0
	case ">":
		return sign > 0
	case ">=":
		return sign >= 0
	}
	return false
}

func signText(sign int) string {
	switch {
	case sign < 0:
		return "-"
	case sign > 0:
		return "+"
	default:
		return "0"
	}
}

func testPointForInterval(lo, hi *big.Rat) *big.Rat {
	switch {
	case lo == nil && hi == nil:
		return ratZero()
	case lo == nil:
		return ratSub(hi, ratOne())
	case hi == nil:
		return ratAdd(lo, ratOne())
	default:
		return ratMul(ratAdd(lo, hi), big.NewRat(1, 2))
	}
}

func signOfRationalAt(num, den Polynomial, v string, at *big.Rat) int {
	sn, err := polynomialSignAt(num, v, at)
	if err != nil {
		return 0
	}
	if den == nil || polynomialIsOne(den) {
		return sn
	}
	sd, err := polynomialSignAt(den, v, at)
	if err != nil || sd == 0 {
		return 0
	}
	return sn * sd
}

func polynomialSignAt(p Polynomial, v string, at *big.Rat) (int, error) {
	if p.isZero() {
		return 0, nil
	}
	_, coeffs, ok := univariateCoeffs(p)
	if !ok {
		return 0, errors.New("el polinomio tiene más de una variable")
	}
	sum := ratZero()
	for deg, coeff := range coeffs {
		pow, err := ratPowInt(at, int64(deg))
		if err != nil {
			return 0, err
		}
		sum = ratAdd(sum, ratMul(coeff, pow))
	}
	return sum.Sign(), nil
}

//nolint:gocyclo // extracción sucesiva de raíces racionales
func rationalRootsOfPolynomial(p Polynomial, v string) ([]*big.Rat, error) {
	if p.isZero() {
		return nil, nil
	}
	name, coeffs, ok := univariateCoeffs(p)
	if !ok {
		return nil, errors.New("la inecuación debe tener una sola variable")
	}
	if name == "" {
		return nil, nil
	}
	if name != v {
		return nil, fmt.Errorf("el polinomio usa %q, no %q", name, v)
	}
	coeffs = fillPolynomialCoeffs(coeffs)
	var roots []*big.Rat
	for len(coeffs) > 0 && coeffs[0] != nil && coeffs[0].Sign() == 0 {
		roots = append(roots, ratZero())
		shifted := map[int]*big.Rat{}
		for deg, c := range coeffs {
			if deg > 0 {
				shifted[deg-1] = c
			}
		}
		coeffs = fillPolynomialCoeffs(shifted)
	}
	for len(coeffs) > 0 {
		deg := 0
		for d := range coeffs {
			if d > deg {
				deg = d
			}
		}
		if deg == 0 {
			break
		}
		if deg == 1 {
			root, err := ratQuo(ratNeg(coeffs[0]), coeffs[1])
			if err != nil {
				return nil, err
			}
			roots = append(roots, root)
			break
		}
		if deg == 2 {
			disc := ratSub(ratMul(coeffs[1], coeffs[1]), ratMul(ratFromInt64(4), ratMul(coeffs[2], coeffs[0])))
			_, r1, r2, ok, err := quadraticRoots(coeffs[2], coeffs[1], coeffs[0])
			if err != nil {
				return nil, err
			}
			if disc.Sign() < 0 {
				break
			}
			if !ok {
				return nil, errors.New("la inecuación tiene raíces no racionales: no soportada")
			}
			roots = append(roots, r1, r2)
			break
		}
		root, ok := findRationalRoot(coeffs, deg)
		if !ok {
			return nil, errors.New("la inecuación tiene raíces no racionales: no soportada")
		}
		roots = append(roots, root)
		q, ok, err := divideByLinear(coeffs, v, root)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errors.New("no se pudo dividir el polinomio por una raíz")
		}
		_, coeffs, ok = univariateCoeffs(q)
		if !ok {
			return nil, errors.New("el cociente no es univariado")
		}
		coeffs = fillPolynomialCoeffs(coeffs)
	}
	return uniqueSortedRationals(roots), nil
}

func fillPolynomialCoeffs(coeffs map[int]*big.Rat) map[int]*big.Rat {
	deg := -1
	for d := range coeffs {
		if d > deg {
			deg = d
		}
	}
	for d := 0; d <= deg; d++ {
		if coeffs[d] == nil {
			coeffs[d] = ratZero()
		}
	}
	return coeffs
}

func uniqueSortedRationals(roots []*big.Rat) []*big.Rat {
	byKey := map[string]*big.Rat{}
	for _, r := range roots {
		byKey[ratString(r)] = r
	}
	out := make([]*big.Rat, 0, len(byKey))
	for _, r := range byKey {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return ratCmp(out[i], out[j]) < 0 })
	return out
}

func rationalSet(roots []*big.Rat) map[string]bool {
	out := map[string]bool{}
	for _, r := range roots {
		out[ratString(r)] = true
	}
	return out
}

func formatRatList(rats []*big.Rat, unicode bool) string {
	parts := make([]string, 0, len(rats))
	for _, r := range rats {
		parts = append(parts, inequalityRat(r, unicode))
	}
	return strings.Join(parts, ", ")
}

func formatSignInterval(lo, hi *big.Rat) string {
	left := "-∞"
	if lo != nil {
		left = ratString(lo)
	}
	right := "∞"
	if hi != nil {
		right = ratString(hi)
	}
	return "(" + left + ", " + right + ")"
}
