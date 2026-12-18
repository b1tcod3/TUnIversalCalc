package engine

import (
	"strings"
	"testing"
)

func TestPuntoMedio(t *testing.T) {
	d := mustPointDecl(t, "t1", "(-7,4) (5,-12)")
	steps, err := Evaluate(d, "/puntomedio", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Punto A: (-7, 4)",
		"Punto B: (5, -12)",
		"Coordenada x: (-7 + 5)/2 = -2/2 = -1",
		"Coordenada y: (4 + (-12))/2 = -8/2 = -4",
		"Punto medio: (-1, -4)",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestPuntoMedioFraccionesYDosObjetos(t *testing.T) {
	d := mustPointDecl(t, "t1", "(1/2,-3/4) (3/2,5/4)")
	steps, err := Evaluate(d, "/puntomedio", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Coordenada x: (1/2 + 3/2)/2 = 2/2 = 1",
		"Coordenada y: (-3/4 + 5/4)/2 = (1/2)/2 = 1/4",
		"Punto medio: (1, 1/4)",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}

	a := mustPointDecl(t, "t1", "(0,0)")
	b := mustPointDecl(t, "t2", "(0,5)")
	req := Request{Target: a, Aux: []Decl{b}, Command: "/puntomedio t1 t2"}
	steps, err = EvaluateRequest(req)
	if err != nil {
		t.Fatalf("EvaluateRequest: %v", err)
	}
	if !strings.Contains(strings.Join(steps, "\n"), "Punto medio: (0, 5/2)") {
		t.Errorf("punto medio con dos objetos incorrecto:\n%s", strings.Join(steps, "\n"))
	}
}

func TestMediatriz(t *testing.T) {
	d := mustPointDecl(t, "t1", "(-7,4) (5,-12)")
	steps, err := Evaluate(d, "/mediatriz", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Punto medio: M = (-1, -4)",
		"Pendiente de AB: m = -4/3",
		"Pendiente perpendicular: m = 3/4",
		"Pendiente-ordenada: y = 3/4*x - 13/4",
		"Forma general: 3*x - 4*y - 13 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestMediatrizVerticalYHorizontal(t *testing.T) {
	// Los dos puntos verticales comparten x, así que se declaran por separado.
	a := mustPointDecl(t, "t1", "(2,1)")
	b := mustPointDecl(t, "t2", "(2,5)")
	vertical := Request{Target: a, Aux: []Decl{b}, Command: "/mediatriz t1 t2"}
	steps, err := EvaluateRequest(vertical)
	if err != nil {
		t.Fatalf("Evaluate vertical: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Punto medio: M = (2, 3)",
		"Pendiente de AB: indefinida (recta vertical)",
		"Pendiente perpendicular: m = 0",
		"Pendiente-ordenada: y = 3",
		"Forma general: y - 3 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}

	horizontal := mustPointDecl(t, "t3", "(1,2) (5,2)")
	steps, err = Evaluate(horizontal, "/mediatriz", "x")
	if err != nil {
		t.Fatalf("Evaluate horizontal: %v", err)
	}
	all = strings.Join(steps, "\n")
	for _, want := range []string{
		"Punto medio: M = (3, 2)",
		"Pendiente de AB: m = 0",
		"Pendiente perpendicular: indefinida (recta vertical)",
		"Pendiente-ordenada: x = 3",
		"Forma general: x - 3 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestMediatrizPuntosIguales(t *testing.T) {
	a := mustPointDecl(t, "t1", "(1,2)")
	b := mustPointDecl(t, "t2", "(1,2)")
	req := Request{Target: a, Aux: []Decl{b}, Command: "/mediatriz t1 t2"}
	if _, err := EvaluateRequest(req); err == nil {
		t.Fatal("se esperaba un error para puntos iguales")
	}
}

func TestDistanciaPuntos(t *testing.T) {
	d := mustPointDecl(t, "t1", "(-7,4) (5,-12)")
	steps, err := Evaluate(d, "/distancia", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Punto A: (-7, 4)",
		"Punto B: (5, -12)",
		"Diferencias: Δx = 5 - (-7) = 12, Δy = -12 - 4 = -16",
		"Distancia al cuadrado: d^2 = 12^2 + (-16)^2 = 144 + 256 = 400",
		"Distancia exacta: 20",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
	if strings.Contains(all, "Aproximación:") {
		t.Errorf("no debe mostrar aproximación para una distancia exacta:\n%s", all)
	}
}

func TestDistanciaPuntosIrracionalYDosObjetos(t *testing.T) {
	a := mustPointDecl(t, "t1", "(0,0)")
	b := mustPointDecl(t, "t2", "(1,1)")
	req := Request{Target: a, Aux: []Decl{b}, Command: "/distancia t1 t2"}
	steps, err := EvaluateRequest(req)
	if err != nil {
		t.Fatalf("EvaluateRequest: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Distancia exacta: sqrt(2)",
		"Aproximación: 1.41421",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestDistanciaConservaRectaPuntoConDosPuntos(t *testing.T) {
	// t1 define una recta por dos puntos; con un punto auxiliar se conserva
	// la distancia punto-recta, no se interpreta como distancia entre puntos.
	line := mustPointDecl(t, "t1", "(0,0) (1,1)")
	point := mustPointDecl(t, "t2", "(1,0)")
	req := Request{Target: line, Aux: []Decl{point}, Command: "/distancia t1 t2"}
	steps, err := EvaluateRequest(req)
	if err != nil {
		t.Fatalf("EvaluateRequest: %v", err)
	}
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "Recta:") || !strings.Contains(all, "Distancia exacta: √(1/2)") {
		t.Errorf("la distancia punto-recta cambió:\n%s", all)
	}
}

func TestDistanciaPuntosErrores(t *testing.T) {
	cases := []struct {
		name string
		req  Request
	}{
		{
			name: "un solo punto sin auxiliar",
			req: Request{
				Target:  mustPointDecl(t, "t1", "(1,2)"),
				Command: "/distancia",
			},
		},
		{
			name: "tres puntos sin auxiliar",
			req: Request{
				Target:  mustPointDecl(t, "t1", "(1,2) (3,4) (5,6)"),
				Command: "/distancia",
			},
		},
		{
			name: "recta sin auxiliar",
			req: Request{
				Target:  mustLineDecl(t, "(1,2) (3,4)"),
				Command: "/distancia",
			},
		},
		{
			name: "objeto que no es puntos",
			req: Request{
				Target:  Decl{Nombre: "p1", Tipo: DeclExpresion, Raw: "x"},
				Command: "/distancia",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := EvaluateRequest(c.req); err == nil {
				t.Fatal("se esperaba un error")
			}
		})
	}
}
