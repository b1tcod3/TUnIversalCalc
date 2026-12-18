package ui

import (
	"strings"
	"testing"
)

func runConvertCommand(t *testing.T, m *Model, command string) string {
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

func TestConvertirCommandFlow(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion 300")
	m.handleEnter()

	all := runConvertCommand(t, &m, "/convertir -radianes")
	for _, want := range []string{
		"Operación: conversión de grados a radianes",
		"Resultado: 300° = 5*pi/3 rad",
		"Unicode: 300° = 5·π/3 rad",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("convertir -radianes: falta %q en:\n%s", want, all)
		}
	}

	all = runConvertCommand(t, &m, "/convertir --radianes p1")
	if !strings.Contains(all, "Resultado: 300° = 5*pi/3 rad") {
		t.Fatalf("convertir --radianes p1 incorrecto:\n%s", all)
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion 5pi/6")
	m.handleEnter()

	all = runConvertCommand(t, &m, "/convertir -grados")
	for _, want := range []string{
		"Ángulo: 5*pi/6 rad (radianes)",
		"Resultado: 5*pi/6 rad = 150°",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("convertir -grados: falta %q en:\n%s", want, all)
		}
	}

	all = runConvertCommand(t, &m, "/convertir p2 -grados")
	if !strings.Contains(all, "Resultado: 5*pi/6 rad = 150°") {
		t.Fatalf("convertir p2 -grados incorrecto:\n%s", all)
	}

	all = runConvertCommand(t, &m, "/convertir -grados p2")
	if !strings.Contains(all, "Resultado: 5*pi/6 rad = 150°") {
		t.Fatalf("convertir -grados p2 incorrecto:\n%s", all)
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion 2")
	m.handleEnter()
	all = runConvertCommand(t, &m, "/convertir -grados")
	for _, want := range []string{
		"Resultado exacto: 2 rad = (360/pi)°",
		"Aproximación: 114.592°",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("convertir 2 rad: falta %q en:\n%s", want, all)
		}
	}
}

func TestConvertirCommandErrors(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion 300")
	m.handleEnter()

	cases := []struct {
		command string
		want    string
	}{
		{"/convertir", "necesita una bandera"},
		{"/convertir -radianes -grados", "una sola bandera"},
		{"/convertir -foo p1", "bandera no reconocida"},
		{"/convertir -radianes -grados p1", "una sola bandera"},
	}
	for _, c := range cases {
		m.cmdInput.SetValue(c.command)
		cmd := m.handleEnter()
		if cmd == nil {
			t.Fatalf("%s debe producir un resultado de error", c.command)
		}
		res := mustResultMsg(t, cmd)
		if res.Err == nil || !strings.Contains(res.Err.Error(), c.want) {
			t.Fatalf("%s: error inesperado: %v", c.command, res.Err)
		}
	}
}
