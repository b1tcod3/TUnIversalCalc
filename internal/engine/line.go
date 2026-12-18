package engine

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// ratPoint y lineEquation son la representación exacta que usan las
// operaciones de rectas. No sustituyen a Point, que sigue siendo la
// representación float64 de la interpolación.
type ratPoint struct {
	X *big.Rat
	Y *big.Rat
}

type lineEquation struct {
	A, B, C *big.Rat
	Source  *ratPoint
}

type lineRelation int

const (
	lineIntersect lineRelation = iota
	lineParallel
	lineCoincident
)

// --- Puntos exactos ---

func parseRatPoint(g string) (ratPoint, error) {
	inner := strings.TrimSpace(strings.Trim(g, "()"))
	parts := strings.Split(inner, ",")
	if len(parts) != 2 {
		return ratPoint{}, fmt.Errorf("punto mal formado: %q — usa (x,y)", g)
	}
	x, errX := ratParse(parts[0])
	y, errY := ratParse(parts[1])
	if errX != nil || errY != nil {
		return ratPoint{}, fmt.Errorf("punto mal formado: %q — usa números como (1,2) o (1/2,-3/4)", g)
	}
	return ratPoint{X: x, Y: y}, nil
}

func parseRatPoints(content string) ([]ratPoint, error) {
	groups := splitPointGroups(content)
	pts := make([]ratPoint, 0, len(groups))
	for _, g := range groups {
		p, err := parseRatPoint(g)
		if err != nil {
			return nil, err
		}
		pts = append(pts, p)
	}
	return pts, nil
}

func ratPointFromFloatPoint(p Point) (ratPoint, error) {
	x := new(big.Rat).SetFloat64(p.X)
	y := new(big.Rat).SetFloat64(p.Y)
	if x == nil || y == nil {
		return ratPoint{}, errors.New("punto no finito")
	}
	return ratPoint{X: x, Y: y}, nil
}

func ratPointsFromDecl(d Decl) ([]ratPoint, error) {
	if strings.TrimSpace(d.Raw) != "" {
		pts, err := parseRatPoints(d.Raw)
		if err != nil {
			return nil, err
		}
		if len(pts) > 0 {
			return pts, nil
		}
	}
	if len(d.Points) == 0 {
		return nil, errors.New("el objeto no contiene puntos")
	}
	pts := make([]ratPoint, 0, len(d.Points))
	for _, p := range d.Points {
		rp, err := ratPointFromFloatPoint(p)
		if err != nil {
			return nil, err
		}
		pts = append(pts, rp)
	}
	return pts, nil
}

func ratPointFromDecl(d Decl) (ratPoint, error) {
	if d.Tipo != DeclPuntos {
		return ratPoint{}, errors.New("se esperaba un objeto /puntos con un único punto")
	}
	pts, err := ratPointsFromDecl(d)
	if err != nil {
		return ratPoint{}, err
	}
	if len(pts) != 1 {
		return ratPoint{}, fmt.Errorf("%s tiene %d puntos: usa un /puntos con un único punto para esta operación", d.Nombre, len(pts))
	}
	return pts[0], nil
}

func pointsCollinear(pts []ratPoint) bool {
	if len(pts) < 3 {
		return true
	}
	dx := ratSub(pts[1].X, pts[0].X)
	dy := ratSub(pts[1].Y, pts[0].Y)
	for _, p := range pts[2:] {
		cross := ratSub(
			ratMul(dx, ratSub(p.Y, pts[0].Y)),
			ratMul(dy, ratSub(p.X, pts[0].X)),
		)
		if cross.Sign() != 0 {
			return false
		}
	}
	return true
}

// --- Construcción y normalización de rectas ---

func newLineEquation(a, b, c *big.Rat) (lineEquation, error) {
	if a == nil {
		a = ratZero()
	}
	if b == nil {
		b = ratZero()
	}
	if c == nil {
		c = ratZero()
	}
	if a.Sign() == 0 && b.Sign() == 0 {
		return lineEquation{}, errors.New("una recta necesita coeficiente de x o de y distinto de cero")
	}
	a, b, c = ratCopy(a), ratCopy(b), ratCopy(c)
	// Signo canónico: A > 0, o B > 0 cuando A = 0.
	if a.Sign() < 0 || (a.Sign() == 0 && b.Sign() < 0) {
		a, b, c = ratNeg(a), ratNeg(b), ratNeg(c)
	}
	return lineEquation{A: a, B: b, C: c}, nil
}

func lineFromPoints(p1, p2 ratPoint) (lineEquation, error) {
	dx := ratSub(p2.X, p1.X)
	dy := ratSub(p2.Y, p1.Y)
	if dx.Sign() == 0 && dy.Sign() == 0 {
		return lineEquation{}, errors.New("los dos puntos son iguales: no definen una recta")
	}
	a := ratCopy(dy)
	b := ratNeg(dx)
	c := ratSub(ratMul(dx, p1.Y), ratMul(dy, p1.X))
	l, err := newLineEquation(a, b, c)
	if err != nil {
		return lineEquation{}, err
	}
	l.Source = &ratPoint{X: ratCopy(p1.X), Y: ratCopy(p1.Y)}
	return l, nil
}

func lineFromPointSlope(p ratPoint, m *big.Rat) (lineEquation, error) {
	a := ratCopy(m)
	b := ratNeg(ratOne())
	c := ratSub(p.Y, ratMul(m, p.X))
	l, err := newLineEquation(a, b, c)
	if err != nil {
		return lineEquation{}, err
	}
	l.Source = &ratPoint{X: ratCopy(p.X), Y: ratCopy(p.Y)}
	return l, nil
}

func lineFromEquationText(content string) (lineEquation, error) {
	lhs, rhs, err := ParseEquation(content)
	if err != nil {
		return lineEquation{}, err
	}
	pl, err := ExprToPolynomial(lhs)
	if err != nil {
		return lineEquation{}, err
	}
	pr, err := ExprToPolynomial(rhs)
	if err != nil {
		return lineEquation{}, err
	}
	p, err := pl.add(pr.neg())
	if err != nil {
		return lineEquation{}, err
	}
	p, err = p.canonical()
	if err != nil {
		return lineEquation{}, err
	}

	a, b, c := ratZero(), ratZero(), ratZero()
	for _, monomial := range p {
		coeff := monomial.Coeff
		if len(monomial.Factors) == 0 {
			c = ratAdd(c, coeff)
			continue
		}
		if len(monomial.Factors) != 1 {
			return lineEquation{}, errors.New("la ecuación de una recta solo puede contener x e y")
		}
		for base, exp := range monomial.Factors {
			if base.Kind != BaseVar || (base.Var != "x" && base.Var != "y") {
				return lineEquation{}, fmt.Errorf("variable %q no válida en la ecuación de una recta", base.Var)
			}
			if exp.Cmp(ratOne()) != 0 {
				return lineEquation{}, errors.New("la ecuación de una recta no puede tener exponentes distintos de 1")
			}
			if base.Var == "x" {
				a = ratAdd(a, coeff)
			} else {
				b = ratAdd(b, coeff)
			}
		}
	}
	return newLineEquation(a, b, c)
}

func parseLineDeclContent(content string) (*LineData, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, errors.New("recta vacía: usa /recta (1,2) (3,4), /recta (1,2) -m -3 o /recta 2x+3y-6=0")
	}
	groups := splitPointGroups(content)
	if lineContentIsEquation(content, groups) {
		l, err := lineFromEquationText(content)
		if err != nil {
			return nil, err
		}
		data := lineDataFromEquation(l)
		return &data, nil
	}
	points, slope, err := parseLinePointArgs(groups)
	if err != nil {
		return nil, err
	}
	return buildLineData(points, slope)
}

func lineContentIsEquation(content string, groups []string) bool {
	if !strings.Contains(content, "=") {
		return false
	}
	for _, g := range groups {
		if isLineSlopeToken(g) {
			return false
		}
		if isLinePointToken(g) {
			if _, err := parseRatPoint(g); err == nil {
				return false
			}
		}
	}
	return true
}

func isLinePointToken(g string) bool {
	return strings.HasPrefix(g, "(") || strings.Contains(g, ",")
}

func isLineSlopeToken(g string) bool {
	return g == "-m" || g == "--m" || strings.HasPrefix(g, "m=")
}

func parseLinePointArgs(groups []string) ([]ratPoint, *big.Rat, error) {
	var points []ratPoint
	var slope *big.Rat
	for i := 0; i < len(groups); {
		g := groups[i]
		switch {
		case isLineSlopeToken(g):
			if slope != nil {
				return nil, nil, errors.New("la pendiente solo se puede indicar una vez")
			}
			value, next, err := parseLineSlopeToken(groups, i)
			if err != nil {
				return nil, nil, err
			}
			slope = value
			i = next
		case isLinePointToken(g):
			p, err := parseRatPoint(g)
			if err != nil {
				return nil, nil, err
			}
			points = append(points, p)
			i++
		default:
			return nil, nil, fmt.Errorf("dato no reconocido en /recta: %q", g)
		}
	}
	return points, slope, nil
}

func parseLineSlopeToken(groups []string, i int) (*big.Rat, int, error) {
	g := groups[i]
	if valueStr, ok := strings.CutPrefix(g, "m="); ok {
		value, err := ratParse(valueStr)
		if err != nil {
			return nil, i + 1, fmt.Errorf("m=: %w", err)
		}
		return value, i + 1, nil
	}
	if i+1 >= len(groups) {
		return nil, i + 1, errors.New("-m necesita un valor: ej. /recta (1,2) -m -3")
	}
	value, err := ratParse(groups[i+1])
	if err != nil {
		return nil, i + 2, fmt.Errorf("-m: %w", err)
	}
	return value, i + 2, nil
}

func buildLineData(points []ratPoint, slope *big.Rat) (*LineData, error) {
	var l lineEquation
	var err error
	switch {
	case len(points) == 2 && slope == nil:
		l, err = lineFromPoints(points[0], points[1])
	case len(points) == 1 && slope != nil:
		l, err = lineFromPointSlope(points[0], slope)
	case len(points) == 2 && slope != nil:
		return nil, errors.New("no combines dos puntos con -m: elige una de las dos formas")
	case len(points) == 1:
		return nil, errors.New("falta la pendiente: usa /recta (1,2) -m -3")
	case len(points) == 0:
		return nil, errors.New("faltan puntos: usa /recta (1,2) (3,4) o /recta (1,2) -m -3")
	default:
		return nil, errors.New("una recta se declara con dos puntos; para más puntos usa /puntos")
	}
	if err != nil {
		return nil, err
	}
	data := lineDataFromEquation(l)
	return &data, nil
}

// --- Conversión entre Decl, LineData y lineEquation ---

func lineDataFromEquation(l lineEquation) LineData {
	p := l.defaultPoint()
	return LineData{
		A:      ratString(l.A),
		B:      ratString(l.B),
		C:      ratString(l.C),
		PointX: ratString(p.X),
		PointY: ratString(p.Y),
	}
}

func lineFromData(data LineData) (lineEquation, error) {
	a, err := ratParse(data.A)
	if err != nil {
		return lineEquation{}, fmt.Errorf("coeficiente A: %w", err)
	}
	b, err := ratParse(data.B)
	if err != nil {
		return lineEquation{}, fmt.Errorf("coeficiente B: %w", err)
	}
	c, err := ratParse(data.C)
	if err != nil {
		return lineEquation{}, fmt.Errorf("coeficiente C: %w", err)
	}
	l, err := newLineEquation(a, b, c)
	if err != nil {
		return lineEquation{}, err
	}
	if data.PointX != "" && data.PointY != "" {
		x, errX := ratParse(data.PointX)
		y, errY := ratParse(data.PointY)
		if errX == nil && errY == nil {
			l.Source = &ratPoint{X: x, Y: y}
		}
	}
	return l, nil
}

func lineFromDecl(d Decl) (lineEquation, error) {
	switch d.Tipo {
	case DeclRecta:
		if d.Line == nil {
			return lineEquation{}, fmt.Errorf("la recta %s no tiene datos", d.Nombre)
		}
		l, err := lineFromData(*d.Line)
		if err != nil {
			return lineEquation{}, err
		}
		return l, nil
	case DeclPuntos:
		pts, err := ratPointsFromDecl(d)
		if err != nil {
			return lineEquation{}, err
		}
		if len(pts) < 2 {
			return lineEquation{}, fmt.Errorf("%s necesita al menos 2 puntos para definir una recta", d.Nombre)
		}
		if !pointsCollinear(pts) {
			return lineEquation{}, errors.New("los puntos no son colineales: no definen una recta (usa /lagrange para interpolar)")
		}
		return lineFromPoints(pts[0], pts[1])
	default:
		return lineEquation{}, fmt.Errorf("%s no es una recta ni un conjunto de puntos", d.Nombre)
	}
}

// --- Propiedades y formas ---

func (l lineEquation) slope() (*big.Rat, bool) {
	if l.B.Sign() == 0 {
		return nil, false
	}
	m, _ := ratQuo(ratNeg(l.A), l.B)
	return m, true
}

func (l lineEquation) yIntercept() (*big.Rat, bool) {
	if l.B.Sign() == 0 {
		return nil, false
	}
	b, _ := ratQuo(ratNeg(l.C), l.B)
	return b, true
}

func (l lineEquation) xIntercept() (*big.Rat, bool) {
	if l.A.Sign() == 0 {
		return nil, false
	}
	x, _ := ratQuo(ratNeg(l.C), l.A)
	return x, true
}

func (l lineEquation) defaultPoint() ratPoint {
	if l.Source != nil {
		return ratPoint{X: ratCopy(l.Source.X), Y: ratCopy(l.Source.Y)}
	}
	if l.B.Sign() != 0 {
		y, _ := ratQuo(ratNeg(l.C), l.B)
		return ratPoint{X: ratZero(), Y: y}
	}
	x, _ := ratQuo(ratNeg(l.C), l.A)
	return ratPoint{X: x, Y: ratZero()}
}

func (l lineEquation) pointSlopeForm() string {
	p := l.defaultPoint()
	if l.B.Sign() == 0 {
		return "x = " + ratString(p.X)
	}
	m, _ := l.slope()
	if m.Sign() == 0 {
		return "y = " + ratString(p.Y)
	}
	left := formatVariableWithPoint("y", p.Y)
	right := slopeFactor(m) + "(" + formatVariableWithPoint("x", p.X) + ")"
	return left + " = " + right
}

func (l lineEquation) slopeInterceptForm() string {
	if l.B.Sign() == 0 {
		x, _ := l.xIntercept()
		return "x = " + ratString(x)
	}
	m, _ := l.slope()
	b, _ := l.yIntercept()
	return "y = " + formatAffine(m, b)
}

func (l lineEquation) generalForm() string {
	a, b, c := integerLineCoeffs(l)
	return formatGeneralLine(a, b, c)
}

func lineSteps(decl Decl, l lineEquation) []string {
	steps := make([]string, 0, 7)
	if decl.Tipo == DeclPuntos {
		if pts, err := ratPointsFromDecl(decl); err == nil && len(pts) > 2 {
			steps = append(steps, fmt.Sprintf("Puntos: %d, todos colineales", len(pts)))
		}
	}
	if m, ok := l.slope(); ok {
		steps = append(steps, "Pendiente: m = "+ratString(m))
	} else {
		steps = append(steps, "Pendiente: indefinida (recta vertical)")
	}
	if b, ok := l.yIntercept(); ok {
		steps = append(steps, "Ordenada al origen: b = "+ratString(b))
	} else {
		steps = append(steps, "Ordenada al origen: no existe")
	}
	if x, ok := l.xIntercept(); ok {
		steps = append(steps, "Intersección con el eje x: x = "+ratString(x))
	}
	steps = append(steps,
		"Punto-pendiente: "+l.pointSlopeForm(),
		"Pendiente-ordenada: "+l.slopeInterceptForm(),
		"Forma general: "+l.generalForm(),
	)
	return steps
}

func lineFromPointAndSlopeDescription(p ratPoint) string {
	return "(" + ratString(p.X) + ", " + ratString(p.Y) + ")"
}

// --- Operaciones entre rectas y puntos ---

func parallelLineThrough(l lineEquation, p ratPoint) (lineEquation, error) {
	c := ratNeg(ratAdd(ratMul(l.A, p.X), ratMul(l.B, p.Y)))
	out, err := newLineEquation(l.A, l.B, c)
	if err != nil {
		return lineEquation{}, err
	}
	out.Source = &ratPoint{X: ratCopy(p.X), Y: ratCopy(p.Y)}
	return out, nil
}

func perpendicularLineThrough(l lineEquation, p ratPoint) (lineEquation, error) {
	a := ratCopy(l.B)
	b := ratNeg(l.A)
	c := ratNeg(ratAdd(ratMul(a, p.X), ratMul(b, p.Y)))
	out, err := newLineEquation(a, b, c)
	if err != nil {
		return lineEquation{}, err
	}
	out.Source = &ratPoint{X: ratCopy(p.X), Y: ratCopy(p.Y)}
	return out, nil
}

func intersectLines(l1, l2 lineEquation) (ratPoint, lineRelation, error) {
	det := ratSub(ratMul(l1.A, l2.B), ratMul(l2.A, l1.B))
	if det.Sign() == 0 {
		coincident := ratSub(ratMul(l1.A, l2.C), ratMul(l2.A, l1.C)).Sign() == 0 &&
			ratSub(ratMul(l1.B, l2.C), ratMul(l2.B, l1.C)).Sign() == 0
		if coincident {
			return ratPoint{}, lineCoincident, nil
		}
		return ratPoint{}, lineParallel, nil
	}
	x, err := ratQuo(ratSub(ratMul(l1.B, l2.C), ratMul(l2.B, l1.C)), det)
	if err != nil {
		return ratPoint{}, lineIntersect, err
	}
	y, err := ratQuo(ratSub(ratMul(l1.C, l2.A), ratMul(l2.C, l1.A)), det)
	if err != nil {
		return ratPoint{}, lineIntersect, err
	}
	return ratPoint{X: x, Y: y}, lineIntersect, nil
}

func lineDistance(l lineEquation, p ratPoint) (exact, approx string) {
	num := ratAbs(ratAdd(ratAdd(ratMul(l.A, p.X), ratMul(l.B, p.Y)), l.C))
	if num.Sign() == 0 {
		return "0", "0"
	}
	denSq := ratAdd(ratMul(l.A, l.A), ratMul(l.B, l.B))
	if sqrtDen, ok := ratSqrtExact(denSq); ok {
		d, _ := ratQuo(num, sqrtDen)
		return ratString(d), formatRatFloat(d)
	}
	q, _ := ratQuo(ratMul(num, num), denSq)
	exact = "√(" + ratString(q) + ")"
	f, _ := q.Float64()
	return exact, strconv.FormatFloat(math.Sqrt(f), 'g', 6, 64)
}

func ratSqrtExact(r *big.Rat) (*big.Rat, bool) {
	if r.Sign() < 0 {
		return nil, false
	}
	num := new(big.Int).Sqrt(r.Num())
	if new(big.Int).Mul(num, num).Cmp(r.Num()) != 0 {
		return nil, false
	}
	den := new(big.Int).Sqrt(r.Denom())
	if new(big.Int).Mul(den, den).Cmp(r.Denom()) != 0 {
		return nil, false
	}
	return new(big.Rat).SetFrac(num, den), true
}

// --- Evaluación de comandos de rectas ---

func isLineCommandWord(word string) bool {
	switch {
	case strings.HasPrefix(word, "ecuacionrecta"),
		strings.HasPrefix(word, "paralela"),
		strings.HasPrefix(word, "perpendicular"),
		strings.HasPrefix(word, "distancia"),
		strings.HasPrefix(word, "interseccion"),
		strings.HasPrefix(word, "puntomedio"),
		strings.HasPrefix(word, "mediatriz"):
		return true
	}
	return false
}

func evalLineCommand(req Request, word string) ([]string, error) {
	switch {
	case strings.HasPrefix(word, "ecuacionrecta"):
		l, err := lineFromDecl(req.Target)
		if err != nil {
			return nil, err
		}
		return lineSteps(req.Target, l), nil
	case strings.HasPrefix(word, "paralela"):
		return evalParalela(req)
	case strings.HasPrefix(word, "perpendicular"):
		return evalPerpendicular(req)
	case strings.HasPrefix(word, "distancia"):
		return evalDistancia(req)
	case strings.HasPrefix(word, "interseccion"):
		return evalInterseccion(req)
	case strings.HasPrefix(word, "puntomedio"):
		return evalPuntoMedio(req)
	case strings.HasPrefix(word, "mediatriz"):
		return evalMediatriz(req)
	}
	return nil, fmt.Errorf("operación de recta no reconocida: %q", word)
}

func evalParalela(req Request) ([]string, error) {
	l, err := lineFromDecl(req.Target)
	if err != nil {
		return nil, err
	}
	if len(req.Aux) != 1 {
		return nil, errors.New("paralela necesita una recta y un punto: /paralela r1 t2")
	}
	p, err := ratPointFromDecl(req.Aux[0])
	if err != nil {
		return nil, err
	}
	out, err := parallelLineThrough(l, p)
	if err != nil {
		return nil, err
	}
	steps := []string{
		"Recta de referencia: " + req.Target.Nombre + " — " + l.generalForm(),
		"Punto: " + lineFromPointAndSlopeDescription(p),
		"Recta paralela:",
	}
	return append(steps, lineSteps(Decl{Tipo: DeclRecta}, out)...), nil
}

func evalPerpendicular(req Request) ([]string, error) {
	l, err := lineFromDecl(req.Target)
	if err != nil {
		return nil, err
	}
	if len(req.Aux) != 1 {
		return nil, errors.New("perpendicular necesita una recta y un punto: /perpendicular r1 t2")
	}
	p, err := ratPointFromDecl(req.Aux[0])
	if err != nil {
		return nil, err
	}
	out, err := perpendicularLineThrough(l, p)
	if err != nil {
		return nil, err
	}
	steps := []string{
		"Recta de referencia: " + req.Target.Nombre + " — " + l.generalForm(),
		"Punto: " + lineFromPointAndSlopeDescription(p),
		"Recta perpendicular:",
	}
	return append(steps, lineSteps(Decl{Tipo: DeclRecta}, out)...), nil
}

func evalDistancia(req Request) ([]string, error) {
	if len(req.Aux) == 0 {
		if req.Target.Tipo != DeclPuntos {
			return nil, errors.New("distancia necesita dos puntos (/distancia t1) o una recta y un punto (/distancia r1 t1)")
		}
		pts, err := ratPointsFromDecl(req.Target)
		if err != nil {
			return nil, err
		}
		if len(pts) != 2 {
			return nil, errors.New("distancia entre dos puntos necesita exactamente 2 puntos: usa /puntos (x1,y1) (x2,y2)")
		}
		return evalDistanciaPuntos(pts[0], pts[1]), nil
	}
	if len(req.Aux) != 1 {
		return nil, errors.New("distancia necesita dos puntos (/distancia t1 o /distancia t1 t2) o una recta y un punto (/distancia r1 t1)")
	}
	if req.Target.Tipo == DeclPuntos {
		pts, err := ratPointsFromDecl(req.Target)
		if err != nil {
			return nil, err
		}
		if len(pts) == 1 {
			p2, err := ratPointFromDecl(req.Aux[0])
			if err != nil {
				return nil, err
			}
			return evalDistanciaPuntos(pts[0], p2), nil
		}
	}
	l, err := lineFromDecl(req.Target)
	if err != nil {
		return nil, err
	}
	p, err := ratPointFromDecl(req.Aux[0])
	if err != nil {
		return nil, err
	}
	exact, approx := lineDistance(l, p)
	steps := []string{
		"Recta: " + l.generalForm(),
		"Punto: " + lineFromPointAndSlopeDescription(p),
		"Fórmula: d = |A·x0 + B·y0 + C| / √(A² + B²)",
		"Distancia exacta: " + exact,
	}
	if exact != approx {
		steps = append(steps, "Aproximación: "+approx)
	}
	return steps, nil
}

func evalInterseccion(req Request) ([]string, error) {
	l1, err := lineFromDecl(req.Target)
	if err != nil {
		return nil, err
	}
	if len(req.Aux) != 1 {
		return nil, errors.New("intersección necesita dos rectas: /interseccion r1 r2")
	}
	l2, err := lineFromDecl(req.Aux[0])
	if err != nil {
		return nil, err
	}
	p, relation, err := intersectLines(l1, l2)
	if err != nil {
		return nil, err
	}
	steps := []string{
		"Recta 1: " + req.Target.Nombre + " — " + l1.generalForm(),
		"Recta 2: " + req.Aux[0].Nombre + " — " + l2.generalForm(),
	}
	switch relation {
	case lineParallel:
		steps = append(steps, "Las rectas son paralelas: no se cortan")
	case lineCoincident:
		steps = append(steps, "Las rectas son coincidentes: infinitas soluciones")
	default:
		steps = append(steps, "Intersección: ("+ratString(p.X)+", "+ratString(p.Y)+")")
	}
	return steps, nil
}

// --- Formato exacto ---

func slopeFactor(m *big.Rat) string {
	switch {
	case m.Cmp(ratOne()) == 0:
		return "1"
	case m.Cmp(ratNeg(ratOne())) == 0:
		return "-1"
	default:
		return ratString(m)
	}
}

func formatVariableWithPoint(v string, coord *big.Rat) string {
	if coord.Sign() == 0 {
		return v
	}
	if coord.Sign() > 0 {
		return v + " - " + ratString(coord)
	}
	return v + " + " + ratString(ratAbs(coord))
}

func formatAffine(m, b *big.Rat) string {
	if m.Sign() == 0 {
		return ratString(b)
	}
	left := formatLinearCoefficient(m)
	switch b.Sign() {
	case 0:
		return left
	case 1:
		return left + " + " + ratString(b)
	default:
		return left + " - " + ratString(ratAbs(b))
	}
}

func formatLinearCoefficient(m *big.Rat) string {
	switch {
	case m.Cmp(ratOne()) == 0:
		return "x"
	case m.Cmp(ratNeg(ratOne())) == 0:
		return "-x"
	default:
		return ratString(m) + "*x"
	}
}

func formatRatFloat(r *big.Rat) string {
	f, _ := r.Float64()
	return strconv.FormatFloat(f, 'g', 6, 64)
}

func integerLineCoeffs(l lineEquation) (*big.Int, *big.Int, *big.Int) {
	lcm := new(big.Int).SetInt64(1)
	for _, r := range []*big.Rat{l.A, l.B, l.C} {
		g := new(big.Int).GCD(nil, nil, lcm, r.Denom())
		lcm.Mul(lcm, r.Denom())
		lcm.Quo(lcm, g)
		lcm.Abs(lcm)
	}
	scale := func(r *big.Rat) *big.Int {
		n := new(big.Int).Mul(r.Num(), new(big.Int).Quo(lcm, r.Denom()))
		return n
	}
	a, b, c := scale(l.A), scale(l.B), scale(l.C)
	g := new(big.Int).GCD(nil, nil, new(big.Int).Abs(a), new(big.Int).Abs(b))
	g = new(big.Int).GCD(nil, nil, g, new(big.Int).Abs(c))
	if g.Sign() > 0 && g.Cmp(big.NewInt(1)) != 0 {
		a.Quo(a, g)
		b.Quo(b, g)
		c.Quo(c, g)
	}
	if a.Sign() < 0 || (a.Sign() == 0 && b.Sign() < 0) {
		a.Neg(a)
		b.Neg(b)
		c.Neg(c)
	}
	return a, b, c
}

func formatGeneralLine(a, b, c *big.Int) string {
	var parts []string
	appendTerm := func(coef *big.Int, variable string) {
		if coef.Sign() == 0 {
			return
		}
		abs := new(big.Int).Abs(coef)
		term := abs.String()
		if variable != "" {
			if abs.Cmp(big.NewInt(1)) == 0 {
				term = variable
			} else {
				term += "*" + variable
			}
		}
		if len(parts) == 0 {
			if coef.Sign() < 0 {
				term = "-" + term
			}
			parts = append(parts, term)
			return
		}
		if coef.Sign() < 0 {
			parts = append(parts, " - "+term)
		} else {
			parts = append(parts, " + "+term)
		}
	}
	appendTerm(a, "x")
	appendTerm(b, "y")
	appendTerm(c, "")
	if len(parts) == 0 {
		return "0 = 0"
	}
	return strings.Join(parts, "") + " = 0"
}
