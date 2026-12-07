package ui

import (
	"strings"
	"testing"
)

func TestLineCommandFlow(t *testing.T) {
	m := newFlowModel()
	m.declInput.SetValue("/recta (1,2) (3,4)")
	m.handleEnter()
	if _, ok := m.objs["r1"]; !ok {
		t.Fatalf("no se declaró r1: %v", m.objs)
	}

	m.switchPanel() // volver al panel de declaración
	m.declInput.SetValue("/puntos (0,0)")
	m.handleEnter()
	if _, ok := m.objs["t1"]; !ok {
		t.Fatalf("no se declaró t1: %v", m.objs)
	}

	m.cmdInput.SetValue("/paralela r1 t1")
	cmd := m.handleEnter()
	if cmd == nil {
		t.Fatal("paralela debe producir un comando")
	}
	msg := mustResultMsg(t, cmd)
	if msg.Err != nil {
		t.Fatalf("paralela falló: %v", msg.Err)
	}
	m.applyResult(msg)
	out := m.plainOutput()
	if !strings.Contains(out, "Pendiente-ordenada: y = x") {
		t.Fatalf("paralela incorrecta:\n%s", out)
	}

	m.cmdInput.SetValue("/perpendicular r1 t1")
	cmd = m.handleEnter()
	if cmd == nil {
		t.Fatal("perpendicular debe producir un comando")
	}
	msg = mustResultMsg(t, cmd)
	if msg.Err != nil {
		t.Fatalf("perpendicular falló: %v", msg.Err)
	}
	m.applyResult(msg)
	out = m.plainOutput()
	if !strings.Contains(out, "Pendiente-ordenada: y = -x") {
		t.Fatalf("perpendicular incorrecta:\n%s", out)
	}

	m.switchPanel()
	m.declInput.SetValue("/recta (0,0) -m -1")
	m.handleEnter()
	if _, ok := m.objs["r2"]; !ok {
		t.Fatalf("no se declaró r2: %v", m.objs)
	}

	m.cmdInput.SetValue("/interseccion r1 r2")
	cmd = m.handleEnter()
	if cmd == nil {
		t.Fatal("intersección debe producir un comando")
	}
	msg = mustResultMsg(t, cmd)
	if msg.Err != nil {
		t.Fatalf("intersección falló: %v", msg.Err)
	}
	m.applyResult(msg)
	out = m.plainOutput()
	if !strings.Contains(out, "Intersección: (-1/2, 1/2)") {
		t.Fatalf("intersección incorrecta:\n%s", out)
	}

	m.cmdInput.SetValue("/distancia r1 t1")
	cmd = m.handleEnter()
	if cmd == nil {
		t.Fatal("distancia debe producir un comando")
	}
	msg = mustResultMsg(t, cmd)
	if msg.Err != nil {
		t.Fatalf("distancia falló: %v", msg.Err)
	}
	m.applyResult(msg)
	out = m.plainOutput()
	if !strings.Contains(out, "Distancia exacta: √(1/2)") {
		t.Fatalf("distancia incorrecta:\n%s", out)
	}
}
