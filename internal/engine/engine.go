package engine

import (
	"errors"
	"fmt"
	"strings"
)

const (
	flagGrados        = "-grados"
	flagGradosLong    = "--grados"
	flagRadianes      = "-radianes"
	flagRadianesLong  = "--radianes"
	flagRadio         = "-radio"
	flagRadioLong     = "--radio"
	flagCuadrante     = "-cuadrante"
	flagCuadranteLong = "--cuadrante"
)

// Request es una evaluación del motor. Target es el objeto principal; Aux
// contiene objetos adicionales para operaciones geométricas (por ejemplo, la
// segunda recta de /interseccion, el punto de /paralela o el punto de paso de
// /circunferencia).
type Request struct {
	Target  Decl
	Aux     []Decl
	Command string
	Var     string
}

// Evaluate es la interfaz histórica para operaciones sobre un solo objeto.
func Evaluate(decl Decl, command, variable string) ([]string, error) {
	return EvaluateRequest(Request{Target: decl, Command: command, Var: variable})
}

// EvaluateRequest ejecuta una petición con uno o más objetos declarados.
func EvaluateRequest(req Request) ([]string, error) {
	if req.Target.Nombre == "" {
		return nil, errors.New("objeto vacío: declara uno en el panel 1 (/puntos (1,2) (3,4))")
	}

	op := normalizeOp(req.Command)
	if op == "" {
		return nil, errors.New("comando vacío en el panel 2")
	}

	steps := []string{
		"Objeto: " + req.Target.Nombre + "  —  " + req.Target.Latex,
	}
	tail, err := evalRequestOp(req, op)
	if err != nil {
		return nil, err
	}
	return append(steps, tail...), nil
}

func evalRequestOp(req Request, op string) ([]string, error) {
	word := op
	if f := strings.Fields(op); len(f) > 0 {
		word = f[0]
	}
	if isArcCommandWord(word) {
		return evalArco(req)
	}
	if isTrigCommandWord(word) {
		return evalTrig(req.Target, req.Command)
	}
	if isCircleCommandWord(word) {
		return evalCircunferencia(req)
	}
	if isLineCommandWord(word) {
		return evalLineCommand(req, word)
	}
	return evalOp(req.Target, op, req.Var)
}

// normalizeOp limpia el comando del panel 2: minúsculas, sin "/" inicial
// ni paréntesis o comas.
func normalizeOp(command string) string {
	op := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(command, "/")))
	op = strings.NewReplacer("(", "", ")", "", ",", "").Replace(op)
	return strings.TrimSpace(op)
}

// evalOp despacha la operación reconocida y devuelve los pasos que siguen
// a la cabecera común del objeto. Las operaciones de interpolación bind
// sobre el objeto declarado.
func evalOp(decl Decl, op, variable string) ([]string, error) {
	word := op
	if f := strings.Fields(op); len(f) > 0 {
		word = f[0]
	}

	switch {
	case strings.HasPrefix(word, "lagrange"):
		return evalLagrange(decl)
	case strings.HasPrefix(word, "newton"):
		return evalNewton(decl)
	case strings.HasPrefix(word, "resolver"):
		return evalResolver(decl, variable)
	case strings.HasPrefix(word, "factor"):
		return evalFactorizar(decl, op)
	case strings.HasPrefix(word, "potencia"):
		return evalPotencia(decl)
	case strings.HasPrefix(word, "radicalizar"):
		return evalRadicalizar(decl)
	case strings.HasPrefix(word, "radical"):
		return evalRadical(decl)
	case strings.HasPrefix(word, "convertir"):
		return evalConvertir(decl, op)
	case strings.HasPrefix(word, "desarrollar"):
		return evalDesarrollar(decl)
	default:
		return nil, fmt.Errorf(
			"operación no reconocida: %q — usa /lagrange, /newton, /resolver, /factorizar, /potencia, /radical, /radicalizar, /convertir, /arco, /trig o /desarrollar",
			word,
		)
	}
}

// evalLagrange exige un objeto de puntos y delega en el algoritmo.
func evalLagrange(decl Decl) ([]string, error) {
	if decl.Tipo != DeclPuntos {
		return nil, errors.New("lagrange opera sobre puntos: declara /puntos (x,y) (x,y)")
	}
	return Lagrange(decl.Points)
}

// evalNewton exige un objeto de puntos y delega en el algoritmo.
func evalNewton(decl Decl) ([]string, error) {
	if decl.Tipo != DeclPuntos {
		return nil, errors.New("newton opera sobre puntos: declara /puntos (x,y) (x,y)")
	}
	return Newton(decl.Points)
}
