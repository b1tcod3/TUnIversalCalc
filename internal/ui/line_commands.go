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
		strings.HasPrefix(toks[0], "interseccion"),
		strings.HasPrefix(toks[0], "puntomedio"),
		strings.HasPrefix(toks[0], "mediatriz"):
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
	case strings.HasPrefix(word, "paralela"), strings.HasPrefix(word, "perpendicular"):
		if len(toks) != 3 {
			return "", nil, fmt.Errorf("usa /%s r1 t2 (recta y punto)", word)
		}
		return toks[1], []string{toks[2]}, nil
	case strings.HasPrefix(word, "distancia"):
		switch len(toks) {
		case 2:
			return toks[1], nil, nil
		case 3:
			return toks[1], []string{toks[2]}, nil
		default:
			return "", nil, errors.New("usa /distancia t1 (dos puntos), /distancia r1 t1 (recta y punto) o /distancia t1 t2 (dos puntos)")
		}
	case strings.HasPrefix(word, "puntomedio"), strings.HasPrefix(word, "mediatriz"):
		switch len(toks) {
		case 2:
			return toks[1], nil, nil
		case 3:
			return toks[1], []string{toks[2]}, nil
		default:
			return "", nil, fmt.Errorf("usa /%s t1 (dos puntos) o /%s t1 t2 (dos puntos)", word, word)
		}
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
	switch {
	case strings.HasPrefix(word, "puntomedio"), strings.HasPrefix(word, "mediatriz"):
		return m.buildTwoPointRequest(targetName, target, auxNames, command)
	case strings.HasPrefix(word, "distancia"):
		return m.buildDistanciaRequest(targetName, target, auxNames, command)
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

func (m *Model) buildTwoPointRequest(targetName string, target engine.Decl, auxNames []string, command string) (engine.Request, error) {
	if target.Tipo != engine.DeclPuntos {
		return engine.Request{}, fmt.Errorf("%s no es un conjunto de puntos: usa /puntos", targetName)
	}
	req := engine.Request{Target: target, Command: command}
	if len(auxNames) == 0 {
		if len(target.Points) != 2 {
			return engine.Request{}, fmt.Errorf(
				"%s debe contener exactamente dos puntos: /puntos (x1,y1) (x2,y2)",
				targetName,
			)
		}
		return req, nil
	}
	if len(target.Points) != 1 {
		return engine.Request{}, fmt.Errorf("%s debe contener un único punto: es el primer punto", targetName)
	}
	aux, err := m.lineObject(auxNames[0])
	if err != nil {
		return engine.Request{}, err
	}
	if aux.Tipo != engine.DeclPuntos || len(aux.Points) != 1 {
		return engine.Request{}, fmt.Errorf("%s debe contener un único punto: es el segundo punto", auxNames[0])
	}
	req.Aux = append(req.Aux, aux)
	return req, nil
}

func (m *Model) buildDistanciaRequest(targetName string, target engine.Decl, auxNames []string, command string) (engine.Request, error) {
	req := engine.Request{Target: target, Command: command}
	if len(auxNames) == 0 {
		if target.Tipo != engine.DeclPuntos || len(target.Points) != 2 {
			return engine.Request{}, errors.New(
				"distancia necesita dos puntos (/distancia t1) o una recta y un punto (/distancia r1 t1)",
			)
		}
		return req, nil
	}
	if target.Tipo == engine.DeclPuntos && len(target.Points) == 1 {
		aux, err := m.lineObject(auxNames[0])
		if err != nil {
			return engine.Request{}, err
		}
		if aux.Tipo != engine.DeclPuntos || len(aux.Points) != 1 {
			return engine.Request{}, fmt.Errorf("%s debe contener un único punto para la distancia entre dos puntos", auxNames[0])
		}
		req.Aux = append(req.Aux, aux)
		return req, nil
	}
	if !isLineLike(target) {
		return engine.Request{}, fmt.Errorf("%s no es una recta ni un conjunto de puntos", targetName)
	}
	aux, err := m.lineObject(auxNames[0])
	if err != nil {
		return engine.Request{}, err
	}
	if err := validateLineAux("distancia", aux); err != nil {
		return engine.Request{}, fmt.Errorf("%s: %w", auxNames[0], err)
	}
	req.Aux = append(req.Aux, aux)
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
