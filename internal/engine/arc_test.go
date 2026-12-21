package engine

import (
	"strings"
	"testing"
)

func TestArcoLongitud(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		command string
		want    []string
		notWant []string
	}{
		{
			name:    "30 grados y radio 12",
			raw:     "30",
			command: "/arco -grados -radio 12",
			want: []string{
				"Operación: longitud de arco",
				"Ángulo: θ = 30° (grados)",
				"Conversión: 30° × π/180° = pi/6 rad",
				"Radio: r = 12",
				"Fórmula: s = r·θ",
				"Sustitución: s = 12 · (pi/6)",
				"Resultado: s = 2*pi",
				"Aproximación: 6.28319",
				"Unicode: s = 2·π ≈ 6.28319",
			},
		},
		{
			name:    "pi sextos en radianes",
			raw:     "pi/6",
			command: "/arco -radio 12",
			want: []string{
				"Ángulo: θ = pi/6 rad",
				"Resultado: s = 2*pi",
				"Unicode: s = 2·π ≈ 6.28319",
			},
			notWant: []string{"Conversión:"},
		},
		{
			name:    "angulo racional en radianes",
			raw:     "2",
			command: "/arco -radio 3",
			want: []string{
				"Ángulo: θ = 2 rad",
				"Resultado: s = 6",
				"Unicode: s = 6",
			},
			notWant: []string{"Aproximación:"},
		},
		{
			name:    "radio con pi",
			raw:     "pi/6",
			command: "/arco -radio 2pi",
			want: []string{
				"Radio: r = 2*pi",
				"Resultado: s = pi^2/3",
				"Aproximación: 3.28987",
				"Unicode: s = π²/3 ≈ 3.28987",
			},
		},
		{
			name:    "suma de angulos",
			raw:     "pi/2 + pi/3",
			command: "/arco -radio 12",
			want: []string{
				"Ángulo: θ = 5*pi/6 rad",
				"Resultado: s = 10*pi",
				"Aproximación: 31.4159",
			},
		},
		{
			name:    "banderas largas y objeto explicito",
			raw:     "30",
			command: "/arco p1 --radio 12 --grados",
			want: []string{
				"Resultado: s = 2*pi",
			},
		},
		{
			name:    "angulo cero",
			raw:     "0",
			command: "/arco -grados -radio 12",
			want: []string{
				"Conversión: 0° × π/180° = 0 rad",
				"Resultado: s = 0",
				"Unicode: s = 0",
			},
			notWant: []string{"Aproximación:"},
		},
		{
			name:    "radio fraccionario y angulo pi",
			raw:     "pi",
			command: "/arco -radio 3/2",
			want: []string{
				"Radio: r = 3/2",
				"Sustitución: s = (3/2) · pi",
				"Resultado: s = 3*pi/2",
				"Aproximación: 4.71239",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := mustAngleDecl(t, c.raw)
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

func TestArcoFuncion(t *testing.T) {
	fn := Decl{Nombre: "f1", Tipo: DeclFuncion, Raw: "30"}
	steps, err := Evaluate(fn, "/arco -grados -radio 12", "x")
	if err != nil {
		t.Fatalf("Evaluate función: %v", err)
	}
	if !strings.Contains(strings.Join(steps, "\n"), "Resultado: s = 2*pi") {
		t.Fatalf("resultado incorrecto:\n%s", strings.Join(steps, "\n"))
	}
}

func TestArcoErrores(t *testing.T) {
	cases := []struct {
		name    string
		decl    Decl
		command string
		want    string
	}{
		{
			name:    "sin radio",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -grados",
			want:    "necesita un radio",
		},
		{
			name:    "radio sin valor",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -radio",
			want:    "falta el valor de -radio",
		},
		{
			name:    "radio seguido de bandera",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -radio -grados",
			want:    "falta el valor de -radio",
		},
		{
			name:    "radio duplicado",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -radio 12 -radio 3",
			want:    "un solo -radio",
		},
		{
			name:    "unidades en conflicto",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -radio 12 -grados -radianes",
			want:    "una sola unidad",
		},
		{
			name:    "bandera desconocida",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -radio 12 -foo",
			want:    "bandera no reconocida",
		},
		{
			name:    "pi en grados",
			decl:    mustAngleDecl(t, "pi"),
			command: "/arco -grados -radio 12",
			want:    "sin pi",
		},
		{
			name:    "variable en angulo",
			decl:    mustAngleDecl(t, "x"),
			command: "/arco -radio 12",
			want:    "solo se admiten",
		},
		{
			name:    "variable en radio",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -grados -radio x",
			want:    "solo se admiten",
		},
		{
			name:    "division por pi",
			decl:    mustAngleDecl(t, "1/pi"),
			command: "/arco -radio 12",
			want:    "dividir",
		},
		{
			name:    "division por cero en radio",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -grados -radio 1/0",
			want:    "división por cero",
		},
		{
			name:    "radio cero",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -grados -radio 0",
			want:    "radio debe ser positivo",
		},
		{
			name:    "radio negativo",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -grados -radio -1",
			want:    "radio debe ser positivo",
		},
		{
			name:    "radio negativo con pi",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -grados -radio 3-pi",
			want:    "radio debe ser positivo",
		},
		{
			name:    "angulo negativo en grados",
			decl:    mustAngleDecl(t, "-30"),
			command: "/arco -grados -radio 12",
			want:    "no negativo",
		},
		{
			name:    "angulo negativo en radianes",
			decl:    mustAngleDecl(t, "-pi/6"),
			command: "/arco -radio 12",
			want:    "no negativo",
		},
		{
			name:    "exponente negativo",
			decl:    mustAngleDecl(t, "30"),
			command: "/arco -grados -radio pi^-1",
			want:    "entero no negativo",
		},
		{
			name:    "declaracion no expresion",
			decl:    Decl{Nombre: "t1", Tipo: DeclPuntos},
			command: "/arco -radio 12",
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
