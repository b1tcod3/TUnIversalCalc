package ui

import (
	"strings"
	"testing"
)

func runArcCommand(t *testing.T, m *Model, command string) string {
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

func TestArcoCommandFlow(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion 30")
	m.handleEnter()

	all := runArcCommand(t, &m, "/arco -grados -radio 12")
	for _, want := range []string{
		"Operación: longitud de arco",
		"Ángulo: θ = 30° (grados)",
		"Conversión: 30° × π/180° = pi/6 rad",
		"Radio: r = 12",
		"Resultado: s = 2*pi",
		"Unicode: s = 2·π ≈ 6.28319",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("arco -grados: falta %q en:\n%s", want, all)
		}
	}

	all = runArcCommand(t, &m, "/arco --radio 12 --grados p1")
	if !strings.Contains(all, "Resultado: s = 2*pi") {
		t.Fatalf("arco --radio --grados p1 incorrecto:\n%s", all)
	}

	all = runArcCommand(t, &m, "/arco p1 -radio 12 -grados")
	if !strings.Contains(all, "Resultado: s = 2*pi") {
		t.Fatalf("arco p1 -radio -grados incorrecto:\n%s", all)
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion pi/6")
	m.handleEnter()
	all = runArcCommand(t, &m, "/arco -radio 12")
	for _, want := range []string{
		"Ángulo: θ = pi/6 rad",
		"Resultado: s = 2*pi",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("arco en radianes: falta %q en:\n%s", want, all)
		}
	}
	if strings.Contains(all, "Conversión:") {
		t.Fatalf("arco en radianes no debe mostrar conversión:\n%s", all)
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion 2")
	m.handleEnter()
	all = runArcCommand(t, &m, "/arco -radio 3")
	for _, want := range []string{
		"Ángulo: θ = 2 rad",
		"Resultado: s = 6",
		"Unicode: s = 6",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("arco racional: falta %q en:\n%s", want, all)
		}
	}
}

func TestArcoCommandPreview(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion 30")
	m.handleEnter()

	m.cmdInput.SetValue("/arco -grados -radio 12")
	m.cmdInput.SetCursor(len([]rune("/arco -grados -radio 12")))
	if cmd := m.schedulePreview(); cmd == nil {
		t.Fatal("schedulePreview debe devolver un tick")
	}
	seq := m.preview.seq
	cmd := m.handlePreviewTick(previewTickMsg{Seq: seq})
	if cmd == nil {
		t.Fatal("el tick debe lanzar la evaluación")
	}
	msg, ok := cmd().(previewResultMsg)
	if !ok || msg.Err != nil {
		t.Fatalf("resultado de preview inesperado: %+v", msg)
	}
	m.applyPreviewResult(msg)
	if !strings.Contains(m.preview.text, "Unicode: s = 2·π ≈ 6.28319") {
		t.Fatalf("preview = %q", m.preview.text)
	}
}

func TestArcoCommandErrors(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion 30")
	m.handleEnter()

	resultCases := []struct {
		command string
		want    string
	}{
		{"/arco -grados", "necesita un radio"},
		{"/arco -radio 12 -grados -radianes p1", "una sola unidad"},
		{"/arco -radio 12 -radio 3 p1", "un solo -radio"},
		{"/arco -radio 0 p1", "radio debe ser positivo"},
	}
	for _, c := range resultCases {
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

	logCases := []struct {
		command string
		want    string
	}{
		{"/arco -radio", "falta el valor de -radio"},
		{"/arco -radio 12 -foo p1", "bandera no reconocida"},
		{"/arco -radio 12 p1 extra", "sobra el argumento"},
		{"/arco -radio 12 p9", "no declarado"},
	}
	for _, c := range logCases {
		m.cmdInput.SetValue(c.command)
		if cmd := m.handleEnter(); cmd != nil {
			t.Fatalf("%s no debe ejecutarse", c.command)
		}
		if out := m.plainOutput(); !strings.Contains(out, c.want) {
			t.Fatalf("%s: falta %q en la salida:\n%s", c.command, c.want, out)
		}
	}
}
