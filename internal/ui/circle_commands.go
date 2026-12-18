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
	targetName, auxNames, diameter, err := circleCommandNames(toks)
	if err != nil {
		return engine.Request{}, m.lineCommandFail(silent, "%s", err)
	}
	if targetName == "" {
		targetName = m.lastObj
	}
	if targetName == "" {
		return engine.Request{}, m.lineCommandFail(silent, "no hay objetos declarados")
	}
	req, err := m.buildCircleRequest(targetName, auxNames, diameter, command)
	if err != nil {
		return engine.Request{}, m.lineCommandFail(silent, "%s", err)
	}
	return req, true
}

func circleCommandNames(toks []string) (target string, aux []string, diameter bool, err error) {
	if len(toks) == 0 || !strings.HasPrefix(toks[0], "circunferencia") {
		return "", nil, false, errors.New("comando de circunferencia no reconocido")
	}
	args := make([]string, 0, len(toks))
	for _, tok := range toks[1:] {
		switch tok {
		case "-diametro", "--diametro":
			diameter = true
		default:
			if strings.HasPrefix(tok, "-") {
				return "", nil, false, fmt.Errorf("bandera no reconocida en /circunferencia: %s", tok)
			}
			args = append(args, tok)
		}
	}
	switch len(args) {
	case 0:
		return "", nil, diameter, nil
	case 1:
		return args[0], nil, diameter, nil
	case 2:
		return args[0], []string{args[1]}, diameter, nil
	default:
		return "", nil, false, errors.New("usa /circunferencia [-diametro] t1 o /circunferencia [-diametro] t1 t2")
	}
}

func (m *Model) buildCircleRequest(targetName string, auxNames []string, diameter bool, command string) (engine.Request, error) {
	target, err := m.lineObject(targetName)
	if err != nil {
		return engine.Request{}, err
	}
	if target.Tipo != engine.DeclPuntos {
		return engine.Request{}, fmt.Errorf("%s no es un conjunto de puntos: usa /puntos", targetName)
	}
	role := "centro y punto de paso"
	if diameter {
		role = "extremos del diámetro"
	}
	req := engine.Request{Target: target, Command: command}
	if len(auxNames) == 0 {
		if len(target.Points) != 2 {
			return engine.Request{}, fmt.Errorf(
				"%s debe contener exactamente dos puntos (%s): /puntos (x1,y1) (x2,y2)",
				targetName, role,
			)
		}
		return req, nil
	}
	if len(target.Points) != 1 {
		return engine.Request{}, fmt.Errorf("%s debe contener un único punto: %s", targetName, circlePointRole(diameter, true))
	}
	for _, name := range auxNames {
		aux, err := m.lineObject(name)
		if err != nil {
			return engine.Request{}, err
		}
		if aux.Tipo != engine.DeclPuntos || len(aux.Points) != 1 {
			return engine.Request{}, fmt.Errorf("%s debe contener un único punto: %s", name, circlePointRole(diameter, false))
		}
		req.Aux = append(req.Aux, aux)
	}
	return req, nil
}

func circlePointRole(diameter, first bool) string {
	if diameter {
		if first {
			return "es uno de los extremos del diámetro"
		}
		return "es el otro extremo del diámetro"
	}
	if first {
		return "es el centro de la circunferencia"
	}
	return "es el punto de paso"
}
