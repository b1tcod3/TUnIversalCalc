package ui

import (
	"errors"
	"fmt"
	"strings"
	"tuniversalcalc/internal/engine"

	tea "github.com/charmbracelet/bubbletea"
)

// isCircleCommand reconoce la operación /circunferencia y sus argumentos.
func isCircleCommand(input string) bool {
	toks := lineCommandTokens(input)
	return len(toks) > 0 && strings.HasPrefix(toks[0], "circunferencia")
}

func (m *Model) executeCircleCommand(command string) tea.Cmd {
	req, ok := m.resolveCircleRequest(command, false)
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

func (m *Model) previewCircleRequest(command string) (engine.Request, bool) {
	return m.resolveCircleRequest(command, true)
}

// resolveCircleRequest resuelve un objeto /puntos con dos puntos o dos
// objetos /puntos con un único punto cada uno.
func (m *Model) resolveCircleRequest(command string, silent bool) (engine.Request, bool) {
	toks := lineCommandTokens(command)
	if len(toks) == 0 {
		return engine.Request{}, m.lineCommandFail(silent, "comando de circunferencia vacío")
	}
	targetName, auxNames, err := circleCommandNames(toks)
	if err != nil {
		return engine.Request{}, m.lineCommandFail(silent, "%s", err)
	}
	if targetName == "" {
		targetName = m.lastObj
	}
	if targetName == "" {
		return engine.Request{}, m.lineCommandFail(silent, "no hay objetos declarados")
	}
	req, err := m.buildCircleRequest(targetName, auxNames, command)
	if err != nil {
		return engine.Request{}, m.lineCommandFail(silent, "%s", err)
	}
	return req, true
}

func circleCommandNames(toks []string) (target string, aux []string, err error) {
	if len(toks) == 0 || !strings.HasPrefix(toks[0], "circunferencia") {
		return "", nil, errors.New("comando de circunferencia no reconocido")
	}
	switch len(toks) {
	case 1:
		return "", nil, nil
	case 2:
		return toks[1], nil, nil
	case 3:
		return toks[1], []string{toks[2]}, nil
	default:
		return "", nil, errors.New("usa /circunferencia t1 (t1 con dos puntos) o /circunferencia t1 t2 (centro y punto)")
	}
}

func (m *Model) buildCircleRequest(targetName string, auxNames []string, command string) (engine.Request, error) {
	target, err := m.lineObject(targetName)
	if err != nil {
		return engine.Request{}, err
	}
	if target.Tipo != engine.DeclPuntos {
		return engine.Request{}, fmt.Errorf("%s no es un conjunto de puntos: usa /puntos", targetName)
	}
	req := engine.Request{Target: target, Command: command}
	if len(auxNames) == 0 {
		if len(target.Points) != 2 {
			return engine.Request{}, fmt.Errorf(
				"%s debe contener exactamente dos puntos (centro y punto de paso): /puntos (x1,y1) (x2,y2)",
				targetName,
			)
		}
		return req, nil
	}
	if len(target.Points) != 1 {
		return engine.Request{}, fmt.Errorf("%s debe contener un único punto: es el centro de la circunferencia", targetName)
	}
	for _, name := range auxNames {
		aux, err := m.lineObject(name)
		if err != nil {
			return engine.Request{}, err
		}
		if aux.Tipo != engine.DeclPuntos || len(aux.Points) != 1 {
			return engine.Request{}, fmt.Errorf("%s debe contener un único punto: es el punto de paso", name)
		}
		req.Aux = append(req.Aux, aux)
	}
	return req, nil
}
