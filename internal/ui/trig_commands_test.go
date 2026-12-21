package ui

import (
	"strings"
	"testing"
)

func runTrigCommand(t *testing.T, m *Model, command string) string {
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

func TestTrigCommandFlow(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion tan(pi/3)")
	m.handleEnter()

	all := runTrigCommand(t, &m, "/trig")
	for _, want := range []string{
		"Operación: valor exacto trigonométrico",
		"Función: tan",
		"Ángulo: θ = pi/3 rad = 60°",
		"Resultado: tan(pi/3) = sqrt(3)",
		"Unicode: tan(π/3) = √3",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("/trig: falta %q en:\n%s", want, all)
		}
	}

	all = runTrigCommand(t, &m, "/trig p1")
	if !strings.Contains(all, "Resultado: tan(pi/3) = sqrt(3)") {
		t.Fatalf("/trig p1 incorrecto:\n%s", all)
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion sin(7pi/6)")
	m.handleEnter()
	all = runTrigCommand(t, &m, "/trig")
	for _, want := range []string{
		"Cuadrante: III (tangente y cotangente positivos)",
		"Resultado: sin(7*pi/6) = -1/2",
		"Unicode: sin(7·π/6) = −1/2",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("sin(7pi/6): falta %q en:\n%s", want, all)
		}
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion sec(5pi/3)")
	m.handleEnter()
	all = runTrigCommand(t, &m, "/trig")
	for _, want := range []string{
		"Recíproco: sec(60°) = 1 / (1/2) = 2",
		"Resultado: sec(5*pi/3) = 2",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("sec(5pi/3): falta %q en:\n%s", want, all)
		}
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion tan(60)")
	m.handleEnter()
	all = runTrigCommand(t, &m, "/trig -grados")
	if !strings.Contains(all, "Resultado: tan(60°) = sqrt(3)") {
		t.Fatalf("/trig -grados incorrecto:\n%s", all)
	}
	all = runTrigCommand(t, &m, "/trig p4 --grados")
	if !strings.Contains(all, "Resultado: tan(60°) = sqrt(3)") {
		t.Fatalf("/trig p4 --grados incorrecto:\n%s", all)
	}
	all = runTrigCommand(t, &m, "/trig --grados p4")
	if !strings.Contains(all, "Resultado: tan(60°) = sqrt(3)") {
		t.Fatalf("/trig --grados p4 incorrecto:\n%s", all)
	}
}

func TestTrigCommandPreview(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion tan(pi/3)")
	m.handleEnter()

	m.cmdInput.SetValue("/trig")
	m.cmdInput.SetCursor(len([]rune("/trig")))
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
	if !strings.Contains(m.preview.text, "Unicode: tan(π/3) = √3") {
		t.Fatalf("preview = %q", m.preview.text)
	}
}

func TestTrigCommandErrors(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion tan(pi/3)")
	m.handleEnter()

	resultCases := []struct {
		command string
		want    string
	}{
		{"/trig -foo", "bandera no reconocida"},
		{"/trig -grados -radianes", "una sola unidad"},
		{"/trig -grados", "sin pi"},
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

	m.cmdInput.SetValue("/trig p1 extra")
	if cmd := m.handleEnter(); cmd != nil {
		t.Fatal("/trig con argumentos de más no debe ejecutarse")
	}
	if out := m.plainOutput(); !strings.Contains(out, "opera sobre una expresión completa") {
		t.Fatalf("error de argumentos inesperado:\n%s", out)
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion sin(pi/12)")
	m.handleEnter()
	m.cmdInput.SetValue("/trig")
	cmd := m.handleEnter()
	if cmd == nil {
		t.Fatal("/trig con ángulo no soportado debe producir error")
	}
	res := mustResultMsg(t, cmd)
	if res.Err == nil || !strings.Contains(res.Err.Error(), "ángulo no soportado") {
		t.Fatalf("error de ángulo inesperado: %v", res.Err)
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion tan(pi/2)")
	m.handleEnter()
	m.cmdInput.SetValue("/trig")
	cmd = m.handleEnter()
	if cmd == nil {
		t.Fatal("/trig con tangente no definida debe producir error")
	}
	res = mustResultMsg(t, cmd)
	if res.Err == nil || !strings.Contains(res.Err.Error(), "no está definida") {
		t.Fatalf("error de tangente inesperado: %v", res.Err)
	}
}

func TestTrigIdentidadCommandFlow(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion sin(x+y)")
	m.handleEnter()

	all := runTrigCommand(t, &m, "/trig -x sin=1/3 -y sec=5/4 -cuadrante I")
	for _, want := range []string{
		"Operación: identidad trigonométrica",
		"Expresión: sin(x + y)",
		"Dato x: sin(x) = 1/3, cuadrante I",
		"Dato y: sec(y) = 5/4, cuadrante I",
		"Resultado: sin(x + y) = (4 + 6*sqrt(2))/15",
		"Unicode: sin(x + y) = (4 + 6·√2)/15",
	} {
		if !strings.Contains(all, want) {
			t.Fatalf("/trig identidad: falta %q en:\n%s", want, all)
		}
	}

	all = runTrigCommand(t, &m, "/trig p1 -x sin=1/3 -y sec=5/4 -cuadrante I")
	if !strings.Contains(all, "Resultado: sin(x + y) = (4 + 6*sqrt(2))/15") {
		t.Fatalf("/trig p1 identidad incorrecto:\n%s", all)
	}

	all = runTrigCommand(t, &m, "/trig -x sin=1/3 p1 -y sec=5/4 -cuadrante I")
	if !strings.Contains(all, "Resultado: sin(x + y) = (4 + 6*sqrt(2))/15") {
		t.Fatalf("/trig con objeto entre banderas incorrecto:\n%s", all)
	}

	m.switchPanel()
	m.declInput.SetValue("/expresion sin(x+y)")
	m.handleEnter()
	all = runTrigCommand(t, &m, "/trig -x sin=1/3 -y sec=-5/4 -cuadrante x=I -cuadrante y=II")
	if !strings.Contains(all, "Resultado: sin(x + y) = (-4 + 6*sqrt(2))/15") {
		t.Fatalf("/trig cuadrantes por variable incorrecto:\n%s", all)
	}
}

func TestTrigIdentidadPreview(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion sin(x+y)")
	m.handleEnter()

	command := "/trig -x sin=1/3 -y sec=5/4 -cuadrante I"
	m.cmdInput.SetValue(command)
	m.cmdInput.SetCursor(len([]rune(command)))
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
	if !strings.Contains(m.preview.text, "Unicode: sin(x + y) = (4 + 6·√2)/15") {
		t.Fatalf("preview = %q", m.preview.text)
	}
}

func TestTrigIdentidadCommandErrors(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/expresion sin(x+y)")
	m.handleEnter()

	cases := []struct {
		command string
		want    string
	}{
		{"/trig -x sin=1/3 -cuadrante I", "falta el dato para y"},
		{"/trig -x sin=1/3 -y sec=5/4", "falta el cuadrante para x"},
		{"/trig -x sin=-1/3 -y sec=5/4 -cuadrante I", "no coincide con el signo"},
		{"/trig -foo", "bandera no reconocida"},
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
