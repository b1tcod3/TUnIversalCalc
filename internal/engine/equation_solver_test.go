package engine

import (
	"strings"
	"testing"
)

func resolverDecl(raw string) Decl {
	return Decl{Nombre: "e1", Tipo: DeclEcuacion, Raw: raw}
}

func resolverAll(t *testing.T, raw, variable string) []string {
	t.Helper()
	steps, err := Resolver(resolverDecl(raw), variable)
	if err != nil {
		t.Fatalf("Resolver(%q): %v", raw, err)
	}
	return steps
}

func TestResolverLineal(t *testing.T) {
	steps := resolverAll(t, "x+5=14-(1/2)x", "")
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "x = 6") {
		t.Fatalf("solución x=6 ausente:\n%s", all)
	}
}

func TestResolverCuadraticas(t *testing.T) {
	steps := resolverAll(t, "x^2-x-12=0", "")
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "x = 4") || !strings.Contains(all, "x = -3") {
		t.Fatalf("raíces 4 y -3 ausentes:\n%s", all)
	}

	steps = resolverAll(t, "2x^2+4x+1=0", "")
	all = strings.Join(steps, "\n")
	if !strings.Contains(all, "x = -1 + sqrt(2)/2") ||
		!strings.Contains(all, "x = -1 - sqrt(2)/2") {
		t.Fatalf("raíces con radicales ausentes:\n%s", all)
	}
}

func TestResolverBicuadrada(t *testing.T) {
	steps := resolverAll(t, "x^4-3x^2+2=0", "")
	all := strings.Join(steps, "\n")
	for _, want := range []string{"x = -sqrt(2)", "x = -1", "x = 1", "x = sqrt(2)"} {
		if !strings.Contains(all, want) {
			t.Fatalf("falta %q:\n%s", want, all)
		}
	}
}

func TestResolverRacional(t *testing.T) {
	steps := resolverAll(t, "(2x)/(2x+1)=(2x-1)/x", "")
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "x = sqrt(2)/2") || !strings.Contains(all, "x = -sqrt(2)/2") {
		t.Fatalf("raíces racionales ausentes:\n%s", all)
	}
}

func TestResolverValorAbsoluto(t *testing.T) {
	for _, raw := range []string{"3|x-4|=10", "3abs(x-4)=10"} {
		steps := resolverAll(t, raw, "")
		all := strings.Join(steps, "\n")
		if !strings.Contains(all, "x = 22/3") || !strings.Contains(all, "x = 2/3") {
			t.Fatalf("soluciones de %q ausentes:\n%s", raw, all)
		}
	}
}

func TestResolverRadicalComun(t *testing.T) {
	steps := resolverAll(t, "2x(4-x)^(-1/2)-3sqrt(4-x)=0", "")
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "x = 12/5") {
		t.Fatalf("solución x=12/5 ausente:\n%s", all)
	}
	if !strings.Contains(all, "Dominio: 4 - x > 0") {
		t.Fatalf("dominio ausente:\n%s", all)
	}
}

func TestResolverFormula(t *testing.T) {
	steps := resolverAll(t, "8/h=5/x", "h")
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "h = 8*x/5") {
		t.Fatalf("despeje h ausente:\n%s", all)
	}
}

func TestEvaluateResolver(t *testing.T) {
	d := resolverDecl("x^4-3x^2+2=0")
	steps, err := Evaluate(d, "/resolver", "")
	if err != nil {
		t.Fatalf("Evaluate /resolver: %v", err)
	}
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "x = sqrt(2)") || !strings.Contains(all, "x = -1") {
		t.Fatalf("resultado incompleto:\n%s", all)
	}

	d = resolverDecl("8/h=5/x")
	steps, err = Evaluate(d, "/resolver h", "h")
	if err != nil {
		t.Fatalf("Evaluate /resolver h: %v", err)
	}
	if !strings.Contains(strings.Join(steps, "\n"), "h = 8*x/5") {
		t.Fatalf("despeje ausente: %v", steps)
	}

	if _, err := Evaluate(Decl{Nombre: "p1", Tipo: DeclExpresion, Raw: "x^2"}, "/resolver", ""); err == nil {
		t.Fatal("resolver debe exigir una ecuación")
	}
}

func TestResolverVariablesMultiplesSinObjetivo(t *testing.T) {
	if _, err := Resolver(resolverDecl("8/h=5/x"), ""); err == nil ||
		!strings.Contains(err.Error(), "varias variables") {
		t.Fatalf("se esperaba error por variable no indicada: %v", err)
	}
}

func TestResolverSinSolucionesReales(t *testing.T) {
	steps := resolverAll(t, "x^2+1=0", "")
	if !strings.Contains(strings.Join(steps, " "), "no hay soluciones reales") {
		t.Fatalf("falta el aviso de discriminante negativo: %v", steps)
	}
	steps = resolverAll(t, "|x|=-1", "")
	if !strings.Contains(strings.Join(steps, " "), "no puede ser negativo") {
		t.Fatalf("falta el aviso de valor absoluto negativo: %v", steps)
	}
}

func TestResolverIdentidadYContradiccion(t *testing.T) {
	steps := resolverAll(t, "x-x=0", "")
	if !strings.Contains(strings.Join(steps, " "), "Identidad") {
		t.Fatalf("falta identidad: %v", steps)
	}
	steps = resolverAll(t, "x-x+2=0", "")
	if !strings.Contains(strings.Join(steps, " "), "Sin solución") {
		t.Fatalf("falta contradicción: %v", steps)
	}
}

func TestResolverRacionalDescartaExtrana(t *testing.T) {
	steps := resolverAll(t, "(x^2-1)/(x-1)=0", "")
	all := strings.Join(steps, "\n")
	if !strings.Contains(all, "x = -1") {
		t.Fatalf("falta la solución válida x=-1:\n%s", all)
	}
	if strings.Contains(all, "x = 1\n") || strings.HasSuffix(all, "x = 1") {
		t.Fatalf("x=1 debe descartarse por anular el denominador:\n%s", all)
	}
}
