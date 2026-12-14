package polynomial

import (
	"github.com/hneemann/control/graph"
	"github.com/hneemann/parser2/funcGen"
	"github.com/hneemann/parser2/value"
	"github.com/hneemann/parser2/value/export/xmlWriter"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSimple(t *testing.T) {

	s := NewNonLinearSystem().
		AddBlock([]string{}, []string{"w"}, Const(1)).
		AddBlock([]string{"ul"}, []string{"y"}, BlockLinear(&Linear{
			Numerator:   Polynomial{70},
			Denominator: NewRoots(complex(-1, 0), complex(-2, 0), complex(-2.5, 0)).Polynomial(),
		})).
		AddBlock([]string{"e"}, []string{"u"}, BlockLinear(Must(PID(0.3, 1.14, 0.77, 0.05)))).
		AddBlock([]string{"w", "y"}, []string{"e"}, Sub()).
		AddBlock([]string{"u"}, []string{"ul"}, Limit(0, 0.8))

	err := s.initialize()
	assert.NoError(t, err)

	data, err := s.run(100, 0, 0)
	assert.NoError(t, err)

	p := graph.Chart{Y: graph.AxisDescription{Bounds: graph.NewBounds(-0.2, 2)}}

	for n, name := range s.signals {
		style := graph.GetColor(n)
		p.AddContent(graph.Scatter{
			Points:         data.toPoints(0, n+1),
			ShapeLineStyle: graph.ShapeLineStyle{LineStyle: style},
			Title:          name,
		}, false)
		n++
	}

	assert.NoError(t, err)
	svg := graph.NewSVG(&graph.DefaultContext, xmlWriter.New())
	assert.NoError(t, p.DrawTo(svg))
	assert.NoError(t, svg.Close())

}

func TestIntegration(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		expected float64
		limit    float64
	}{
		{name: "PT2", code: `
func PT2_Calculated(T,d)
  let w0 = 1/T;
  let we = w0*sqrt(1-d*d);
  let phi = acos(d);
  t->if t<0 then 0
            else 1-exp(-w0*d*t)/sqrt(1-d*d)*sin(we*t+phi);

func PT2_Simulated(T,d)
  let g = 1/(T*T*s^2+2*T*d*s+1);
  g.simStep(40);

let T=1;
let d=0.1;

let calcFunc = PT2_Calculated(T,d);
let simData  = PT2_Simulated(T,d);
let maxError = simData.minMax(e->e.y-calcFunc(e.x)).max;

maxError`, expected: 0, limit: 1e-4},
		{name: "PT2,d=1", code: `
let T=1;

func calcFunc(t)
  1-exp(-t/T)-t*exp(-t/T)/T;

let PT1 = nonLinearSystem()
   .in("w")
   .block(["w","y"], (w,y)->(w-y)/T, "dy")
   .integrate("dy", "y")
   .out("y");

let simData = nonLinearSystem()
   .in(1, "w")
   .block("w", PT1, "ys")
   .block("ys", PT1, "y")
   .sim(10);

let maxError = simData.y.minMax(e->e.y-calcFunc(e.x)).max;

maxError`, expected: 0, limit: 1e-5},
		{name: "PT2,nonLin", code: `
func PT2_Calculated(T,d)
  let w0 = 1/T;
  let we = w0*sqrt(1-d*d);
  let phi = acos(d);
  t->if t<0 then 0
            else 1-exp(-w0*d*t)/sqrt(1-d*d)*sin(we*t+phi);

func PT2_Simulated(T,d)
  nonLinearSystem()
    .in(1,"w")
    .block(["w","vi1"], "-", "e0")
    .block(["e0","i2"], "-", "e")
    .block("e", 1/(T*T), "g")
    .integrate("g","i1")
    .integrate("i1","i2")
    .block("i1", 2*d*T, "vi1")
    .sim(40, 1e-6).i2;
  
let T=1;
let d=0.1;

let calcFunc = PT2_Calculated(T,d);
let simData  = PT2_Simulated(T,d);
let maxError = simData.minMax(e->e.y-calcFunc(e.x)).max;

maxError`, expected: 0, limit: 1e-5},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fu, _, err := Parser.Generate(test.code)
			assert.NoError(t, err, test.code)
			if fu != nil {
				res, err := fu(funcGen.NewEmptyStack[value.Value]())
				assert.NoError(t, err, test.code)
				fl, ok := res.ToFloat()
				assert.True(t, ok, test.code)
				assert.InDelta(t, test.expected, fl, test.limit, test.code)
			}
		})
	}
}
