package engine

import (
	"strings"
	"testing"
)

func mustTrigDecl(t *testing.T, raw string) Decl {
	t.Helper()
	d, err := ParseDecl("/expresion " + raw)
	if err != nil {
		t.Fatalf("ParseDecl /expresion %s: %v", raw, err)
	}
	d.Nombre = "p1"
	return d
}

func TestTrigValoresExactos(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		command string
		want    []string
		notWant []string
	}{
		{
			name:    "tan de pi tercios",
			raw:     "tan(pi/3)",
			command: "/trig",
			want: []string{
				"Operación: valor exacto trigonométrico",
				"Función: tan",
				"Ángulo: θ = pi/3 rad = 60°",
				"Cuadrante: I (todas las funciones son positivas)",
				"Ángulo de referencia: 60° = pi/3 rad",
				"Valor de referencia: sin(60°) = sqrt(3)/2, cos(60°) = 1/2",
				"Cociente: tan(60°) = sin(60°)/cos(60°) = (sqrt(3)/2)/(1/2) = sqrt(3)",
				"Signo en el cuadrante I: positivo",
				"Resultado: tan(pi/3) = sqrt(3)",
				"Unicode: tan(π/3) = √3",
			},
		},
		{
			name:    "sin de siete pi sextos",
			raw:     "sin(7pi/6)",
			command: "/trig",
			want: []string{
				"Función: sin",
				"Ángulo: θ = 7*pi/6 rad = 210°",
				"Cuadrante: III (tangente y cotangente positivos)",
				"Ángulo de referencia: 210° - 180° = 30° = pi/6 rad",
				"Valor de referencia: sin(30°) = 1/2",
				"Signo en el cuadrante III: negativo",
				"Resultado: sin(7*pi/6) = -1/2",
				"Unicode: sin(7·π/6) = −1/2",
			},
		},
		{
			name:    "sec de cinco pi tercios",
			raw:     "sec(5pi/3)",
			command: "/trig",
			want: []string{
				"Función: sec",
				"Ángulo: θ = 5*pi/3 rad = 300°",
				"Cuadrante: IV (coseno y secante positivos)",
				"Ángulo de referencia: 360° - 300° = 60° = pi/3 rad",
				"Valor de referencia: cos(60°) = 1/2",
				"Recíproco: sec(60°) = 1 / (1/2) = 2",
				"Signo en el cuadrante IV: positivo",
				"Resultado: sec(5*pi/3) = 2",
				"Unicode: sec(5·π/3) = 2",
			},
		},
		{
			name:    "cos de tres pi cuartos",
			raw:     "cos(3pi/4)",
			command: "/trig",
			want: []string{
				"Cuadrante: II (seno y cosecante positivos)",
				"Ángulo de referencia: 180° - 135° = 45° = pi/4 rad",
				"Valor de referencia: cos(45°) = sqrt(2)/2",
				"Signo en el cuadrante II: negativo",
				"Resultado: cos(3*pi/4) = -sqrt(2)/2",
				"Unicode: cos(3·π/4) = −√2/2",
			},
		},
		{
			name:    "tan de pi sextos",
			raw:     "tan(pi/6)",
			command: "/trig",
			want: []string{
				"Resultado: tan(pi/6) = sqrt(3)/3",
				"Unicode: tan(π/6) = √3/3",
			},
		},
		{
			name:    "cot de pi cuartos",
			raw:     "cot(pi/4)",
			command: "/trig",
			want: []string{
				"Valor de referencia: sin(45°) = sqrt(2)/2, cos(45°) = sqrt(2)/2",
				"Cociente: cot(45°) = cos(45°)/sin(45°) = (sqrt(2)/2)/(sqrt(2)/2) = 1",
				"Resultado: cot(pi/4) = 1",
			},
		},
		{
			name:    "csc de pi sextos",
			raw:     "csc(pi/6)",
			command: "/trig",
			want: []string{
				"Recíproco: csc(30°) = 1 / (1/2) = 2",
				"Resultado: csc(pi/6) = 2",
			},
		},
		{
			name:    "sin de pi",
			raw:     "sin(pi)",
			command: "/trig",
			want: []string{
				"Ángulo cuadrantal: 180° (eje x negativo)",
				"Ángulo de referencia: 0° = 0 rad",
				"Valor de referencia: sin(0°) = 0",
				"Resultado: sin(pi) = 0",
				"Unicode: sin(π) = 0",
			},
			notWant: []string{"Signo en"},
		},
		{
			name:    "cos de pi",
			raw:     "cos(pi)",
			command: "/trig",
			want: []string{
				"Signo en el eje: negativo",
				"Resultado: cos(pi) = -1",
				"Unicode: cos(π) = −1",
			},
		},
		{
			name:    "tan de pi",
			raw:     "tan(pi)",
			command: "/trig",
			want: []string{
				"Cociente: tan(0°) = sin(0°)/cos(0°) = 0/1 = 0",
				"Resultado: tan(pi) = 0",
			},
			notWant: []string{"Signo en"},
		},
		{
			name:    "sec de pi",
			raw:     "sec(pi)",
			command: "/trig",
			want: []string{
				"Signo en el eje: negativo",
				"Resultado: sec(pi) = -1",
			},
		},
		{
			name:    "sin de pi medios",
			raw:     "sin(pi/2)",
			command: "/trig",
			want: []string{
				"Ángulo cuadrantal: 90° (eje y positivo)",
				"Signo en el eje: positivo",
				"Resultado: sin(pi/2) = 1",
			},
		},
		{
			name:    "cos de pi medios",
			raw:     "cos(pi/2)",
			command: "/trig",
			want: []string{
				"Resultado: cos(pi/2) = 0",
			},
			notWant: []string{"Signo en"},
		},
		{
			name:    "cot de pi medios",
			raw:     "cot(pi/2)",
			command: "/trig",
			want: []string{
				"Cociente: cot(90°) = cos(90°)/sin(90°) = 0/1 = 0",
				"Resultado: cot(pi/2) = 0",
			},
			notWant: []string{"Signo en"},
		},
		{
			name:    "csc de tres pi medios",
			raw:     "csc(3pi/2)",
			command: "/trig",
			want: []string{
				"Signo en el eje: negativo",
				"Resultado: csc(3*pi/2) = -1",
				"Unicode: csc(3·π/2) = −1",
			},
		},
		{
			name:    "angulo negativo con coterminal",
			raw:     "sin(-pi/6)",
			command: "/trig",
			want: []string{
				"Ángulo: θ = -pi/6 rad = -30°",
				"Ángulo coterminal: 330° = 11*pi/6 rad",
				"Cuadrante: IV (coseno y secante positivos)",
				"Ángulo de referencia: 360° - 330° = 30° = pi/6 rad",
				"Resultado: sin(-pi/6) = -1/2",
				"Unicode: sin(−π/6) = −1/2",
			},
		},
		{
			name:    "angulo mayor que dos pi",
			raw:     "cos(13pi/6)",
			command: "/trig",
			want: []string{
				"Ángulo: θ = 13*pi/6 rad = 390°",
				"Ángulo coterminal: 30° = pi/6 rad",
				"Resultado: cos(13*pi/6) = sqrt(3)/2",
			},
		},
		{
			name:    "grados",
			raw:     "tan(60)",
			command: "/trig -grados",
			want: []string{
				"Ángulo: θ = 60° (grados) = pi/3 rad",
				"Resultado: tan(60°) = sqrt(3)",
				"Unicode: tan(60°) = √3",
			},
		},
		{
			name:    "grados con angulo negativo",
			raw:     "sin(210)",
			command: "/trig --grados",
			want: []string{
				"Ángulo: θ = 210° (grados) = 7*pi/6 rad",
				"Resultado: sin(210°) = -1/2",
			},
		},
		{
			name:    "alias sen",
			raw:     "sen(7pi/6)",
			command: "/trig",
			want: []string{
				"Función: sin",
				"Resultado: sin(7*pi/6) = -1/2",
			},
		},
		{
			name:    "bandera larga radianes y objeto",
			raw:     "tan(pi/3)",
			command: "/trig p1 --radianes",
			want: []string{
				"Resultado: tan(pi/3) = sqrt(3)",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := mustTrigDecl(t, c.raw)
			steps, err := Evaluate(d, c.command, "x")
			if err != nil {
				t.Fatalf("Evaluate %s: %v", c.raw, err)
			}
			all := strings.Join(steps, "\n")
			for _, want := range c.want {
				if !strings.Contains(all, want) {
					t.Errorf("falta %q en:\n%s", want, all)
				}
			}
			for _, notWant := range c.notWant {
				if strings.Contains(all, notWant) {
					t.Errorf("no se esperaba %q en:\n%s", notWant, all)
				}
			}
		})
	}
}

func TestTrigFuncion(t *testing.T) {
	fn := Decl{Nombre: "f1", Tipo: DeclFuncion, Raw: "tan(pi/3)"}
	steps, err := Evaluate(fn, "/trig", "x")
	if err != nil {
		t.Fatalf("Evaluate función: %v", err)
	}
	if !strings.Contains(strings.Join(steps, "\n"), "Resultado: tan(pi/3) = sqrt(3)") {
		t.Fatalf("resultado incorrecto:\n%s", strings.Join(steps, "\n"))
	}
}

func TestTrigErrores(t *testing.T) {
	cases := []struct {
		name    string
		decl    Decl
		command string
		want    string
	}{
		{
			name:    "angulo de quince grados",
			decl:    mustTrigDecl(t, "sin(pi/12)"),
			command: "/trig",
			want:    "ángulo no soportado",
		},
		{
			name:    "angulo de veintidos grados y medio",
			decl:    mustTrigDecl(t, "sin(pi/8)"),
			command: "/trig",
			want:    "ángulo no soportado",
		},
		{
			name:    "angulo racional sin pi",
			decl:    mustTrigDecl(t, "sin(2)"),
			command: "/trig",
			want:    "múltiplo racional de pi",
		},
		{
			name:    "potencia de pi",
			decl:    mustTrigDecl(t, "sin(pi^2)"),
			command: "/trig",
			want:    "múltiplo racional de pi",
		},
		{
			name:    "variable en angulo sin datos",
			decl:    mustTrigDecl(t, "sin(x)"),
			command: "/trig",
			want:    "falta el dato para x",
		},
		{
			name:    "expresion mixta en angulo",
			decl:    mustTrigDecl(t, "sin(1+pi/6)"),
			command: "/trig",
			want:    "múltiplo racional de pi",
		},
		{
			name:    "pi con bandera grados",
			decl:    mustTrigDecl(t, "tan(pi/3)"),
			command: "/trig -grados",
			want:    "sin pi",
		},
		{
			name:    "tangente no definida",
			decl:    mustTrigDecl(t, "tan(pi/2)"),
			command: "/trig",
			want:    "tan(pi/2) no está definida",
		},
		{
			name:    "secante no definida",
			decl:    mustTrigDecl(t, "sec(pi/2)"),
			command: "/trig",
			want:    "sec(pi/2) no está definida",
		},
		{
			name:    "cosecante no definida",
			decl:    mustTrigDecl(t, "csc(pi)"),
			command: "/trig",
			want:    "csc(pi) no está definida",
		},
		{
			name:    "cotangente no definida en cero",
			decl:    mustTrigDecl(t, "cot(0)"),
			command: "/trig",
			want:    "cot(0) no está definida",
		},
		{
			name:    "tangente no definida en tres pi medios",
			decl:    mustTrigDecl(t, "tan(3pi/2)"),
			command: "/trig",
			want:    "tan(3*pi/2) no está definida",
		},
		{
			name:    "expresion sin trig",
			decl:    mustTrigDecl(t, "2+2"),
			command: "/trig",
			want:    "llamada trigonométrica",
		},
		{
			name:    "funcion no trigonometrica",
			decl:    mustTrigDecl(t, "sqrt(3)"),
			command: "/trig",
			want:    "solo admite sin, cos, tan, sec, csc o cot",
		},
		{
			name:    "bandera desconocida",
			decl:    mustTrigDecl(t, "tan(pi/3)"),
			command: "/trig -foo",
			want:    "bandera no reconocida",
		},
		{
			name:    "unidades en conflicto",
			decl:    mustTrigDecl(t, "tan(pi/3)"),
			command: "/trig -grados -radianes",
			want:    "una sola unidad",
		},
		{
			name:    "declaracion no expresion",
			decl:    Decl{Nombre: "t1", Tipo: DeclPuntos},
			command: "/trig",
			want:    "expresión",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Evaluate(c.decl, c.command, "x")
			if err == nil {
				t.Fatal("se esperaba un error")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q no contiene %q", err, c.want)
			}
		})
	}
}
