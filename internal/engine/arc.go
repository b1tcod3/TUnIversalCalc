package engine

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"tuniversalcalc/internal/render"
)

// isArcCommandWord reconoce la operación /arco.
func isArcCommandWord(word string) bool {
	return strings.HasPrefix(word, "arco")
}

type arcOptions struct {
	radiusRaw string
	degrees   bool
	radians   bool
}

// evalArco calcula la longitud de arco s = r·θ a partir de una expresión
// angular y del radio indicado con -radio. Por defecto el ángulo se
// interpreta en radianes; -grados lo interpreta en grados.
func evalArco(req Request) ([]string, error) {
	opts, err := parseArcCommand(req.Command)
	if err != nil {
		return nil, err
	}
	angleExpr, err := exactDeclExpr(req.Target, "arco")
	if err != nil {
		return nil, err
	}
	anglePoly, err := evalPiPoly(angleExpr)
	if err != nil {
		return nil, fmt.Errorf("ángulo: %w", err)
	}
	radiusExpr, err := ParseExpr(opts.radiusRaw)
	if err != nil {
		return nil, fmt.Errorf("radio %q: %w", opts.radiusRaw, err)
	}
	radiusPoly, err := evalPiPoly(radiusExpr)
	if err != nil {
		return nil, fmt.Errorf("radio: %w", err)
	}
	if err := validateArcRadius(radiusPoly); err != nil {
		return nil, err
	}
	thetaPoly, angleLine, conversionLine, err := arcAngleRadians(anglePoly, opts.degrees)
	if err != nil {
		return nil, err
	}
	result := radiusPoly.mul(thetaPoly)
	return arcSteps(radiusPoly, thetaPoly, result, angleLine, conversionLine), nil
}

func parseArcCommand(command string) (arcOptions, error) {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return arcOptions{}, errors.New("comando de arco vacío")
	}
	var opts arcOptions
	for i := 1; i < len(fields); i++ {
		field := strings.ToLower(fields[i])
		switch field {
		case flagRadio, flagRadioLong:
			if opts.radiusRaw != "" {
				return arcOptions{}, errors.New("arco admite un solo -radio")
			}
			if i+1 >= len(fields) || isArcFlagToken(fields[i+1]) {
				return arcOptions{}, errors.New("falta el valor de -radio: usa /arco -radio 12")
			}
			i++
			opts.radiusRaw = fields[i]
		case flagGrados, flagGradosLong:
			if opts.radians {
				return arcOptions{}, errors.New("arco admite una sola unidad: -grados o -radianes")
			}
			opts.degrees = true
		case flagRadianes, flagRadianesLong:
			if opts.degrees {
				return arcOptions{}, errors.New("arco admite una sola unidad: -grados o -radianes")
			}
			opts.radians = true
		default:
			if strings.HasPrefix(field, "-") {
				return arcOptions{}, fmt.Errorf("bandera no reconocida en /arco: %q", field)
			}
		}
	}
	if opts.radiusRaw == "" {
		return arcOptions{}, errors.New("arco necesita un radio: usa /arco -radio 12 [-grados]")
	}
	return opts, nil
}

func isArcFlagToken(token string) bool {
	switch strings.ToLower(token) {
	case flagRadio, flagRadioLong, flagGrados, flagGradosLong, flagRadianes, flagRadianesLong:
		return true
	}
	return false
}

func validateArcRadius(radius piPoly) error {
	sign, err := piPolySign(radius)
	if err != nil {
		return fmt.Errorf("radio: %w", err)
	}
	if sign <= 0 {
		return errors.New("el radio debe ser positivo")
	}
	return nil
}

func arcAngleRadians(angle piPoly, degrees bool) (theta piPoly, angleLine, conversionLine string, err error) {
	if !degrees {
		sign, signErr := piPolySign(angle)
		if signErr != nil {
			return piPoly{}, "", "", fmt.Errorf("ángulo: %w", signErr)
		}
		if sign < 0 {
			return piPoly{}, "", "", errors.New("el ángulo central debe ser no negativo")
		}
		return angle, "Ángulo: θ = " + angle.format() + " rad", "", nil
	}
	a, ok := angle.constant()
	if !ok {
		return piPoly{}, "", "", errors.New("con -grados el ángulo debe ser un número racional sin pi")
	}
	if a.Sign() < 0 {
		return piPoly{}, "", "", errors.New("el ángulo central debe ser no negativo")
	}
	inv180 := new(big.Rat).Quo(ratOne(), ratFromInt64(180))
	theta = angle.scale(inv180).mul(piPolyPi())
	angleLine = "Ángulo: θ = " + ratString(a) + "° (grados)"
	conversionLine = "Conversión: " + ratString(a) + "° × π/180° = " + theta.format() + " rad"
	return theta, angleLine, conversionLine, nil
}

func arcSteps(radius, theta, result piPoly, angleLine, conversionLine string) []string {
	steps := []string{
		"Operación: longitud de arco",
		angleLine,
	}
	if conversionLine != "" {
		steps = append(steps, conversionLine)
	}
	steps = append(steps,
		"Radio: r = "+radius.format(),
		"Fórmula: s = r·θ",
		"Sustitución: s = "+arcFactor(radius.format())+" · "+arcFactor(theta.format()),
		"Resultado: s = "+result.format(),
	)
	if result.hasPi() {
		approx := formatPiPolyApprox(result)
		steps = append(steps,
			"Aproximación: "+approx,
			"Unicode: s = "+render.Pretty(result.format())+" ≈ "+approx,
		)
		return steps
	}
	return append(steps, "Unicode: s = "+render.Pretty(result.format()))
}

func arcFactor(s string) string {
	if strings.ContainsAny(s, "+-/") {
		return "(" + s + ")"
	}
	return s
}
