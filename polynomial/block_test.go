package polynomial

import (
	"iter"
	"testing"

	"github.com/hneemann/control/graph"
	"github.com/hneemann/parser2/funcGen"
	"github.com/hneemann/parser2/value"
	"github.com/hneemann/parser2/value/export/xmlWriter"
	"github.com/stretchr/testify/assert"
)

func TestSimple(t *testing.T) {
	s, err := NewNonLinearSystem(
		[]SystemBlock{
			{[]string{}, []string{"w"}, Const(1)},
			{[]string{"ul"}, []string{"y"}, BlockLinear(&Linear{
				Numerator:   Polynomial{70},
				Denominator: NewRoots(complex(-1, 0), complex(-2, 0), complex(-2.5, 0)).Polynomial(),
			})},
			{[]string{"e"}, []string{"u"}, BlockLinear(Must(PID(0.3, 1.14, 0.77, 0.05)))},
			{[]string{"w", "y"}, []string{"e"}, Sub()},
			{[]string{"u"}, []string{"ul"}, Limit(0, 0.8)},
		}, nil,
	)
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

	svg := graph.NewSVG(&graph.DefaultContext, xmlWriter.New())
	assert.NoError(t, p.DrawTo(svg))
	assert.NoError(t, svg.Close())
}

func TestInitial(t *testing.T) {
	// pid-controller with initial value for y=1 and u=1 should keep y=1
	s, err := NewNonLinearSystem(
		[]SystemBlock{
			{[]string{}, []string{"w"}, Const(1)},
			{[]string{"w", "y"}, []string{"e"}, Sub()},
			{[]string{"e"}, []string{"u"}, Must(BlockPID(1, 1, 0))},
			{[]string{"u", "y"}, []string{"yp"}, Sub()},
			{[]string{"yp"}, []string{"y"}, Integrate()},
		}, map[string]float64{"y": 1, "u": 1},
	)
	assert.NoError(t, err)

	yIndex := -1
	for i, name := range s.signals {
		if name == "y" {
			yIndex = i + 1
			break
		}
	}
	assert.NotEqual(t, -1, yIndex)

	data, err := s.run(5, 0, 0)
	assert.NoError(t, err)

	for i := range data.rows {
		y := data.get(i, yIndex)
		assert.InDelta(t, 1.0, y, 1e-6)
	}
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
    .in(1,"u")
    .weightedSum(["u", "yp", "y"], [1/T^2, -2*d/T, -1/T^2], "ypp")
    .integrate("ypp","yp")
    .integrate("yp","y")
    .sim(40, 1e-6).y;
  
let T=1;
let d=0.1;

let calcFunc = PT2_Calculated(T,d);
let simData  = PT2_Simulated(T,d);
let maxError = simData.minMax(e->e.y-calcFunc(e.x)).max;

maxError`, expected: 0, limit: 1e-5},
		{name: "initial", code: `
let y=nonLinearSystem()
  .in(1,"w")
  .block(["w","y"],"-","e")
  .pid("e",1,1,0,"u")
  .block(["u","y"], "-", "yp")
  .integrate("yp","y")
  .initial("y",1)
  .initial("u",1)
  .sim(6).y;

y.map(p->abs(p.y-1)).max()`, expected: 0, limit: 1e-5},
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

func Permutations[T any](input []T) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		// Arbeitskopie erstellen, damit das Original unberührt bleibt
		arr := make([]T, len(input))
		copy(arr, input)

		var backtrack func(index int) bool
		backtrack = func(index int) bool {
			if index == len(arr) {
				// Kopie der aktuellen Permutation für den Aufrufer erstellen
				perm := make([]T, len(arr))
				copy(perm, arr)

				// yield gibt das Element an die Schleife zurück.
				// Wenn yield false liefert, bricht der Aufrufer die Schleife ab.
				return yield(perm)
			}

			for i := index; i < len(arr); i++ {
				arr[index], arr[i] = arr[i], arr[index]
				if !backtrack(index + 1) {
					return false
				}
				arr[index], arr[i] = arr[i], arr[index] // Backtracking
			}
			return true
		}

		backtrack(0)
	}
}

func TestPermutations(t *testing.T) {
	input := []int{1, 2, 3, 4}
	expected := [][]int{
		{1, 2, 3, 4},
		{1, 2, 4, 3},
		{1, 3, 2, 4},
		{1, 3, 4, 2},
		{1, 4, 3, 2},
		{1, 4, 2, 3},
		{2, 1, 3, 4},
		{2, 1, 4, 3},
		{2, 3, 1, 4},
		{2, 3, 4, 1},
		{2, 4, 3, 1},
		{2, 4, 1, 3},
		{3, 2, 1, 4},
		{3, 2, 4, 1},
		{3, 1, 2, 4},
		{3, 1, 4, 2},
		{3, 4, 1, 2},
		{3, 4, 2, 1},
		{4, 2, 3, 1},
		{4, 2, 1, 3},
		{4, 3, 2, 1},
		{4, 3, 1, 2},
		{4, 1, 3, 2},
		{4, 1, 2, 3},
	}

	i := 0
	for perm := range Permutations(input) {
		assert.EqualValues(t, expected[i], perm)
		i++
	}
	assert.Equal(t, len(expected), i, "Number of permutations does not match expected count")
}

func Test_orderBlocks(t *testing.T) {
	tests := []struct {
		name   string
		blocks []SystemBlock
		want   [][]string
	}{
		{"simple", []SystemBlock{
			{inputs: []string{}, outputs: []string{"w"}, factory: BlockFactory{name: "W"}},
			{inputs: []string{"w", "y"}, outputs: []string{"e"}, factory: BlockFactory{name: "sub"}},
			{inputs: []string{"e"}, outputs: []string{"u"}, factory: BlockFactory{name: "K"}},
			{inputs: []string{"u"}, outputs: []string{"y"}, factory: BlockFactory{name: "G"}},
		}, [][]string{{"W", "sub", "K", "G"}}},
		{"simple D", []SystemBlock{
			{inputs: []string{}, outputs: []string{"w"}, factory: BlockFactory{name: "W"}},
			{inputs: []string{}, outputs: []string{"d"}, factory: BlockFactory{name: "D"}},
			{inputs: []string{"w", "y"}, outputs: []string{"e"}, factory: BlockFactory{name: "sub"}},
			{inputs: []string{"e"}, outputs: []string{"u"}, factory: BlockFactory{name: "K"}},
			{inputs: []string{"u", "d"}, outputs: []string{"y"}, factory: BlockFactory{name: "G"}},
		}, [][]string{{"W", "D", "sub", "K", "G"}, {"D", "W", "G", "sub", "K"}}},
		{"simple split", []SystemBlock{
			{inputs: []string{}, outputs: []string{"a"}, factory: BlockFactory{name: "A"}},
			{inputs: []string{}, outputs: []string{"b"}, factory: BlockFactory{name: "B"}},
			{inputs: []string{"b"}, outputs: []string{"c"}, factory: BlockFactory{name: "B->C"}},
			{inputs: []string{"a", "c"}, outputs: []string{"y"}, factory: BlockFactory{name: "(A,C)->Y"}},
		}, [][]string{{"A", "B", "B->C", "(A,C)->Y"}, {"B", "A", "B->C", "(A,C)->Y"}, {"B", "B->C", "A", "(A,C)->Y"}}},
		{"wien", []SystemBlock{
			{inputs: []string{}, outputs: []string{"w"}, factory: BlockFactory{name: "W"}},
			{inputs: []string{"w", "a"}, outputs: []string{"e"}, factory: BlockFactory{name: "sub"}},
			{inputs: []string{"e"}, outputs: []string{"u"}, factory: BlockFactory{name: "K"}},
			{inputs: []string{"y"}, outputs: []string{"f"}, factory: BlockFactory{name: "Wien"}},
			{inputs: []string{"f", "u"}, outputs: []string{"y"}, factory: BlockFactory{name: "mul"}},
			{inputs: []string{"y"}, outputs: []string{"a"}, factory: BlockFactory{name: "Ampl"}},
		}, [][]string{{"W", "sub", "K", "mul", "Wien", "Ampl"}, {"W", "sub", "K", "mul", "Ampl", "Wien"}}},
		{"PT2", []SystemBlock{
			{inputs: []string{}, outputs: []string{"u"}, factory: BlockFactory{name: "in"}},
			{inputs: []string{"yp", "y", "u"}, outputs: []string{"ypp"}, factory: BlockFactory{name: "sub"}},
			{inputs: []string{"ypp"}, outputs: []string{"yp"}, factory: BlockFactory{name: "int1"}},
			{inputs: []string{"yp"}, outputs: []string{"y"}, factory: BlockFactory{name: "int2"}},
		}, [][]string{{"in", "sub", "int1", "int2"}}},
		{"Test-Y", []SystemBlock{
			{inputs: []string{}, outputs: []string{"a1"}, factory: BlockFactory{name: "A1"}},
			{inputs: []string{"a1"}, outputs: []string{"b1"}, factory: BlockFactory{name: "B1"}},
			{inputs: []string{}, outputs: []string{"a2"}, factory: BlockFactory{name: "A2"}},
			{inputs: []string{"a2"}, outputs: []string{"b2"}, factory: BlockFactory{name: "B2"}},
			{inputs: []string{"b1", "b2"}, outputs: []string{"y"}, factory: BlockFactory{name: "sum"}},
		}, [][]string{
			{"A1", "A2", "B1", "B2", "sum"},
			{"A1", "A2", "B2", "B1", "sum"},
			{"A2", "A1", "B1", "B2", "sum"},
			{"A2", "A1", "B2", "B1", "sum"},
		}},
		{"Test-Yf", []SystemBlock{
			{inputs: []string{}, outputs: []string{"a1"}, factory: BlockFactory{name: "A1"}},
			{inputs: []string{"a1"}, outputs: []string{"b1"}, factory: BlockFactory{name: "B1"}},
			{inputs: []string{}, outputs: []string{"a2"}, factory: BlockFactory{name: "A2"}},
			{inputs: []string{"a2"}, outputs: []string{"b2"}, factory: BlockFactory{name: "B2"}},
			{inputs: []string{"b2", "y"}, outputs: []string{"c2"}, factory: BlockFactory{name: "sum"}},
			{inputs: []string{"b1", "c2"}, outputs: []string{"y"}, factory: BlockFactory{name: "sum2"}},
		}, [][]string{
			{"A1", "A2", "B1", "B2", "sum2", "sum"},
			{"A1", "A2", "B2", "B1", "sum2", "sum"},
			{"A2", "A1", "B1", "B2", "sum", "sum2"},
			{"A2", "A1", "B2", "B1", "sum", "sum2"},
		}},
		{"noInput", []SystemBlock{
			{inputs: []string{"a"}, outputs: []string{"b"}, factory: BlockFactory{name: "AB"}},
			{inputs: []string{"b"}, outputs: []string{"c"}, factory: BlockFactory{name: "BC"}},
			{inputs: []string{"c"}, outputs: []string{"d"}, factory: BlockFactory{name: "CD"}},
			{inputs: []string{"d"}, outputs: []string{"a"}, factory: BlockFactory{name: "DA"}},
		}, [][]string{
			{"AB", "BC", "CD", "DA"},
			{"DA", "AB", "BC", "CD"},
			{"CD", "DA", "AB", "BC"},
			{"BC", "CD", "DA", "AB"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for perm := range Permutations(tt.blocks) {
				blocks := orderBlocks(perm)
				got := make([]string, len(blocks))
				for i, b := range blocks {
					got[i] = b.factory.name
				}
				// Check if the order of blocks is valid according to the inputs and outputs
				allowed := false
				for _, validOrder := range tt.want {
					if len(validOrder) != len(got) {
						continue
					}
					match := true
					for i := range validOrder {
						if validOrder[i] != got[i] {
							match = false
							break
						}
					}
					if match {
						allowed = true
						break
					}
				}
				if !allowed {
					t.Errorf("orderBlocks(%v) = %v, want one of %v", perm, got, tt.want)
				}
			}
		})
	}
}
