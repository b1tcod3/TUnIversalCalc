package engine

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// isCircleCommandWord reconoce la operación /circunferencia.
func isCircleCommandWord(word string) bool {
	return strings.HasPrefix(word, "circunferencia")
}

// evalCircunferencia calcula la ecuación exacta de una circunferencia a
// partir de su centro y un punto de paso. Acepta un objeto /puntos con dos
// puntos (el primero es el centro) o dos objetos /puntos con un único punto.
func evalCircunferencia(req Request) ([]string, error) {
	if circleDiameterFlag(req.Command) {
		return evalCircunferenciaDiametro(req)
	}
	center, through, err := circlePoints(req)
	if err != nil {
		return nil, err
	}
	if center.X.Cmp(through.X) == 0 && center.Y.Cmp(through.Y) == 0 {
		return nil, errors.New("el centro y el punto deben ser distintos: el radio sería 0")
	}
	return circleCenterPointSteps(center, through), nil
}

func circleCenterPointSteps(center, through ratPoint) []string {
	dx := ratSub(through.X, center.X)
	dy := ratSub(through.Y, center.Y)
	dx2 := ratMul(dx, dx)
	dy2 := ratMul(dy, dy)
	r2 := ratAdd(dx2, dy2)
	return []string{
		"Centro: " + formatPointLabel(center),
		"Punto: " + formatPointLabel(through),
		"Diferencias: Δx = " + formatCoordinateDifference(through.X, center.X, dx) +
			", Δy = " + formatCoordinateDifference(through.Y, center.Y, dy),
		"Radio al cuadrado: r^2 = " + formatSquaredFactor(dx) + " + " + formatSquaredFactor(dy) +
			" = " + ratString(dx2) + " + " + ratString(dy2) + " = " + ratString(r2),
		"Radio: " + formatSqrtValueLine("r", r2),
		"Forma estándar: " + circleStandardForm(center, r2),
		"Forma general: " + circleGeneralForm(center, r2),
	}
}

func circleDiameterFlag(command string) bool {
	for tok := range strings.FieldsSeq(normalizeOp(command)) {
		if tok == "-diametro" || tok == "--diametro" {
			return true
		}
	}
	return false
}

func evalCircunferenciaDiametro(req Request) ([]string, error) {
	a, b, err := twoPointsFromRequest(req, "circunferencia -diametro", "extremos del diámetro")
	if err != nil {
		return nil, err
	}
	if a.X.Cmp(b.X) == 0 && a.Y.Cmp(b.Y) == 0 {
		return nil, errors.New("los extremos del diámetro deben ser distintos: el radio sería 0")
	}
	center := midpoint(a, b)
	dx := ratSub(b.X, a.X)
	dy := ratSub(b.Y, a.Y)
	dx2 := ratMul(dx, dx)
	dy2 := ratMul(dy, dy)
	d2 := ratAdd(dx2, dy2)
	r2, _ := ratQuo(d2, ratFromInt64(4))
	return []string{
		"Extremos del diámetro:",
		"Punto A: " + formatPointLabel(a),
		"Punto B: " + formatPointLabel(b),
		"Centro (punto medio): " + formatPointLabel(center),
		"Diferencias: Δx = " + formatCoordinateDifference(b.X, a.X, dx) +
			", Δy = " + formatCoordinateDifference(b.Y, a.Y, dy),
		"Diámetro al cuadrado: d^2 = " + formatSquaredFactor(dx) + " + " + formatSquaredFactor(dy) +
			" = " + ratString(dx2) + " + " + ratString(dy2) + " = " + ratString(d2),
		"Diámetro: " + formatSqrtValueLine("d", d2),
		"Radio: " + formatSqrtValueLine("r", r2),
		"Forma estándar: " + circleStandardForm(center, r2),
		"Forma general: " + circleGeneralForm(center, r2),
	}, nil
}

func circlePoints(req Request) (ratPoint, ratPoint, error) {
	if len(req.Aux) == 0 {
		pts, err := pointListFromDecl(req.Target)
		if err != nil {
			return ratPoint{}, ratPoint{}, err
		}
		if len(pts) != 2 {
			return ratPoint{}, ratPoint{}, fmt.Errorf(
				"%s necesita exactamente 2 puntos (centro y punto de paso): usa /puntos (x1,y1) (x2,y2)",
				req.Target.Nombre,
			)
		}
		return pts[0], pts[1], nil
	}
	if len(req.Aux) != 1 {
		return ratPoint{}, ratPoint{}, errors.New(
			"circunferencia necesita un objeto con dos puntos o dos objetos con un punto: /circunferencia t1 o /circunferencia t1 t2",
		)
	}
	center, err := singlePointFromDecl(req.Target)
	if err != nil {
		return ratPoint{}, ratPoint{}, err
	}
	through, err := singlePointFromDecl(req.Aux[0])
	if err != nil {
		return ratPoint{}, ratPoint{}, err
	}
	return center, through, nil
}

func circleStandardForm(center ratPoint, r2 *big.Rat) string {
	return circleBinomial("x", center.X) + " + " + circleBinomial("y", center.Y) + " = " + ratString(r2)
}

func circleBinomial(v string, coord *big.Rat) string {
	switch coord.Sign() {
	case 0:
		return v + "^2"
	case 1:
		return "(" + v + " - " + ratString(coord) + ")^2"
	default:
		return "(" + v + " + " + ratString(ratAbs(coord)) + ")^2"
	}
}

func circleGeneralForm(center ratPoint, r2 *big.Rat) string {
	a, d, e, f := circleGeneralCoeffs(center, r2)
	var parts []string
	circleAppendTerm(&parts, a, "x^2")
	circleAppendTerm(&parts, a, "y^2")
	circleAppendTerm(&parts, d, "x")
	circleAppendTerm(&parts, e, "y")
	circleAppendTerm(&parts, f, "")
	if len(parts) == 0 {
		return "0 = 0"
	}
	return strings.Join(parts, "") + " = 0"
}

// circleGeneralCoeffs devuelve coeficientes enteros proporcionales a
// x^2 + y^2 + Dx + Ey + F = 0, multiplicados por el mínimo común múltiplo
// de los denominadores para evitar fracciones y divididos por su MCD.
func circleGeneralCoeffs(center ratPoint, r2 *big.Rat) (a, d, e, f *big.Int) {
	dRat := ratNeg(ratMul(ratFromInt64(2), center.X))
	eRat := ratNeg(ratMul(ratFromInt64(2), center.Y))
	fRat := ratSub(ratAdd(ratMul(center.X, center.X), ratMul(center.Y, center.Y)), r2)

	lcm := circleLCMDenoms(dRat, eRat, fRat)
	a = new(big.Int).Set(lcm)
	d = circleScaleRat(dRat, lcm)
	e = circleScaleRat(eRat, lcm)
	f = circleScaleRat(fRat, lcm)

	g := new(big.Int).GCD(nil, nil, new(big.Int).Abs(a), new(big.Int).Abs(d))
	g = new(big.Int).GCD(nil, nil, g, new(big.Int).Abs(e))
	g = new(big.Int).GCD(nil, nil, g, new(big.Int).Abs(f))
	if g.Sign() > 0 && g.Cmp(big.NewInt(1)) != 0 {
		a.Quo(a, g)
		d.Quo(d, g)
		e.Quo(e, g)
		f.Quo(f, g)
	}
	return a, d, e, f
}

func circleLCMDenoms(values ...*big.Rat) *big.Int {
	lcm := big.NewInt(1)
	for _, r := range values {
		g := new(big.Int).GCD(nil, nil, lcm, r.Denom())
		lcm.Mul(lcm, r.Denom())
		lcm.Quo(lcm, g)
	}
	return lcm
}

func circleScaleRat(r *big.Rat, scale *big.Int) *big.Int {
	return new(big.Int).Mul(r.Num(), new(big.Int).Quo(scale, r.Denom()))
}

func circleAppendTerm(parts *[]string, coef *big.Int, variable string) {
	if coef.Sign() == 0 {
		return
	}
	abs := new(big.Int).Abs(coef)
	term := abs.String()
	if variable != "" {
		if abs.Cmp(big.NewInt(1)) == 0 {
			term = variable
		} else {
			term += variable
		}
	}
	if len(*parts) == 0 {
		if coef.Sign() < 0 {
			term = "-" + term
		}
		*parts = append(*parts, term)
		return
	}
	if coef.Sign() < 0 {
		*parts = append(*parts, " - "+term)
	} else {
		*parts = append(*parts, " + "+term)
	}
}
