package ui

import (
	"strings"
	"testing"
)

func runGeometryCommand(t *testing.T, m *Model, command string) string {
	t.Helper()
	m.cmdInput.SetValue(command)
	cmd := m.handleEnter()
	if cmd == nil {
		t.Fatalf("%s no produjo comando", command)
	}
	res := mustResultMsg(t, cmd)
	if res.Err != nil {
		t.Fatalf("%s falló: %v", command, res.Err)
	}
	return strings.Join(res.Steps, "\n")
}

func TestPointGeometryCommandsFlow(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/puntos (-7,4) (5,-12)")
	m.handleEnter()

	all := runGeometryCommand(t, &m, "/puntomedio t1")
	for _, want := range []string{
		"Coordenada x: (-7 + 5)/2 = -2/2 = -1",
		"Coordenada y: (4 + (-12))/2 = -8/2 = -4",
		"Punto medio: (-1, -4)",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("puntomedio: falta %q en:\n%s", want, all)
		}
	}

	all = runGeometryCommand(t, &m, "/distancia t1")
	for _, want := range []string{
		"Distancia al cuadrado: d^2 = 12^2 + (-16)^2 = 144 + 256 = 400",
		"Distancia exacta: 20",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("distancia: falta %q en:\n%s", want, all)
		}
	}

	all = runGeometryCommand(t, &m, "/mediatriz t1")
	for _, want := range []string{
		"Punto medio: M = (-1, -4)",
		"Pendiente de AB: m = -4/3",
		"Pendiente perpendicular: m = 3/4",
		"Forma general: 3*x - 4*y - 13 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("mediatriz: falta %q en:\n%s", want, all)
		}
	}

	// El comportamiento anterior de /circunferencia (centro + punto) se conserva.
	all = runGeometryCommand(t, &m, "/circunferencia t1")
	if !strings.Contains(all, "Centro: (-7, 4)") {
		t.Fatalf("circunferencia centro+punto cambió:\n%s", all)
	}

	all = runGeometryCommand(t, &m, "/circunferencia -diametro t1")
	for _, want := range []string{
		"Centro (punto medio): (-1, -4)",
		"Diámetro: d = 20",
		"Radio: r = 10",
		"Forma estándar: (x + 1)^2 + (y + 4)^2 = 100",
		"Forma general: x^2 + y^2 + 2x + 8y - 83 = 0",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("circunferencia -diametro: falta %q en:\n%s", want, all)
		}
	}

	all = runGeometryCommand(t, &m, "/circunferencia t1 -diametro")
	if !strings.Contains(all, "Radio: r = 10") {
		t.Fatalf("circunferencia con bandera al final:\n%s", all)
	}

	all = runGeometryCommand(t, &m, "/circunferencia -diametro")
	if !strings.Contains(all, "Radio: r = 10") {
		t.Fatalf("circunferencia -diametro sin objeto debe usar el último:\n%s", all)
	}
}

func TestPointGeometryTwoObjectsAndSameX(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/puntos (0,0)")
	m.handleEnter()
	m.switchPanel()
	m.declInput.SetValue("/puntos (0,5)")
	m.handleEnter()

	all := runGeometryCommand(t, &m, "/puntomedio t1 t2")
	if !strings.Contains(all, "Punto medio: (0, 5/2)") {
		t.Fatalf("puntomedio t1 t2 incorrecto:\n%s", all)
	}

	all = runGeometryCommand(t, &m, "/distancia t1 t2")
	if !strings.Contains(all, "Distancia exacta: 5") {
		t.Fatalf("distancia t1 t2 incorrecta:\n%s", all)
	}

	all = runGeometryCommand(t, &m, "/mediatriz t1 t2")
	for _, want := range []string{
		"Punto medio: M = (0, 5/2)",
		"Pendiente de AB: indefinida (recta vertical)",
		"Pendiente perpendicular: m = 0",
		"Pendiente-ordenada: y = 5/2",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("mediatriz t1 t2: falta %q en:\n%s", want, all)
		}
	}

	all = runGeometryCommand(t, &m, "/circunferencia -diametro t1 t2")
	for _, want := range []string{
		"Centro (punto medio): (0, 5/2)",
		"Radio: r = 5/2",
		"Forma estándar: x^2 + (y - 5/2)^2 = 25/4",
		"Forma general: x^2 + y^2 - 5y = 0",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("circunferencia -diametro t1 t2: falta %q en:\n%s", want, all)
		}
	}

	// Sin -diametro, los mismos dos puntos siguen siendo centro y punto de paso.
	all = runGeometryCommand(t, &m, "/circunferencia t1 t2")
	if !strings.Contains(all, "Centro: (0, 0)") || !strings.Contains(all, "Radio: r = 5") {
		t.Fatalf("circunferencia centro+punto con dos objetos cambió:\n%s", all)
	}
}

func TestPointGeometryCommandErrors(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/puntos (1,2)")
	m.handleEnter()

	for _, command := range []string{"/puntomedio t1", "/mediatriz t1", "/distancia t1"} {
		m.cmdInput.SetValue(command)
		if cmd := m.handleEnter(); cmd != nil {
			t.Fatalf("%s no debe ejecutarse con un solo punto", command)
		}
	}

	m.cmdInput.SetValue("/circunferencia -bandera t1")
	if cmd := m.handleEnter(); cmd != nil {
		t.Fatal("circunferencia debe rechazar banderas desconocidas")
	}
	out := m.plainOutput()
	if !strings.Contains(out, "bandera no reconocida") {
		t.Fatalf("error de bandera no registrado:\n%s", out)
	}
}
