package engine

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
)

// solveAbsoluteEquation resuelve ecuaciones con un único término |u| que se
// pueda aislar como |u| = r, con r racional.
//
//nolint:gocyclo // aislamiento y dos casos de valor absoluto
func solveAbsoluteEquation(e Expr, v string) ([]exactRoot, []string, bool, error) {
	terms := equationTerms(e)
	var (
		absArg Expr
		coeff  *big.Rat
		rest   []Expr
	)
	for _, term := range terms {
		if !termHasAbs(term) {
			rest = append(rest, term)
			continue
		}
		c, arg, ok, err := extractAbsTerm(term)
		if err != nil {
			return nil, nil, true, err
		}
		if !ok {
			return nil, nil, true, errors.New("valor absoluto no aislable en esta ecuación")
		}
		if absArg != nil {
			return nil, nil, true, errors.New("solo se admite un término con valor absoluto")
		}
		absArg = arg
		coeff = c
	}
	if absArg == nil {
		return nil, nil, false, nil
	}
	if coeff.Sign() == 0 {
		return nil, nil, true, errors.New("el coeficiente del valor absoluto no puede ser cero")
	}

	restExpr := Expr(Num{Text: "0"})
	if len(rest) > 0 {
		restExpr = Add{Terms: rest}
	}
	rhsExpr := Div{Num: Neg{X: restExpr}, Den: Num{Text: ratString(coeff)}}
	rhs, err := constantRational(rhsExpr)
	if err != nil {
		return nil, nil, true, fmt.Errorf("el lado derecho de |u| = r debe ser una constante racional: %w", err)
	}

	steps := []string{
		"Ecuación con valor absoluto: |" + absArg.Ascii() + "| = " + ratString(rhs),
	}
	if rhs.Sign() < 0 {
		steps = append(steps, "Un valor absoluto no puede ser negativo: sin soluciones reales.")
		return nil, steps, true, nil
	}

	var roots []exactRoot
	appendCase := func(label string, caseExpr Expr) error {
		steps = append(steps, label)
		caseRoots, caseSteps, err := solveEquationExpr(caseExpr, v)
		if err != nil {
			return err
		}
		steps = append(steps, caseSteps...)
		if len(caseRoots) == 0 {
			steps = append(steps, "  Sin solución en este caso.")
		}
		roots = append(roots, caseRoots...)
		return nil
	}

	if rhs.Sign() == 0 {
		if err := appendCase("Caso único: "+absArg.Ascii()+" = 0", absArg); err != nil {
			return nil, steps, true, err
		}
	} else {
		positive := Add{Terms: []Expr{absArg, Neg{X: Num{Text: ratString(rhs)}}}}
		negative := Add{Terms: []Expr{absArg, Num{Text: ratString(rhs)}}}
		if err := appendCase("Caso 1: "+absArg.Ascii()+" = "+ratString(rhs), positive); err != nil {
			return nil, steps, true, err
		}
		if err := appendCase("Caso 2: "+absArg.Ascii()+" = -"+ratString(rhs), negative); err != nil {
			return nil, steps, true, err
		}
	}
	return dedupeRoots(roots), steps, true, nil
}

func equationTerms(e Expr) []Expr {
	if add, ok := e.(Add); ok {
		return flattenAdd(add).Terms
	}
	return []Expr{e}
}

func termHasAbs(e Expr) bool {
	switch n := e.(type) {
	case Call:
		return n.Name == fnAbs || termHasAbs(n.Arg)
	case Neg:
		return termHasAbs(n.X)
	case Mul:
		return slices.ContainsFunc(n.Factors, termHasAbs)
	case Div:
		return termHasAbs(n.Num) || termHasAbs(n.Den)
	case Pow:
		return termHasAbs(n.Base) || termHasAbs(n.Exp)
	case Add:
		return slices.ContainsFunc(n.Terms, termHasAbs)
	}
	return false
}

func extractAbsTerm(e Expr) (*big.Rat, Expr, bool, error) {
	switch n := e.(type) {
	case Call:
		if n.Name == fnAbs {
			return ratOne(), n.Arg, true, nil
		}
		return nil, nil, false, nil
	case Neg:
		c, arg, ok, err := extractAbsTerm(n.X)
		if err != nil || !ok {
			return nil, nil, false, err
		}
		return ratNeg(c), arg, true, nil
	case Mul:
		coeff := ratOne()
		var absArg Expr
		for _, f := range flattenMulFactors(n.Factors) {
			if c, ok, err := numericFactor(f); err != nil {
				return nil, nil, false, err
			} else if ok {
				coeff = ratMul(coeff, c)
				continue
			}
			if call, ok := f.(Call); ok && call.Name == fnAbs {
				if absArg != nil {
					return nil, nil, false, errors.New("más de un valor absoluto en un término")
				}
				absArg = call.Arg
				continue
			}
			return nil, nil, false, errors.New("el valor absoluto está multiplicado por una expresión no constante")
		}
		if absArg == nil {
			return nil, nil, false, nil
		}
		return coeff, absArg, true, nil
	}
	return nil, nil, false, nil
}

func flattenMulFactors(factors []Expr) []Expr {
	var out []Expr
	for _, f := range factors {
		if m, ok := f.(Mul); ok {
			out = append(out, flattenMulFactors(m.Factors)...)
			continue
		}
		out = append(out, f)
	}
	return out
}

func numericFactor(e Expr) (*big.Rat, bool, error) {
	switch n := e.(type) {
	case Num:
		r, err := ratParse(n.Text)
		return r, err == nil, err
	case Neg:
		c, ok, err := numericFactor(n.X)
		if err != nil || !ok {
			return nil, false, err
		}
		return ratNeg(c), true, nil
	}
	return nil, false, nil
}

// constantRational exige una expresión constante racional.
func constantRational(e Expr) (*big.Rat, error) {
	p, err := ExprToPolynomial(e)
	if err != nil {
		return nil, err
	}
	p, err = p.canonical()
	if err != nil {
		return nil, err
	}
	sum := ratZero()
	for _, m := range p {
		if len(m.Factors) != 0 {
			return nil, errors.New("expresión no constante")
		}
		sum = ratAdd(sum, m.Coeff)
	}
	return sum, nil
}
