package polynomial

import (
	"fmt"
	"maps"
	"sort"
	"strings"
	"unicode"

	"github.com/hneemann/parser2/funcGen"
	"github.com/hneemann/parser2/value"
)

type BlockFactory struct {
	creator BlockFactoryFunc
	inputs  int
	outputs int
	name    string
}

type BlockFactoryFunc func(in []*float64, out []*float64) (BlockNextFunc, error)

type BlockNextFunc func(t, dt float64) error

func Gain(g float64) BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			i := in[0]
			o := out[0]
			return func(_, _ float64) error {
				*o = *i * g
				return nil
			}, nil
		},
		inputs:  1,
		outputs: 1,
		name:    fmt.Sprintf("Gain %f", g),
	}
}

func Const(c float64) BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			o := out[0]
			return func(_, _ float64) error {
				*o = c
				return nil
			}, nil
		},
		inputs:  0,
		outputs: 1,
		name:    fmt.Sprintf("Const %f", c),
	}
}

func Closure(c value.Closure) BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			st := funcGen.NewEmptyStack[value.Value]()
			vals := make([]value.Value, len(in))
			o := out[0]
			return func(_, _ float64) error {
				for i, a := range in {
					vals[i] = value.Float(*a)
				}
				res, err := c.EvalSt(st, vals...)
				if err != nil {
					return err
				}
				if f, ok := res.ToFloat(); ok {
					*o = f
					return nil
				}
				return fmt.Errorf("invalid return value %v", res)
			}, nil
		},
		inputs:  c.Args,
		outputs: 1,
		name:    "function",
	}
}

func ClosureTime(c value.Closure) BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			st := funcGen.NewEmptyStack[value.Value]()
			o := out[0]
			return func(t, _ float64) error {
				res, err := c.Eval(st, value.Float(t))
				if err != nil {
					return err
				}
				if f, ok := res.ToFloat(); ok {
					*o = f
					return nil
				}
				return fmt.Errorf("invalid return value %v", res)
			}, nil
		},
		inputs:  0,
		outputs: 1,
		name:    "function of time",
	}
}
func Mul() BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			a := in[0]
			b := in[1]
			o := out[0]
			return func(_, _ float64) error {
				*o = *a * *b
				return nil
			}, nil
		},
		inputs:  2,
		outputs: 1,
		name:    "Mul",
	}
}

func Div() BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			a := in[0]
			b := in[1]
			o := out[0]
			return func(_, _ float64) error {
				*o = *a / *b
				return nil
			}, nil
		},
		inputs:  2,
		outputs: 1,
		name:    "Div",
	}
}

func Add() BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			a := in[0]
			b := in[1]
			o := out[0]
			return func(_, _ float64) error {
				*o = *a + *b
				return nil
			}, nil
		},
		inputs:  2,
		outputs: 1,
		name:    "Add",
	}
}

func AddMultiple(n int) BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			o := out[0]
			return func(_, _ float64) error {
				var sum float64
				for i := range n {
					sum += *in[i]
				}
				*o = sum
				return nil
			}, nil
		},
		inputs:  n,
		outputs: 1,
		name:    "Add",
	}
}

func Sum(operations string) (BlockFactory, error) {
	var factors []float64
	for _, c := range operations {
		switch c {
		case '+':
			factors = append(factors, 1)
		case '-':
			factors = append(factors, -1)
		default:
			return BlockFactory{}, fmt.Errorf("invalid character '%c' in operations string for sum. Only '+' and '-' are allowed", c)
		}
	}
	if len(factors) < 2 {
		return BlockFactory{}, fmt.Errorf("operations string in sum must have at least two characters")
	}
	return WeightedSum(factors), nil
}

func WeightedSum(factors []float64) BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			o := out[0]
			return func(_, _ float64) error {
				var sum float64
				for i, fac := range factors {
					sum += *in[i] * fac
				}
				*o = sum
				return nil
			}, nil
		},
		inputs:  len(factors),
		outputs: 1,
		name:    fmt.Sprintf("WeightedSum%v", factors),
	}
}

func Limit(min, max float64) BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			i := in[0]
			o := out[0]
			return func(_, _ float64) error {
				if *i < min {
					*o = min
					return nil
				} else if *i > max {
					*o = max
					return nil
				}
				*o = *i
				return nil
			}, nil
		},
		inputs:  1,
		outputs: 1,
		name:    fmt.Sprintf("Limit %f-%f", min, max)}
}

func Sub() BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			a := in[0]
			b := in[1]
			o := out[0]
			return func(_, _ float64) error {
				*o = *a - *b
				return nil
			}, nil
		},
		inputs:  2,
		outputs: 1,
		name:    "Sub",
	}
}

func Integrate() BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			a := in[0]
			o := out[0]
			sum := *o
			return func(_, dt float64) error {
				tf := sum
				sum += *a * dt
				*o = tf
				return nil
			}, nil
		},
		inputs:  1,
		outputs: 1,
		name:    "Integrate",
	}
}

func BlockPID(kp, Ti, Td float64) (BlockFactory, error) {
	if Ti == 0 {
		return BlockFactory{}, fmt.Errorf("Ti must not be zero")
	}
	if kp == 0 {
		return BlockFactory{}, fmt.Errorf("kp must not be zero")
	}
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			a := in[0]
			o := out[0]
			sum := *o * Ti / kp
			var last float64
			return func(_, dt float64) error {
				dif := (*a - last) / dt
				*o = kp * (*a + sum/Ti + dif*Td)
				last = *a
				sum += *a * dt
				return nil
			}, nil
		},
		inputs:  1,
		outputs: 1,
		name:    fmt.Sprintf("PID kp=%f, Ti=%f, Td=%f", kp, Ti, Td),
	}, nil
}

func Differentiate() BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			a := in[0]
			o := out[0]
			var last float64
			return func(_, dt float64) error {
				*o = (*a - last) / dt
				last = *a
				return nil
			}, nil
		},
		inputs:  1,
		outputs: 1,
		name:    "Differentiate",
	}
}

func Delay(delayTime float64) BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			if delayTime <= 0 {
				return nil, fmt.Errorf("delay time must be greater than zero")
			}
			a := in[0]
			o := out[0]
			var buffer []float64
			initial := *o
			i := 0
			n := 0
			return func(_, dt float64) error {
				if n == 0 {
					n = int(delayTime / dt)
					if n < 1 {
						return fmt.Errorf("delay time %g is too small for the given step width %g", delayTime, dt)
					}
					buffer = make([]float64, n)
					if initial != 0 {
						for j := range buffer {
							buffer[j] = initial
						}
					}
				}

				*o = buffer[i]
				buffer[i] = *a
				i++
				if i >= n {
					i = 0
				}
				return nil
			}, nil
		},
		inputs:  1,
		outputs: 1,
		name:    fmt.Sprintf("Delay %f", delayTime),
	}
}

func BlockLinear(lin *Linear) BlockFactory {
	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			i := in[0]
			o := out[0]
			a, c, d, err := lin.GetStateSpaceRepresentation()
			if err != nil {
				return nil, err
			}
			n := len(lin.Denominator) - 1
			if n > 0 {
				x := make(Vector, n)
				xDot := make(Vector, n)
				return func(_, dt float64) error {
					*o = c.Mul(x) + d**i

					a.Mul(xDot, x)
					xDot[n-1] += *i
					x.Add(dt, xDot)

					return nil
				}, nil
			} else {
				return func(_, dt float64) error {
					*o = d * *i
					return nil
				}, nil
			}
		},
		inputs:  1,
		outputs: 1,
		name:    fmt.Sprintf("Linear %v", lin),
	}
}

type SystemBlock struct {
	inputs  []string
	outputs []string
	factory BlockFactory
}

func (b SystemBlock) String() string {
	return fmt.Sprintf("%v->{%s}->%v", b.inputs, b.factory.name, b.outputs)
}

type NonLinearSystem struct {
	signals []string
	next    []BlockNextFunc
	values  []float64
}

func createSignals(blocks []SystemBlock) ([]string, map[string]int, error) {
	var signals []string
	var signalIndexMap = make(map[string]int)
	for _, block := range blocks {
		if len(block.inputs) != block.factory.inputs {
			return nil, nil, fmt.Errorf("invalid number of inputs in '%v'", block)
		}
		if len(block.outputs) != block.factory.outputs {
			return nil, nil, fmt.Errorf("invalid number of outputs in '%v'", block)
		}
		if len(block.inputs) == 0 && len(block.outputs) != 1 {
			return nil, nil, fmt.Errorf("blocks without inputs must have exactly one output, but '%v' has %d outputs", block, len(block.outputs))
		}

		for _, output := range block.outputs {
			if _, ok := signalIndexMap[output]; ok {
				return nil, nil, fmt.Errorf("signal %s is created twice", output)
			}
			signalIndexMap[output] = len(signals)
			signals = append(signals, output)
		}
	}
	if len(signals) == 0 {
		return nil, nil, fmt.Errorf("no outputs defined")
	}

	for _, block := range blocks {
		for _, input := range block.inputs {
			if _, ok := signalIndexMap[input]; !ok {
				return nil, nil, fmt.Errorf("input %s is not defined", input)
			}
		}
	}

	return signals, signalIndexMap, nil
}

func NewNonLinearSystem(blocks []SystemBlock, initial map[string]float64) (*NonLinearSystem, error) {
	blocks = orderBlocks(blocks)
	signals, signalIndexMap, err := createSignals(blocks)
	if err != nil {
		return nil, err
	}

	var next []BlockNextFunc
	var values = make([]float64, len(signals))
	if initial != nil {
		for name, val := range initial {
			if idx, ok := signalIndexMap[name]; ok {
				values[idx] = val
			} else {
				return nil, fmt.Errorf("initial value for signal %s is set, but the signal is not defined in the system", name)
			}
		}
	}
	for _, block := range blocks {
		in := make([]*float64, block.factory.inputs)
		for i, input := range block.inputs {
			in[i] = &values[signalIndexMap[input]]
		}
		out := make([]*float64, block.factory.outputs)
		for i, output := range block.outputs {
			out[i] = &values[signalIndexMap[output]]
		}
		nextFunc, err := block.factory.creator(in, out)
		if err != nil {
			return nil, fmt.Errorf("error creating block '%v': %w", block, err)
		}
		next = append(next, nextFunc)
	}

	return &NonLinearSystem{
		signals: signals,
		next:    next,
		values:  values,
	}, nil
}

func (s *NonLinearSystem) run(tMax, dt float64, pointsExported int) (*dataSet, error) {
	if tMax <= 0 {
		return nil, fmt.Errorf("tMax must be greater than 0")
	}

	if dt <= 0 {
		dt = tMax * tMaxDtFactor
	}

	if pointsExported < 1000 {
		pointsExported = 1000
	}

	skip := int(tMax/dt) / pointsExported
	if skip < 1 {
		return nil, fmt.Errorf("step width (dt=%v) is too large for a meaningful simulation", dt)
	}
	pointsExported = int(tMax / (dt * float64(skip)))

	t := 0.0

	dataSetRows := pointsExported + 10

	resultData := newDataSet(dataSetRows, len(s.signals)+1)

	counter := 0
	row := 0
	for {
		if counter == 0 || row < 10 {
			counter = skip
			resultData.set(row, 0, t)
			for i, y := range s.values {
				resultData.set(row, i+1, y)
			}
			row++
			if row >= dataSetRows {
				break
			}
		}
		counter--

		for i, next := range s.next {
			err := next(t, dt)
			if err != nil {
				return nil, fmt.Errorf("error in block %d: %w", i+1, err)
			}
		}
		t += dt
	}

	return resultData, nil
}

func valueToBlock(blockValue value.Value, in []string, st funcGen.Stack[value.Value]) (BlockFactory, error) {
	if lin, ok := blockValue.(*Linear); ok {
		return BlockLinear(lin), nil
	}
	if strVal, ok := blockValue.(value.String); ok {
		str := strings.ToLower(string(strVal))
		switch str {
		case "+":
			if len(in) > 2 {
				return AddMultiple(len(in)), nil
			} else {
				return Add(), nil
			}
		case "-":
			return Sub(), nil
		case "*":
			return Mul(), nil
		case "/":
			return Div(), nil
		case "dif", "differentiate":
			return Differentiate(), nil
		case "int", "integrate":
			return Integrate(), nil
		default:
			return Sum(str)
		}
	}
	if c, ok := blockValue.ToFloat(); ok {
		if len(in) == 0 {
			return Const(c), nil
		} else {
			return Gain(c), nil
		}
	}

	if c, ok := blockValue.(value.Closure); ok {
		if len(in) == 0 {
			return ClosureTime(c), nil
		} else {
			return Closure(c), nil
		}
	}

	if nls, ok := blockValue.(NonLinDescription); ok {
		return nls.ToBlockFactory()
	}

	if factorValues, ok := blockValue.(*value.List); ok {
		factors, err := valuesToFloats(st, factorValues)
		if err != nil {
			return BlockFactory{}, err
		}
		return WeightedSum(factors), nil
	}

	return BlockFactory{}, fmt.Errorf("invalid block type %v", blockValue)
}

func valuesToFloats(st funcGen.Stack[value.Value], val value.Value) ([]float64, error) {
	if factorValues, ok := val.(*value.List); ok {
		slice, err := factorValues.ToSlice(st)
		if err != nil {
			return nil, fmt.Errorf("error evaluating weightedSum factors: %v", err)
		}
		factors := make([]float64, len(slice))
		for i, v := range slice {
			if f, ok := v.ToFloat(); ok {
				factors[i] = f
			} else {
				return nil, fmt.Errorf("error evaluating weightedSum factors: factor %d is not a number: %v", i+1, v)
			}
		}
		return factors, nil
	}
	return nil, fmt.Errorf("error evaluating weightedSum factors: %v is not a list", val)
}

func isIdent(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i, c := range s {
		if i == 0 {
			if !unicode.IsLetter(c) || c == '_' {
				return false
			}
		} else {
			if !(unicode.IsLetter(c) || unicode.IsDigit(c) || c == '_') {
				return false
			}
		}
	}
	return true
}

type NonLinDescription struct {
	blocks         []SystemBlock
	outSignalNames []string
	initialValues  map[string]float64
}

func (s NonLinDescription) ToList() (*value.List, bool) {
	return nil, false
}

func (s NonLinDescription) ToMap() (value.Map, bool) {
	return value.Map{}, false
}

func (s NonLinDescription) ToFloat() (float64, bool) {
	return 0, false
}

func (s NonLinDescription) ToString(_ funcGen.Stack[value.Value]) (string, error) {
	if len(s.outSignalNames) == 0 {
		return fmt.Sprintf("non linear system of %d blocks", len(s.blocks)), nil
	}
	var inputNames []string
	for _, block := range s.blocks {
		if len(block.inputs) == 0 {
			inputNames = append(inputNames, block.outputs...)
		}
	}
	return fmt.Sprintf("non linear system (%s) -> %d blocks -> (%s) ",
		strings.Join(inputNames, ", "),
		len(s.blocks)-len(inputNames),
		strings.Join(s.outSignalNames, ", ")), nil
}

func (s NonLinDescription) GetType() value.Type {
	return NonLinearValueType
}

func (s *NonLinDescription) add(in, out []string, bf BlockFactory) (NonLinDescription, error) {
	if len(in) != bf.inputs {
		return NonLinDescription{}, fmt.Errorf("invalid number of inputs for block '%s': expected %d, got %d", bf.name, bf.inputs, len(in))
	}
	if len(out) != bf.outputs {
		return NonLinDescription{}, fmt.Errorf("invalid number of outputs for block '%s': expected %d, got %d", bf.name, bf.outputs, len(out))
	}

	block := SystemBlock{
		inputs:  in,
		outputs: out,
		factory: bf,
	}
	blocks := append(s.blocks, block)
	s.blocks = s.blocks[0:len(s.blocks):len(s.blocks)]
	return NonLinDescription{outSignalNames: s.outSignalNames, blocks: blocks, initialValues: s.initialValues}, nil
}

func (s NonLinDescription) ToBlockFactory() (BlockFactory, error) {
	if len(s.outSignalNames) == 0 {
		return BlockFactory{}, fmt.Errorf("non linear system must have at least one named output signal")
	}

	_, signalIndexMap, err := createSignals(s.blocks)
	if err != nil {
		return BlockFactory{}, fmt.Errorf("error creating signals: %w", err)
	}

	outIndex := make([]int, len(s.outSignalNames))
	for i, out := range s.outSignalNames {
		var ok bool
		outIndex[i], ok = signalIndexMap[out]
		if !ok {
			return BlockFactory{}, fmt.Errorf("output signal %s not found in output signal list", out)
		}
	}

	var systemIn []string
	for _, block := range s.blocks {
		if len(block.inputs) == 0 {
			systemIn = append(systemIn, block.outputs[0])
		}
	}

	return BlockFactory{
		creator: func(in []*float64, out []*float64) (BlockNextFunc, error) {
			var blocks []SystemBlock
			index := 0
			for _, b := range s.blocks {
				if len(b.inputs) == 0 {
					inNum := index
					blocks = append(blocks, SystemBlock{
						factory: BlockFactory{
							creator: func(_ []*float64, out []*float64) (BlockNextFunc, error) {
								return func(_, _ float64) error {
									*out[0] = *in[inNum]
									return nil
								}, nil
							},
							inputs:  0,
							outputs: 1,
							name:    fmt.Sprintf("input %d->%s", index+1, b.outputs[0]),
						},
						inputs:  []string{},
						outputs: b.outputs,
					})
					index++
				} else {
					blocks = append(blocks, b)
				}
			}
			nls, err := NewNonLinearSystem(blocks, s.initialValues)
			if err != nil {
				return nil, fmt.Errorf("error initializing nested non linear system: %w", err)
			}
			return func(t, dt float64) error {
				for _, next := range nls.next {
					err := next(t, dt)
					if err != nil {
						return fmt.Errorf("error in inner system evaluation: %w", err)
					}
				}
				for i, outNum := range outIndex {
					*out[i] = nls.values[outNum]
				}
				return nil
			}, nil
		},
		inputs:  len(systemIn),
		outputs: len(s.outSignalNames),
		name:    fmt.Sprintf("non linear %v->%d blocks->%v", systemIn, len(s.blocks), s.outSignalNames),
	}, nil
}

func (s NonLinDescription) initial(name value.String, v float64) (NonLinDescription, error) {
	if _, ok := s.initialValues[string(name)]; ok {
		return NonLinDescription{}, fmt.Errorf("initial value for signal '%s' is already set", string(name))
	}
	initialValues := make(map[string]float64, len(s.initialValues)+1)
	maps.Copy(initialValues, s.initialValues)
	initialValues[string(name)] = v
	return NonLinDescription{
		blocks:         s.blocks,
		outSignalNames: s.outSignalNames,
		initialValues:  initialValues,
	}, nil
}

func nonLinMethods() value.MethodMap {
	return value.MethodMap{
		"in": value.MethodAtType(2, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			oNameIndex := 2
			var bf BlockFactory
			if st.Size() == 2 {
				bf = Const(1)
				oNameIndex = 1
			} else {
				val := st.Get(1)
				var err error
				bf, err = valueToBlock(val, []string{}, st)
				if err != nil {
					return nil, fmt.Errorf("only a function or a constant can be used in an input block: %w", err)
				}
			}
			if out, err := checkIdent(st.Get(oNameIndex)); err == nil {
				return s.add([]string{}, []string{out}, bf)
			} else {
				return nil, err
			}
		}).SetMethodDescription("signal", "name", "Adds a constant or a function of time as an input to the system. "+
			"The argument 'name' gives the name of the signal and the argument 'signal' specifies the input signal itself. "+
			"It can be a constant or a function of time. If the signal is omitted, the constant 1 is used.").VarArgsMethod(1, 2),
		"initial": value.MethodAtType(2, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			if name, ok := st.Get(1).(value.String); ok {
				if _, err := checkIdent(name); err != nil {
					return nil, err
				}

				if val, ok := st.Get(2).ToFloat(); ok {
					return s.initial(name, val)
				}

				return nil, fmt.Errorf("initial value must be a number")
			}
			return nil, fmt.Errorf("initial signal name must be a string")
		}).SetMethodDescription("name", "value", "Sets the initial value of a signal in the system. "+
			"This could be necessary to set the initial value of an integrator or delay. Another use case is setting the initial "+
			"value of a delay block, which was implicitly created to resolve a circular dependency. (See the sim-method for details.) "+
			"The argument 'name' specifies the name of the signal, "+
			"and the argument 'value' specifies the initial value of that signal."),
		"out": value.MethodAtType(1, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			out, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			for _, o1 := range s.outSignalNames {
				for _, o2 := range out {
					if o1 == o2 {
						return nil, fmt.Errorf("output signal '%s' is already declared", o2)
					}
				}
			}
			return NonLinDescription{
				blocks:         s.blocks,
				outSignalNames: append(s.outSignalNames, out...),
				initialValues:  s.initialValues,
			}, nil
		}).SetMethodDescription("name", "Sets the output signal of the system. Is necessary only if the system is used as part of an other system."),
		"block": value.MethodAtType(3, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			val := st.Get(2)
			bf, err := valueToBlock(val, inList, st)
			if err != nil {
				return nil, err
			}
			outList, err := getSignalList(st, st.Get(3))
			if err != nil {
				return nil, err
			}
			return s.add(inList, outList, bf)
		}).SetMethodDescription("in", "behavior", "out", "Adds a block to the system. The behavior can be a string representing a basic "+
			"operation (\"+\", \"-\", \"*\", \"/\", \"differentiate\", \"integrate\"), a float value for a constant gain, a Linear System, or a "+
			"function (function of input signals). "+
			"If a function is used, and no input signals are specified, the function is assumed to be a function of time. Otherwise, "+
			"the number of input signals must match the number of arguments of the function. "+
			"It is also possible to use a list of factors as behavior for a weighted sum of the input signals. "+
			"In this case, the number of input signals must match the number of factors in the list. "+
			"Also, a nonlinear system can be used as behavior. This allows a hierarchical composition of systems. "+
			"The input and output signals of the block are specified by a string or a list of strings in the arguments 'in' and 'out'."),
		"sum": value.MethodAtType(3, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			if operation, ok := st.Get(2).(value.String); ok {
				bf, err := Sum(string(operation))
				if err != nil {
					return nil, err
				}
				outList, err := getSignalList(st, st.Get(3))
				if err != nil {
					return nil, err
				}
				return s.add(inList, outList, bf)
			} else {
				return nil, fmt.Errorf("operations argument must be a string of '+' and '-' characters")
			}
		}).SetMethodDescription("in", "operations", "out", "Adds a block to the system which sums the input signals. "+
			"The argument 'operations' needs to be a string consisting of '+' and '-' characters, where each character "+
			"specifies whether the corresponding input signal is added or subtracted"),
		"weightedSum": value.MethodAtType(3, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			factors, err := valuesToFloats(st, st.Get(2))
			if err != nil {
				return nil, err
			}
			outList, err := getSignalList(st, st.Get(3))
			if err != nil {
				return nil, err
			}
			return s.add(inList, outList, WeightedSum(factors))
		}).SetMethodDescription("in", "[factor, ...]", "out", "Adds a block to the system which calculates the weighted sum of the input signals. "+
			"Each input signal is multiplied by the corresponding factor in the list of factors, and the results are summed to produce the output signal."),
		"function": value.MethodAtType(3, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			if fu, ok := st.Get(2).(value.Closure); ok {
				outList, err := getSignalList(st, st.Get(3))
				if err != nil {
					return nil, err
				}
				return s.add(inList, outList, Closure(fu))
			}
			return nil, fmt.Errorf("invalid function value %v", st.Get(2))
		}).SetMethodDescription("in", "function", "out", "Adds a function block to the system. The output signal "+
			"is the result of applying the specified function to the input signals."),
		"sub": value.MethodAtType(2, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			outList, err := getSignalList(st, st.Get(2))
			if err != nil {
				return nil, err
			}
			return s.add(inList, outList, Sub())
		}).SetMethodDescription("in", "out", "Adds a subtractor block to the system. The output signal is the difference of the two input signals."),
		"integrate": value.MethodAtType(2, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			outList, err := getSignalList(st, st.Get(2))
			if err != nil {
				return nil, err
			}
			return s.add(inList, outList, Integrate())
		}).SetMethodDescription("in", "out", "Adds an integrator block to the system."),
		"differentiate": value.MethodAtType(2, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			outList, err := getSignalList(st, st.Get(2))
			if err != nil {
				return nil, err
			}
			return s.add(inList, outList, Differentiate())

		}).SetMethodDescription("in", "out", "Adds a differentiator block to the system."),
		"delay": value.MethodAtType(3, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			if delay, ok := st.Get(2).ToFloat(); ok {
				outList, err := getSignalList(st, st.Get(3))
				if err != nil {
					return nil, err
				}

				return s.add(inList, outList, Delay(delay))
			} else {
				return nil, fmt.Errorf("invalid delay value %v", st.Get(2))
			}
		}).SetMethodDescription("in", "delayTime", "out", "Adds a delay block to the system. "+
			"The specified delay time is rounded to a multiple of the step width."),
		"limiter": value.MethodAtType(4, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			if uMin, ok := st.Get(2).ToFloat(); ok {
				if uMax, ok := st.Get(3).ToFloat(); ok {
					outList, err := getSignalList(st, st.Get(4))
					if err != nil {
						return nil, err
					}

					return s.add(inList, outList, Limit(uMin, uMax))
				} else {
					return nil, fmt.Errorf("invalid max value %v", st.Get(3))
				}
			} else {
				return nil, fmt.Errorf("invalid min value %v", st.Get(2))
			}
		}).SetMethodDescription("in", "min", "max", "out", "Adds a limiter block to the system. The output is limited to the range [min, max]."),
		"pid": value.MethodAtType(5, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			inList, err := getSignalList(st, st.Get(1))
			if err != nil {
				return nil, err
			}
			if kp, ok := st.Get(2).ToFloat(); ok {
				if Ti, ok := st.Get(3).ToFloat(); ok {
					if Td, ok := st.Get(4).ToFloat(); ok {
						pid, err := BlockPID(kp, Ti, Td)
						if err != nil {
							return nil, fmt.Errorf("invalid PID parameters: %v", err)
						}

						outList, err := getSignalList(st, st.Get(5))
						if err != nil {
							return nil, err
						}

						return s.add(inList, outList, pid)
					} else {
						return nil, fmt.Errorf("invalid Td value %v", st.Get(4))
					}
				} else {
					return nil, fmt.Errorf("invalid Ti value %v", st.Get(3))
				}
			} else {
				return nil, fmt.Errorf("invalid kp value %v", st.Get(2))
			}
		}).SetMethodDescription("in", "kp", "Ti", "Td", "out", "Adds a PID block to the system."),
		"sim": value.MethodAtType(3, func(s NonLinDescription, st funcGen.Stack[value.Value]) (value.Value, error) {
			tMax, ok := st.Get(1).ToFloat()
			if !ok {
				return nil, fmt.Errorf("invalid tMax %v", st.Get(1))
			}

			dt := 0.0
			if dtVal, ok := st.GetOptional(2, value.Float(0)).ToFloat(); ok {
				dt = dtVal
			} else {
				return nil, fmt.Errorf("the second argument of simulate requires a float value")
			}

			points := 0
			if pointsVal, ok := st.GetOptional(3, value.Int(0)).ToFloat(); ok {
				points = int(pointsVal)
			} else {
				return nil, fmt.Errorf("the third argument of simulate requires an int value")
			}

			sys, err := NewNonLinearSystem(s.blocks, s.initialValues)
			if err != nil {
				return nil, err
			}

			resultData, err := sys.run(tMax, dt, points)
			if err != nil {
				return nil, err
			}
			rm := make(map[string]value.Value)
			for i, name := range sys.signals {
				rm[name] = resultData.toPointList(0, i+1)
			}

			return value.NewMap(value.RealMap(rm)), nil
		}).SetMethodDescription("tMax", "dt", "pointsExported", "Simulates the system and returns a map of output signals. "+
			"The first argument is the maximum simulation time, the second argument is the time step (if set to 0, the default value tMax*1e-6 is used). "+
			"The argument pointsExported specifies how many points should be exported. The time step dt is used for the simulation itself, "+
			"but not every point needs to be stored. For example, if only every 1000th point is stored, this is sufficient for a graphical "+
			"representation while requiring significantly less memory. "+
			"By default, around 1000 points are exported. "+
			"The return value is a map of output signals, where each signal is a list of points. "+
			"To resolve cycles in the system, a time delay is implicitly added by following the graph starting from the inputs. "+
			"As soon as an already visited block is reached, a time delay is inserted to break the cycle (3-color DFS). "+
			"The Euler method is used to solve the differential equation. This method is sufficient for most simple cases, "+
			"but it is not well-suited when the system is very stiff (when the ratio of the largest to the smallest time "+
			"constant is very large).").VarArgsMethod(1, 3),
	}
}

func checkIdent(v value.Value) (string, error) {
	if str, ok := v.(value.String); ok {
		name := string(str)
		if !isIdent(name) {
			return name, fmt.Errorf("invalid signal name %s", name)
		}
		return name, nil
	} else {
		return "", fmt.Errorf("signal name needs to be a string")
	}
}

func getSignalList(st funcGen.Stack[value.Value], v value.Value) ([]string, error) {
	if s, ok := v.(value.String); ok {
		if s == "" {
			return []string{}, nil
		}
		if isIdent(string(s)) {
			return []string{string(s)}, nil
		}
		return nil, fmt.Errorf("invalid signal name %v", v)
	}
	if l, ok := v.(*value.List); ok {
		var result []string
		for v, err := range l.Iterate(st) {
			if err != nil {
				return nil, err
			}
			if s, ok := v.(value.String); ok {
				if isIdent(string(s)) {
					result = append(result, string(s))
				} else {
					return nil, fmt.Errorf("invalid signal name %v", v)
				}
			} else {
				return nil, fmt.Errorf("not a string %v", v)
			}
		}
		return result, nil
	}
	return nil, fmt.Errorf("invalid signal type: %v", v)
}

// ***********************************************************************************************************************
// Ordering of blocks is necessary to ensure that all inputs of a block are computed before the block itself is computed.
// If a cycle is detected, a time delay is inserted. The DFS algorithm is used to order the blocks. The starting points of
// the DFS are the blocks without inputs in the order of their declaration.
// ***********************************************************************************************************************

type treeColor int

const (
	white treeColor = iota
	gray
	black
)

type TreeNode struct {
	block  *SystemBlock
	next   []*TreeNode
	color  treeColor
	number int
}

func (n TreeNode) String() string {
	return fmt.Sprintf("%s->(%v)", n.block.factory.name, n.next)
}

type CycleEdge struct {
	from *TreeNode
	to   *TreeNode
}

func (e CycleEdge) String() string {
	return fmt.Sprintf("%s -> %s", e.from.block.factory.name, e.to.block.factory.name)
}

func orderBlocks(blocks []SystemBlock) []SystemBlock {
	treeNodes := make([]*TreeNode, len(blocks))
	// initialize tree nodes
	for i := range blocks {
		treeNodes[i] = &TreeNode{
			block: &blocks[i],
			color: white,
		}
	}
	// create edges between tree nodes based on the inputs and outputs of the blocks
	var initial []*TreeNode
	for i := range blocks {
		var next []*TreeNode
		for j := range blocks {
			for _, output := range blocks[i].outputs {
				for _, input := range blocks[j].inputs {
					if output == input {
						next = append(next, treeNodes[j])
					}
				}
			}
		}
		treeNodes[i].next = next

		// collect initial nodes (nodes without inputs) for the DFS traversal
		if len(blocks[i].inputs) == 0 {
			initial = append(initial, treeNodes[i])
		}
	}

	var cycleEdges []CycleEdge

	// perform DFS traversal to assign numbers to the nodes and detect cycles
	var visit func(n *TreeNode, number int) int
	visit = func(n *TreeNode, number int) int {
		n.color = gray
		minNumber := number
		for _, next := range n.next {
			switch next.color {
			case white:
				num := visit(next, number+1)
				if num < minNumber {
					minNumber = num
				}
			case gray:
				cycleEdges = append(cycleEdges, CycleEdge{from: n, to: next})
			case black:
				if next.number-1 < minNumber {
					minNumber = next.number - 1
				}
			}
		}
		n.color = black
		n.number = minNumber
		return n.number - 1
	}

	for _, node := range initial {
		visit(node, 0)
	}

	for _, node := range treeNodes {
		if node.color == white {
			visit(node, 0)
		}
	}

	sort.Slice(treeNodes, func(i, j int) bool {
		return treeNodes[i].number < treeNodes[j].number
	})
	sortedBlocks := make([]SystemBlock, len(blocks))

	// How to deal with cycles?
	// The solver handles cycles as if a memory block was added.
	// This means that the output of the cycle is delayed by one time step.
	// The user has no influence on where this memory block is implicitly added.

	for i, node := range treeNodes {
		sortedBlocks[i] = *node.block
	}
	return sortedBlocks
}
