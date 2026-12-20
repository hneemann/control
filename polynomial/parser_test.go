package polynomial

import (
	"github.com/hneemann/control/graph"
	"github.com/hneemann/control/graph/grParser"
	"github.com/hneemann/parser2/funcGen"
	"github.com/hneemann/parser2/value"
	"github.com/hneemann/parser2/value/export/xmlWriter"
	"github.com/stretchr/testify/assert"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestLinear(t *testing.T) {
	tests := []struct {
		name string
		exp  string
		res  any
	}{
		{name: "poly1", exp: "let p=poly(1,2,3); string(p)", res: value.String("3*s^2+2*s+1")},
		{name: "poly2", exp: "let p=poly(1,2,3); string(p.derivative())", res: value.String("6*s+2")},
		{name: "poly3", exp: "let p=poly(1,2,3); p(1)", res: value.Float(6)},
		{name: "poly4", exp: "let p1=poly(1,2,3);let p2=poly(1,3); string(p1*p2)", res: value.String("9*s^3+9*s^2+5*s+1")},
		{name: "poly5", exp: "let p=poly(1,0,1); string(p.roots())", res: value.String("[-0-j, -0+j]")},
		{name: "poly6", exp: "let p=poly(-1,0,1); string(p.roots())", res: value.String("[-1, 1]")},
		{name: "poly7", exp: "let p=poly(4,2)/2; string(p)", res: value.String("s+2")},
		{name: "poly8", exp: "let p=poly(4,2)/2.0; string(p)", res: value.String("s+2")},

		{name: "polyMul", exp: "let p=poly(2,1)*2; string(p)", res: value.String("2*s+4")},
		{name: "polyMul", exp: "let p=poly(2,1)*2.0; string(p)", res: value.String("2*s+4")},
		{name: "polyDiv", exp: "let p=2/poly(2,1); string(p)", res: value.String("2/(s+2)")},
		{name: "polyDiv", exp: "let p=2.0/poly(2,1); string(p)", res: value.String("2/(s+2)")},

		{name: "polyExp1", exp: "let p=poly(1,1)^2; string(p)", res: value.String("s^2+2*s+1")},
		{name: "polyExp2", exp: "let p=poly(1,1)^(-2); string(p)", res: value.String("1/(s^2+2*s+1)")},

		{name: "polySub1", exp: "let p=poly(4,2)-poly(1,1); string(p)", res: value.String("s+3")},
		{name: "polySub2", exp: "let p=poly(4,2)-1; string(p)", res: value.String("2*s+3")},
		{name: "polySub3", exp: "let p=1-poly(4,2); string(p)", res: value.String("-2*s-3")},
		{name: "polySub2", exp: "let p=poly(4,2)-1.0; string(p)", res: value.String("2*s+3")},
		{name: "polySub3", exp: "let p=1.0-poly(4,2); string(p)", res: value.String("-2*s-3")},

		{name: "polyAdd1", exp: "let p=1+poly(4,2); string(p)", res: value.String("2*s+5")},
		{name: "polyAdd2", exp: "let p=1.0+poly(4,2); string(p)", res: value.String("2*s+5")},

		{name: "polyFunc", exp: "let p=poly(4,2); p(2)", res: value.Float(8)},
		{name: "polyFunc", exp: "let p=poly(4,2); p(j)", res: Complex(complex(4, 2))},

		{name: "linMul", exp: "let l=(poly(4,2)/poly(1,1))*poly(3,1); string(l)", res: value.String("(2*s^2+10*s+12)/(s+1)")},
		{name: "linMul", exp: "let l=poly(3,1)*(poly(4,2)/poly(1,1)); string(l)", res: value.String("(2*s^2+10*s+12)/(s+1)")},
		{name: "linMul2", exp: "let l=(poly(4,2)/poly(1,1))*2.0; string(l)", res: value.String("(4*s+8)/(s+1)")},
		{name: "linMul3", exp: "let l=(poly(4,2)/poly(1,1))*2; string(l)", res: value.String("(4*s+8)/(s+1)")},

		{name: "linDiv1", exp: "let l=(poly(4,2)/poly(1,1))/2; string(l)", res: value.String("(2*s+4)/(2*s+2)")},
		{name: "linDiv1", exp: "let l=(poly(4,2)/poly(1,1))/2.0; string(l)", res: value.String("(2*s+4)/(2*s+2)")},
		{name: "linDiv2", exp: "let l=2/(poly(4,2)/poly(1,1)); string(l)", res: value.String("(2*s+2)/(2*s+4)")},
		{name: "linDiv3", exp: "let l=2.0/(poly(4,2)/poly(1,1)); string(l)", res: value.String("(2*s+2)/(2*s+4)")},

		{name: "linDiv3", exp: "let l=(poly(4,2)/poly(1,1))/poly(2,1); string(l)", res: value.String("(2*s+4)/(s^2+3*s+2)")},
		{name: "linDiv4", exp: "let l=poly(2,1)/(poly(4,2)/poly(1,1)); string(l)", res: value.String("(s^2+3*s+2)/(2*s+4)")},

		{name: "linDiv5", exp: "let l=(poly(4,2)/poly(1,1))/(poly(1,2)/poly(2,1)); string(l)", res: value.String("(2*s^2+8*s+8)/(2*s^2+3*s+1)")},

		{name: "linPoly", exp: "let n=poly(1,2); let d=poly(1,2,3);string((n/d))", res: value.String("(2*s+1)/(3*s^2+2*s+1)")},
		{name: "linPoly2", exp: "let l=(poly(1,2)/poly(1,3)); let d=l*poly(1,4);string(d)", res: value.String("(8*s^2+6*s+1)/(3*s+1)")},

		{name: "linFunc", exp: "let l=poly(3,1)/poly(1,1); l(1)", res: value.Float(2)},
		{name: "linFunc", exp: "let l=poly(3,1)/poly(1,1); l(j)", res: Complex(complex(2, -1))},

		{name: "linAdd1", exp: "string((poly(2,2)/poly(2,1))+1)", res: value.String("(3*s+4)/(s+2)")},
		{name: "linAdd1", exp: "string((poly(2,2)/poly(2,1))+1.0)", res: value.String("(3*s+4)/(s+2)")},
		{name: "linAdd1", exp: "string(1+(poly(2,2)/poly(2,1)))", res: value.String("(3*s+4)/(s+2)")},
		{name: "linAdd1", exp: "string(1.0+(poly(2,2)/poly(2,1)))", res: value.String("(3*s+4)/(s+2)")},

		{name: "linAdd1", exp: "string((poly(2,2)/poly(2,1))+(poly(1,1)/poly(3,1)))", res: value.String("(3*s^2+11*s+8)/(s^2+5*s+6)")},
		{name: "linAdd2", exp: "string((poly(2,2)/poly(2,1))+poly(1,1))", res: value.String("(s^2+5*s+4)/(s+2)")},
		{name: "linAdd2", exp: "string(poly(1,1)+(poly(2,2)/poly(2,1)))", res: value.String("(s^2+5*s+4)/(s+2)")},

		{name: "linSub1", exp: "string((poly(2,2)/poly(2,1))-(poly(1,1)/poly(3,1)))", res: value.String("(s^2+5*s+4)/(s^2+5*s+6)")},
		{name: "linSub2", exp: "string((poly(2,2)/poly(2,1))-poly(1,1))", res: value.String("(-s^2-s)/(s+2)")},
		{name: "linSub3", exp: "string(poly(1,1)-(poly(2,2)/poly(2,1)))", res: value.String("(s^2+s)/(s+2)")},

		{name: "linSub4", exp: "string(1-(poly(2,2)/poly(2,1)))", res: value.String("-s/(s+2)")},
		{name: "linSub5", exp: "string((poly(2,2)/poly(2,1))-1)", res: value.String("s/(s+2)")},
		{name: "linSub4", exp: "string(1.0-(poly(2,2)/poly(2,1)))", res: value.String("-s/(s+2)")},
		{name: "linSub5", exp: "string((poly(2,2)/poly(2,1))-1.0)", res: value.String("s/(s+2)")},

		{name: "linExp", exp: "string((poly(2,2)/poly(2,1))^2)", res: value.String("(4*s^2+8*s+4)/(s^2+4*s+4)")},
		{name: "linExp2", exp: "string((poly(2,2)/poly(2,1))^(-2))", res: value.String("(s^2+4*s+4)/(4*s^2+8*s+4)")},

		{name: "simple", exp: "string(12*(1+1/(1.5*s)+2*s))", res: value.String("(36*s^2+18*s+12)/(1.5*s)")},
		{name: "simple2", exp: "string(12*(1+1/(1.5*s)+2*s))", res: value.String("(36*s^2+18*s+12)/(1.5*s)")},
		{name: "pid", exp: "let kp=12;let ti=1.5;let td=2;let p=pid(kp,ti,td); string(p)", res: value.String("(36*s^2+18*s+12)/(1.5*s)")},

		{name: "loop", exp: "let g=(s+1)/(s^2+4*s+5); string(g.loop())", res: value.String("(s+1)/(s^2+5*s+6)")},
		{name: "evans", exp: "let g=(s+1)/(s^2+4*s+5); string(plot(g.evans(10)))", res: value.String("Chart: Scatter: Poles, Scatter: Zeros, Root Locus, Polar Grid, Asymptotes")},
		{name: "nyquist", exp: "let g=(s+1)/(s^2+4*s+5); string(plot(g.nyquist()))", res: value.String("Chart: Scatter: ω=0, Parameter curve, coordinate cross")},

		{name: "gMargin", exp: "let g=(s+0.2)/((s^2+2*s+10)*(s+4)*(s^2+0.2*s+0.1));10^(g.gMargin().gMargin/20)", res: value.Float(74.45626527211962)},
		{name: "pMargin", exp: "let g=74.45626527211962*(s+0.2)/((s^2+2*s+10)*(s+4)*(s^2+0.2*s+0.1));g.pMargin().pMargin/100", res: value.Float(0)},
		{name: "pMargin", exp: "let g=70*(s+0.2)/((s^2+2*s+10)*(s+4)*(s^2+0.2*s+0.1));g.pMargin().pMargin", res: value.Float(11.868562012450866)},

		{name: "bode-lin", exp: "let g=(s+0.2)/((s+1)*(s+2));string(g.bode())", res: value.String("[BodeAmplitude((s+0.2)/(s^2+3*s+2)), BodePhase((s+0.2)/(s^2+3*s+2))]")},
		{name: "bode-poly", exp: "let g=s+0.2;string(g.bode())", res: value.String("[BodeAmplitude(s+0.2), BodePhase(s+0.2)]")},
		{name: "bode-float", exp: "let g=0.2;string(g.bode())", res: value.String("[BodeAmplitude(0.2), BodePhase(0.2)]")},
		{name: "bode-int", exp: "let g=2;string(g.bode())", res: value.String("[BodeAmplitude(2), BodePhase(2)]")},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			fu, pure, err := Parser.Generate(test.exp)
			assert.True(t, pure, "expected pure function for expression: %s", test.exp)
			assert.NoError(t, err, test.exp)
			if fu != nil {
				res, err := fu(funcGen.NewEmptyStack[value.Value]())
				assert.NoError(t, err, test.exp)
				switch expected := test.res.(type) {
				case value.Float:
					f, ok := res.ToFloat()
					assert.True(t, ok)
					assert.InDelta(t, float64(expected), f, 1e-6, test.exp)
				case Complex:
					c, ok := res.(Complex)
					assert.True(t, ok)
					assert.InDelta(t, real(expected), real(c), 1e-6, test.exp)
					assert.InDelta(t, imag(expected), imag(c), 1e-6, test.exp)
				default:
					assert.Equal(t, test.res, res, test.exp)
				}
			}
		})
	}
}

func TestLinearRounding(t *testing.T) {
	tests := []struct {
		name string
		exp  string
		want *Linear
	}{
		{
			name: "linPoly3",
			exp:  "let n=poly(2,3,1); let d=poly(24,26,9,1);(n/d).reduce()",
			// (s+1)/((s+3)*(s+4)) = (s+1)/(12*s^2+7*s+1)
			want: &Linear{Numerator: Polynomial{1, 1}, Denominator: Polynomial{12, 7, 1}},
		},

		{name: "int", exp: `
let kp=10;
let ti=2;
let td=1;
let k=pid(kp,ti,td);
let g=(1.5*s)/((2*s+1)*(s+1)*(s^2+3*s+3.1));
let g0=k*g;
let gw=g0.reduce().loop();
gw
`,
			//30*(s^2+s+0.5)/(4*s^4+18*s^3+62.4*s^2+54.6*s+21.2)") externally checked
			want: &Linear{Numerator: Polynomial{15, 30, 30}, Denominator: Polynomial{21.2, 54.6, 62.4, 18, 4}},
		},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			fu, pure, err := Parser.Generate(test.exp)
			assert.True(t, pure, "expected pure function for expression: %s", test.exp)
			assert.NoError(t, err, test.exp)
			if fu != nil {
				res, err := fu(funcGen.NewEmptyStack[value.Value]())
				assert.NoError(t, err, test.exp)
				linear, ok := res.(*Linear)
				assert.True(t, ok)
				assert.True(t, test.want.Numerator.Equals(linear.Numerator))
				assert.True(t, test.want.Denominator.Equals(linear.Denominator))
			}
		})
	}
}

func TestComplex(t *testing.T) {
	tests := []struct {
		name string
		exp  string
		res  any
	}{
		{name: "add", exp: "2+j*3", res: Complex(complex(2, 3))},
		{name: "add3", exp: "2.0+j*3", res: Complex(complex(2, 3))},
		{name: "add", exp: "j*3+2", res: Complex(complex(2, 3))},
		{name: "add3", exp: "j*3+2.0", res: Complex(complex(2, 3))},
		{name: "add2", exp: "cmplx(1,2)+cmplx(3,4)", res: Complex(complex(4, 6))},
		{name: "sub1", exp: "cmplx(1,2)-cmplx(3,4)", res: Complex(complex(-2, -2))},
		{name: "sub2", exp: "2-j*3", res: Complex(complex(2, -3))},
		{name: "sub3", exp: "j*3-2", res: Complex(complex(-2, 3))},
		{name: "sub2", exp: "2.0-j*3", res: Complex(complex(2, -3))},
		{name: "sub3", exp: "j*3-2.0", res: Complex(complex(-2, 3))},
		{name: "mul", exp: "cmplx(1,2)*cmplx(3,4)", res: Complex(complex(-5, 10))},
		{name: "mul", exp: "2.0*cmplx(3,4)", res: Complex(complex(6, 8))},
		{name: "div", exp: "cmplx(1,2)/cmplx(3,4)", res: Complex(complex(11.0/25, 2.0/25))},
		{name: "div2", exp: "25*cmplx(1,2)/cmplx(3,4)", res: Complex(complex(11, 2))},
		{name: "div3", exp: "cmplx(1,2)/cmplx(3,4)*25", res: Complex(complex(11, 2))},
		{name: "div4", exp: "1/cmplx(1,2)", res: Complex(complex(0.2, -0.4))},
		{name: "div4", exp: "1.0/cmplx(1,2)", res: Complex(complex(0.2, -0.4))},
		{name: "div5", exp: "cmplx(1,2)/2", res: Complex(complex(0.5, 1))},
		{name: "div6", exp: "cmplx(1,2)/2.0", res: Complex(complex(0.5, 1))},
		{name: "exp1", exp: "cmplx(1,2)^cmplx(3,4)", res: Complex(complex(0.1290095940, 0.03392409290))},
		{name: "exp2", exp: "cmplx(1,2)^2", res: Complex(complex(-3, 4))},
		{name: "exp2", exp: "cmplx(1,2)^2.0", res: Complex(complex(-3, 4))},
		{name: "exp3", exp: "2^cmplx(1,2)", res: Complex(complex(0.3669139494, 1.966055480))},
		{name: "exp3", exp: "2.0^cmplx(1,2)", res: Complex(complex(0.3669139494, 1.966055480))},
		{name: "expf", exp: "exp(1)", res: value.Float(math.E)},
		{name: "expf2", exp: "exp(1.0)", res: value.Float(math.E)},
		{name: "expf3", exp: "exp(j*pi)", res: Complex(complex(-1, 0))},
		{name: "expf4", exp: "exp(j*pi/2)", res: Complex(complex(0, 1))},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			fu, pure, err := Parser.Generate(test.exp)
			assert.True(t, pure, "expected pure function for expression: %s", test.exp)
			assert.NoError(t, err, test.exp)
			if fu != nil {
				res, err := fu(funcGen.NewEmptyStack[value.Value]())
				assert.NoError(t, err, test.exp)
				switch expected := test.res.(type) {
				case Complex:
					f, ok := res.(Complex)
					assert.True(t, ok)
					assert.InDelta(t, real(expected), real(f), 1e-6, test.exp)
					assert.InDelta(t, imag(expected), imag(f), 1e-6, test.exp)
				case value.Float:
					f, ok := res.ToFloat()
					assert.True(t, ok)
					assert.InDelta(t, float64(expected), f, 1e-6, test.exp)
				default:
					assert.Equal(t, test.res, res, test.exp)
				}
			}
		})
	}
}

func TestSVGExport(t *testing.T) {
	tests := []struct {
		name string
		exp  string
		file string
	}{
		{name: "nyquist", exp: "let g=(s+1)/(s^2+4*s+5); plot(g.nyquist())"},
		{name: "nyquist2", exp: "plot(pid(1,1,1).nyquist())"},
		{name: "nyquist3", exp: "let g=60/((s+1)*(s+2)*(s+3)*(s+4));plot(g.nyquist()).zoom(0,0,10)"},
		{name: "bode", exp: "let g=(1.5*s+1)/((2*s+1)*(s+1)*(s^2+3*s+3.1));\nlet k=pid(12,1.5,1);\nplot(\n  g.bode(green,\"g\"),\n  k.bode(blue,\"k\"),\n  (k*g).bode(black,\"k*g\") )"},
		{name: "test", exp: "let p=numbers(10).map(i->[i,i*i]); plot(p.graph(),p.graph().line(green.darker(20).dash(10,10,2,10)))"},
		{name: "func", exp: "plot((x->sin(x)).graph().line(black).title(\"sin\"),(x->cos(x)).graph().line(red).title(\"cos\")).xBounds(0,2*pi)"},
		{name: "evans-zoom", exp: `
let g = (s^2+2.5*s+2.234)/((s+1)*(s+2)*(s)*(s+3)*(s+4));

let p = g.numerator()*g.denominator().derivative()-g.denominator()*g.numerator().derivative();
let r = p.roots().map(r->cmplx(r));
let cr = r.accept(r->r.imag()>1).single();

plot(
  g.evans(24),
  r.graph(c->c.real(),c->c.imag())
).zoom(cr.real(),cr.imag(),20)
`},

		// If modified, also modify the README.md
		{name: "bodeExample", exp: `
let g  = 70/((s+1)*(s+2)*(s+2.5));
let kp = 0.11;
let Ti = 2.0;
let k  = pid(kp,Ti);

plot(
  g.bode(green, "G"),
  k.bode(blue, "K"),
  (k*g).bode(black, "G_{0}")
)
`, file: "bode.svg"},
		// If modified, also modify the README.md
		{name: "evansExample", exp: `
let g = (s^2+2.5*s+2.225)/(s*(s+1)*(s+2)*(s+3)*(s+4));

plot(
  g.evans(150),
).xBounds(-4.5, 0.2)
 .yBounds(-2, 2)
`, file: "evans.svg"},

		// If modified, also modify the README.md
		{name: "rootLocusExample", exp: `
let G = 70/((s+1)*(s+2)*(s+2.5));

plot(
  text(-2.2, 1.9, "Root Locus Plot varying T_{I}"),
  (Ti->(pid(0.1,Ti)*G).loop()).rootLocus(0.1, 10, "T_{I}"),
).legendPos(-2.7,-1.4)
`, file: "rootLocus.svg"},
		// If modified, also modify the README.md
		{name: "solidOfRevolutionExample", exp: `
func sor(r, phi)
  vec(r*cos(phi), r*sin(phi), r^2);

plot3d(
  sor.solid3d()
     .uBounds(0, 3)
     .vBounds(0, 2*pi)
     .color(black.fill(red.darker(50)), red)
).xBounds(-4.5, 4.5)
 .yBounds(-4.5, 4.5)
 .zBounds( 0  , 9  )
`, file: "sor.svg"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			fu, pure, err := Parser.Generate(test.exp)
			assert.True(t, pure, "expected pure function for expression: %s", test.exp)
			assert.NoError(t, err, test.exp)
			if fu != nil {
				res, err := fu(funcGen.NewEmptyStack[value.Value]())
				assert.NoError(t, err, test.exp)

				image, ok := res.(grParser.ToImageInterface)
				assert.True(t, ok, "expected chart value for expression: %s", test.exp)

				xml := xmlWriter.New()
				svg := graph.NewSVG(&graph.DefaultContext, xml)
				err = image.ToImage().DrawTo(svg)
				assert.NoError(t, err, test.exp)
				err = svg.Close()
				assert.NoError(t, err, test.exp)

				if test.file != "" {
					if f, iErr := os.Create(filepath.Join(testFolder, test.file)); iErr == nil {
						defer f.Close()
						f.Write(xml.Bytes())
					}
				}
			}
		})
	}
}

func TestNelderMead(t *testing.T) {
	tests := []struct {
		name string
		exp  string
		res  []float64
	}{
		{name: "simple", exp: "( (x,y)->sqr(x-2)+sqr(y-1) ).nelderMead([0.1,0.1])", res: []float64{2, 1}},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			fu, pure, err := Parser.Generate(test.exp)
			assert.True(t, pure, "expected pure function for expression: %s", test.exp)
			assert.NoError(t, err, test.exp)
			if fu != nil {
				stack := funcGen.NewEmptyStack[value.Value]()
				res, err := fu(stack)
				assert.NoError(t, err, test.exp)
				m, ok := res.ToMap()
				assert.True(t, ok, test.exp)
				vec, ok := m.Get("vec")
				assert.True(t, ok, test.exp)
				vecList, ok := vec.ToList()
				assert.True(t, ok, test.exp)
				floatList, err := vecList.ToSlice(stack)
				assert.NoError(t, err, test.exp)
				assert.Equal(t, len(test.res), len(floatList), test.exp)
				for i, v := range test.res {
					f, ok := floatList[i].ToFloat()
					assert.True(t, ok, test.exp)
					assert.InDelta(t, v, f, 1e-6, test.exp)
				}
			}
		})
	}
}

func Test_toUniCode(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "#alpha", want: "⍺"},
		{name: "#blabla", want: "#blabla"},
		{name: "#blabla q", want: "#blablaq"},
		{name: "#blabla#blabla", want: "#blabla#blabla"},
		{name: "##", want: "#"},
		{name: "####", want: "##"},
		{name: "##a", want: "#a"},
		{name: "#omega", want: "ω"},
		{name: "###omega", want: "#ω"},
		{name: "#omega#s", want: "ωₛ"},
		{name: "#Omega", want: "Ω"},
		{name: "#Omega s", want: "Ωs"},
		{name: "#Omega#i", want: "Ωᵢ"},
		{name: "#Omega  s", want: "Ω s"},
		{name: "#Omega~s", want: "Ω s"},
		{name: "#alpha#beta", want: "⍺β"},
		{name: "#Phi#0", want: "Φ₀"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toUniCode(tt.name)
			assert.Equalf(t, tt.want, got, "toUniCode(%v)", tt.name)
		})
	}
}

func TestErrorBandEntrance(t *testing.T) {
	tests := []struct {
		name string
		exp  string
		res  float64
	}{
		{name: "e1", exp: "[[0,0],[1,1],[2,1]].errorBandEntrance(1,0.2,p->p[0],p->p[1])", res: 0.8},
		{name: "e2", exp: "[[0,2],[1,1],[2,1]].errorBandEntrance(1,0.2,p->p[0],p->p[1])", res: 0.8},
		{name: "e3", exp: "[[0,1],[1,1],[2,1]].errorBandEntrance(1,0.2,p->p[0],p->p[1])", res: 0},
		{name: "e4", exp: "[[0,1],[1,1],[2,2]].errorBandEntrance(1,0.2,p->p[0],p->p[1])", res: 2},
		{name: "s1", exp: "[[0,0],[1,1],[2,1]].errorBandEntrance(1,0.2)", res: 0.8},
		{name: "s2", exp: "[[0,2],[1,1],[2,1]].errorBandEntrance(1,0.2)", res: 0.8},
		{name: "s3", exp: "[[0,1],[1,1],[2,1]].errorBandEntrance(1,0.2)", res: 0},
		{name: "s4", exp: "[[0,1],[1,1],[2,2]].errorBandEntrance(1,0.2)", res: 2},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			fu, pure, err := Parser.Generate(test.exp)
			assert.True(t, pure, "expected pure function for expression: %s", test.exp)
			assert.NoError(t, err, test.exp)
			if fu != nil {
				res, err := fu(funcGen.NewEmptyStack[value.Value]())
				assert.NoError(t, err, test.exp)
				fl, ok := res.ToFloat()
				assert.True(t, ok, test.exp)
				assert.InDelta(t, test.res, fl, 1e-6, test.exp)
			}
		})
	}
}

func Test_addPrefix(t *testing.T) {
	tests := []struct {
		name string
		arg  float64
		want string
	}{
		{name: "simple", arg: 10, want: "10 "},
		{name: "nano", arg: 1e-9, want: "1 n"},
		{name: "nano2", arg: 100e-9, want: "100 n"},
		{name: "mu", arg: 1e-6, want: "1 μ"},
		{name: "mu1", arg: 100e-6, want: "100 μ"},
		{name: "milli", arg: 2e-3, want: "2 m"},
		{name: "kilo", arg: 2e3, want: "2 k"},
		{name: "kilo1", arg: 1e3, want: "1 k"},
		{name: "kilo2", arg: 20e3, want: "20 k"},
		{name: "kilo3", arg: 200e3, want: "200 k"},
		{name: "kilo4", arg: 2200, want: "2.2 k"},
		{name: "kilo5", arg: 470000, want: "470 k"},
		{name: "kilo6", arg: 680000, want: "680 k"},
		{name: "kilo7", arg: 680123, want: "680.1 k"},
		{name: "mega", arg: 2e6, want: "2 M"},
		{name: "giga", arg: 2e9, want: "2 G"},
		{name: "tera", arg: 2e12, want: "2 T"},

		{name: "s1", arg: 1e-18, want: "1 a"},
		{name: "s2", arg: 1e-19, want: "1e-19 "},
		{name: "s3", arg: 1e-26, want: "1e-26 "},

		{name: "l1", arg: 1e18, want: "1 E"},
		{name: "l2", arg: 1e19, want: "10 E"},
		{name: "l3", arg: 1e20, want: "100 E"},
		{name: "l4", arg: 1e21, want: "1e+21 "},

		{name: "b1", arg: 1000, want: "1 k"},
		{name: "b2", arg: 999, want: "999 "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, addPrefix(tt.arg), "addPrefix(%v)", tt.arg)
		})
	}
}
