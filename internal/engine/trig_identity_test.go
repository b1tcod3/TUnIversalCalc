package engine

import (
	"strings"
	"testing"
)

func TestTrigIdentidadEjercicio(t *testing.T) {
	d := mustTrigDecl(t, "sin(x+y)")
	steps, err := Evaluate(d, "/trig -x sin=1/3 -y sec=5/4 -cuadrante I", "x")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	all := strings.Join(steps, "\n")
	for _, want := range []string{
		"Operación: identidad trigonométrica",
		"Expresión: sin(x + y)",
		"Dato x: sin(x) = 1/3, cuadrante I",
		"Dato y: sec(y) = 5/4, cuadrante I",
		"Ángulo x:",
		"  sin(x) = 1/3",
		"  cos^2(x) = 1 - (1/3)^2 = 8/9",
		"  cos(x) = +sqrt(8/9) = 2*sqrt(2)/3",
		"Ángulo y:",
		"  sec(y) = 5/4",
		"  cos(y) = 1 / (5/4) = 4/5",
		"  sin^2(y) = 1 - (4/5)^2 = 9/25",
		"  sin(y) = +sqrt(9/25) = 3/5",
		"Identidad: sin(x + y) = sin(x)*cos(y) + cos(x)*sin(y)",
		"Sustitución: (1/3)*(4/5) + (2*sqrt(2)/3)*(3/5)",
		"Productos: 4/15 + 2*sqrt(2)/5",
		"Resultado: sin(x + y) = (4 + 6*sqrt(2))/15",
		"Unicode: sin(x + y) = (4 + 6·√2)/15",
		"Aproximación: 0.832352",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
}

func TestTrigIdentidadOtrasFormas(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		command string
		want    []string
	}{
		{
			name:    "coseno de suma",
			raw:     "cos(x+y)",
			command: "/trig -x sin=1/3 -y sec=5/4 -cuadrante I",
			want: []string{
				"Expresión: cos(x + y)",
				"Identidad: cos(x + y) = cos(x)*cos(y) - sin(x)*sin(y)",
				"Resultado: cos(x + y) = (-3 + 8*sqrt(2))/15",
				"Unicode: cos(x + y) = (−3 + 8·√2)/15",
			},
		},
		{
			name:    "seno de resta",
			raw:     "sin(x-y)",
			command: "/trig -x cos=1/2 -y sin=3/5 -cuadrante I",
			want: []string{
				"Identidad: sin(x - y) = sin(x)*cos(y) - cos(x)*sin(y)",
				"Resultado: sin(x - y) = (-3 + 4*sqrt(3))/10",
			},
		},
		{
			name:    "angulo doble seno",
			raw:     "sin(2x)",
			command: "/trig -x sin=1/3 -cuadrante I",
			want: []string{
				"Identidad: sin(2*x) = 2*sin(x)*cos(x)",
				"Resultado: sin(2*x) = 4*sqrt(2)/9",
				"Unicode: sin(2·x) = 4·√2/9",
			},
		},
		{
			name:    "angulo doble coseno",
			raw:     "cos(2x)",
			command: "/trig -x cos=1/2 -cuadrante I",
			want: []string{
				"Identidad: cos(2*x) = cos(x)^2 - sin(x)^2",
				"Resultado: cos(2*x) = -1/2",
				"Unicode: cos(2·x) = −1/2",
			},
		},
		{
			name:    "cuadrantes por variable",
			raw:     "sin(x+y)",
			command: "/trig -x sin=1/3 -y sec=-5/4 -cuadrante x=I -cuadrante y=II",
			want: []string{
				"Dato x: sin(x) = 1/3, cuadrante I",
				"Dato y: sec(y) = -5/4, cuadrante II",
				"Resultado: sin(x + y) = (-4 + 6*sqrt(2))/15",
			},
		},
		{
			name:    "tangente conocida",
			raw:     "cos(x)",
			command: "/trig -x tan=3/4 -cuadrante I",
			want: []string{
				"  tan(x) = 3/4",
				"  1 + tan^2(x) = 1 + (3/4)^2 = 25/16",
				"  cos(x) = +1 / sqrt(25/16) = 4/5",
				"  sin(x) = tan(x)*cos(x) = 3/5",
				"Resultado: cos(x) = 4/5",
			},
		},
		{
			name:    "cosecante conocida",
			raw:     "sin(y)",
			command: "/trig -y csc=5/3 -cuadrante I",
			want: []string{
				"  csc(y) = 5/3",
				"  sin(y) = 1 / (5/3) = 3/5",
				"Resultado: sin(y) = 3/5",
			},
		},
		{
			name:    "cotangente conocida",
			raw:     "cos(x)",
			command: "/trig -x cot=4/3 -cuadrante I",
			want: []string{
				"  cot(x) = 4/3",
				"  tan(x) = 1 / (4/3) = 3/4",
				"Resultado: cos(x) = 4/5",
			},
		},
		{
			name:    "cuadrante tres negativo",
			raw:     "sin(x+y)",
			command: "/trig -x sin=-1/3 -y cos=-4/5 -cuadrante III",
			want: []string{
				"Dato x: sin(x) = -1/3, cuadrante III",
				"  cos(x) = -sqrt(8/9) = -2*sqrt(2)/3",
				"Dato y: cos(y) = -4/5, cuadrante III",
				"  sin(y) = -sqrt(9/25) = -3/5",
				"Resultado: sin(x + y) = (4 + 6*sqrt(2))/15",
			},
		},
		{
			name:    "alias sen y bandera cuadrante larga",
			raw:     "sen(x+y)",
			command: "/trig -x sin=1/3 -y sec=5/4 --cuadrante I",
			want: []string{
				"Expresión: sin(x + y)",
				"Resultado: sin(x + y) = (4 + 6*sqrt(2))/15",
			},
		},
		{
			name:    "objeto explicito entre banderas",
			raw:     "sin(x+y)",
			command: "/trig p1 -x sin=1/3 -y sec=5/4 -cuadrante I",
			want: []string{
				"Resultado: sin(x + y) = (4 + 6*sqrt(2))/15",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := mustTrigDecl(t, c.raw)
			steps, err := Evaluate(d, c.command, "x")
			if err != nil {
				t.Fatalf("Evaluate: %v", err)
			}
			all := strings.Join(steps, "\n")
			for _, want := range c.want {
				if !strings.Contains(all, want) {
					t.Errorf("falta %q en:\n%s", want, all)
				}
			}
		})
	}
}

func TestTrigIdentidadErrores(t *testing.T) {
	cases := []struct {
		name    string
		decl    Decl
		command string
		want    string
	}{
		{
			name:    "falta dato",
			decl:    mustTrigDecl(t, "sin(x+y)"),
			command: "/trig -x sin=1/3 -cuadrante I",
			want:    "falta el dato para y",
		},
		{
			name:    "falta cuadrante",
			decl:    mustTrigDecl(t, "sin(x+y)"),
			command: "/trig -x sin=1/3 -y sec=5/4",
			want:    "falta el cuadrante para x",
		},
		{
			name:    "signo incompatible",
			decl:    mustTrigDecl(t, "sin(x+y)"),
			command: "/trig -x sin=-1/3 -y sec=5/4 -cuadrante I",
			want:    "no coincide con el signo del cuadrante",
		},
		{
			name:    "valor fuera de rango",
			decl:    mustTrigDecl(t, "sin(x+y)"),
			command: "/trig -x sin=2 -y sec=5/4 -cuadrante I",
			want:    "fuera del intervalo",
		},
		{
			name:    "valor no monomial",
			decl:    mustTrigDecl(t, "sin(x)"),
			command: "/trig -x sin=(1+sqrt(2))/3 -cuadrante I",
			want:    "número o radical simple",
		},
		{
			name:    "dato de variable no usada",
			decl:    mustTrigDecl(t, "sin(x)"),
			command: "/trig -x sin=1/3 -z cos=4/5 -cuadrante I",
			want:    "no aparece en la expresión",
		},
		{
			name:    "cuadrante sin dato",
			decl:    mustTrigDecl(t, "sin(x)"),
			command: "/trig -x sin=1/3 -cuadrante z=I",
			want:    "no tiene un dato asociado",
		},
		{
			name:    "argumento no lineal",
			decl:    mustTrigDecl(t, "sin(x*y)"),
			command: "/trig -x sin=1/3 -y cos=4/5 -cuadrante I",
			want:    "suma, resta o múltiplo entero",
		},
		{
			name:    "argumento con potencia",
			decl:    mustTrigDecl(t, "sin(x^2)"),
			command: "/trig -x sin=1/3 -cuadrante I",
			want:    "sin potencias",
		},
		{
			name:    "argumento fraccionario",
			decl:    mustTrigDecl(t, "sin(x/2)"),
			command: "/trig -x sin=1/3 -cuadrante I",
			want:    "coeficientes de los ángulos deben ser enteros",
		},
		{
			name:    "funcion objetivo no soportada",
			decl:    mustTrigDecl(t, "tan(x+y)"),
			command: "/trig -x sin=1/3 -y cos=4/5 -cuadrante I",
			want:    "solo admiten sin o cos",
		},
		{
			name:    "forma no soportada",
			decl:    mustTrigDecl(t, "sin(x+2y)"),
			command: "/trig -x sin=1/3 -y cos=4/5 -cuadrante I",
			want:    "admiten sin/cos de x+y, x-y o 2x",
		},
		{
			name:    "grados con simbolico",
			decl:    mustTrigDecl(t, "sin(x+y)"),
			command: "/trig -grados -x sin=1/3 -y sec=5/4 -cuadrante I",
			want:    "solo se usa con ángulos constantes",
		},
		{
			name:    "datos con angulo constante",
			decl:    mustTrigDecl(t, "sin(pi/6)"),
			command: "/trig -x sin=1/3 -cuadrante I",
			want:    "solo se usan con ángulos simbólicos",
		},
		{
			name:    "dato duplicado",
			decl:    mustTrigDecl(t, "sin(x)"),
			command: "/trig -x sin=1/3 -x cos=4/5 -cuadrante I",
			want:    "dato duplicado",
		},
		{
			name:    "cuadrante invalido",
			decl:    mustTrigDecl(t, "sin(x)"),
			command: "/trig -x sin=1/3 -cuadrante V",
			want:    "cuadrante no válido",
		},
		{
			name:    "cuadrante global duplicado",
			decl:    mustTrigDecl(t, "sin(x)"),
			command: "/trig -x sin=1/3 -cuadrante I -cuadrante II",
			want:    "cuadrante global duplicado",
		},
		{
			name:    "dato sin valor",
			decl:    mustTrigDecl(t, "sin(x)"),
			command: "/trig -x sin= -cuadrante I",
			want:    "falta el valor en el dato -x",
		},
		{
			name:    "funcion conocida invalida",
			decl:    mustTrigDecl(t, "sin(x)"),
			command: "/trig -x sqrt=4 -cuadrante I",
			want:    "función conocida no válida",
		},
		{
			name:    "declaracion no expresion",
			decl:    Decl{Nombre: "t1", Tipo: DeclPuntos},
			command: "/trig -x sin=1/3 -cuadrante I",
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
