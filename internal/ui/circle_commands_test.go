package ui

import (
	"strings"
	"testing"
)

func TestCircleCommandFlow(t *testing.T) {
	m := newFlowModel()

	m.declInput.SetValue("/puntos (-1,4) (3,-2)")
	m.handleEnter()
	if _, ok := m.objs["t1"]; !ok {
		t.Fatalf("no se declaró t1: %v", m.objs)
	}

	m.cmdInput.SetValue("/circunferencia t1")
	cmd := m.handleEnter()
	if cmd == nil {
		t.Fatal("circunferencia debe ejecutarse")
	}
	res := mustResultMsg(t, cmd)
	if res.Err != nil {
		t.Fatalf("circunferencia falló: %v", res.Err)
	}
	all := strings.Join(res.Steps, "\n")
	for _, want := range []string{
		"Centro: (-1, 4)",
		"Radio: r = sqrt(52) = 2*sqrt(13) ≈ 7.2111",
		"Forma estándar: (x + 1)^2 + (y - 4)^2 = 52",
		"Forma general: x^2 + y^2 + 2x - 8y - 35 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("falta %q en:\n%s", want, all)
		}
	}

	// Sin argumentos usa el último objeto declarado.
	m.cmdInput.SetValue("/circunferencia")
	cmd = m.handleEnter()
	if cmd == nil {
		t.Fatal("/circunferencia sin argumentos debe usar el último objeto")
	}
	res = mustResultMsg(t, cmd)
	if res.Err != nil {
		t.Fatalf("circunferencia sin argumentos falló: %v", res.Err)
	}

	// Dos objetos con un único punto permiten centros y puntos con la misma x.
	m.switchPanel()
	m.declInput.SetValue("/puntos (0,0)")
	m.handleEnter()
	m.switchPanel()
	m.declInput.SetValue("/puntos (0,5)")
	m.handleEnter()

	m.cmdInput.SetValue("/circunferencia t2 t3")
	cmd = m.handleEnter()
	if cmd == nil {
		t.Fatal("circunferencia t2 t3 debe ejecutarse")
	}
	res = mustResultMsg(t, cmd)
	if res.Err != nil {
		t.Fatalf("circunferencia t2 t3 falló: %v", res.Err)
	}
	all = strings.Join(res.Steps, "\n")
	for _, want := range []string{
		"Centro: (0, 0)",
		"Punto: (0, 5)",
		"Radio: r = 5",
		"Forma estándar: x^2 + y^2 = 25",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("falta %q en:\n%s", want, all)
		}
	}
}

func TestCircleCommandErrores(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/puntos (1,2)")
	m.handleEnter()
	m.cmdInput.SetValue("/circunferencia t1")
	if cmd := m.handleEnter(); cmd != nil {
		t.Fatal("circunferencia con un solo punto no debe ejecutarse")
	}
	if out := m.plainOutput(); !strings.Contains(out, "exactamente dos puntos") {
		t.Fatalf("error inesperado:\n%s", out)
	}

	m.cmdInput.SetValue("/circunferencia")
	if cmd := m.handleEnter(); cmd != nil {
		t.Fatal("circunferencia sin argumentos no debe ejecutarse con un solo punto")
	}
	if out := m.plainOutput(); !strings.Contains(out, "exactamente dos puntos") {
		t.Fatalf("error sin argumentos inesperado:\n%s", out)
	}
}
