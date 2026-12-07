package engine

import (
	"errors"
	"math/big"
	"slices"
	"sort"
)

type radicalPowerFactor struct {
	base Expr
	exp  *big.Rat
}

// hasRadicalPower detecta potencias fraccionarias o raíces que dependan de
// la variable objetivo.
func hasRadicalPower(e Expr, v string) bool {
	switch n := e.(type) {
	case Call:
		if n.Name == fnSqrt && isVarIn(n.Arg, v) {
			return true
		}
		return hasRadicalPower(n.Arg, v)
	case Neg:
		return hasRadicalPower(n.X, v)
	case Add:
		return slices.ContainsFunc(n.Terms, func(t Expr) bool { return hasRadicalPower(t, v) })
	case Mul:
		return slices.ContainsFunc(n.Factors, func(t Expr) bool { return hasRadicalPower(t, v) })
	case Div:
		return hasRadicalPower(n.Num, v) || hasRadicalPower(n.Den, v)
	case Pow:
		if exp, err := exactExponent(n.Exp); err == nil && isVarIn(n.Base, v) &&
			(!exp.IsInt() || exp.Sign() < 0) {
			return true
		}
		return hasRadicalPower(n.Base, v) || hasRadicalPower(n.Exp, v)
	}
	return false
}

// solveRadicalCommonFactor factoriza una potencia radical común cuando
// todos los términos la contienen, como en
// 2x(4-x)^(-1/2) - 3sqrt(4-x) = 0.
//
//nolint:gocyclo // búsqueda de base común y comprobación de dominio
func solveRadicalCommonFactor(e Expr, v string) ([]exactRoot, []string, bool, error) {
	terms := equationTerms(e)
	if len(terms) < 2 {
		return nil, nil, false, nil
	}
	perTerm := make([]map[string]radicalPowerFactor, len(terms))
	for i, term := range terms {
		factors := map[string]radicalPowerFactor{}
		if !collectRadicalPowers(term, v, factors) || len(factors) == 0 {
			return nil, nil, false, nil
		}
		perTerm[i] = factors
	}

	var common []string
	for key := range perTerm[0] {
		found := true
		for _, m := range perTerm[1:] {
			if _, ok := m[key]; !ok {
				found = false
				break
			}
		}
		if found {
			common = append(common, key)
		}
	}
	if len(common) == 0 {
		return nil, nil, false, nil
	}
	sort.Strings(common)
	chosen := common[0]
	for _, key := range common {
		info := perTerm[0][key]
		if info.exp.Sign() < 0 {
			chosen = key
			break
		}
	}
	base := perTerm[0][chosen].base

	minExp := perTerm[0][chosen].exp
	for _, m := range perTerm[1:] {
		if m[chosen].exp.Cmp(minExp) < 0 {
			minExp = m[chosen].exp
		}
	}
	if minExp.Sign() >= 0 {
		return nil, nil, false, nil
	}

	var residual []Expr
	for _, term := range terms {
		rest, exp, ok := removeRadicalPower(term, chosen)
		if !ok {
			return nil, nil, false, nil
		}
		rem := ratSub(exp, minExp)
		if rem.Sign() != 0 {
			rest = Mul{Factors: []Expr{rest, radicalPowerExpr(base, rem)}}
		}
		residual = append(residual, rest)
	}
	residualExpr := Expr(Num{Text: "0"})
	if len(residual) > 0 {
		residualExpr = Add{Terms: residual}
	}
	factorText := formatEquationValueAscii(radicalPowerExpr(base, minExp))
	steps := []string{
		"Factor común radical: " + factorText,
		"Ecuación equivalente: " + residualExpr.Ascii() + " = 0",
	}

	roots, subSteps, err := solveEquationExpr(residualExpr, v)
	steps = append(steps, subSteps...)
	if err != nil {
		return nil, steps, true, err
	}

	// La potencia negativa exige que la base sea estrictamente positiva.
	steps = append(steps, "Dominio: "+base.Ascii()+" > 0")
	valid := make([]exactRoot, 0, len(roots))
	for _, root := range roots {
		val, ok, err := evaluateExprAtRoot(base, v, root)
		if err != nil {
			return nil, steps, true, err
		}
		if !ok {
			steps = append(steps, "No se pudo comprobar el dominio para "+v+" = "+root.Ascii+".")
			valid = append(valid, root)
			continue
		}
		if val.Sign() <= 0 {
			steps = append(steps, "Se descarta "+v+" = "+root.Ascii+" porque "+base.Ascii()+" no es positivo.")
			continue
		}
		valid = append(valid, root)
	}
	return valid, steps, true, nil
}

func collectRadicalPowers(e Expr, v string, out map[string]radicalPowerFactor) bool {
	switch n := e.(type) {
	case Neg:
		return collectRadicalPowers(n.X, v, out)
	case Mul:
		for _, f := range n.Factors {
			if !collectRadicalPowers(f, v, out) {
				return false
			}
		}
		return true
	case Call:
		if n.Name == fnSqrt && isVarIn(n.Arg, v) {
			key := n.Arg.Ascii()
			if old, ok := out[key]; ok {
				old.exp = ratAdd(old.exp, big.NewRat(1, 2))
				out[key] = old
			} else {
				out[key] = radicalPowerFactor{base: n.Arg, exp: big.NewRat(1, 2)}
			}
		}
		return true
	case Pow:
		exp, err := exactExponent(n.Exp)
		if err != nil {
			return true
		}
		if isVarIn(n.Base, v) && (!exp.IsInt() || exp.Sign() < 0) {
			key := n.Base.Ascii()
			if old, ok := out[key]; ok {
				old.exp = ratAdd(old.exp, exp)
				out[key] = old
			} else {
				out[key] = radicalPowerFactor{base: n.Base, exp: exp}
			}
		}
		return true
	default:
		return true
	}
}

func radicalPowerExpr(base Expr, exp *big.Rat) Expr {
	if exp.Sign() == 0 {
		return Num{Text: "1"}
	}
	if exp.Cmp(ratOne()) == 0 {
		return base
	}
	if exp.Cmp(big.NewRat(1, 2)) == 0 {
		return Call{Name: fnSqrt, Arg: base}
	}
	return Pow{Base: base, Exp: Num{Text: ratString(exp)}}
}

// removeRadicalPower elimina el factor indicado y devuelve el resto y el
// exponente que tenía.
func removeRadicalPower(e Expr, key string) (Expr, *big.Rat, bool) {
	switch n := e.(type) {
	case Neg:
		rest, exp, ok := removeRadicalPower(n.X, key)
		if !ok {
			return nil, nil, false
		}
		return Neg{X: rest}, exp, true
	case Mul:
		var factors []Expr
		var removed *big.Rat
		for _, f := range n.Factors {
			if base, exp, ok := radicalPowerOf(f); ok && base.Ascii() == key {
				if removed == nil {
					removed = exp
				} else {
					removed = ratAdd(removed, exp)
				}
				continue
			}
			factors = append(factors, f)
		}
		if removed == nil {
			return nil, nil, false
		}
		return productOfFactors(factors), removed, true
	default:
		if base, exp, ok := radicalPowerOf(e); ok && base.Ascii() == key {
			return Num{Text: "1"}, exp, true
		}
		return nil, nil, false
	}
}

func radicalPowerOf(e Expr) (Expr, *big.Rat, bool) {
	switch n := e.(type) {
	case Call:
		if n.Name == fnSqrt {
			return n.Arg, big.NewRat(1, 2), true
		}
	case Pow:
		exp, err := exactExponent(n.Exp)
		if err == nil && (!exp.IsInt() || exp.Sign() < 0) {
			return n.Base, exp, true
		}
	}
	return nil, nil, false
}

func productOfFactors(factors []Expr) Expr {
	switch len(factors) {
	case 0:
		return Num{Text: "1"}
	case 1:
		return factors[0]
	default:
		return Mul{Factors: factors}
	}
}

// evaluateExprAtRoot evalúa una expresión univariada en una raíz racional.
// Para raíces radicales devuelve ok=false.
func evaluateExprAtRoot(e Expr, v string, root exactRoot) (*big.Rat, bool, error) {
	if root.Rat == nil {
		return nil, false, nil
	}
	p, err := ExprToPolynomial(e)
	if err != nil {
		return nil, false, err
	}
	p, err = p.canonical()
	if err != nil {
		return nil, false, err
	}
	sum := ratZero()
	for _, m := range p {
		coeff := ratCopy(m.Coeff)
		for base, exp := range m.Factors {
			if base.Kind != BaseVar || base.Var != v {
				return nil, false, errors.New("la expresión del dominio contiene otras variables")
			}
			if !exp.IsInt() {
				return nil, false, errors.New("el dominio contiene exponentes no enteros")
			}
			k, ok := ratInt64(exp)
			if !ok {
				return nil, false, errors.New("exponente de dominio demasiado grande")
			}
			pow, err := ratPowInt(root.Rat, k)
			if err != nil {
				return nil, false, err
			}
			coeff = ratMul(coeff, pow)
		}
		sum = ratAdd(sum, coeff)
	}
	return sum, true, nil
}
