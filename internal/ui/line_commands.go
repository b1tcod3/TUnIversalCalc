package ui

import (
	"errors"
	"fmt"
	"strings"
	"tuniversalcalc/internal/engine"

	tea "github.com/charmbracelet/bubbletea"
)

// isLineCommand reconoce las operaciones que trabajan con rectas y puntos.
func isLineCommand(input string) bool {
	toks := lineCommandTokens(input)
	if len(toks) == 0 {
		return false
	}
	switch {
	case strings.HasPrefix(toks[0], "ecuacionrecta"),
		strings.HasPrefix(toks[0], "paralela"),
		strings.HasPrefix(toks[0], "perpendicular"),
		strings.HasPrefix(toks[0], "distancia"),
		strings.HasPrefix(toks[0], "interseccion"):
		return true
	}
	return false
}

func lineCommandTokens(input string) []string {
	fields := strings.Fields(strings.TrimSpace(input))
	if len(fields) == 0 {
		return nil
	}
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = strings.ToLower(strings.TrimPrefix(f, "/"))
	}
	return out
}

func isLineLike(d engine.Decl) bool {
	return d.Tipo == engine.DeclRecta || d.Tipo == engine.DeclPuntos
}

func (m *Model) executeLineCommand(command string) tea.Cmd {
	req, ok := m.resolveLineRequest(command, false)
	if !ok {
		return nil
	}
	m.pushUndo()
	m.pushHistory(command)
	m.addLog(LevelInfo, "Comando: "+command)
	m.clearPreview()
	m.reqSeq++
	m.pendingReq = m.reqSeq
	return evaluateRequestCmd(req, m.pendingReq)
}

func (m *Model) previewLineRequest(command string) (engine.Request, bool) {
	return m.resolveLineRequest(command, true)
}

// resolveLineRequest resuelve los objetos de una operación de rectas. No
// reutiliza resolveTarget porque estas operaciones pueden recibir dos
// objetos y no interpretan una variable.
func (m *Model) resolveLineRequest(command string, silent bool) (engine.Request, bool) {
	toks := lineCommandTokens(command)
	if len(toks) == 0 {
		return engine.Request{}, m.lineCommandFail(silent, "comando de recta vacío")
	}
	targetName, auxNames, err := lineCommandNames(toks)
	if err != nil {
		return engine.Request{}, m.lineCommandFail(silent, "%s", err)
	}
	if targetName == "" {
		targetName = m.lastObj
	}
	if targetName == "" {
		return engine.Request{}, m.lineCommandFail(silent, "no hay objetos declarados")
	}
	req, err := m.buildLineRequest(toks[0], targetName, auxNames, command)
	if err != nil {
		return engine.Request{}, m.lineCommandFail(silent, "%s", err)
	}
	return req, true
}

func lineCommandNames(toks []string) (target string, aux []string, err error) {
	word := toks[0]
	switch {
	case strings.HasPrefix(word, "ecuacionrecta"):
		switch len(toks) {
		case 1:
			return "", nil, nil
		case 2:
			return toks[1], nil, nil
		default:
			return "", nil, errors.New("usa /ecuacionrecta o /ecuacionrecta r1")
		}
	case strings.HasPrefix(word, "paralela"), strings.HasPrefix(word, "perpendicular"), strings.HasPrefix(word, "distancia"):
		if len(toks) != 3 {
			return "", nil, fmt.Errorf("usa /%s r1 t2 (recta y punto)", word)
		}
		return toks[1], []string{toks[2]}, nil
	case strings.HasPrefix(word, "interseccion"):
		if len(toks) != 3 {
			return "", nil, errors.New("usa /interseccion r1 r2")
		}
		return toks[1], []string{toks[2]}, nil
	default:
		return "", nil, errors.New("comando de recta no reconocido")
	}
}

func (m *Model) buildLineRequest(word, targetName string, auxNames []string, command string) (engine.Request, error) {
	target, err := m.lineObject(targetName)
	if err != nil {
		return engine.Request{}, err
	}
	if !isLineLike(target) {
		return engine.Request{}, fmt.Errorf("%s no es una recta ni un conjunto de puntos", targetName)
	}
	req := engine.Request{Target: target, Command: command}
	for _, name := range auxNames {
		aux, err := m.lineObject(name)
		if err != nil {
			return engine.Request{}, err
		}
		if err := validateLineAux(word, aux); err != nil {
			return engine.Request{}, fmt.Errorf("%s: %w", name, err)
		}
		req.Aux = append(req.Aux, aux)
	}
	return req, nil
}

func (m *Model) lineObject(name string) (engine.Decl, error) {
	d, ok := m.objs[strings.ToLower(name)]
	if !ok {
		return engine.Decl{}, fmt.Errorf("objeto %q no declarado — declarados: %s", name, m.objList())
	}
	return d, nil
}

func validateLineAux(word string, aux engine.Decl) error {
	if strings.HasPrefix(word, "interseccion") {
		if !isLineLike(aux) {
			return errors.New("no es una recta ni un conjunto de puntos")
		}
		return nil
	}
	if aux.Tipo != engine.DeclPuntos {
		return errors.New("no es un conjunto de puntos")
	}
	if len(aux.Points) != 1 {
		return errors.New("debe contener un único punto: declara /puntos (x,y)")
	}
	return nil
}

func (m *Model) lineCommandFail(silent bool, format string, args ...any) bool {
	if !silent {
		m.addLog(LevelError, fmt.Sprintf(format, args...))
	}
	return false
}
