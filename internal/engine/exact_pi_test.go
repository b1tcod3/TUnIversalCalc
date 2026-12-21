package engine

import (
	"strings"
	"testing"
)

func TestEvalPiPolyFormato(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "constante", raw: "2+pi/3", want: "pi/3 + 2"},
		{name: "potencia de pi", raw: "pi^2/6", want: "pi^2/6"},
		{name: "binomio al cuadrado", raw: "(1+pi)^2", want: "pi^2 + 2*pi + 1"},
		{name: "potencia racional", raw: "2^3", want: "8"},
		{name: "suma de multiplos", raw: "pi/2 + pi/3", want: "5*pi/6"},
		{name: "cancelacion", raw: "2*pi/2", want: "pi"},
		{name: "producto por cero", raw: "0*pi", want: "0"},
		{name: "resta exacta", raw: "pi-pi", want: "0"},
		{name: "negativo", raw: "-pi/10", want: "-pi/10"},
		{name: "varios terminos", raw: "3*pi^2/2 - pi/4 + 5", want: "3*pi^2/2 - pi/4 + 5"},
		{name: "potencia cero", raw: "pi^0", want: "1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, err := ParseExpr(c.raw)
			if err != nil {
				t.Fatalf("ParseExpr %s: %v", c.raw, err)
			}
			p, err := evalPiPoly(e)
			if err != nil {
				t.Fatalf("evalPiPoly %s: %v", c.raw, err)
			}
			if got := p.format(); got != c.want {
				t.Fatalf("format(%s) = %q, se esperaba %q", c.raw, got, c.want)
			}
		})
	}
}

func TestEvalPiPolyErrores(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "variable", raw: "x", want: "solo se admiten"},
		{name: "raiz", raw: "sqrt(2)", want: "solo se admiten"},
		{name: "division por pi", raw: "1/pi", want: "dividir"},
		{name: "division por cero", raw: "1/0", want: "división por cero"},
		{name: "exponente negativo", raw: "pi^-1", want: "entero no negativo"},
		{name: "exponente fraccionario", raw: "2^(1/2)", want: "entero no negativo"},
		{name: "exponente excesivo", raw: "pi^1001", want: "demasiado grande"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, err := ParseExpr(c.raw)
			if err != nil {
				t.Fatalf("ParseExpr %s: %v", c.raw, err)
			}
			if _, err := evalPiPoly(e); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("evalPiPoly %s: error %v, se esperaba %q", c.raw, err, c.want)
			}
		})
	}
}

func TestPiPolySign(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want int
	}{
		{name: "pi mayor que tres", raw: "pi - 3", want: 1},
		{name: "tres menor que pi", raw: "3 - pi", want: -1},
		{name: "cero exacto", raw: "pi - pi", want: 0},
		{name: "pi cuadrado mayor que nueve", raw: "pi^2 - 9", want: 1},
		{name: "pi cuadrado menor que diez", raw: "pi^2 - 10", want: -1},
		{name: "veintidos septimos mayor que pi", raw: "22/7 - pi", want: 1},
		{name: "fraccion de mil ochocientos", raw: "355/113 - pi", want: 1},
		{name: "decimal de float menor que pi", raw: "3.141592653589793 - pi", want: -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, err := ParseExpr(c.raw)
			if err != nil {
				t.Fatalf("ParseExpr %s: %v", c.raw, err)
			}
			p, err := evalPiPoly(e)
			if err != nil {
				t.Fatalf("evalPiPoly %s: %v", c.raw, err)
			}
			got, err := piPolySign(p)
			if err != nil {
				t.Fatalf("piPolySign %s: %v", c.raw, err)
			}
			if got != c.want {
				t.Fatalf("sign(%s) = %d, se esperaba %d", c.raw, got, c.want)
			}
		})
	}
}
