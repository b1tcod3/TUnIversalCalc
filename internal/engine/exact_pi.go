package engine

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

// piPoly representa un polinomio exacto en π con coeficientes racionales:
// suma de c_e·π^e para exponentes enteros no negativos. Es la base para
// operaciones geométricas exactas que pueden producir π² o π³.
type piPoly struct {
	terms map[int]*big.Rat
}

func newPiPoly() piPoly {
	return piPoly{terms: map[int]*big.Rat{}}
}

func piPolyFromRat(r *big.Rat) piPoly {
	p := newPiPoly()
	if r.Sign() != 0 {
		p.terms[0] = ratCopy(r)
	}
	return p
}

func piPolyPi() piPoly {
	p := newPiPoly()
	p.terms[1] = ratOne()
	return p
}

func (p piPoly) isZero() bool {
	return len(p.terms) == 0
}

func (p piPoly) coeff(exp int) *big.Rat {
	if c, ok := p.terms[exp]; ok {
		return c
	}
	return ratZero()
}

func (p piPoly) hasPi() bool {
	for exp := range p.terms {
		if exp > 0 {
			return true
		}
	}
	return false
}

func (p piPoly) constant() (*big.Rat, bool) {
	for exp := range p.terms {
		if exp != 0 {
			return nil, false
		}
	}
	return p.coeff(0), true
}

func (p piPoly) add(q piPoly) piPoly {
	out := newPiPoly()
	for exp, c := range p.terms {
		out.terms[exp] = ratCopy(c)
	}
	for exp, c := range q.terms {
		sum := ratAdd(out.coeff(exp), c)
		if sum.Sign() == 0 {
			delete(out.terms, exp)
			continue
		}
		out.terms[exp] = sum
	}
	return out
}

func (p piPoly) neg() piPoly {
	out := newPiPoly()
	for exp, c := range p.terms {
		out.terms[exp] = ratNeg(c)
	}
	return out
}

func (p piPoly) scale(r *big.Rat) piPoly {
	out := newPiPoly()
	if r.Sign() == 0 {
		return out
	}
	for exp, c := range p.terms {
		prod := ratMul(c, r)
		if prod.Sign() != 0 {
			out.terms[exp] = prod
		}
	}
	return out
}

func (p piPoly) mul(q piPoly) piPoly {
	out := newPiPoly()
	for expA, coeffA := range p.terms {
		for expB, coeffB := range q.terms {
			exp := expA + expB
			prod := ratMul(coeffA, coeffB)
			sum := ratAdd(out.coeff(exp), prod)
			if sum.Sign() == 0 {
				delete(out.terms, exp)
				continue
			}
			out.terms[exp] = sum
		}
	}
	return out
}

func (p piPoly) pow(n int) piPoly {
	result := piPolyFromRat(ratOne())
	base := p
	for n > 0 {
		if n&1 == 1 {
			result = result.mul(base)
		}
		n >>= 1
		if n > 0 {
			base = base.mul(base)
		}
	}
	return result
}

func (p piPoly) format() string {
	if p.isZero() {
		return "0"
	}
	exps := make([]int, 0, len(p.terms))
	for exp := range p.terms {
		exps = append(exps, exp)
	}
	slices.Sort(exps)
	slices.Reverse(exps)

	var b strings.Builder
	for i, exp := range exps {
		c := p.terms[exp]
		if c.Sign() == 0 {
			continue
		}
		term := formatPiTerm(ratAbs(c), exp)
		switch {
		case i == 0 && c.Sign() < 0:
			b.WriteString("-" + term)
		case i == 0:
			b.WriteString(term)
		case c.Sign() < 0:
			b.WriteString(" - " + term)
		default:
			b.WriteString(" + " + term)
		}
	}
	return b.String()
}

func formatPiTerm(abs *big.Rat, exp int) string {
	if exp == 0 {
		return ratString(abs)
	}
	num := abs.Num().String()
	den := abs.Denom()
	body := "pi"
	if num != "1" {
		body = num + "*pi"
	}
	if exp > 1 {
		body += "^" + strconv.Itoa(exp)
	}
	if den.Cmp(big.NewInt(1)) != 0 {
		body += "/" + den.String()
	}
	return body
}

func formatPiPolyApprox(p piPoly) string {
	if p.isZero() {
		return "0"
	}
	sum := 0.0
	for exp, c := range p.terms {
		cf, _ := c.Float64()
		sum += cf * math.Pow(math.Pi, float64(exp))
	}
	return strconv.FormatFloat(sum, 'g', 6, 64)
}

// evalPiPoly evalúa una expresión como polinomio exacto en π. Admite
// números, fracciones, sumas, productos, potencias enteras no negativas y
// divisiones por números racionales.
func evalPiPoly(e Expr) (piPoly, error) {
	switch n := e.(type) {
	case Num:
		r, err := ratParse(n.Text)
		if err != nil {
			return piPoly{}, err
		}
		return piPolyFromRat(r), nil
	case Const:
		if n.Name == "pi" {
			return piPolyPi(), nil
		}
		return piPoly{}, fmt.Errorf("constante no soportada: %q", n.Name)
	case Neg:
		p, err := evalPiPoly(n.X)
		if err != nil {
			return piPoly{}, err
		}
		return p.neg(), nil
	case Add:
		return evalPiPolyAdd(n)
	case Mul:
		return evalPiPolyMul(n)
	case Div:
		return evalPiPolyDiv(n)
	case Pow:
		return evalPiPolyPow(n)
	default:
		return piPoly{}, errors.New("solo se admiten números, fracciones, potencias enteras y pi")
	}
}

func evalPiPolyAdd(n Add) (piPoly, error) {
	out := newPiPoly()
	for _, term := range n.Terms {
		p, err := evalPiPoly(term)
		if err != nil {
			return piPoly{}, err
		}
		out = out.add(p)
	}
	return out, nil
}

func evalPiPolyMul(n Mul) (piPoly, error) {
	out := piPolyFromRat(ratOne())
	for _, factor := range n.Factors {
		p, err := evalPiPoly(factor)
		if err != nil {
			return piPoly{}, err
		}
		out = out.mul(p)
	}
	return out, nil
}

func evalPiPolyDiv(n Div) (piPoly, error) {
	num, err := evalPiPoly(n.Num)
	if err != nil {
		return piPoly{}, err
	}
	den, err := evalPiPoly(n.Den)
	if err != nil {
		return piPoly{}, err
	}
	denRat, ok := den.constant()
	if !ok {
		return piPoly{}, errors.New("solo se permite dividir por números racionales")
	}
	if denRat.Sign() == 0 {
		return piPoly{}, errors.New("división por cero")
	}
	inv := new(big.Rat).Inv(denRat)
	return num.scale(inv), nil
}

func evalPiPolyPow(n Pow) (piPoly, error) {
	base, err := evalPiPoly(n.Base)
	if err != nil {
		return piPoly{}, err
	}
	expPoly, err := evalPiPoly(n.Exp)
	if err != nil {
		return piPoly{}, err
	}
	expRat, ok := expPoly.constant()
	if !ok {
		return piPoly{}, errors.New("el exponente debe ser un entero no negativo")
	}
	exp, ok := ratInt64(expRat)
	if !ok || exp < 0 {
		return piPoly{}, errors.New("el exponente debe ser un entero no negativo")
	}
	if exp > 1000 {
		return piPoly{}, errors.New("exponente demasiado grande")
	}
	return base.pow(int(exp)), nil
}

const maxPiSignTerms = 512

// piPolySign determina exactamente el signo de p(π). Como π es
// trascendente, un polinomio no nulo con coeficientes racionales nunca se
// anula en π; se usan cotas racionales de π cada vez más ajustadas.
func piPolySign(p piPoly) (int, error) {
	if p.isZero() {
		return 0, nil
	}
	if r, ok := p.constant(); ok {
		return r.Sign(), nil
	}
	for terms := 8; terms <= maxPiSignTerms; terms *= 2 {
		lo, hi := piRationalBounds(terms)
		if sign, ok := piPolyIntervalSign(p, lo, hi); ok {
			return sign, nil
		}
	}
	return 0, errors.New("no se pudo determinar el signo de la expresión con pi")
}

func piPolyIntervalSign(p piPoly, lo, hi *big.Rat) (int, bool) {
	sumLo, sumHi := ratZero(), ratZero()
	for exp, c := range p.terms {
		termLo := ratMul(c, ratPowNonNeg(lo, exp))
		termHi := ratMul(c, ratPowNonNeg(hi, exp))
		if termLo.Cmp(termHi) > 0 {
			termLo, termHi = termHi, termLo
		}
		sumLo = ratAdd(sumLo, termLo)
		sumHi = ratAdd(sumHi, termHi)
	}
	if sumLo.Sign() > 0 {
		return 1, true
	}
	if sumHi.Sign() < 0 {
		return -1, true
	}
	return 0, false
}

func ratPowNonNeg(r *big.Rat, exp int) *big.Rat {
	if exp == 0 {
		return ratOne()
	}
	num := new(big.Int).Exp(r.Num(), big.NewInt(int64(exp)), nil)
	den := new(big.Int).Exp(r.Denom(), big.NewInt(int64(exp)), nil)
	return new(big.Rat).SetFrac(num, den)
}

func piRationalBounds(terms int) (lo, hi *big.Rat) {
	lo5, hi5 := atanInvBounds(5, terms)
	lo239, hi239 := atanInvBounds(239, terms)
	lo = ratSub(
		ratMul(ratFromInt64(16), lo5),
		ratMul(ratFromInt64(4), hi239),
	)
	hi = ratSub(
		ratMul(ratFromInt64(16), hi5),
		ratMul(ratFromInt64(4), lo239),
	)
	return lo, hi
}

// atanInvBounds acota arctan(1/n) con la serie alterna de Machin. La suma
// parcial y la suma parcial más el siguiente término encierran el valor
// exacto de la serie.
func atanInvBounds(n int64, terms int) (lo, hi *big.Rat) {
	sum := ratZero()
	pow := big.NewInt(n)
	n2 := big.NewInt(n * n)
	for k := range terms {
		denom := new(big.Int).Mul(big.NewInt(int64(2*k+1)), pow)
		term := new(big.Rat).SetFrac(big.NewInt(1), denom)
		if k%2 == 1 {
			term.Neg(term)
		}
		sum.Add(sum, term)
		pow.Mul(pow, n2)
	}
	denom := new(big.Int).Mul(big.NewInt(int64(2*terms+1)), pow)
	next := new(big.Rat).SetFrac(big.NewInt(1), denom)
	if terms%2 == 1 {
		next.Neg(next)
	}
	other := new(big.Rat).Add(sum, next)
	if sum.Cmp(other) <= 0 {
		return new(big.Rat).Set(sum), new(big.Rat).Set(other)
	}
	return new(big.Rat).Set(other), new(big.Rat).Set(sum)
}
