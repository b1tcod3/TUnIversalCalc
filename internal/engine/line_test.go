package engine

import (
	"strings"
	"testing"
)

func mustLineDecl(t *testing.T, content string) Decl {
	t.Helper()
	d, err := ParseDecl("/recta " + content)
	if err != nil {
		t.Fatalf("ParseDecl /recta %s: %v", content, err)
	}
	d.Nombre = "r1"
	return d
}

func mustPointDecl(t *testing.T, name, content string) Decl {
	t.Helper()
	d, err := ParseDecl("/puntos " + content)
	if err != nil {
		t.Fatalf("ParseDecl /puntos %s: %v", content, err)
	}
	d.Nombre = name
	return d
}

func TestParseDeclRecta(t *testing.T) {
	cases := []struct {
		in  string
		err bool
	}{
		{"/recta (1,2) (3,4)", false},
		{"/recta (1,2) -m -3", false},
		{"/recta -m -3 (1,2)", false},
		{"/recta (1,2) m=1/2", false},
		{"/recta (1,2) m=-0.5", false},
		{"/recta 2x+3y-6=0", false},
		{"/recta y=2x+3", false},
		{"/recta x=3", false},
		{"/recta (1,2) (1,2)", true},
		{"/recta (1,2)", true},
		{"/recta (1,2) (3,4) -m 1", true},
		{"/recta (1,2) (3,4) (5,6)", true},
		{"/recta x^2+y=0", true},
		{"/recta z=0", true},
		{"/recta", true},
		{"/recta foo", true},
	}
	for _, c := range cases {
		_, err := ParseDecl(c.in)
		if (err != nil) != c.err {
			t.Errorf("ParseDecl(%q): error=%v, se esperaba err=%v", c.in, err, c.err)
		}
	}
}

func TestLineForms(t *testing.T) {
	d := mustLineDecl(t, "(1,2) (3,4)")
	steps, err := Evaluate(d, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Pendiente: m = 1",
		"Ordenada al origen: b = 1",
		"Punto-pendiente: y - 2 = 1(x - 1)",
		"Pendiente-ordenada: y = x + 1",
		"Forma general: x - y + 1 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestLinePointSlopeAndFractions(t *testing.T) {
	d := mustLineDecl(t, "(1,2) m=-3")
	steps, err := Evaluate(d, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Pendiente: m = -3",
		"Pendiente-ordenada: y = -3*x + 5",
		"Forma general: 3*x + y - 5 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}

	d = mustLineDecl(t, "(1,2) m=1/2")
	steps, err = Evaluate(d, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate fracción: %v", err)
	}
	all = strings.Join(steps, "\n")
	for _, want := range []string{
		"Pendiente: m = 1/2",
		"Pendiente-ordenada: y = 1/2*x + 3/2",
		"Forma general: x - 2*y + 3 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestLineVerticalAndHorizontal(t *testing.T) {
	d := mustLineDecl(t, "(2,1) (2,5)")
	steps, err := Evaluate(d, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate vertical: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Pendiente: indefinida",
		"Punto-pendiente: x = 2",
		"Pendiente-ordenada: x = 2",
		"Forma general: x - 2 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}

	d = mustLineDecl(t, "(1,3) m=0")
	steps, err = Evaluate(d, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate horizontal: %v", err)
	}
	all = strings.Join(steps, "\n")
	for _, want := range []string{
		"Pendiente: m = 0",
		"Punto-pendiente: y = 3",
		"Pendiente-ordenada: y = 3",
		"Forma general: y - 3 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestLineFromEquation(t *testing.T) {
	d := mustLineDecl(t, "2x+3y-6=0")
	steps, err := Evaluate(d, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Pendiente: m = -2/3",
		"Ordenada al origen: b = 2",
		"Forma general: 2*x + 3*y - 6 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestLineFromEquationSlopeInterceptAndVertical(t *testing.T) {
	d := mustLineDecl(t, "y=2x+3")
	steps, err := Evaluate(d, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate y=2x+3: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Pendiente: m = 2",
		"Ordenada al origen: b = 3",
		"Pendiente-ordenada: y = 2*x + 3",
		"Forma general: 2*x - y + 3 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}

	d = mustLineDecl(t, "x=3")
	steps, err = Evaluate(d, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate x=3: %v", err)
	}
	all = strings.Join(steps, "\n")
	if !strings.Contains(all, "Pendiente: indefinida") || !strings.Contains(all, "Forma general: x - 3 = 0") {
		t.Errorf("recta vertical incorrecta:\n%s", all)
	}
}

func TestLineFromPointsUsesExactFractions(t *testing.T) {
	d := mustLineDecl(t, "(1/2,3/4) (3/2,7/4)")
	steps, err := Evaluate(d, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Pendiente: m = 1",
		"Pendiente-ordenada: y = x + 1/4",
		"Forma general: 4*x - 4*y + 1 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestLineFromPuntos(t *testing.T) {
	points := mustPointDecl(t, "t1", "(1,2) (3,4) (5,6)")
	steps, err := Evaluate(points, "/ecuacionrecta", "x")
	if err != nil {
		t.Fatalf("Evaluate puntos: %v", err)
	}
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "3, todos colineales") {
		t.Errorf("falta la comprobación de colinealidad:\n%s", all)
	}
	if !strings.Contains(all, "Pendiente: m = 1") {
		t.Errorf("falta la pendiente:\n%s", all)
	}

	notCollinear := mustPointDecl(t, "t2", "(1,2) (3,4) (5,7)")
	if _, err := Evaluate(notCollinear, "/ecuacionrecta", "x"); err == nil {
		t.Fatal("los puntos no colineales deben fallar")
	}
}

func TestLineParallelPerpendicular(t *testing.T) {
	line := mustLineDecl(t, "(1,2) (3,4)")
	point := mustPointDecl(t, "t2", "(5,6)")

	req := Request{Target: line, Aux: []Decl{point}, Command: "/paralela r1 t2"}
	steps, err := EvaluateRequest(req)
	if err != nil {
		t.Fatalf("paralela: %v", err)
	}
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "Pendiente-ordenada: y = x + 1") {
		t.Errorf("paralela incorrecta:\n%s", all)
	}

	req.Command = "/perpendicular r1 t2"
	steps, err = EvaluateRequest(req)
	if err != nil {
		t.Fatalf("perpendicular: %v", err)
	}
	all = strings.Join(steps, "\n")
	if !strings.Contains(all, "Pendiente: m = -1") {
		t.Errorf("perpendicular incorrecta:\n%s", all)
	}
	if !strings.Contains(all, "Pendiente-ordenada: y = -x + 11") {
		t.Errorf("perpendicular incorrecta:\n%s", all)
	}
}

func TestLineDistance(t *testing.T) {
	line := mustLineDecl(t, "3x+4y-10=0")
	point := mustPointDecl(t, "t2", "(0,0)")
	req := Request{Target: line, Aux: []Decl{point}, Command: "/distancia r1 t2"}
	steps, err := EvaluateRequest(req)
	if err != nil {
		t.Fatalf("distancia: %v", err)
	}
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "Distancia exacta: 2") {
		t.Errorf("distancia incorrecta:\n%s", all)
	}

	// Distancia irracional: y = x + 1 desde (0,0) es √2/2.
	line = mustLineDecl(t, "(1,2) (3,4)")
	req = Request{Target: line, Aux: []Decl{point}, Command: "/distancia r1 t2"}
	steps, err = EvaluateRequest(req)
	if err != nil {
		t.Fatalf("distancia irracional: %v", err)
	}
	all = strings.Join(steps, "\n")
	if !strings.Contains(all, "√(1/2)") {
		t.Errorf("distancia irracional incorrecta:\n%s", all)
	}
}

func TestLineCoincident(t *testing.T) {
	l1 := mustLineDecl(t, "(1,2) (3,4)")
	l2 := mustLineDecl(t, "(0,1) (2,3)")
	l2.Nombre = "r2"
	req := Request{Target: l1, Aux: []Decl{l2}, Command: "/interseccion r1 r2"}
	steps, err := EvaluateRequest(req)
	if err != nil {
		t.Fatalf("interseccion: %v", err)
	}
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "coincidentes") {
		t.Errorf("debería detectar coincidentes:\n%s", all)
	}
}

func TestLineDistanceZeroAndExactFraction(t *testing.T) {
	line := mustLineDecl(t, "3x+4y-10=0")
	point := mustPointDecl(t, "t2", "(2,1)") // 6+4-10=0
	req := Request{Target: line, Aux: []Decl{point}, Command: "/distancia r1 t2"}
	steps, err := EvaluateRequest(req)
	if err != nil {
		t.Fatalf("distancia: %v", err)
	}
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "Distancia exacta: 0") {
		t.Errorf("distancia cero incorrecta:\n%s", all)
	}

	point = mustPointDecl(t, "t3", "(0,1)")
	req = Request{Target: line, Aux: []Decl{point}, Command: "/distancia r1 t3"}
	steps, err = EvaluateRequest(req)
	if err != nil {
		t.Fatalf("distancia: %v", err)
	}
	all = strings.Join(steps, "\n")
	if !strings.Contains(all, "Distancia exacta: 6/5") {
		t.Errorf("distancia fraccionaria incorrecta:\n%s", all)
	}
}

func TestLineIntersection(t *testing.T) {
	l1 := mustLineDecl(t, "(1,2) (3,4)") // y = x + 1
	l2 := mustLineDecl(t, "(0,0) -m 1")  // y = x
	l2.Nombre = "r2"

	req := Request{Target: l1, Aux: []Decl{l2}, Command: "/interseccion r1 r2"}
	steps, err := EvaluateRequest(req)
	if err != nil {
		t.Fatalf("interseccion: %v", err)
	}
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "paralelas") {
		t.Errorf("debería detectar paralelas:\n%s", all)
	}

	l2 = mustLineDecl(t, "(0,0) -m -1") // y = -x
	l2.Nombre = "r3"
	req = Request{Target: l1, Aux: []Decl{l2}, Command: "/interseccion r1 r3"}
	steps, err = EvaluateRequest(req)
	if err != nil {
		t.Fatalf("interseccion: %v", err)
	}
	all = strings.Join(steps, "\n")
	if !strings.Contains(all, "Intersección: (-1/2, 1/2)") {
		t.Errorf("intersección incorrecta:\n%s", all)
	}
}
