package engine

import "errors"

// solveRationalEquation resuelve N/D = 0 comprobando que las soluciones no
// anulen el denominador. Devuelve handled=false si N tiene varias variables.
func solveRationalEquation(r rationalExpr, v string) ([]exactRoot, []string, bool, error) {
	roots, polySteps, err := solvePolynomialEquation(r.Num, v)
	if errors.Is(err, errNotUnivariate) {
		return nil, nil, false, nil
	}
	if err != nil {
		return nil, nil, true, err
	}
	steps := []string{
		"Ecuación racional: se combinan las fracciones.",
		"Numerador: " + formatPolynomialDisplay(r.Num, false) + " = 0",
		"Denominador original: " + formatPolynomialDisplay(r.Den, false) + " ≠ 0",
	}
	steps = append(steps, polySteps...)

	valid := make([]exactRoot, 0, len(roots))
	for _, root := range roots {
		zero, err := polynomialZeroAtRoot(r.Den, v, root)
		if err != nil {
			return nil, steps, true, err
		}
		if zero {
			steps = append(steps, "Se descarta "+v+" = "+root.Ascii+" porque anula el denominador.")
			continue
		}
		valid = append(valid, root)
	}
	if len(valid) == 0 && len(roots) > 0 {
		steps = append(steps, "Ninguna solución cumple la restricción del denominador.")
	}
	return valid, steps, true, nil
}

// polynomialZeroAtRoot evalúa p(v) en una raíz exacta y comprueba si vale 0.
//
//nolint:gocyclo // evaluación exacta de un polinomio en una raíz
func polynomialZeroAtRoot(p Polynomial, v string, root exactRoot) (bool, error) {
	value := root.Expr
	if value == nil && root.Rat != nil {
		value = Num{Text: ratString(root.Rat)}
	}
	if value == nil {
		return false, errors.New("no se pudo comprobar el dominio de la solución")
	}
	valPoly, err := ExprToPolynomial(value)
	if err != nil {
		return false, err
	}
	var out Polynomial
	for _, m := range p {
		base := m.clone()
		exp := int64(0)
		for b, e := range base.Factors {
			if b.Kind != BaseVar || b.Var != v {
				continue
			}
			if !e.IsInt() {
				return false, errors.New("el denominador tiene exponentes no enteros")
			}
			k, ok := ratInt64(e)
			if !ok || k < 0 {
				return false, errors.New("el denominador no es polinómico")
			}
			exp += k
			delete(base.Factors, b)
		}
		term := polynomialFromMonomial(base)
		if exp > 0 {
			powered, err := valPoly.powInt(exp)
			if err != nil {
				return false, err
			}
			term, err = term.mul(powered)
			if err != nil {
				return false, err
			}
		}
		out, err = out.add(term)
		if err != nil {
			return false, err
		}
	}
	return out.isZero(), nil
}

// solveLinearFormula despeja v de una ecuación lineal en v, permitiendo
// otros símbolos como coeficientes. Es la ruta para ecuaciones con varias
// variables, como 8/h = 5/x al resolver h.
func solveLinearFormula(num, den Polynomial, v string) ([]exactRoot, []string, bool, error) {
	a, b, ok, err := splitLinearInVariable(num, v)
	if err != nil || !ok {
		return nil, nil, false, err
	}
	if a.isZero() {
		if b.isZero() {
			return nil, []string{"Identidad: cualquier " + v + " es solución."}, true, nil
		}
		return nil, []string{"Sin solución: no queda ningún término con " + v + "."}, true, nil
	}
	sol := rationalExpr{Num: b.neg(), Den: a}
	sol, err = sol.canonical()
	if err != nil {
		return nil, nil, true, err
	}
	if len(sol.Den) > 0 && sol.Den[0].Coeff.Sign() < 0 {
		sol.Num = sol.Num.neg()
		sol.Den = sol.Den.neg()
	}
	ascii := formatRationalExpression(sol, false)
	unicode := formatRationalExpression(sol, true)

	steps := []string{
		"Ecuación con varias variables: se despeja " + v + ".",
		"Coeficiente de " + v + ": " + formatPolynomialDisplay(a, false),
		"Término independiente: " + formatPolynomialDisplay(b, false),
	}
	if !den.isZero() && !polynomialIsOne(den) {
		steps = append(steps, "Restricción: "+formatPolynomialDisplay(den, false)+" ≠ 0")
	}
	if !isConstantPolynomial(a) {
		steps = append(steps, "Restricción: "+formatPolynomialDisplay(a, false)+" ≠ 0")
	}
	steps = append(steps, "Solución: "+v+" = "+ascii)
	return []exactRoot{{Ascii: ascii, Unicode: unicode}}, steps, true, nil
}

// splitLinearInVariable separa num = A*v + B, donde A y B pueden contener
// otras variables.
func splitLinearInVariable(p Polynomial, v string) (a, b Polynomial, ok bool, err error) {
	for _, m := range p {
		base := m.clone()
		exp := 0
		for baseFactor, e := range base.Factors {
			if baseFactor.Kind != BaseVar || baseFactor.Var != v {
				continue
			}
			if !e.IsInt() {
				return nil, nil, false, nil
			}
			k, ok := ratInt64(e)
			if !ok || k < 0 {
				return nil, nil, false, nil
			}
			exp += int(k)
			delete(base.Factors, baseFactor)
		}
		switch exp {
		case 0:
			b = append(b, base)
		case 1:
			a = append(a, base)
		default:
			return nil, nil, false, nil
		}
	}
	var errA, errB error
	a, errA = a.canonical()
	b, errB = b.canonical()
	if errA != nil || errB != nil {
		return nil, nil, false, firstError(errA, errB)
	}
	return a, b, true, nil
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func isConstantPolynomial(p Polynomial) bool {
	for _, m := range p {
		if len(m.Factors) != 0 {
			return false
		}
	}
	return true
}
