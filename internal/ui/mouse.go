package ui

import tea "github.com/charmbracelet/bubbletea"

// handleMouse gestiona rueda y clics. Devuelve handled=false solo para
// eventos que deben seguir su curso normal.
func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Cmd, bool) {
	if m.picker.open {
		m.scrollbarDragging = false
		return nil, true
	}
	if m.helpOpen {
		m.scrollbarDragging = false
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			m.helpViewport.ScrollUp(3)
		case tea.MouseButtonWheelDown:
			m.helpViewport.ScrollDown(3)
		}
		return nil, true
	}

	switch msg.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
		var cmd tea.Cmd
		m.output, cmd = m.output.Update(msg)
		return cmd, true
	}

	if m.handleScrollbarMouse(msg) {
		return nil, true
	}

	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return nil, false
	}
	if msg.X < 0 || msg.Y < 0 {
		return nil, false
	}
	if msg.X >= m.width || msg.Y >= m.gridAvailable() {
		return nil, false
	}

	if msg.X < m.leftWidth() {
		focus := FocusDecl
		if msg.Y >= m.leftHeight() {
			focus = FocusCmd
		}
		m.focusPanel(focus)
		return nil, true
	}
	return nil, true
}

// focusPanel cambia el foco por clic. El panel 2 sigue bloqueado hasta que
// exista al menos un objeto declarado.
func (m *Model) focusPanel(f Focus) {
	if f == FocusCmd && !m.declValid {
		if !m.tabHinted {
			m.tabHinted = true
			m.addLog(LevelInfo, "Panel 2 bloqueado: declara un objeto en el panel 1 y pulsa Enter")
		}
		return
	}
	m.closePalette()
	m.closeCompletion()
	m.clearPreview()
	m.focus = f
	m.declInput.Blur()
	m.cmdInput.Blur()
	switch f {
	case FocusDecl:
		m.declInput.Focus()
	default:
		m.cmdInput.Focus()
	}
}
