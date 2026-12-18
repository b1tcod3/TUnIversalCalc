package engine

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
)

// pointListFromDecl devuelve los puntos exactos de un objeto /puntos.
func pointListFromDecl(d Decl) ([]ratPoint, error) {
	if d.Tipo != DeclPuntos {
		return nil, fmt.Errorf("%s no es un conjunto de puntos: usa /puntos", d.Nombre)
	}
	return ratPointsFromDecl(d)
}

// singlePointFromDecl exige que el objeto /puntos contenga un único punto.
func singlePointFromDecl(d Decl) (ratPoint, error) {
	pts, err := pointListFromDecl(d)
	if err != nil {
		return ratPoint{}, err
	}
	if len(pts) != 1 {
		return ratPoint{}, fmt.Errorf("%s debe contener un único punto", d.Nombre)
	}
	return pts[0], nil
}

// twoPointsFromRequest obtiene dos puntos de un objeto con dos puntos o de
// dos objetos con un único punto cada uno.
func twoPointsFromRequest(req Request, command, role string) (ratPoint, ratPoint, error) {
	if len(req.Aux) == 0 {
		pts, err := pointListFromDecl(req.Target)
		if err != nil {
			return ratPoint{}, ratPoint{}, err
		}
		if len(pts) != 2 {
			return ratPoint{}, ratPoint{}, fmt.Errorf(
				"%s necesita exactamente 2 puntos (%s): usa /puntos (x1,y1) (x2,y2)",
				command, role,
			)
		}
		return pts[0], pts[1], nil
	}
	if len(req.Aux) != 1 {
		return ratPoint{}, ratPoint{}, fmt.Errorf(
			"%s necesita un objeto con dos puntos o dos objetos con un único punto: usa /%s t1 o /%s t1 t2",
			command, command, command,
		)
	}
	first, err := singlePointFromDecl(req.Target)
	if err != nil {
		return ratPoint{}, ratPoint{}, err
	}
	second, err := singlePointFromDecl(req.Aux[0])
	if err != nil {
		return ratPoint{}, ratPoint{}, err
	}
	return first, second, nil
}

func midpoint(a, b ratPoint) ratPoint {
	two := ratFromInt64(2)
	sumX := ratAdd(a.X, b.X)
	sumY := ratAdd(a.Y, b.Y)
	midX, _ := ratQuo(sumX, two)
	midY, _ := ratQuo(sumY, two)
	return ratPoint{X: midX, Y: midY}
}

func evalPuntoMedio(req Request) ([]string, error) {
	a, b, err := twoPointsFromRequest(req, "puntomedio", "los dos puntos")
	if err != nil {
		return nil, err
	}
	mid := midpoint(a, b)
	sumX := ratAdd(a.X, b.X)
	sumY := ratAdd(a.Y, b.Y)
	return []string{
		"Punto A: " + formatPointLabel(a),
		"Punto B: " + formatPointLabel(b),
		"Fórmula: M = ((x1 + x2)/2, (y1 + y2)/2)",
		"Coordenada x: (" + formatSum(a.X, b.X) + ")/2 = " + formatHalf(sumX) + " = " + ratString(mid.X),
		"Coordenada y: (" + formatSum(a.Y, b.Y) + ")/2 = " + formatHalf(sumY) + " = " + ratString(mid.Y),
		"Punto medio: " + formatPointLabel(mid),
	}, nil
}

func evalMediatriz(req Request) ([]string, error) {
	a, b, err := twoPointsFromRequest(req, "mediatriz", "los dos puntos")
	if err != nil {
		return nil, err
	}
	line, err := lineFromPoints(a, b)
	if err != nil {
		return nil, err
	}
	mid := midpoint(a, b)
	perp, err := perpendicularLineThrough(line, mid)
	if err != nil {
		return nil, err
	}
	steps := []string{
		"Punto A: " + formatPointLabel(a),
		"Punto B: " + formatPointLabel(b),
		"Punto medio: M = " + formatPointLabel(mid),
	}
	if m, ok := line.slope(); ok {
		steps = append(steps, "Pendiente de AB: m = "+ratString(m))
	} else {
		steps = append(steps, "Pendiente de AB: indefinida (recta vertical)")
	}
	if m, ok := perp.slope(); ok {
		steps = append(steps, "Pendiente perpendicular: m = "+ratString(m))
	} else {
		steps = append(steps, "Pendiente perpendicular: indefinida (recta vertical)")
	}
	steps = append(steps, "Recta mediatriz:")
	return append(steps, lineSteps(Decl{Tipo: DeclRecta}, perp)...), nil
}

func evalDistanciaPuntos(a, b ratPoint) []string {
	dx := ratSub(b.X, a.X)
	dy := ratSub(b.Y, a.Y)
	dx2 := ratMul(dx, dx)
	dy2 := ratMul(dy, dy)
	d2 := ratAdd(dx2, dy2)
	steps := []string{
		"Punto A: " + formatPointLabel(a),
		"Punto B: " + formatPointLabel(b),
		"Fórmula: d = √((x2 - x1)^2 + (y2 - y1)^2)",
		"Diferencias: Δx = " + formatCoordinateDifference(b.X, a.X, dx) +
			", Δy = " + formatCoordinateDifference(b.Y, a.Y, dy),
		"Distancia al cuadrado: d^2 = " + formatSquaredFactor(dx) + " + " + formatSquaredFactor(dy) +
			" = " + ratString(dx2) + " + " + ratString(dy2) + " = " + ratString(d2),
		"Distancia exacta: " + formatExactSqrt(d2),
	}
	if _, ok := ratSqrtExact(d2); !ok {
		steps = append(steps, "Aproximación: "+formatSqrtApprox(d2))
	}
	return steps
}

func formatSum(a, b *big.Rat) string {
	if b.Sign() < 0 {
		return ratString(a) + " + (" + ratString(b) + ")"
	}
	return ratString(a) + " + " + ratString(b)
}

func formatHalf(sum *big.Rat) string {
	if sum.IsInt() {
		return ratString(sum) + "/2"
	}
	return "(" + ratString(sum) + ")/2"
}

func formatPointLabel(p ratPoint) string {
	return "(" + ratString(p.X) + ", " + ratString(p.Y) + ")"
}

func formatCoordinateDifference(value, base, diff *big.Rat) string {
	baseText := ratString(base)
	if base.Sign() < 0 {
		baseText = "(" + baseText + ")"
	}
	return ratString(value) + " - " + baseText + " = " + ratString(diff)
}

func formatSquaredFactor(r *big.Rat) string {
	if r.Sign() < 0 {
		return "(" + ratString(r) + ")^2"
	}
	return ratString(r) + "^2"
}

func formatExactSqrt(r2 *big.Rat) string {
	if root, ok := ratSqrtExact(r2); ok {
		return ratString(root)
	}
	return formatRadicalExpr(Call{Name: fnSqrt, Arg: Num{Text: ratString(r2)}})
}

func formatSqrtApprox(r2 *big.Rat) string {
	f, _ := r2.Float64()
	return strconv.FormatFloat(math.Sqrt(f), 'g', 6, 64)
}

func formatSqrtValueLine(name string, r2 *big.Rat) string {
	if root, ok := ratSqrtExact(r2); ok {
		return name + " = " + ratString(root)
	}
	return name + " = sqrt(" + ratString(r2) + ") = " + formatExactSqrt(r2) + " ≈ " + formatSqrtApprox(r2)
}
