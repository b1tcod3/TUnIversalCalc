package engine

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"tuniversalcalc/internal/render"
)

type angleConversion int

const (
	angleToRadians angleConversion = iota + 1
	angleToDegrees
)

// evalConvertir convierte una expresión entre grados y radianes según la
// bandera -radianes o -grados.
func evalConvertir(decl Decl, op string) ([]string, error) {
	mode, err := parseConvertFlags(op)
	if err != nil {
		return nil, err
	}
	e, err := exactDeclExpr(decl, "convertir")
	if err != nil {
		return nil, err
	}
	return convertirAngulo(e, mode)
}

func parseConvertFlags(op string) (angleConversion, error) {
	var mode angleConversion
	for field := range strings.FieldsSeq(op) {
		if !strings.HasPrefix(field, "-") {
			continue
		}
		switch strings.ToLower(field) {
		case flagRadianes, flagRadianesLong:
			if mode == angleToDegrees {
				return 0, errors.New("convertir admite una sola bandera: -radianes o -grados")
			}
			mode = angleToRadians
		case flagGrados, flagGradosLong:
			if mode == angleToRadians {
				return 0, errors.New("convertir admite una sola bandera: -radianes o -grados")
			}
			mode = angleToDegrees
		default:
			return 0, fmt.Errorf("bandera no reconocida en /convertir: %q", field)
		}
	}
	if mode == 0 {
		return 0, errors.New("convertir necesita una bandera: -radianes (grados→radianes) o -grados (radianes→grados)")
	}
	return mode, nil
}

// linearPi descompone una expresión como a + b·π con coeficientes racionales.
func linearPi(e Expr) (*big.Rat, *big.Rat, error) {
	p, err := evalPiPoly(e)
	if err != nil {
		return nil, nil, fmt.Errorf("conversión de ángulos: %w", err)
	}
	for exp := range p.terms {
		if exp > 1 {
			return nil, nil, errors.New("la conversión de ángulos no admite productos ni potencias de pi")
		}
	}
	return ratCopy(p.coeff(0)), ratCopy(p.coeff(1)), nil
}

func convertirAngulo(e Expr, mode angleConversion) ([]string, error) {
	a, b, err := linearPi(e)
	if err != nil {
		return nil, err
	}
	switch mode {
	case angleToRadians:
		return convertirARadianes(a, b)
	case angleToDegrees:
		return convertirAGrados(a, b)
	}
	return nil, errors.New("bandera de conversión no reconocida")
}

func convertirARadianes(a, b *big.Rat) ([]string, error) {
	if b.Sign() != 0 {
		return nil, errors.New("para convertir grados a radianes el ángulo debe ser un número sin pi")
	}
	coef, _ := ratQuo(a, ratFromInt64(180))
	result := ratString(a) + "° = " + formatPiMultiple(coef) + " rad"
	return []string{
		"Operación: conversión de grados a radianes",
		"Ángulo: " + ratString(a) + "° (grados)",
		"Fórmula: rad = grados × π / 180",
		"Multiplicación: " + ratString(a) + "° × π / 180°",
		"Simplificación: " + ratString(a) + "/180 = " + ratString(coef),
		"Resultado: " + result,
		"Unicode: " + render.Pretty(result),
	}, nil
}

func convertirAGrados(a, b *big.Rat) ([]string, error) {
	if a.Sign() == 0 && b.Sign() == 0 {
		return []string{
			"Operación: conversión de radianes a grados",
			"Ángulo: 0 rad (radianes)",
			"Fórmula: grados = rad × 180 / π",
			"Resultado: 0 rad = 0°",
		}, nil
	}
	if b.Sign() == 0 {
		k := ratMul(a, ratFromInt64(180))
		exact := "(" + formatRationalOverPi(k) + ")°"
		approx := formatAngleApprox(a) + "°"
		result := ratString(a) + " rad = " + exact
		return []string{
			"Operación: conversión de radianes a grados",
			"Ángulo: " + ratString(a) + " rad (radianes)",
			"Fórmula: grados = rad × 180 / π",
			"Multiplicación: " + ratString(a) + " × 180 / π",
			"Resultado exacto: " + result,
			"Aproximación: " + approx,
			"Unicode: " + render.Pretty(result+" ≈ "+approx),
		}, nil
	}
	if a.Sign() != 0 {
		return nil, errors.New("expresión mixta no soportada: usa un número racional o un múltiplo de pi")
	}
	deg := ratMul(b, ratFromInt64(180))
	input := formatPiMultiple(b)
	result := input + " rad = " + ratString(deg) + "°"
	return []string{
		"Operación: conversión de radianes a grados",
		"Ángulo: " + input + " rad (radianes)",
		"Fórmula: grados = rad × 180 / π",
		"Multiplicación: (" + input + ") × (180 / π)",
		"Cancelación: π se cancela",
		"Simplificación: (" + ratString(b) + ") × 180 = " + ratString(deg),
		"Resultado: " + result,
		"Unicode: " + render.Pretty(result),
	}, nil
}

func formatPiMultiple(c *big.Rat) string {
	if c.Sign() == 0 {
		return "0"
	}
	sign := ""
	if c.Sign() < 0 {
		sign = "-"
	}
	abs := ratAbs(c)
	num := abs.Num()
	den := abs.Denom()
	var body string
	if num.Cmp(big.NewInt(1)) == 0 {
		body = "pi"
	} else {
		body = num.String() + "*pi"
	}
	if den.Cmp(big.NewInt(1)) != 0 {
		body += "/" + den.String()
	}
	return sign + body
}

func formatRationalOverPi(k *big.Rat) string {
	if k.Sign() == 0 {
		return "0"
	}
	sign := ""
	if k.Sign() < 0 {
		sign = "-"
	}
	abs := ratAbs(k)
	num := abs.Num().String()
	den := abs.Denom()
	if den.Cmp(big.NewInt(1)) == 0 {
		return sign + num + "/pi"
	}
	return sign + num + "/(" + den.String() + "*pi)"
}

func formatAngleApprox(q *big.Rat) string {
	f, _ := q.Float64()
	return strconv.FormatFloat(f*180/math.Pi, 'g', 6, 64)
}
