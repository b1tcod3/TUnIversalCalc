package ui

import (
	"errors"
	"fmt"
	"strings"
	"tuniversalcalc/internal/engine"

	tea "github.com/charmbracelet/bubbletea"
)

// isArcCommand reconoce la operación /arco y sus argumentos.
func isArcCommand(input string) bool {
	toks := lineCommandTokens(input)
	return len(toks) > 0 && strings.HasPrefix(toks[0], "arco")
}

func (m *Model) executeArcCommand(command string) tea.Cmd {
	req, ok := m.resolveArcRequest(command, false)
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

func (m *Model) previewArcRequest(command string) (engine.Request, bool) {
	return m.resolveArcRequest(command, true)
}

// resolveArcRequest resuelve el objeto angular de /arco. Las banderas y el
// valor de -radio se dejan al motor; aquí solo se identifica el objeto para
// no confundir el valor del radio con un nombre de objeto.
func (m *Model) resolveArcRequest(command string, silent bool) (engine.Request, bool) {
	toks := lineCommandTokens(command)
	if len(toks) == 0 {
		return engine.Request{}, m.lineCommandFail(silent, "comando de arco vacío")
	}
	targetName, err := arcCommandTarget(toks)
	if err != nil {
		return engine.Request{}, m.lineCommandFail(silent, "%s", err)
	}
	if targetName == "" {
		targetName = m.lastObj
	}
	if targetName == "" {
		return engine.Request{}, m.lineCommandFail(silent, "no hay objetos declarados")
	}
	target, err := m.lineObject(targetName)
	if err != nil {
		return engine.Request{}, m.lineCommandFail(silent, "%s", err)
	}
	return engine.Request{Target: target, Command: command}, true
}

func arcCommandTarget(toks []string) (string, error) {
	if len(toks) == 0 || !strings.HasPrefix(toks[0], "arco") {
		return "", errors.New("comando de arco no reconocido")
	}
	target := ""
	for i := 1; i < len(toks); i++ {
		tok := toks[i]
		switch tok {
		case "-radio", "--radio":
			if i+1 >= len(toks) || isArcUIFlag(toks[i+1]) {
				return "", errors.New("falta el valor de -radio: usa /arco -radio 12")
			}
			i++
		case "-grados", "--grados", "-radianes", "--radianes":
			continue
		default:
			if strings.HasPrefix(tok, "-") {
				return "", fmt.Errorf("bandera no reconocida en /arco: %q", tok)
			}
			if target != "" {
				return "", fmt.Errorf("sobra el argumento %q: usa /arco [objeto] -radio r [-grados]", tok)
			}
			target = tok
		}
	}
	return target, nil
}

func isArcUIFlag(tok string) bool {
	switch strings.ToLower(tok) {
	case "-radio", "--radio", "-grados", "--grados", "-radianes", "--radianes":
		return true
	}
	return false
}
