package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Ancho reservado a la derecha del viewport para la barra de scroll.
const scrollbarWidth = 1

const (
	scrollbarTrackRune = "│"
	scrollbarThumbRune = "▐"
)

// scrollbarMetrics calcula el alto y la posición del pulgar dentro de la
// pista. Devuelve thumb=0 cuando todo el contenido cabe en la vista.
func scrollbarMetrics(height, total, visible, offset int) (thumb, top, maxOffset int) {
	maxOffset = max(total-visible, 0)
	if height <= 0 || visible <= 0 || maxOffset == 0 {
		return 0, 0, maxOffset
	}
	if height == 1 {
		return 1, 0, maxOffset
	}
	// Proporción visible/total, con un mínimo de una celda para que el
	// pulgar nunca desaparezca cuando hay overflow.
	thumb = max(1, height*visible/total)
	thumb = min(thumb, height-1)
	top = offset * (height - thumb) / maxOffset
	top = min(max(top, 0), height-thumb)
	return thumb, top, maxOffset
}

// renderScrollbar pinta la pista y el pulgar. Siempre devuelve height líneas
// de una columna para poder unirlas al viewport sin desalinear la vista.
func renderScrollbar(height, total, visible, offset int) string {
	if height <= 0 {
		return ""
	}
	thumb, top, _ := scrollbarMetrics(height, total, visible, offset)
	lines := make([]string, height)
	for i := range lines {
		switch {
		case thumb == 0:
			lines[i] = " "
		case i >= top && i < top+thumb:
			lines[i] = scrollbarThumbStyle.Render(scrollbarThumbRune)
		default:
			lines[i] = scrollbarTrackStyle.Render(scrollbarTrackRune)
		}
	}
	return strings.Join(lines, "\n")
}

// scrollbarView renderiza la barra con el estado actual del viewport.
func (m *Model) scrollbarView() string {
	return renderScrollbar(
		m.output.Height,
		m.output.TotalLineCount(),
		m.output.VisibleLineCount(),
		m.output.YOffset,
	)
}

// scrollbarX devuelve la columna (0-based) de la barra en la terminal.
func (m *Model) scrollbarX() int {
	return m.width - panelBorder/2 - outputPadX/2 - scrollbarWidth
}

// scrollbarTop devuelve la primera fila ocupada por la pista; coincide con
// el inicio del viewport tras el borde, el padding y la cabecera.
func (m *Model) scrollbarTop() int {
	return panelBorder/2 + outputPadY/2 + m.panel3HeaderRows()
}

// beginScrollbarDrag inicia el arrastre del pulgar desde la fila y. Devuelve
// false si el clic no cae en la pista o no hay contenido que desplazar.
func (m *Model) beginScrollbarDrag(y int) bool {
	height := m.output.Height
	top := m.scrollbarTop()
	if height <= 0 || y < top || y >= top+height {
		return false
	}

	thumb, thumbTop, maxOffset := scrollbarMetrics(
		height,
		m.output.TotalLineCount(),
		m.output.VisibleLineCount(),
		m.output.YOffset,
	)
	if maxOffset <= 0 || thumb <= 0 {
		return false
	}

	// Si se pulsa fuera del pulgar, se centra en el cursor; si se pulsa
	// encima, se conserva el punto de agarre para que no salte.
	rel := y - top
	if rel < thumbTop || rel >= thumbTop+thumb {
		m.scrollbarGrab = thumb / 2
	} else {
		m.scrollbarGrab = rel - thumbTop
	}
	m.scrollbarDragging = true
	m.scrollbarDragTo(y)
	return true
}

// scrollbarDragTo lleva el viewport a la posición marcada por la fila y.
func (m *Model) scrollbarDragTo(y int) {
	height := m.output.Height
	thumb, _, maxOffset := scrollbarMetrics(
		height,
		m.output.TotalLineCount(),
		m.output.VisibleLineCount(),
		m.output.YOffset,
	)
	if maxOffset <= 0 || thumb <= 0 || height <= thumb {
		return
	}

	rel := min(max(y-m.scrollbarTop(), 0), height-1)
	newTop := min(max(rel-m.scrollbarGrab, 0), height-thumb)
	m.output.SetYOffset(newTop * maxOffset / (height - thumb))
}

// handleScrollbarMouse gestiona clic, arrastre y liberación de la barra.
func (m *Model) handleScrollbarMouse(msg tea.MouseMsg) bool {
	if msg.Action == tea.MouseActionRelease {
		if !m.scrollbarDragging {
			return false
		}
		m.scrollbarDragging = false
		return true
	}
	if m.scrollbarDragging && msg.Action == tea.MouseActionMotion {
		m.scrollbarDragTo(msg.Y)
		return true
	}
	if msg.X != m.scrollbarX() {
		return false
	}
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
		return m.beginScrollbarDrag(msg.Y)
	}
	return false
}
