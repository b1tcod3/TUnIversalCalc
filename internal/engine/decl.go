package engine

import (
	"errors"
	"fmt"
	"strings"
	"tuniversalcalc/internal/render"
)

// DeclType clasifica los objetos declarados en el panel 1.
type DeclType int

const (
	DeclEcuacion DeclType = iota
	DeclFuncion
	DeclExpresion
	DeclPuntos
	DeclInecuacion
	DeclRecta
)

func (t DeclType) String() string {
	switch t {
	case DeclEcuacion:
		return "ecuación"
	case DeclFuncion:
		return "función"
	case DeclPuntos:
		return "puntos"
	case DeclInecuacion:
		return "inecuación"
	case DeclRecta:
		return "recta"
	}
	return "expresión"
}

// Prefix es el prefijo del nombre automático: e1, f1, p1, t1, r1...
func (t DeclType) Prefix() string {
	switch t {
	case DeclEcuacion:
		return "e"
	case DeclFuncion:
		return "f"
	case DeclPuntos:
		return "t"
	case DeclInecuacion:
		return "i"
	case DeclRecta:
		return "r"
	}
	return "p"
}

// Point representa un par de coordenadas para interpolación.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// LineData es la representación serializable de una recta Ax + By + C = 0.
// Los coeficientes se guardan como racionales en texto para conservar la
// exactitud en las sesiones.
type LineData struct {
	A      string `json:"a"`
	B      string `json:"b"`
	C      string `json:"c"`
	PointX string `json:"point_x,omitempty"`
	PointY string `json:"point_y,omitempty"`
}

// Decl es un objeto matemático declarado por el usuario. Nombre lo asigna
// la UI automáticamente (auto-nombre: e1, f1, p1, t1, r1...) al registrarlo.
type Decl struct {
	Tipo   DeclType  `json:"tipo"`
	Nombre string    `json:"nombre"`
	Raw    string    `json:"raw"`    // contenido tal como se escribió (con "=" para ecuaciones)
	Latex  string    `json:"latex"`  // emulación LaTeX para la salida
	Pretty string    `json:"pretty"` // versión Unicode legible
	Points []Point   `json:"points"` // puntos para DeclPuntos
	Line   *LineData `json:"line,omitempty"`
}

// ParseDecl valida y clasifica una declaración del panel 1. Acepta
// slash-commands y, como atajo, un entero literal suelto. Devuelve un error
// "inteligente" si no reconoce la entrada. El nombre se asigna después
// (auto-nombre).
func ParseDecl(raw string) (Decl, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return Decl{}, errors.New("declaración vacía: usa /inecuacion, /ecuacion, /funcion o /expresion")
	}
	// Un entero literal suelto se considera una expresión: es la vía más
	// directa para factorizar (120 → p1 = 120).
	if n, ok := ParseIntegerLiteral(s); ok {
		return IntegerDecl(n), nil
	}
	if !strings.HasPrefix(s, "/") {
		return Decl{}, errors.New("el panel 1 es de declaración: usa /inecuacion, /ecuacion, /funcion o /expresion")
	}

	fields := strings.Fields(s)
	cmd := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	content := strings.TrimSpace(s[len(fields[0]):])
	if content == "" {
		return Decl{}, fmt.Errorf("comando %s sin contenido: ej. /ecuacion 2x+2=0", cmd)
	}

	d, err := parseDeclContent(cmd, content)
	if err != nil {
		return Decl{}, err
	}
	d.Raw = content
	if d.Tipo == DeclRecta {
		d.Latex = content
		d.Pretty = content
		return d, nil
	}
	d.Latex = render.ToLatex(content)
	d.Pretty = render.Pretty(content)
	return d, nil
}

func parseDeclContent(cmd, content string) (Decl, error) {
	d := Decl{}
	switch {
	case strings.HasPrefix(cmd, "inecuac"):
		d.Tipo = DeclInecuacion
		if err := validInequality(content); err != nil {
			return Decl{}, err
		}
	case strings.HasPrefix(cmd, "ecuac"):
		d.Tipo = DeclEcuacion
		if err := validEquation(content); err != nil {
			return Decl{}, err
		}
	case strings.HasPrefix(cmd, "func"):
		d.Tipo = DeclFuncion
		if err := validateExpressionDecl(content, "una función", "/funcion 2x+2"); err != nil {
			return Decl{}, err
		}
	case strings.HasPrefix(cmd, "expres"):
		d.Tipo = DeclExpresion
		if err := validateExpressionDecl(content, "una expresión", "/expresion x^2+1"); err != nil {
			return Decl{}, err
		}
	case strings.HasPrefix(cmd, "punt"):
		d.Tipo = DeclPuntos
		points, err := parsePoints(content)
		if err != nil {
			return Decl{}, err
		}
		d.Points = points
	case strings.HasPrefix(cmd, "rect"):
		d.Tipo = DeclRecta
		line, err := parseLineDeclContent(content)
		if err != nil {
			return Decl{}, err
		}
		d.Line = line
	default:
		return Decl{}, fmt.Errorf("comando no reconocido: %q — usa /inecuacion, /ecuacion, /funcion, /expresion, /puntos o /recta", cmd)
	}
	return d, nil
}

func validateExpressionDecl(content, kind, example string) error {
	if strings.Contains(content, "=") {
		return fmt.Errorf("%s no lleva '=': %s", kind, example)
	}
	_, err := ParseExpr(content)
	return err
}

// parsePoints interpreta una lista de puntos en formato "(x,y)" separados
// por espacios: /puntos (1,2) (3,4) (5,6). Se exige al menos 1 punto y
// abscisas distintas (con abscisas repetidas no existe polinomio único).
func parsePoints(content string) ([]Point, error) {
	groups := splitPointGroups(content)
	if len(groups) < 1 {
		return nil, errors.New("se necesita al menos 1 punto: ej. /puntos (1,2) o /puntos (1,2) (3,4)")
	}
	pts := make([]Point, 0, len(groups))
	xs := map[float64]bool{}
	for _, g := range groups {
		x, y, err := parsePoint(g)
		if err != nil {
			return nil, err
		}
		if xs[x] {
			return nil, fmt.Errorf("abscisa repetida x=%g: los puntos deben tener x distintas", x)
		}
		xs[x] = true
		pts = append(pts, Point{X: x, Y: y})
	}
	return pts, nil
}

// splitPointGroups separa el contenido en grupos "(x,y)". Cada grupo envuelve
// un punto con paréntesis; los que no, se agrupan por pares de números.
func splitPointGroups(content string) []string {
	s := strings.TrimSpace(content)
	if s == "" {
		return nil
	}
	var groups []string
	var cur strings.Builder
	flush := func() {
		rest := strings.Fields(cur.String())
		cur.Reset()
		groups = append(groups, rest...)
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '(' {
			flush()
			depth := 1
			j := i + 1
			for j < len(s) && depth > 0 {
				switch s[j] {
				case '(':
					depth++
				case ')':
					depth--
				}
				j++
			}
			groups = append(groups, strings.TrimSpace(s[i:j]))
			i = j - 1
			continue
		}
		cur.WriteByte(c)
	}
	flush()
	return groups
}

// parsePoint extrae (x,y) de un grupo; acepta "1,2", "(1,2)", "1 , 2" y
// coordenadas racionales como "1/2,-3/4".
func parsePoint(g string) (float64, float64, error) {
	inner := strings.TrimSpace(strings.Trim(g, "()"))
	parts := strings.Split(inner, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("punto mal formado: %q — usa (x,y)", g)
	}
	rx, errX := ratParse(parts[0])
	ry, errY := ratParse(parts[1])
	if errX != nil || errY != nil {
		return 0, 0, fmt.Errorf("punto mal formado: %q — usa números como (1,2) o (1/2,-3/4)", g)
	}
	x, _ := rx.Float64()
	y, _ := ry.Float64()
	return x, y, nil
}

// validEquation valida la ecuación con el parser simbólico real.
func validEquation(content string) error {
	if _, _, err := ParseEquation(content); err != nil {
		return err
	}
	return nil
}

// validInequality valida una inecuación (o cadena) con el parser simbólico.
func validInequality(content string) error {
	_, err := ParseInequality(content)
	return err
}
