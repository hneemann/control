package polynomial

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/hneemann/control/graph"
	"github.com/hneemann/parser2/funcGen"
	"github.com/hneemann/parser2/value"
	"github.com/hneemann/parser2/value/export"
	"github.com/hneemann/parser2/value/export/xmlWriter"
	"log"
	"math"
	"math/cmplx"
	"strconv"
	"strings"
)

const eps = 1e-10

type Polynomial []float64

var _ export.ToHtmlInterface = Polynomial{}

func (p Polynomial) Degree() int {
	return len(p) - 1
}

func (p Polynomial) Eval(x float64) float64 {
	var result float64
	var xPower float64 = 1
	for _, c := range p {
		result += c * xPower
		xPower *= x
	}
	return result
}

func (p Polynomial) EvalCplx(s complex128) complex128 {
	var result complex128
	var sPower complex128 = 1
	for _, c := range p {
		result += complex(c, 0) * sPower
		sPower *= s
	}
	return result
}

func (p Polynomial) String() string {
	if p.IsZero() {
		return "0"
	}
	result := ""
	for i := range p {
		n := len(p) - i - 1
		c := p[n]
		if math.Abs(c) > eps {
			neg := false
			if c < 0 {
				neg = true
			}
			c = math.Abs(c)
			if neg || i > 0 {
				if neg {
					result += "-"
				} else {
					result += "+"
				}
			}
			if c != 1 || n == 0 {
				result += strconv.FormatFloat(c, 'g', -1, 64)
				if n != 0 {
					result += "*"
				}
			}
			switch n {
			case 0:
			case 1:
				result += "s"
			default:
				result += fmt.Sprintf("s^%d", n)
			}
		}
	}
	return result
}

func (p Polynomial) ToUnicode() string {
	if p.IsZero() {
		return "0"
	}
	b := bytes.Buffer{}
	for i := range p {
		n := len(p) - i - 1
		c := p[n]
		factorAbs := export.NewFormattedFloat(math.Abs(c), 6)
		if !factorAbs.IsZero() {
			if c < 0 || i > 0 {
				if c < 0 {
					b.WriteRune('-')
				} else {
					b.WriteRune('+')
				}
			}
			if !factorAbs.IsOne() || n == 0 {
				b.WriteString(factorAbs.Unicode())
			}
			switch n {
			case 0:
			case 1:
				b.WriteRune('s')
			default:
				b.WriteRune('s')
				b.WriteString(export.ExpStr(n))
			}
		}
	}
	return b.String()
}

func (p Polynomial) ToHtml(_ funcGen.Stack[value.Value], w *xmlWriter.XMLWriter) error {
	w.Open("math").
		Attr("xmlns", "http://www.w3.org/1998/Math/MathML")

	w.Open("mstyle").
		Attr("displaystyle", "true").
		Attr("scriptlevel", "0")

	p.ToMathML(w)

	w.Close()
	w.Close()
	return nil
}

func (p Polynomial) ToMathML(w *xmlWriter.XMLWriter) {
	if p.IsZero() {
		w.Open("mn").Write("0").Close()
		return
	}
	w.Open("mrow")
	for i := range p {
		n := len(p) - i - 1
		c := p[n]
		factorAbs := export.NewFormattedFloat(math.Abs(c), 6)
		if !factorAbs.IsZero() {
			if c < 0 || i > 0 {
				if c < 0 {
					w.Open("mo").Write("-").Close()
				} else {
					w.Open("mo").Write("+").Close()
				}
			}
			if !factorAbs.IsOne() || n == 0 {
				factorAbs.MathMl(w)
			}
			switch n {
			case 0:
			case 1:
				w.Open("mi").Write("s").Close()
			default:
				w.Open("msup")
				w.Open("mi").Write("s").Close()
				w.Open("mn").Write(strconv.Itoa(n)).Close()
				w.Close()
			}
		}
	}
	w.Close()
}

func (p Polynomial) ToLaTeX(w *bytes.Buffer) {
	if p.IsZero() {
		w.WriteString("0")
		return
	}
	for i := range p {
		n := len(p) - i - 1
		c := p[n]
		factorAbs := export.NewFormattedFloat(math.Abs(c), 6)
		if !factorAbs.IsZero() {
			if c < 0 || i > 0 {
				if c < 0 {
					w.WriteRune('-')
				} else {
					w.WriteRune('+')
				}
			}
			if !factorAbs.IsOne() || n == 0 {
				w.WriteString(factorAbs.LaTeX())
			}
			switch n {
			case 0:
			case 1:
				w.WriteRune('s')
			default:
				w.WriteString(fmt.Sprintf("s^{%d}", n))
			}
		}
	}
}

func (p Polynomial) Derivative() Polynomial {
	if len(p) <= 1 {
		return Polynomial{0}
	}
	result := make(Polynomial, len(p)-1)
	for i := 1; i < len(p); i++ {
		result[i-1] = float64(i) * p[i]
	}
	return result
}

func (p Polynomial) Add(q Polynomial) Polynomial {
	if len(p) >= len(q) {
		result := make(Polynomial, len(p))
		copy(result, p)
		for i := range q {
			result[i] += q[i]
		}
		return result.Canonical()
	} else {
		return q.Add(p)
	}
}

func (p Polynomial) Mul(q Polynomial) Polynomial {
	result := make(Polynomial, p.Degree()+q.Degree()+1)
	for i := range p {
		for j := range q {
			result[i+j] += p[i] * q[j]
		}
	}
	return result.Canonical()
}

func (p Polynomial) MulFloat(f float64) Polynomial {
	mp := make(Polynomial, len(p))
	copy(mp, p)
	for i := range p {
		mp[i] *= f
	}
	return mp.Canonical()
}

func (p Polynomial) DivFloat(f float64) Polynomial {
	mp := make(Polynomial, len(p))
	copy(mp, p)
	for i := range p {
		mp[i] /= f
	}
	return mp.Canonical()
}

func (p Polynomial) AddFloat(f float64) Polynomial {
	mp := make(Polynomial, len(p))
	copy(mp, p)
	mp[0] += f
	return mp.Canonical()
}

// Normalize returns a normalized polynomial, which is the same polynomial
// divided by its leading coefficient. This makes the leading coefficient 1.
func (p Polynomial) Normalize() (Polynomial, float64) {
	poly := p.Canonical()
	mp := make(Polynomial, len(poly))

	dif := poly[len(poly)-1]
	copy(mp, poly)
	for i := range poly {
		mp[i] /= dif
	}
	return mp, dif
}

func (p Polynomial) Scale(f float64) Polynomial {
	poly := p.Canonical()
	mp := make(Polynomial, len(poly))

	s := 1.0
	for i := range poly {
		mp[i] = poly[i] * s
		s *= f
	}
	return mp
}

// NormalizeTail returns a normalized polynomial, which is the same polynomial
// divided by its lowest non-zero coefficient.
func (p Polynomial) NormalizeTail() (Polynomial, float64) {
	poly := p.Canonical()
	for i := range poly {
		if math.Abs(poly[i]) > eps {
			mp := make(Polynomial, len(poly))
			dif := poly[i]
			copy(mp, poly)
			for i := range poly {
				mp[i] /= dif
			}
			return mp, dif
		}
	}
	return p, 1
}

func (p Polynomial) Div(q Polynomial) (Polynomial, Polynomial, error) {
	if q.IsZero() {
		return Polynomial{}, Polynomial{}, errors.New("division by zero")
	}
	degP := p.Degree()
	degQ := q.Degree()
	if degP < degQ {
		return Polynomial{}, p, nil
	}
	result := make(Polynomial, degP-degQ+1)
	remainder := make(Polynomial, len(p))
	copy(remainder, p)
	for i := degP - degQ; i >= 0; i-- {
		result[i] = remainder[i+degQ] / q[degQ]
		for j := degQ; j >= 0; j-- {
			remainder[i+j] -= q[j] * result[i]
		}
	}
	return result, remainder.Canonical(), nil
}

func (p Polynomial) Pow(n int) Polynomial {
	if n < 0 {
		panic("negative exponent")
	}
	result := Polynomial{1}
	for i := 0; i < n; i++ {
		result = result.Mul(p)
	}
	return result
}

// Canonical returns a canonical form of the polynomial, which
// is the same polynomial without leading zeros.
func (p Polynomial) Canonical() Polynomial {
	for i := len(p) - 1; i >= 0; i-- {
		if math.Abs(p[i]) > 1e-15 {
			return p[:i+1]
		}
	}
	return Polynomial{0}
}

func (p Polynomial) Equals(b Polynomial) bool {
	if len(p) != len(b) {
		return false
	}
	for i := range p {
		if math.Abs(p[i]-b[i]) > eps {
			return false
		}
	}
	return true
}

// IsZero checks if the polynomial is equal to 0.
func (p Polynomial) IsZero() bool {
	return len(p) == 0 || (len(p) == 1 && math.Abs(p[0]) < eps)
}

// IsOne checks if the polynomial is equal to 1.
func (p Polynomial) IsOne() bool {
	return len(p) == 1 && math.Abs(p[0]-1) < eps
}

// IsSum checks if the polynomial is a sum of at least two terms.
func (p Polynomial) IsSum() bool {
	n := 0
	for i := range p {
		if math.Abs(p[i]) > eps {
			n++
			if n > 1 {
				return true
			}
		}
	}
	return false
}

type Roots struct {
	roots  []complex128
	factor float64
}

func NewRoots(roots ...complex128) Roots {
	return Roots{roots: roots, factor: 1}
}

// Roots calculates the roots of the polynomial p. It returns a Roots struct
// containing the roots and the leading coefficient of the polynomial.
// If there are complex roots, only the root with the positive imaginary part is returned.
func (p Polynomial) Roots() (Roots, error) {
	return p.rootsNewton()
}

func (p Polynomial) rootsNewton() (Roots, error) {
	if len(p) == 0 {
		return Roots{}, errors.New("no coefficients given")
	}
	if math.Abs(p[len(p)-1]) < eps {
		return Roots{}, errors.New("not canonical")
	}

	if math.Abs(p[0]) < eps {
		np := p[1:]
		r, err := np.Roots()
		if err != nil {
			return Roots{}, err
		}
		r.roots = append(r.roots, 0)
		return r, nil
	}

	if len(p) <= 3 {
		return p.rootUpToThree()
	}

	zero, err := p.findRootNewton(1e-9)
	if err != nil {
		return Roots{}, err
	}
	rp := FromRoot(zero)
	var np Polynomial
	np, _, err = p.Div(rp)
	if err != nil {
		return Roots{}, err
	}
	var r Roots
	r, err = np.Roots()
	if err != nil {
		return Roots{}, err
	}
	r.roots = append(r.roots, zero)
	return r, nil
}

var startPoints = []complex128{complex(1, 1), complex(-2, 1), complex(10, 4)}

func (p Polynomial) findRootNewton(zEps float64) (complex128, error) {
	pSearch, _ := p.Normalize()
	deriv := pSearch.Derivative()
	for i, z := range startPoints {
		var f complex128
		var lastz complex128
		for range 1000 {
			f = pSearch.EvalCplx(z)
			if cmplx.Abs(z-lastz) < eps && cmplx.Abs(f) < zEps {
				return cleanUp(z), nil
			}
			lastz = z
			z = z - f/deriv.EvalCplx(z)
		}
		z = cleanUp(z)

		if cmplx.Abs(f) < zEps {
			return cleanUp(z), nil
		}

		log.Println("Newton: no convergence for start point", i)
	}
	return 0, fmt.Errorf("no root found in Newton solver: no convergence in %v", p)
}

func cleanUp(z complex128) complex128 {
	absImag := math.Abs(imag(z))
	if absImag < 1e-7 {
		return complex(real(z), 0)
	}
	return complex(real(z), absImag)
}

func (p Polynomial) rootUpToThree() (Roots, error) {
	switch len(p) {
	case 1:
		return Roots{roots: nil, factor: p[0]}, nil
	case 2:
		return Roots{roots: []complex128{complex(-p[0]/p[1], 0)}, factor: p[1]}, nil
	case 3:
		a, b, c := p[2], p[1], p[0]
		d := b*b - 4*a*c
		if d < 0 {
			sqrtD := math.Sqrt(-d)
			return Roots{roots: []complex128{complex(-b/(2*a), math.Abs(sqrtD/(2*a)))}, factor: a}, nil
		}
		sqrtD := math.Sqrt(d)
		return Roots{roots: []complex128{complex((-b+sqrtD)/(2*a), 0), complex((-b-sqrtD)/(2*a), 0)}, factor: a}, nil
	default:
		return Roots{}, errors.New("polynomial degree is greater than 3, use Roots() method")
	}
}

// see: Oliver Aberth, "Iteration Methods for Finding all Zeros of
// a Polynomial Simultaneously" MATHEMATICS OF COMPUTATION, VOLUME 27, NUMBER 122, APRIL, 1973
func (p Polynomial) rootsAberth() (Roots, error) {
	if len(p) == 0 {
		return Roots{}, errors.New("no coefficients given")
	}
	if math.Abs(p[len(p)-1]) < eps {
		return Roots{}, errors.New("not canonical")
	}

	if math.Abs(p[0]) < eps {
		np := p[1:]
		r, err := np.rootsAberth()
		if err != nil {
			return Roots{}, err
		}
		r.roots = append(r.roots, 0)
		return r, nil
	}

	if len(p) <= 3 {
		return p.rootUpToThree()
	}

	maxR := 1.0
	n := len(p) - 1
	for i := 0; i < n; i++ {
		r := math.Abs(p[i] / p[n])
		if r > maxR {
			maxR = r
		}
	}

	z := make([]complex128, n)

	for i := 0; i < n; i++ {
		angle := 2 * math.Pi * (float64(i) + 0.25) / float64(n+2) // breaking symmetry to avoid convergence issues
		z[i] = complex(-p[n]/float64(n)+maxR*math.Cos(angle)/2, maxR*math.Sin(angle)/2)
	}

	d := p.Derivative()
	w := make([]complex128, n)

	for range 100 {
		for i := 0; i < n; i++ {
			fa := p.EvalCplx(z[i]) / d.EvalCplx(z[i])
			m := complex(0, 0)
			for k := 0; k < n; k++ {
				if i != k {
					m += 1 / (z[i] - z[k])
				}
			}
			w[i] = fa / (1 - fa*m)
		}
		maxW := 0.0
		for k := 0; k < n; k++ {
			z[k] -= w[k]
			maxW = max(maxW, math.Abs(real(w[k])), math.Abs(imag(w[k])))
		}

		if maxW < eps {
			return Roots{roots: cleanUpAberth(z), factor: p[n]}, nil
		}
	}

	// probably a precision issue (zeros are calculated, but maxW stays larger eps)
	areZeros := true
	for k := 0; k < n; k++ {
		pv := cmplx.Abs(p.EvalCplx(z[k]))
		if pv > eps {
			areZeros = false
			break
		}
	}
	if areZeros {
		return Roots{roots: cleanUpAberth(z), factor: p[n]}, nil
	} else {
		return Roots{}, fmt.Errorf("no root found in Aberth solver: no convergence in %v", p)
	}

}

func cleanUpAberth(z []complex128) []complex128 {
	var r []complex128
	for _, zz := range z {
		if math.Abs(imag(zz)) < 1e-7 {
			r = append(r, complex(real(zz), 0))
		} else if imag(zz) > 0 {
			r = append(r, zz)
		}
	}
	return r
}

func FromRoot(zero complex128) Polynomial {
	if math.Abs(imag(zero)) < eps {
		return Polynomial{-real(zero), 1}
	} else {
		return Polynomial{real(zero)*real(zero) + imag(zero)*imag(zero), -2 * real(zero), 1}
	}
}

func Equals(a, b complex128) bool {
	return math.Abs(real(a)-real(b)) < 1e-6 &&
		math.Abs(imag(a)-imag(b)) < 1e-6
}

func (r Roots) Valid() bool {
	return r.factor != 0
}

func (r Roots) Polynomial() Polynomial {
	p := Polynomial{r.factor}
	for _, root := range r.roots {
		m := FromRoot(root)
		p = p.Mul(m)
	}
	return p
}

func (r Roots) MulFloat(k float64) Roots {
	return Roots{
		roots:  r.roots,
		factor: r.factor * k,
	}
}

func (r Roots) Real(a, b float64) (Roots, error) {
	if a == 0 {
		return Roots{}, errors.New("not a real root")
	}
	return Roots{
		roots:  append(r.roots, complex(-b/a, 0)),
		factor: r.factor * a,
	}, nil
}

func (r Roots) Complex(a, b, c float64) (Roots, error) {
	if a == 0 {
		return r.Real(b, c)
	}
	d := b*b - 4*a*c
	if d < 0 {
		sqrtD := math.Sqrt(-d)
		z := complex(-b/(2*a), math.Abs(sqrtD/(2*a)))
		return Roots{
			roots:  append(r.roots, z),
			factor: r.factor * a,
		}, nil
	} else {
		sqrtD := math.Sqrt(d)
		z1 := complex((-b-sqrtD)/(2*a), 0)
		z2 := complex((-b+sqrtD)/(2*a), 0)
		return Roots{
			roots:  append(r.roots, z1, z2),
			factor: r.factor * a,
		}, nil
	}
}

func (r Roots) String() string {
	var b strings.Builder
	if math.Abs(1-r.factor) > eps || len(r.roots) == 0 {
		b.WriteString(strconv.FormatFloat(r.factor, 'g', -1, 64))
	}
	for _, root := range r.roots {
		if b.Len() > 0 {
			b.WriteString("*")
		}
		if cmplx.Abs(root) < eps {
			b.WriteString("s")
		} else {
			p := FromRoot(root)
			b.WriteString("(")
			b.WriteString(p.String())
			b.WriteString(")")
		}
	}
	return b.String()
}

func (r Roots) ToMathML(w *xmlWriter.XMLWriter) {
	w.Open("mrow")
	parenthesize := len(r.roots) > 1
	if math.Abs(1-r.factor) > eps || len(r.roots) == 0 {
		export.NewFormattedFloat(r.factor, 6).MathMl(w)
		parenthesize = true
	}
	for _, root := range r.roots {
		if cmplx.Abs(root) < eps {
			w.Open("mi").Write("s").Close()
		} else {
			w.Open("mrow")
			if parenthesize {
				w.Open("mo").Write("(").Close()
			}
			FromRoot(root).ToMathML(w)
			if parenthesize {
				w.Open("mo").Write(")").Close()
			}
			w.Close()
		}
	}
	w.Close()
}

func (r Roots) ToLaTeX(w *bytes.Buffer) {
	parenthesize := len(r.roots) > 1
	if math.Abs(1-r.factor) > eps || len(r.roots) == 0 {
		w.WriteString(export.NewFormattedFloat(r.factor, 6).LaTeX())
		parenthesize = true
	}
	for _, root := range r.roots {
		if cmplx.Abs(root) < eps {
			w.WriteString("s")
		} else {
			if parenthesize {
				w.WriteString("(")
			}
			FromRoot(root).ToLaTeX(w)
			if parenthesize {
				w.WriteString(")")
			}
		}
	}
}

func (r Roots) parenthesize() bool {
	parenthesize := len(r.roots) > 1
	if math.Abs(1-r.factor) > eps || len(r.roots) == 0 {
		parenthesize = true
	}
	return parenthesize
}

func (r Roots) ToUnicode(w *bytes.Buffer) {
	parenthesize := len(r.roots) > 1
	if math.Abs(1-r.factor) > eps || len(r.roots) == 0 {
		w.WriteString(export.NewFormattedFloat(r.factor, 6).LaTeX())
		parenthesize = true
	}
	for _, root := range r.roots {
		if cmplx.Abs(root) < eps {
			w.WriteString("s")
		} else {
			if parenthesize {
				w.WriteString("(")
			}
			w.WriteString(FromRoot(root).ToUnicode())
			if parenthesize {
				w.WriteString(")")
			}
		}
	}
}

func (r Roots) Mul(b Roots) Roots {
	return Roots{
		roots:  append(r.roots, b.roots...),
		factor: r.factor * b.factor,
	}
}

func (r Roots) NumComplex() int {
	n := 0
	for _, root := range r.roots {
		if math.Abs(imag(root)) > eps {
			n++
		}
	}
	return n
}

func (r Roots) Equals(b Roots) bool {
	if math.Abs(r.factor-b.factor) > eps {
		return false
	}
	if len(r.roots) != len(b.roots) {
		return false
	}
	for i := range r.roots {
		if !Equals(r.roots[i], b.roots[i]) {
			return false
		}
	}
	return true
}

func (r Roots) reduce(poles Roots) (Roots, Roots, bool) {
	nZeros := Roots{factor: r.factor}
	nPoles := Roots{factor: poles.factor, roots: append([]complex128{}, poles.roots...)}
	success := false
	for _, z := range r.roots {
		found := -1
		for i, p := range nPoles.roots {
			if Equals(z, p) {
				found = i
				break
			}
		}
		if found < 0 {
			nZeros.roots = append(nZeros.roots, z)
		} else {
			nPoles.roots = append(nPoles.roots[:found], nPoles.roots[found+1:]...)
			success = true
		}
	}
	return nZeros, nPoles, success
}

func (r Roots) Count() int {
	c := 0
	for _, root := range r.roots {
		if math.Abs(imag(root)) < eps {
			c++
		} else {
			c += 2
		}
	}
	return c
}

func (r Roots) ToPoints() []graph.Point {
	var points []graph.Point
	for _, ro := range r.roots {
		points = append(points, graph.Point{X: real(ro), Y: imag(ro)})
		if math.Abs(imag(ro)) > eps {
			points = append(points, graph.Point{X: real(ro), Y: -imag(ro)})
		}
	}
	return points
}
