package engine

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"tuniversalcalc/internal/render"
)

// isTrigCommandWord reconoce la operación /trig.
func isTrigCommandWord(word string) bool {
	return strings.HasPrefix(word, "trig")
}

// evalTrig calcula valores exactos trigonométricos. En ángulos constantes
// interpreta el ángulo en radianes salvo -grados; con datos simbólicos
// (-x sin=..., -y cos=..., -cuadrante ...) evalúa identidades de suma, resta
// o ángulo doble.
func evalTrig(decl Decl, command string) ([]string, error) {
	opts, err := parseTrigOptions(command)
	if err != nil {
		return nil, err
	}
	e, err := exactDeclExpr(decl, "trig")
	if err != nil {
		return nil, err
	}
	call, ok := e.(Call)
	if !ok {
		return nil, errors.New("trig necesita una única llamada trigonométrica: sin(...), cos(...), tan(...), sec(...), csc(...) o cot(...)")
	}
	hasVars := len(varList(call.Arg)) > 0
	symbolic := len(opts.known) > 0 || hasVars || len(opts.quadrants) > 0 || opts.globalQuadrant != 0
	if !symbolic {
		return trigExprSteps(e, opts.degrees)
	}
	if opts.degrees || opts.radians {
		return nil, errors.New("trig -grados/-radianes solo se usa con ángulos constantes")
	}
	if !hasVars {
		return nil, errors.New("los datos de ángulos (-x, -y, -cuadrante) solo se usan con ángulos simbólicos")
	}
	return trigIdentitySteps(call, opts)
}

func trigExprSteps(e Expr, degreesMode bool) ([]string, error) {
	call, ok := e.(Call)
	if !ok {
		return nil, errors.New("trig necesita una única llamada trigonométrica: sin(...), cos(...), tan(...), sec(...), csc(...) o cot(...)")
	}
	fn, err := canonicalTrigFunc(call.Name)
	if err != nil {
		return nil, err
	}
	info, err := classifyTrigAngle(call.Arg, degreesMode)
	if err != nil {
		return nil, err
	}
	return trigSteps(fn, info)
}

func canonicalTrigFunc(name string) (string, error) {
	switch name {
	case fnSin, fnCos, fnTan, fnSec, fnCsc, fnCot:
		return name, nil
	case "sen":
		return fnSin, nil
	default:
		return "", fmt.Errorf("trig solo admite sin, cos, tan, sec, csc o cot (no %q)", name)
	}
}

type trigAngleInfo struct {
	inputRadians      string
	inputDegrees      *big.Rat
	reducedDegrees    int
	reducedRadians    string
	coterminal        bool
	quadrant          int
	quadrantal        bool
	quadrantRule      string
	axisLabel         string
	referenceDegrees  int
	referenceExpr     string
	referenceRadians  string
	sinSign           int
	cosSign           int
	callArg           string
	angleDisplay      string
	coterminalDisplay string
}

func classifyTrigAngle(arg Expr, degreesMode bool) (trigAngleInfo, error) {
	p, err := evalPiPoly(arg)
	if err != nil {
		return trigAngleInfo{}, fmt.Errorf("ángulo: %w", err)
	}
	info, err := trigInputAngle(p, degreesMode)
	if err != nil {
		return trigAngleInfo{}, err
	}
	full := ratFromInt64(360)
	cycles := ratFloor(new(big.Rat).Quo(info.inputDegrees, full))
	reduced := ratSub(info.inputDegrees, ratMul(full, ratFromInt(cycles)))
	info.coterminal = reduced.Cmp(info.inputDegrees) != 0
	if !isTrigSpecialDegrees(reduced) {
		return trigAngleInfo{}, fmt.Errorf(
			"ángulo no soportado: %s°; usa múltiplos exactos de 30° o 45° (pi/6 o pi/4)",
			formatTrigDegrees(reduced),
		)
	}
	deg, ok := ratInt64(reduced)
	if !ok {
		return trigAngleInfo{}, errors.New("ángulo no soportado")
	}
	info.reducedDegrees = int(deg)
	qReduced := new(big.Rat).Quo(reduced, ratFromInt64(180))
	info.reducedRadians = formatPiMultiple(qReduced)
	if info.coterminal {
		info.coterminalDisplay = strconv.Itoa(info.reducedDegrees) + "° = " + info.reducedRadians + " rad"
	}
	fillTrigAngleClass(&info)
	return info, nil
}

func trigInputAngle(p piPoly, degreesMode bool) (trigAngleInfo, error) {
	var info trigAngleInfo
	if degreesMode {
		deg, ok := p.constant()
		if !ok {
			return info, errors.New("con -grados el ángulo debe ser un número racional sin pi")
		}
		info.inputDegrees = ratCopy(deg)
		q := new(big.Rat).Quo(deg, ratFromInt64(180))
		info.inputRadians = formatPiMultiple(q)
		degText := formatTrigDegrees(deg)
		info.callArg = degText + "°"
		info.angleDisplay = degText + "° (grados) = " + info.inputRadians + " rad"
		return info, nil
	}
	q, ok := purePiCoefficient(p)
	if !ok {
		return info, errors.New("el ángulo debe ser un múltiplo racional de pi (por ejemplo pi/3 o 7pi/6)")
	}
	info.inputDegrees = ratMul(q, ratFromInt64(180))
	info.inputRadians = formatPiMultiple(q)
	info.callArg = info.inputRadians
	info.angleDisplay = info.inputRadians + " rad = " + formatTrigDegrees(info.inputDegrees) + "°"
	return info, nil
}

func purePiCoefficient(p piPoly) (*big.Rat, bool) {
	if p.isZero() {
		return ratZero(), true
	}
	if len(p.terms) != 1 {
		return nil, false
	}
	c, ok := p.terms[1]
	if !ok {
		return nil, false
	}
	return ratCopy(c), true
}

func formatTrigDegrees(r *big.Rat) string {
	return ratString(r)
}

func isTrigSpecialDegrees(reduced *big.Rat) bool {
	return isRatMultiple(reduced, 30) || isRatMultiple(reduced, 45)
}

func isRatMultiple(r *big.Rat, base int64) bool {
	q := new(big.Rat).Quo(r, ratFromInt64(base))
	return q.IsInt()
}

func fillTrigAngleClass(info *trigAngleInfo) {
	deg := info.reducedDegrees
	if deg == 0 || deg == 90 || deg == 180 || deg == 270 {
		fillTrigQuadrantal(info, deg)
		info.referenceRadians = trigDegreesToPi(info.referenceDegrees)
		return
	}
	switch {
	case deg < 90:
		info.quadrant = 1
		info.referenceDegrees = deg
		info.sinSign, info.cosSign = 1, 1
		info.quadrantRule = "todas las funciones son positivas"
		info.referenceExpr = strconv.Itoa(deg) + "°"
	case deg < 180:
		info.quadrant = 2
		info.referenceDegrees = 180 - deg
		info.sinSign, info.cosSign = 1, -1
		info.quadrantRule = "seno y cosecante positivos"
		info.referenceExpr = fmt.Sprintf("180° - %d° = %d°", deg, info.referenceDegrees)
	case deg < 270:
		info.quadrant = 3
		info.referenceDegrees = deg - 180
		info.sinSign, info.cosSign = -1, -1
		info.quadrantRule = "tangente y cotangente positivos"
		info.referenceExpr = fmt.Sprintf("%d° - 180° = %d°", deg, info.referenceDegrees)
	default:
		info.quadrant = 4
		info.referenceDegrees = 360 - deg
		info.sinSign, info.cosSign = -1, 1
		info.quadrantRule = "coseno y secante positivos"
		info.referenceExpr = fmt.Sprintf("360° - %d° = %d°", deg, info.referenceDegrees)
	}
	info.referenceRadians = trigDegreesToPi(info.referenceDegrees)
}

func fillTrigQuadrantal(info *trigAngleInfo, deg int) {
	info.quadrantal = true
	switch deg {
	case 0:
		info.referenceDegrees = 0
		info.sinSign, info.cosSign = 1, 1
		info.axisLabel = "0° (eje x positivo)"
	case 90:
		info.referenceDegrees = 90
		info.sinSign, info.cosSign = 1, 1
		info.axisLabel = "90° (eje y positivo)"
	case 180:
		info.referenceDegrees = 0
		info.sinSign, info.cosSign = 1, -1
		info.axisLabel = "180° (eje x negativo)"
	case 270:
		info.referenceDegrees = 90
		info.sinSign, info.cosSign = -1, 1
		info.axisLabel = "270° (eje y negativo)"
	}
	info.referenceExpr = strconv.Itoa(info.referenceDegrees) + "°"
}

func trigDegreesToPi(deg int) string {
	q := new(big.Rat).Quo(ratFromInt64(int64(deg)), ratFromInt64(180))
	return formatPiMultiple(q)
}

func trigSteps(fn string, info trigAngleInfo) ([]string, error) {
	baseSin, baseCos, err := trigBaseSinCos(info.referenceDegrees)
	if err != nil {
		return nil, err
	}
	actualSin := applyTrigSign(baseSin, info.sinSign)
	actualCos := applyTrigSign(baseCos, info.cosSign)
	baseResult, result, err := trigCompute(fn, info, baseSin, baseCos, actualSin, actualCos)
	if err != nil {
		return nil, err
	}
	steps := []string{
		"Operación: valor exacto trigonométrico",
		"Función: " + fn,
		"Ángulo: θ = " + info.angleDisplay,
	}
	if info.coterminal {
		steps = append(steps, "Ángulo coterminal: "+info.coterminalDisplay)
	}
	if info.quadrantal {
		steps = append(steps, "Ángulo cuadrantal: "+info.axisLabel)
	} else {
		steps = append(steps, "Cuadrante: "+romanQuadrant(info.quadrant)+" ("+info.quadrantRule+")")
	}
	steps = append(steps, "Ángulo de referencia: "+info.referenceExpr+" = "+info.referenceRadians+" rad")
	steps = append(steps, trigReferenceLines(fn, info, baseSin, baseCos, baseResult)...)
	if !result.isZero() {
		steps = append(steps, trigSignLine(fn, info))
	}
	call := trigCallDisplay(fn, info)
	ascii, unicode := FormatPolynomial(result)
	steps = append(steps,
		"Resultado: "+call+" = "+ascii,
		"Unicode: "+render.Pretty(call)+" = "+unicode,
	)
	return steps, nil
}

func trigCompute(
	fn string,
	info trigAngleInfo,
	baseSin, baseCos, actualSin, actualCos Polynomial,
) (Polynomial, Polynomial, error) {
	call := trigCallDisplay(fn, info)
	switch fn {
	case fnSin:
		return baseSin, actualSin, nil
	case fnCos:
		return baseCos, actualCos, nil
	case fnTan:
		if actualCos.isZero() {
			return nil, nil, trigUndefinedError(call, info, fnCos)
		}
		return trigRatios(baseSin, baseCos, actualSin, actualCos)
	case fnCot:
		if actualSin.isZero() {
			return nil, nil, trigUndefinedError(call, info, fnSin)
		}
		return trigRatios(baseCos, baseSin, actualCos, actualSin)
	case fnSec:
		if actualCos.isZero() {
			return nil, nil, trigUndefinedError(call, info, fnCos)
		}
		return trigReciprocals(baseCos, actualCos)
	case fnCsc:
		if actualSin.isZero() {
			return nil, nil, trigUndefinedError(call, info, fnSin)
		}
		return trigReciprocals(baseSin, actualSin)
	default:
		return nil, nil, fmt.Errorf("función trigonométrica no soportada: %q", fn)
	}
}

func trigRatios(baseNum, baseDen, actualNum, actualDen Polynomial) (Polynomial, Polynomial, error) {
	base, err := trigDivide(baseNum, baseDen)
	if err != nil {
		return nil, nil, err
	}
	actual, err := trigDivide(actualNum, actualDen)
	if err != nil {
		return nil, nil, err
	}
	return base, actual, nil
}

func trigReciprocals(baseDen, actualDen Polynomial) (Polynomial, Polynomial, error) {
	base, err := trigDivide(onePolynomial(), baseDen)
	if err != nil {
		return nil, nil, err
	}
	actual, err := trigDivide(onePolynomial(), actualDen)
	if err != nil {
		return nil, nil, err
	}
	return base, actual, nil
}

func trigDivide(num, den Polynomial) (Polynomial, error) {
	if den.isZero() {
		return nil, errors.New("división por cero")
	}
	if len(den) != 1 {
		return nil, errors.New("división por una suma no soportada")
	}
	return num.divMonomial(den[0])
}

func trigUndefinedError(call string, info trigAngleInfo, base string) error {
	denom := base + "(" + info.callArg + ")"
	return fmt.Errorf("%s no está definida: %s = 0", call, denom)
}

func trigCallDisplay(fn string, info trigAngleInfo) string {
	return fn + "(" + info.callArg + ")"
}

func trigReferenceLines(
	fn string,
	info trigAngleInfo,
	baseSin, baseCos, baseResult Polynomial,
) []string {
	refArg := strconv.Itoa(info.referenceDegrees) + "°"
	sinText := trigFormatASCII(baseSin)
	cosText := trigFormatASCII(baseCos)
	resultText := trigFormatASCII(baseResult)
	switch fn {
	case fnSin:
		return []string{"Valor de referencia: sin(" + refArg + ") = " + sinText}
	case fnCos:
		return []string{"Valor de referencia: cos(" + refArg + ") = " + cosText}
	case fnTan:
		return []string{
			"Valor de referencia: sin(" + refArg + ") = " + sinText + ", cos(" + refArg + ") = " + cosText,
			"Cociente: tan(" + refArg + ") = sin(" + refArg + ")/cos(" + refArg + ") = " +
				trigFactor(sinText) + "/" + trigFactor(cosText) + " = " + resultText,
		}
	case fnCot:
		return []string{
			"Valor de referencia: sin(" + refArg + ") = " + sinText + ", cos(" + refArg + ") = " + cosText,
			"Cociente: cot(" + refArg + ") = cos(" + refArg + ")/sin(" + refArg + ") = " +
				trigFactor(cosText) + "/" + trigFactor(sinText) + " = " + resultText,
		}
	case fnSec:
		return []string{
			"Valor de referencia: cos(" + refArg + ") = " + cosText,
			"Recíproco: sec(" + refArg + ") = 1 / " + trigFactor(cosText) + " = " + resultText,
		}
	case fnCsc:
		return []string{
			"Valor de referencia: sin(" + refArg + ") = " + sinText,
			"Recíproco: csc(" + refArg + ") = 1 / " + trigFactor(sinText) + " = " + resultText,
		}
	}
	return nil
}

func trigFormatASCII(p Polynomial) string {
	ascii, _ := FormatPolynomial(p)
	return ascii
}

func trigFactor(s string) string {
	if strings.ContainsAny(s, "/+-") {
		return "(" + s + ")"
	}
	return s
}

func trigSignLine(fn string, info trigAngleInfo) string {
	text := "positivo"
	if trigFunctionSign(fn, info) < 0 {
		text = "negativo"
	}
	if info.quadrantal {
		return "Signo en el eje: " + text
	}
	return "Signo en el cuadrante " + romanQuadrant(info.quadrant) + ": " + text
}

func trigFunctionSign(fn string, info trigAngleInfo) int {
	switch fn {
	case fnSin, fnCsc:
		return info.sinSign
	case fnCos, fnSec:
		return info.cosSign
	case fnTan, fnCot:
		return info.sinSign * info.cosSign
	}
	return 0
}

func romanQuadrant(q int) string {
	switch q {
	case 1:
		return "I"
	case 2:
		return "II"
	case 3:
		return "III"
	case 4:
		return "IV"
	}
	return ""
}

func trigBaseSinCos(ref int) (Polynomial, Polynomial, error) {
	switch ref {
	case 0:
		return trigRatPoly(0, 1), trigRatPoly(1, 1), nil
	case 30:
		cos, err := trigRadicalPoly(1, 2, 3)
		return trigRatPoly(1, 2), cos, err
	case 45:
		sin, err := trigRadicalPoly(1, 2, 2)
		if err != nil {
			return nil, nil, err
		}
		cos, err := trigRadicalPoly(1, 2, 2)
		return sin, cos, err
	case 60:
		sin, err := trigRadicalPoly(1, 2, 3)
		return sin, trigRatPoly(1, 2), err
	case 90:
		return trigRatPoly(1, 1), trigRatPoly(0, 1), nil
	default:
		return nil, nil, fmt.Errorf("ángulo de referencia no soportado: %d°", ref)
	}
}

func trigRatPoly(num, den int64) Polynomial {
	m := monomialFromRat(new(big.Rat).SetFrac(big.NewInt(num), big.NewInt(den)))
	return polynomialFromMonomial(m)
}

func trigRadicalPoly(num, den int64, prime uint64) (Polynomial, error) {
	m := monomialFromRat(new(big.Rat).SetFrac(big.NewInt(num), big.NewInt(den)))
	m.Factors[primeBase(prime)] = big.NewRat(1, 2)
	m, err := m.canonical()
	if err != nil {
		return nil, err
	}
	return polynomialFromMonomial(m), nil
}

func applyTrigSign(p Polynomial, sign int) Polynomial {
	if sign < 0 {
		return p.neg()
	}
	return p.clone()
}
