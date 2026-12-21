package engine

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"tuniversalcalc/internal/render"
)

type trigKnown struct {
	fn  string
	raw string
}

type trigOptions struct {
	degrees        bool
	radians        bool
	known          map[string]trigKnown
	knownOrder     []string
	quadrants      map[string]int
	globalQuadrant int
}

type trigTerm struct {
	name  string
	coeff int64
}

type trigAngleData struct {
	name      string
	known     trigKnown
	quadrant  int
	knownText string
	sinVal    Polynomial
	cosVal    Polynomial
	lines     []string
}

func parseTrigOptions(command string) (trigOptions, error) {
	opts := trigOptions{
		known:     map[string]trigKnown{},
		quadrants: map[string]int{},
	}
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return opts, errors.New("comando trig vacío")
	}
	for i := 1; i < len(fields); i++ {
		next, err := parseTrigOptionField(fields, i, &opts)
		if err != nil {
			return opts, err
		}
		i = next
	}
	return opts, nil
}

func parseTrigOptionField(fields []string, i int, opts *trigOptions) (int, error) {
	raw := fields[i]
	switch strings.ToLower(raw) {
	case flagGrados, flagGradosLong:
		if opts.radians {
			return i, errors.New("trig admite una sola unidad: -grados o -radianes")
		}
		opts.degrees = true
		return i, nil
	case flagRadianes, flagRadianesLong:
		if opts.degrees {
			return i, errors.New("trig admite una sola unidad: -grados o -radianes")
		}
		opts.radians = true
		return i, nil
	case flagCuadrante, flagCuadranteLong:
		if i+1 >= len(fields) {
			return i, errors.New("falta el valor de -cuadrante: usa -cuadrante I o -cuadrante x=II")
		}
		if err := parseTrigQuadrantSpec(fields[i+1], opts); err != nil {
			return i, err
		}
		return i + 1, nil
	}
	if strings.HasPrefix(raw, "--") {
		return i, fmt.Errorf("bandera no reconocida en /trig: %q", raw)
	}
	if !strings.HasPrefix(raw, "-") {
		return i, nil
	}
	if i+1 >= len(fields) {
		return i, fmt.Errorf("bandera no reconocida o falta el valor de %s: usa %s sin=1/3", raw, raw)
	}
	name := strings.ToLower(strings.TrimPrefix(raw, "-"))
	if !ValidIdentifier(name) {
		return i, fmt.Errorf("bandera no reconocida en /trig: %q", raw)
	}
	known, err := parseTrigKnownSpec(name, fields[i+1])
	if err != nil {
		return i, err
	}
	if _, exists := opts.known[name]; exists {
		return i, fmt.Errorf("dato duplicado para -%s", name)
	}
	opts.known[name] = known
	opts.knownOrder = append(opts.knownOrder, name)
	return i + 1, nil
}

func parseTrigQuadrantSpec(spec string, opts *trigOptions) error {
	if left, right, ok := strings.Cut(spec, "="); ok {
		name := strings.ToLower(strings.TrimSpace(left))
		if !ValidIdentifier(name) {
			return fmt.Errorf("variable no válida en -cuadrante: %q", spec)
		}
		q, err := parseTrigQuadrant(right)
		if err != nil {
			return err
		}
		if _, exists := opts.quadrants[name]; exists {
			return fmt.Errorf("cuadrante duplicado para %s", name)
		}
		opts.quadrants[name] = q
		return nil
	}
	q, err := parseTrigQuadrant(spec)
	if err != nil {
		return err
	}
	if opts.globalQuadrant != 0 {
		return errors.New("cuadrante global duplicado")
	}
	opts.globalQuadrant = q
	return nil
}

func parseTrigQuadrant(spec string) (int, error) {
	switch strings.ToUpper(strings.TrimSpace(spec)) {
	case "I", "1":
		return 1, nil
	case "II", "2":
		return 2, nil
	case "III", "3":
		return 3, nil
	case "IV", "4":
		return 4, nil
	}
	return 0, fmt.Errorf("cuadrante no válido: %q; usa I, II, III o IV", spec)
}

func parseTrigKnownSpec(name, spec string) (trigKnown, error) {
	fnRaw, valueRaw, ok := strings.Cut(spec, "=")
	if !ok {
		return trigKnown{}, fmt.Errorf(
			"dato inválido para -%s: usa sin=1/3, cos=4/5, tan=3/4, sec=5/4, csc=5/3 o cot=4/3",
			name,
		)
	}
	fnRaw = strings.ToLower(strings.TrimSpace(fnRaw))
	valueRaw = strings.TrimSpace(valueRaw)
	if valueRaw == "" {
		return trigKnown{}, fmt.Errorf("falta el valor en el dato -%s", name)
	}
	fn, err := canonicalTrigFunc(fnRaw)
	if err != nil {
		return trigKnown{}, fmt.Errorf(
			"función conocida no válida en -%s: %q (usa sin, cos, tan, sec, csc o cot)",
			name, fnRaw,
		)
	}
	return trigKnown{fn: fn, raw: valueRaw}, nil
}

func trigIdentitySteps(call Call, opts trigOptions) ([]string, error) {
	fn, err := canonicalTrigFunc(call.Name)
	if err != nil {
		return nil, err
	}
	if fn != fnSin && fn != fnCos {
		return nil, fmt.Errorf("las identidades simbólicas de /trig solo admiten sin o cos (no %s)", fn)
	}
	terms, err := trigLinearTerms(call.Arg)
	if err != nil {
		return nil, err
	}
	angles, err := resolveTrigAngles(terms, opts)
	if err != nil {
		return nil, err
	}
	data := make(map[string]*trigAngleData, len(angles))
	for _, a := range angles {
		data[a.name] = a
	}
	sinSum, cosSum, err := trigCombineAngles(terms, data)
	if err != nil {
		return nil, err
	}
	result := sinSum
	if fn == fnCos {
		result = cosSum
	}
	callDisplay := fn + "(" + call.Arg.Ascii() + ")"
	identity, substitution, err := trigIdentityFormula(fn, callDisplay, terms, data)
	if err != nil {
		return nil, err
	}
	steps := []string{
		"Operación: identidad trigonométrica",
		"Expresión: " + callDisplay,
	}
	steps = append(steps, trigAngleStepLines(angles)...)
	steps = append(steps, trigResultStepLines(callDisplay, result, identity, substitution)...)
	return steps, nil
}

func trigAngleStepLines(angles []*trigAngleData) []string {
	var steps []string
	for _, a := range angles {
		steps = append(steps,
			"Dato "+a.name+": "+a.known.fn+"("+a.name+") = "+a.knownText+", cuadrante "+romanQuadrant(a.quadrant),
		)
	}
	for _, a := range angles {
		steps = append(steps, "Ángulo "+a.name+":")
		for _, line := range a.lines {
			steps = append(steps, "  "+line)
		}
	}
	return steps
}

func trigResultStepLines(callDisplay string, result Polynomial, identity, substitution string) []string {
	var steps []string
	if identity != "" {
		steps = append(steps, "Identidad: "+identity)
	}
	if substitution != "" {
		steps = append(steps, "Sustitución: "+substitution)
	}
	expanded := trigFormatASCII(result)
	ascii, unicode := trigFormatCommonDenominator(result)
	if expanded != ascii {
		steps = append(steps, "Productos: "+expanded)
	}
	steps = append(steps, "Resultado: "+callDisplay+" = "+ascii)
	if approx, ok := trigApproxString(result); ok {
		steps = append(steps, "Aproximación: "+approx)
	}
	steps = append(steps, "Unicode: "+render.Pretty(callDisplay)+" = "+unicode)
	return steps
}

func trigLinearTerms(arg Expr) ([]trigTerm, error) {
	p, err := ExprToPolynomial(arg)
	if err != nil {
		return nil, fmt.Errorf("argumento de la función: %w", err)
	}
	if p.isZero() {
		return nil, errors.New("el argumento debe contener al menos un ángulo")
	}
	terms := make([]trigTerm, 0, len(p))
	for _, m := range p {
		term, err := trigTermFromMonomial(m)
		if err != nil {
			return nil, err
		}
		terms = append(terms, term)
	}
	return terms, nil
}

func trigTermFromMonomial(m *Monomial) (trigTerm, error) {
	if len(m.Factors) != 1 {
		return trigTerm{}, errors.New("el argumento debe ser una suma, resta o múltiplo entero de ángulos")
	}
	var name string
	var exp *big.Rat
	for base, e := range m.Factors {
		if base.Kind != BaseVar {
			return trigTerm{}, errors.New("el argumento debe contener solo variables angulares")
		}
		name = base.Var
		exp = e
	}
	if exp == nil || exp.Cmp(ratOne()) != 0 {
		return trigTerm{}, errors.New("solo se admiten ángulos sin potencias (no x^2)")
	}
	if m.Coeff == nil || !m.Coeff.IsInt() {
		return trigTerm{}, errors.New("los coeficientes de los ángulos deben ser enteros")
	}
	k, ok := ratInt64(m.Coeff)
	if !ok || k == 0 {
		return trigTerm{}, errors.New("coeficiente de ángulo no válido")
	}
	if k > 20 || k < -20 {
		return trigTerm{}, errors.New("coeficiente de ángulo demasiado grande (máximo 20)")
	}
	return trigTerm{name: name, coeff: k}, nil
}

func resolveTrigAngles(terms []trigTerm, opts trigOptions) ([]*trigAngleData, error) {
	used := make(map[string]bool, len(terms))
	for _, t := range terms {
		used[t.name] = true
	}
	for _, name := range opts.knownOrder {
		if !used[name] {
			return nil, fmt.Errorf("el dato -%s no aparece en la expresión", name)
		}
	}
	for name := range opts.quadrants {
		if _, ok := opts.known[name]; !ok {
			return nil, fmt.Errorf("el cuadrante de %s no tiene un dato asociado", name)
		}
	}
	var angles []*trigAngleData
	seen := map[string]bool{}
	for _, t := range terms {
		if seen[t.name] {
			continue
		}
		seen[t.name] = true
		known, ok := opts.known[t.name]
		if !ok {
			return nil, fmt.Errorf(
				"falta el dato para %s: usa -%s sin=1/3, cos=4/5, tan=3/4, sec=5/4, csc=5/3 o cot=4/3",
				t.name, t.name,
			)
		}
		q, err := resolveTrigQuadrant(t.name, opts)
		if err != nil {
			return nil, err
		}
		angle, err := deriveTrigAngle(t.name, known, q)
		if err != nil {
			return nil, err
		}
		angles = append(angles, angle)
	}
	return angles, nil
}

func resolveTrigQuadrant(name string, opts trigOptions) (int, error) {
	if q, ok := opts.quadrants[name]; ok {
		return q, nil
	}
	if opts.globalQuadrant != 0 {
		return opts.globalQuadrant, nil
	}
	return 0, fmt.Errorf("falta el cuadrante para %s: usa -cuadrante I o -cuadrante %s=II", name, name)
}

func deriveTrigAngle(name string, known trigKnown, quadrant int) (*trigAngleData, error) {
	sinSign, cosSign, err := trigQuadrantSigns(quadrant)
	if err != nil {
		return nil, fmt.Errorf("dato -%s: %w", name, err)
	}
	v, err := parseTrigMonomialValue(known.raw)
	if err != nil {
		return nil, fmt.Errorf("dato -%s: %w", name, err)
	}
	data := &trigAngleData{
		name:      name,
		known:     known,
		quadrant:  quadrant,
		knownText: trigFormatASCII(v),
	}
	switch known.fn {
	case fnSin:
		err = trigDeriveFromSin(data, v, sinSign, cosSign)
	case fnCos:
		err = trigDeriveFromCos(data, v, sinSign, cosSign)
	case fnTan:
		err = trigDeriveFromTan(data, v, sinSign, cosSign, false)
	case fnCot:
		err = trigDeriveFromCot(data, v, sinSign, cosSign)
	case fnSec:
		err = trigDeriveFromSec(data, v, sinSign, cosSign)
	case fnCsc:
		err = trigDeriveFromCsc(data, v, sinSign, cosSign)
	default:
		err = fmt.Errorf("función conocida no soportada: %q", known.fn)
	}
	if err != nil {
		return nil, fmt.Errorf("dato -%s: %w", name, err)
	}
	return data, nil
}

func trigQuadrantSigns(q int) (sinSign, cosSign int, err error) {
	switch q {
	case 1:
		return 1, 1, nil
	case 2:
		return 1, -1, nil
	case 3:
		return -1, -1, nil
	case 4:
		return -1, 1, nil
	}
	return 0, 0, fmt.Errorf("cuadrante no válido: %d", q)
}

func parseTrigMonomialValue(raw string) (Polynomial, error) {
	e, err := ParseExpr(raw)
	if err != nil {
		return nil, fmt.Errorf("valor %q: %w", raw, err)
	}
	p, err := ExprToPolynomial(e)
	if err != nil {
		return nil, fmt.Errorf("valor %q: %w", raw, err)
	}
	if p.isZero() {
		return nil, errors.New("el valor no puede ser cero")
	}
	if len(p) != 1 {
		return nil, errors.New("el valor debe ser un número o radical simple exacto")
	}
	for base := range p[0].Factors {
		if base.Kind == BaseVar {
			return nil, errors.New("el valor no puede contener variables")
		}
	}
	return p, nil
}

func trigMonomialSign(p Polynomial) (int, error) {
	if len(p) != 1 {
		return 0, errors.New("el valor debe ser un número o radical simple exacto")
	}
	if p[0].Coeff == nil || p[0].Coeff.Sign() == 0 {
		return 0, errors.New("el valor no puede ser cero")
	}
	return p[0].Coeff.Sign(), nil
}

func trigRequireSign(p Polynomial, want int, desc string) error {
	sign, err := trigMonomialSign(p)
	if err != nil {
		return err
	}
	if sign != want {
		return fmt.Errorf("el valor de %s no coincide con el signo del cuadrante", desc)
	}
	return nil
}

func trigOneMinusSquare(v Polynomial) (Polynomial, error) {
	v2, err := v.mul(v)
	if err != nil {
		return nil, err
	}
	return onePolynomial().add(v2.neg())
}

func trigOnePlusSquare(v Polynomial) (Polynomial, error) {
	v2, err := v.mul(v)
	if err != nil {
		return nil, err
	}
	return onePolynomial().add(v2)
}

func trigSqrtPolynomial(p Polynomial) (Polynomial, error) {
	if p.isZero() {
		return nil, errors.New("el valor conocido no corresponde a un ángulo interior del cuadrante")
	}
	if len(p) != 1 {
		return nil, errors.New("la raíz exacta no se puede simplificar: el radicando no es un monomio")
	}
	if p[0].Coeff.Sign() < 0 {
		return nil, errors.New("el valor conocido está fuera del intervalo [-1, 1]")
	}
	m, err := p[0].pow(big.NewRat(1, 2))
	if err != nil {
		return nil, err
	}
	return polynomialFromMonomial(m), nil
}

func trigReciprocalMonomial(p Polynomial) (Polynomial, error) {
	if p.isZero() {
		return nil, errors.New("división por cero")
	}
	if len(p) != 1 {
		return nil, errors.New("el valor debe ser un número o radical simple exacto")
	}
	return onePolynomial().divMonomial(p[0])
}

func trigSignPrefix(sign int) string {
	if sign < 0 {
		return "-"
	}
	return "+"
}

func trigDeriveFromSin(data *trigAngleData, s Polynomial, sinSign, cosSign int) error {
	if err := trigRequireSign(s, sinSign, "sin("+data.name+")"); err != nil {
		return err
	}
	oneMinus, err := trigOneMinusSquare(s)
	if err != nil {
		return err
	}
	cMag, err := trigSqrtPolynomial(oneMinus)
	if err != nil {
		return err
	}
	c := applyTrigSign(cMag, cosSign)
	data.sinVal, data.cosVal = s, c
	sText := trigFormatASCII(s)
	omText := trigFormatASCII(oneMinus)
	data.lines = []string{
		"sin(" + data.name + ") = " + sText,
		"cos^2(" + data.name + ") = 1 - (" + sText + ")^2 = " + omText,
		"cos(" + data.name + ") = " + trigSignPrefix(cosSign) + "sqrt(" + omText + ") = " + trigFormatASCII(c),
	}
	return nil
}

func trigDeriveFromCos(data *trigAngleData, c Polynomial, sinSign, cosSign int) error {
	if err := trigRequireSign(c, cosSign, "cos("+data.name+")"); err != nil {
		return err
	}
	oneMinus, err := trigOneMinusSquare(c)
	if err != nil {
		return err
	}
	sMag, err := trigSqrtPolynomial(oneMinus)
	if err != nil {
		return err
	}
	s := applyTrigSign(sMag, sinSign)
	data.sinVal, data.cosVal = s, c
	cText := trigFormatASCII(c)
	omText := trigFormatASCII(oneMinus)
	data.lines = []string{
		"cos(" + data.name + ") = " + cText,
		"sin^2(" + data.name + ") = 1 - (" + cText + ")^2 = " + omText,
		"sin(" + data.name + ") = " + trigSignPrefix(sinSign) + "sqrt(" + omText + ") = " + trigFormatASCII(s),
	}
	return nil
}

func trigDeriveFromTan(data *trigAngleData, t Polynomial, sinSign, cosSign int, fromCot bool) error {
	if err := trigRequireSign(t, sinSign*cosSign, "tan("+data.name+")"); err != nil {
		return err
	}
	tText := trigFormatASCII(t)
	onePlus, err := trigOnePlusSquare(t)
	if err != nil {
		return err
	}
	denom, err := trigSqrtPolynomial(onePlus)
	if err != nil {
		return err
	}
	cMag, err := trigReciprocalMonomial(denom)
	if err != nil {
		return err
	}
	c := applyTrigSign(cMag, cosSign)
	s, err := t.mul(c)
	if err != nil {
		return err
	}
	data.sinVal, data.cosVal = s, c
	lines := []string{}
	if fromCot {
		lines = append(lines,
			"cot("+data.name+") = "+data.knownText,
			"tan("+data.name+") = 1 / ("+data.knownText+") = "+tText,
		)
	} else {
		lines = append(lines, "tan("+data.name+") = "+tText)
	}
	onePlusText := trigFormatASCII(onePlus)
	lines = append(lines,
		"1 + tan^2("+data.name+") = 1 + ("+tText+")^2 = "+onePlusText,
		"cos("+data.name+") = "+trigSignPrefix(cosSign)+"1 / sqrt("+onePlusText+") = "+trigFormatASCII(c),
		"sin("+data.name+") = tan("+data.name+")*cos("+data.name+") = "+trigFormatASCII(s),
	)
	data.lines = lines
	return nil
}

func trigDeriveFromCot(data *trigAngleData, v Polynomial, sinSign, cosSign int) error {
	if err := trigRequireSign(v, sinSign*cosSign, "cot("+data.name+")"); err != nil {
		return err
	}
	t, err := trigReciprocalMonomial(v)
	if err != nil {
		return err
	}
	return trigDeriveFromTan(data, t, sinSign, cosSign, true)
}

func trigDeriveFromSec(data *trigAngleData, v Polynomial, sinSign, cosSign int) error {
	return trigDeriveFromReciprocal(data, v, sinSign, cosSign, true)
}

func trigDeriveFromCsc(data *trigAngleData, v Polynomial, sinSign, cosSign int) error {
	return trigDeriveFromReciprocal(data, v, sinSign, cosSign, false)
}

func trigDeriveFromReciprocal(
	data *trigAngleData,
	v Polynomial,
	sinSign, cosSign int,
	isSec bool,
) error {
	knownFn, knownSign := "sec", cosSign
	reciprocalFn, otherFn, otherSign := "cos", "sin", sinSign
	if !isSec {
		knownFn, knownSign = "csc", sinSign
		reciprocalFn, otherFn, otherSign = "sin", "cos", cosSign
	}
	if err := trigRequireSign(v, knownSign, knownFn+"("+data.name+")"); err != nil {
		return err
	}
	reciprocalVal, err := trigReciprocalMonomial(v)
	if err != nil {
		return err
	}
	oneMinus, err := trigOneMinusSquare(reciprocalVal)
	if err != nil {
		return err
	}
	otherMag, err := trigSqrtPolynomial(oneMinus)
	if err != nil {
		return err
	}
	otherVal := applyTrigSign(otherMag, otherSign)
	if isSec {
		data.sinVal, data.cosVal = otherVal, reciprocalVal
	} else {
		data.sinVal, data.cosVal = reciprocalVal, otherVal
	}
	recText := trigFormatASCII(reciprocalVal)
	omText := trigFormatASCII(oneMinus)
	data.lines = []string{
		knownFn + "(" + data.name + ") = " + data.knownText,
		reciprocalFn + "(" + data.name + ") = 1 / (" + data.knownText + ") = " + recText,
		otherFn + "^2(" + data.name + ") = 1 - (" + recText + ")^2 = " + omText,
		otherFn + "(" + data.name + ") = " + trigSignPrefix(otherSign) + "sqrt(" + omText + ") = " + trigFormatASCII(otherVal),
	}
	return nil
}

func trigCombineAngles(terms []trigTerm, data map[string]*trigAngleData) (Polynomial, Polynomial, error) {
	sinSum := Polynomial(nil)
	cosSum := onePolynomial()
	for _, term := range terms {
		d := data[term.name]
		count := term.coeff
		sign := 1
		if count < 0 {
			sign = -1
			count = -count
		}
		for range count {
			var err error
			sinSum, cosSum, err = trigAddAngle(sinSum, cosSum, d.sinVal, d.cosVal, sign)
			if err != nil {
				return nil, nil, err
			}
		}
	}
	return sinSum, cosSum, nil
}

func trigAddAngle(sinA, cosA, sinB, cosB Polynomial, sign int) (Polynomial, Polynomial, error) {
	sinACosB, err := sinA.mul(cosB)
	if err != nil {
		return nil, nil, err
	}
	cosASinB, err := cosA.mul(sinB)
	if err != nil {
		return nil, nil, err
	}
	sinSum, err := trigPolyCombine(sinACosB, cosASinB, sign > 0)
	if err != nil {
		return nil, nil, err
	}
	cosACosB, err := cosA.mul(cosB)
	if err != nil {
		return nil, nil, err
	}
	sinASinB, err := sinA.mul(sinB)
	if err != nil {
		return nil, nil, err
	}
	cosSum, err := trigPolyCombine(cosACosB, sinASinB, sign < 0)
	if err != nil {
		return nil, nil, err
	}
	return sinSum, cosSum, nil
}

func trigPolyCombine(a, b Polynomial, add bool) (Polynomial, error) {
	if add {
		return a.add(b)
	}
	return a.add(b.neg())
}

func trigIdentityFormula(
	fn, callDisplay string,
	terms []trigTerm,
	data map[string]*trigAngleData,
) (string, string, error) {
	switch len(terms) {
	case 1:
		return trigSingleTermFormula(fn, callDisplay, terms[0], data)
	case 2:
		return trigTwoTermFormula(fn, callDisplay, terms, data)
	default:
		return "", "", errors.New("las identidades simbólicas de /trig admiten sin/cos de x+y, x-y o 2x")
	}
}

func trigSingleTermFormula(
	fn, callDisplay string,
	term trigTerm,
	data map[string]*trigAngleData,
) (string, string, error) {
	if term.coeff == 1 {
		return "", "", nil
	}
	if term.coeff != 2 {
		return "", "", errors.New("las identidades simbólicas de /trig admiten sin/cos de x+y, x-y o 2x")
	}
	d := data[term.name]
	sinText := trigFormatASCII(d.sinVal)
	cosText := trigFormatASCII(d.cosVal)
	switch fn {
	case fnSin:
		return callDisplay + " = 2*sin(" + term.name + ")*cos(" + term.name + ")",
			"2*" + trigFactor(sinText) + "*" + trigFactor(cosText), nil
	case fnCos:
		return callDisplay + " = cos(" + term.name + ")^2 - sin(" + term.name + ")^2",
			trigFactor(cosText) + "^2 - " + trigFactor(sinText) + "^2", nil
	}
	return "", "", fmt.Errorf("identidad no soportada para %s", fn)
}

func trigTwoTermFormula(
	fn, callDisplay string,
	terms []trigTerm,
	data map[string]*trigAngleData,
) (string, string, error) {
	aTerm, bTerm := terms[0], terms[1]
	if aTerm.coeff == -1 && bTerm.coeff == 1 {
		aTerm, bTerm = bTerm, aTerm
	}
	if aTerm.coeff != 1 || (bTerm.coeff != 1 && bTerm.coeff != -1) {
		return "", "", errors.New("las identidades simbólicas de /trig admiten sin/cos de x+y, x-y o 2x")
	}
	diff := bTerm.coeff == -1
	da, db := data[aTerm.name], data[bTerm.name]
	sinA, cosA := trigFormatASCII(da.sinVal), trigFormatASCII(da.cosVal)
	sinB, cosB := trigFormatASCII(db.sinVal), trigFormatASCII(db.cosVal)
	op := " + "
	cosOp := " - "
	if diff {
		op = " - "
		cosOp = " + "
	}
	if fn == fnSin {
		identity := callDisplay + " = sin(" + aTerm.name + ")*cos(" + bTerm.name + ")" +
			op + "cos(" + aTerm.name + ")*sin(" + bTerm.name + ")"
		substitution := trigFactor(sinA) + "*" + trigFactor(cosB) + op +
			trigFactor(cosA) + "*" + trigFactor(sinB)
		return identity, substitution, nil
	}
	identity := callDisplay + " = cos(" + aTerm.name + ")*cos(" + bTerm.name + ")" +
		cosOp + "sin(" + aTerm.name + ")*sin(" + bTerm.name + ")"
	substitution := trigFactor(cosA) + "*" + trigFactor(cosB) + cosOp +
		trigFactor(sinA) + "*" + trigFactor(sinB)
	return identity, substitution, nil
}

func trigFormatCommonDenominator(p Polynomial) (string, string) {
	if p.isZero() {
		return "0", "0"
	}
	lcm := big.NewInt(1)
	for _, m := range p {
		if m.Coeff == nil {
			continue
		}
		den := m.Coeff.Denom()
		g := new(big.Int).GCD(nil, nil, lcm, den)
		lcm.Mul(lcm, den)
		lcm.Quo(lcm, g)
	}
	if lcm.Cmp(big.NewInt(1)) == 0 {
		return FormatPolynomial(p)
	}
	scaled := p.clone()
	scale := ratFromInt(lcm)
	for _, m := range scaled {
		m.Coeff = ratMul(m.Coeff, scale)
	}
	canonical, err := scaled.canonical()
	if err != nil {
		return FormatPolynomial(p)
	}
	innerASCII, innerUnicode := FormatPolynomial(canonical)
	ascii := innerASCII + "/" + lcm.String()
	unicode := innerUnicode + "/" + lcm.String()
	if len(canonical) > 1 {
		ascii = "(" + innerASCII + ")/" + lcm.String()
		unicode = "(" + innerUnicode + ")/" + lcm.String()
	}
	return ascii, unicode
}

func trigHasRadicals(p Polynomial) bool {
	for _, m := range p {
		for base, exp := range m.Factors {
			if base.Kind == BasePrime && !exp.IsInt() {
				return true
			}
		}
	}
	return false
}

func trigApproxString(p Polynomial) (string, bool) {
	if !trigHasRadicals(p) {
		return "", false
	}
	ascii, _ := FormatPolynomial(p)
	e, err := ParseExpr(ascii)
	if err != nil {
		return "", false
	}
	value, err := numEval(e, "", 0)
	if err != nil {
		return "", false
	}
	return strconv.FormatFloat(value, 'g', 6, 64), true
}
