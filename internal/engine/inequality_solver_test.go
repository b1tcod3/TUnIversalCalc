package engine

import (
	"strings"
	"testing"
)

func inequalityDecl(raw string) Decl {
	return Decl{Nombre: "i1", Tipo: DeclInecuacion, Raw: raw}
}

func TestResolverInecuaciones(t *testing.T) {
	cases := []struct{ in, want string }{
		{"x(x-1)(x+2)>0", "(-2, 0) ∪ (1, ∞)"},
		{"-4 < 5-3x <= 14", "[-3, 3)"},
		{"x^2 < 2x+8", "(-2, 4)"},
		{"|x-4| < 3", "(1, 7)"},
		{"(2x-5)/(x+1) <= 1", "(-1, 6]"},
		{"x^2 <= 0", "{0}"},
		{"x^2 > 0", "(-∞, 0) ∪ (0, ∞)"},
		{"x^2 >= 0", "(-∞, ∞)"},
		{"|x-4| <= 3", "[1, 7]"},
		{"|x-4| > 3", "(-∞, 1) ∪ (7, ∞)"},
		{"x^2+1 < 0", "∅"},
		{"x^2+1 > 0", "(-∞, ∞)"},
	}
	for _, c := range cases {
		steps, err := Resolver(inequalityDecl(c.in), "")
		if err != nil {
			t.Fatalf("Resolver(%q): %v", c.in, err)
		}
		all := strings.Join(steps, "\n")
		if !strings.Contains(all, "Solución: "+c.want) {
			t.Errorf("Resolver(%q) no contiene %q:\n%s", c.in, c.want, all)
		}
	}
}

func TestResolverInecuacionPasos(t *testing.T) {
	steps, err := Resolver(inequalityDecl("(2x-5)/(x+1) <= 1"), "")
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(steps, "\n")
	for _, frag := range []string{
		"Inecuación racional",
		"Numerador: x - 6",
		"Denominador: x + 1",
		"Excluidos por el denominador: -1",
		"Solución: (-1, 6]",
	} {
		if !strings.Contains(all, frag) {
			t.Errorf("falta %q:\n%s", frag, all)
		}
	}
}

func TestEvaluateResolverInecuacion(t *testing.T) {
	d := inequalityDecl("x^2 < 2x+8")
	steps, err := Evaluate(d, "/resolver", "")
	if err != nil {
		t.Fatalf("Evaluate /resolver: %v", err)
	}
	if !strings.Contains(strings.Join(steps, "\n"), "Solución: (-2, 4)") {
		t.Fatalf("resultado ausente: %v", steps)
	}

	d = inequalityDecl("-4 < 5-3x <= 14")
	steps, err = Evaluate(d, "/resolver", "x")
	if err != nil {
		t.Fatalf("Evaluate /resolver x: %v", err)
	}
	if !strings.Contains(strings.Join(steps, "\n"), "Solución: [-3, 3)") {
		t.Fatalf("resultado de cadena ausente: %v", steps)
	}
}

func TestResolverInecuacionVariableMultiple(t *testing.T) {
	d := inequalityDecl("x<y")
	if _, err := Resolver(d, ""); err == nil || !strings.Contains(err.Error(), "varias variables") {
		t.Fatalf("se esperaba error por variable: %v", err)
	}
}
