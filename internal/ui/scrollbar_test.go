package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestScrollbarMetrics(t *testing.T) {
	tests := []struct {
		name                           string
		height, total, visible, offset int
		wantThumb, wantTop, wantMax    int
	}{
		{"sin contenido", 10, 0, 0, 0, 0, 0, 0},
		{"todo cabe", 10, 8, 8, 0, 0, 0, 0},
		{"inicio", 10, 100, 10, 0, 1, 0, 90},
		{"medio", 10, 100, 10, 45, 1, 4, 90},
		{"final", 10, 100, 10, 90, 1, 9, 90},
		{"proporcional", 10, 40, 20, 0, 5, 0, 20},
		{"altura mínima", 1, 100, 1, 50, 1, 0, 99},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			thumb, top, maxOffset := scrollbarMetrics(tt.height, tt.total, tt.visible, tt.offset)
			if thumb != tt.wantThumb || top != tt.wantTop || maxOffset != tt.wantMax {
				t.Fatalf("scrollbarMetrics(%d, %d, %d, %d) = (%d, %d, %d), quería (%d, %d, %d)",
					tt.height, tt.total, tt.visible, tt.offset,
					thumb, top, maxOffset,
					tt.wantThumb, tt.wantTop, tt.wantMax)
			}
		})
	}
}

func TestRenderScrollbarSiempreUnaColumna(t *testing.T) {
	for _, height := range []int{1, 2, 5, 10} {
		out := renderScrollbar(height, 100, height, 0)
		lines := strings.Split(out, "\n")
		if len(lines) != height {
			t.Fatalf("alto %d: se pintaron %d líneas", height, len(lines))
		}
		for i, line := range lines {
			if w := visualWidth(line); w != scrollbarWidth {
				t.Errorf("alto %d, línea %d: ancho %d, quería %d", height, i, w, scrollbarWidth)
			}
		}
	}
}

func TestRenderScrollbarPulgarEnLosExtremos(t *testing.T) {
	top := strings.Split(ansi.Strip(renderScrollbar(10, 100, 10, 0)), "\n")
	if top[0] != scrollbarThumbRune || top[len(top)-1] != scrollbarTrackRune {
		t.Fatalf("el pulgar debe empezar arriba: %q", ansi.Strip(strings.Join(top, "|")))
	}

	bottom := strings.Split(ansi.Strip(renderScrollbar(10, 100, 10, 90)), "\n")
	if bottom[0] != scrollbarTrackRune || bottom[len(bottom)-1] != scrollbarThumbRune {
		t.Fatalf("el pulgar debe terminar abajo: %q", ansi.Strip(strings.Join(bottom, "|")))
	}
}

// barColumn extrae la columna de la barra de una fila del panel de salida.
func barColumn(t *testing.T, line string, x int) string {
	t.Helper()
	return ansi.Cut(ansi.Strip(line), x, x+scrollbarWidth)
}

func TestPanelSalidaMuestraBarraSoloConOverflow(t *testing.T) {
	m := newFlowModel()
	rw := m.rightWidth()
	x := rw - 3 // borde + padding derechos y ancho de la barra
	lineAt := func(i int) string {
		return strings.Split(m.outputPanel(rw), "\n")[i]
	}
	top := m.scrollbarTop()

	if got := barColumn(t, lineAt(top), x); got != " " {
		t.Fatalf("sin overflow la barra debe quedar en blanco, hay %q", got)
	}

	for range 80 {
		m.addLog(LevelStep, strings.Repeat("paso largo ", 4))
	}

	if got := barColumn(t, lineAt(top), x); got != scrollbarTrackRune {
		t.Fatalf("con overflow la pista debe empezar arriba, hay %q", got)
	}
	last := top + m.output.Height - 1
	if got := barColumn(t, lineAt(last), x); got != scrollbarThumbRune {
		t.Fatalf("al final el pulgar debe quedar abajo, hay %q", got)
	}
}

func TestScrollbarClicYArrastre(t *testing.T) {
	m := newFlowModel()
	for range 120 {
		m.addLog(LevelInfo, strings.Repeat("linea ", 5))
	}
	m.output.GotoTop()

	x := m.scrollbarX()
	top := m.scrollbarTop()
	bottom := top + m.output.Height - 1

	press := tea.MouseMsg{
		Action: tea.MouseActionPress,
		Button: tea.MouseButtonLeft,
		X:      x,
		Y:      bottom,
	}
	if _, handled := m.handleMouse(press); !handled {
		t.Fatal("el clic en la barra debe manejarse")
	}
	if !m.output.AtBottom() {
		t.Fatal("el clic al final de la pista debe llevar al final del contenido")
	}

	motion := tea.MouseMsg{
		Action: tea.MouseActionMotion,
		Button: tea.MouseButtonLeft,
		X:      x,
		Y:      top,
	}
	if _, handled := m.handleMouse(motion); !handled {
		t.Fatal("el arrastre debe manejarse")
	}
	if m.output.YOffset != 0 {
		t.Fatalf("arrastrar el pulgar arriba debe llevar al inicio, offset=%d", m.output.YOffset)
	}

	release := tea.MouseMsg{
		Action: tea.MouseActionRelease,
		Button: tea.MouseButtonNone,
		X:      x,
		Y:      top,
	}
	if _, handled := m.handleMouse(release); !handled {
		t.Fatal("la liberación del arrastre debe manejarse")
	}
	if m.scrollbarDragging {
		t.Fatal("la liberación debe terminar el arrastre")
	}
}

func TestShiftFlechasDesplazanSalida(t *testing.T) {
	m := newFlowModel()
	for range 60 {
		m.addLog(LevelInfo, "paso")
	}
	m.output.GotoBottom()
	before := m.output.YOffset

	if _, handled := m.handleOutputScroll(tea.KeyMsg{Type: tea.KeyShiftUp}); !handled {
		t.Fatal("Shift+↑ debe manejarse")
	}
	if m.output.YOffset != before-1 {
		t.Fatalf("Shift+↑ debe subir una línea: %d → %d", before, m.output.YOffset)
	}
	if _, handled := m.handleOutputScroll(tea.KeyMsg{Type: tea.KeyShiftDown}); !handled {
		t.Fatal("Shift+↓ debe manejarse")
	}
	if m.output.YOffset != before {
		t.Fatalf("Shift+↓ debe volver una línea: %d → %d", before, m.output.YOffset)
	}
}

func TestAddLogRespetaLaPosicionDeLectura(t *testing.T) {
	m := newFlowModel()
	for range 80 {
		m.addLog(LevelInfo, "paso")
	}
	m.output.GotoTop()
	before := m.output.YOffset

	m.addLog(LevelStep, "paso nuevo")
	if m.output.YOffset != before {
		t.Fatalf("leer arriba no debe saltar al final: %d → %d", before, m.output.YOffset)
	}

	m.output.GotoBottom()
	m.addLog(LevelStep, "otro paso")
	if !m.output.AtBottom() {
		t.Fatal("si estaba al final, la salida nueva debe seguir el final")
	}
}
