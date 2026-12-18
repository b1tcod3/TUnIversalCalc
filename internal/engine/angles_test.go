package engine

import (
	"strings"
	"testing"
)

func mustAngleDecl(t *testing.T, raw string) Decl {
	t.Helper()
	d, err := ParseDecl("/expresion " + raw)
	if err != nil {
		t.Fatalf("ParseDecl /expresion %s: %v", raw, err)
	}
	d.Nombre = "p1"
	return d
}

func TestConvertirRadianes(t *testing.T) {
	cases := []struct {
		raw  string
		want []string
	}{
		{
			raw: "300",
			want: []string{
				"Operación: conversión de grados a radianes",
				"Fórmula: rad = grados × π / 180",
				"Simplificación: 300/180 = 5/3",
				"Resultado: 300° = 5*pi/3 rad",
				"Unicode: 300° = 5·π/3 rad",
			},
		},
		{
			raw: "-18",
			want: []string{
				"Simplificación: -18/180 = -1/10",
				"Resultado: -18° = -pi/10 rad",
				"Unicode: −18° = −π/10 rad",
			},
		},
		{
			raw: "0",
			want: []string{
				"Resultado: 0° = 0 rad",
			},
		},
	}
	for _, c := range cases {
		d := mustAngleDecl(t, c.raw)
		steps, err := Evaluate(d, "/convertir -radianes", "x")
		if err != nil {
			t.Fatalf("Evaluate %s: %v", c.raw, err)
		}
		all := strings.Join(steps, "\n")
		for _, want := range c.want {
			if !strings.Contains(all, want) {
				t.Errorf("%s: falta %q en:\n%s", c.raw, want, all)
			}
		}
	}
}

func TestConvertirGrados(t *testing.T) {
	cases := []struct {
		raw  string
		want []string
	}{
		{
			raw: "5pi/6",
			want: []string{
				"Operación: conversión de radianes a grados",
				"Ángulo: 5*pi/6 rad (radianes)",
				"Cancelación: π se cancela",
				"Simplificación: (5/6) × 180 = 150",
				"Resultado: 5*pi/6 rad = 150°",
				"Unicode: 5·π/6 rad = 150°",
			},
		},
		{
			raw: "-pi/10",
			want: []string{
				"Resultado: -pi/10 rad = -18°",
			},
		},
		{
			raw: "pi",
			want: []string{
				"Resultado: pi rad = 180°",
			},
		},
		{
			raw: "2pi",
			want: []string{
				"Resultado: 2*pi rad = 360°",
			},
		},
		{
			raw: "pi/2 + pi/3",
			want: []string{
				"Resultado: 5*pi/6 rad = 150°",
			},
		},
		{
			raw: "2",
			want: []string{
				"Multiplicación: 2 × 180 / π",
				"Resultado exacto: 2 rad = (360/pi)°",
				"Aproximación: 114.592°",
				"Unicode: 2 rad = (360/π)° ≈ 114.592°",
			},
		},
		{
			raw: "1/2",
			want: []string{
				"Resultado exacto: 1/2 rad = (90/pi)°",
				"Aproximación: 28.6479°",
			},
		},
	}
	for _, c := range cases {
		d := mustAngleDecl(t, c.raw)
		steps, err := Evaluate(d, "/convertir -grados", "x")
		if err != nil {
			t.Fatalf("Evaluate %s: %v", c.raw, err)
		}
		all := strings.Join(steps, "\n")
		for _, want := range c.want {
			if !strings.Contains(all, want) {
				t.Errorf("%s: falta %q en:\n%s", c.raw, want, all)
			}
		}
	}
}

func TestConvertirBanderasYDeclaracion(t *testing.T) {
	d := mustAngleDecl(t, "300")
	steps, err := Evaluate(d, "/convertir p1 --radianes", "x")
	if err != nil {
		t.Fatalf("Evaluate flag larga: %v", err)
	}
	if !strings.Contains(strings.Join(steps, "\n"), "Resultado: 300° = 5*pi/3 rad") {
		t.Fatalf("bandera larga incorrecta:\n%s", strings.Join(steps, "\n"))
	}

	fn := Decl{Nombre: "f1", Tipo: DeclFuncion, Raw: "5pi/6"}
	steps, err = Evaluate(fn, "/convertir -grados", "x")
	if err != nil {
		t.Fatalf("Evaluate función: %v", err)
	}
	if !strings.Contains(strings.Join(steps, "\n"), "Resultado: 5*pi/6 rad = 150°") {
		t.Fatalf("conversión de función incorrecta:\n%s", strings.Join(steps, "\n"))
	}
}

func TestConvertirErrores(t *testing.T) {
	cases := []struct {
		name string
		decl Decl
		op   string
	}{
		{"sin bandera", mustAngleDecl(t, "300"), "/convertir"},
		{"dos banderas", mustAngleDecl(t, "300"), "/convertir -radianes -grados"},
		{"bandera desconocida", mustAngleDecl(t, "300"), "/convertir -foo"},
		{"pi en grados", mustAngleDecl(t, "pi"), "/convertir -radianes"},
		{"variable", mustAngleDecl(t, "x"), "/convertir -grados"},
		{"potencia de pi", mustAngleDecl(t, "pi^2"), "/convertir -grados"},
		{"división por pi", mustAngleDecl(t, "1/pi"), "/convertir -grados"},
		{"expresión mixta", mustAngleDecl(t, "1 + pi/2"), "/convertir -grados"},
		{"declaración no expresión", Decl{Nombre: "t1", Tipo: DeclPuntos}, "/convertir -radianes"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := Evaluate(c.decl, c.op, "x"); err == nil {
				t.Fatal("se esperaba un error")
			}
		})
	}
}
