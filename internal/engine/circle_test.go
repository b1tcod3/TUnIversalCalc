package engine

import (
	"strings"
	"testing"
)

func TestCircunferenciaCentroYPunto(t *testing.T) {
	d := mustPointDecl(t, "t1", "(-1,4) (3,-2)")
	steps, err := Evaluate(d, "/circunferencia", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Centro: (-1, 4)",
		"Punto: (3, -2)",
		"Diferencias: Δx = 3 - (-1) = 4, Δy = -2 - 4 = -6",
		"Radio al cuadrado: r^2 = 4^2 + (-6)^2 = 16 + 36 = 52",
		"Radio: r = sqrt(52) = 2*sqrt(13) ≈ 7.2111",
		"Forma estándar: (x + 1)^2 + (y - 4)^2 = 52",
		"Forma general: x^2 + y^2 + 2x - 8y - 35 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestCircunferenciaDosObjetosConFracciones(t *testing.T) {
	center := mustPointDecl(t, "t1", "(1/2,-3/4)")
	through := mustPointDecl(t, "t2", "(1/2,1/4)")
	req := Request{
		Target:  center,
		Aux:     []Decl{through},
		Command: "/circunferencia t1 t2",
	}
	steps, err := EvaluateRequest(req)
	if err != nil {
		t.Fatalf("EvaluateRequest: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Centro: (1/2, -3/4)",
		"Punto: (1/2, 1/4)",
		"Radio: r = 1",
		"Forma estándar: (x - 1/2)^2 + (y + 3/4)^2 = 1",
		"Forma general: 16x^2 + 16y^2 - 16x + 24y - 3 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestCircunferenciaRadioIrracionalRacional(t *testing.T) {
	d := mustPointDecl(t, "t1", "(0,0) (1/2,3/2)")
	steps, err := Evaluate(d, "/circunferencia", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "Radio: r = sqrt(5/2) = sqrt(10)/2 ≈ 1.58114") {
		t.Fatalf("radio irracional incorrecto:\n%s", all)
	}
	if !strings.Contains(all, "Forma estándar: x^2 + y^2 = 5/2") {
		t.Fatalf("forma estándar incorrecta:\n%s", all)
	}
}

func TestCircunferenciaRadioEntero(t *testing.T) {
	d := mustPointDecl(t, "t1", "(0,0) (3,4)")
	steps, err := Evaluate(d, "/circunferencia", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Radio: r = 5",
		"Forma estándar: x^2 + y^2 = 25",
		"Forma general: x^2 + y^2 - 25 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestCircunferenciaDiametro(t *testing.T) {
	d := mustPointDecl(t, "t1", "(-7,4) (5,-12)")
	steps, err := Evaluate(d, "/circunferencia -diametro", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Extremos del diámetro:",
		"Punto A: (-7, 4)",
		"Punto B: (5, -12)",
		"Centro (punto medio): (-1, -4)",
		"Diferencias: Δx = 5 - (-7) = 12, Δy = -12 - 4 = -16",
		"Diámetro al cuadrado: d^2 = 12^2 + (-16)^2 = 144 + 256 = 400",
		"Diámetro: d = 20",
		"Radio: r = 10",
		"Forma estándar: (x + 1)^2 + (y + 4)^2 = 100",
		"Forma general: x^2 + y^2 + 2x + 8y - 83 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}

	// La bandera también se acepta después del objeto.
	steps, err = Evaluate(d, "/circunferencia t1 -diametro", "x")
	if err != nil {
		t.Fatalf("Evaluate bandera al final: %v", err)
	}
	if !strings.Contains(strings.Join(steps, "\n"), "Radio: r = 10") {
		t.Errorf("bandera al final incorrecta:\n%s", strings.Join(steps, "\n"))
	}
}

func TestCircunferenciaDiametroDosObjetosYFracciones(t *testing.T) {
	a := mustPointDecl(t, "t1", "(0,0)")
	b := mustPointDecl(t, "t2", "(0,5)")
	req := Request{Target: a, Aux: []Decl{b}, Command: "/circunferencia -diametro t1 t2"}
	steps, err := EvaluateRequest(req)
	if err != nil {
		t.Fatalf("EvaluateRequest: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Centro (punto medio): (0, 5/2)",
		"Diámetro: d = 5",
		"Radio: r = 5/2",
		"Forma estándar: x^2 + (y - 5/2)^2 = 25/4",
		"Forma general: x^2 + y^2 - 5y = 0",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestCircunferenciaErrores(t *testing.T) {
	cases := []struct {
		name string
		req  Request
	}{
		{
			name: "un solo punto",
			req: Request{
				Target:  mustPointDecl(t, "t1", "(1,2)"),
				Command: "/circunferencia",
			},
		},
		{
			name: "tres puntos",
			req: Request{
				Target:  mustPointDecl(t, "t1", "(1,2) (3,4) (5,6)"),
				Command: "/circunferencia",
			},
		},
		{
			name: "objeto que no es puntos",
			req: Request{
				Target:  Decl{Nombre: "p1", Tipo: DeclExpresion, Raw: "x"},
				Command: "/circunferencia",
			},
		},
		{
			name: "centro y punto iguales",
			req: Request{
				Target:  mustPointDecl(t, "t1", "(1,2)"),
				Aux:     []Decl{mustPointDecl(t, "t2", "(1,2)")},
				Command: "/circunferencia t1 t2",
			},
		},
		{
			name: "demasiados auxiliares",
			req: Request{
				Target:  mustPointDecl(t, "t1", "(1,2)"),
				Aux:     []Decl{mustPointDecl(t, "t2", "(2,3)"), mustPointDecl(t, "t3", "(3,4)")},
				Command: "/circunferencia t1 t2 t3",
			},
		},
		{
			name: "extremos del diámetro iguales",
			req: Request{
				Target:  mustPointDecl(t, "t1", "(1,2)"),
				Aux:     []Decl{mustPointDecl(t, "t2", "(1,2)")},
				Command: "/circunferencia -diametro t1 t2",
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
