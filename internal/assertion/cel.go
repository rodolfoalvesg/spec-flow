package assertion

import (
	"errors"
	"fmt"

	"flowspec/internal/manifest"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types"
)

var ErrCEL = errors.New("erro na avaliação CEL")

type Evaluator struct {
	programs map[string]cel.Program
}

func Compile(m *manifest.Manifest) (*Evaluator, error) {
	fields := cel.MapType(cel.StringType, cel.DynType)
	env, err := cel.NewEnv(
		cel.Variable("request", fields),
		cel.Variable("response", fields),
		cel.Variable("vars", fields),
		cel.ParserExpressionSizeLimit(4096),
		cel.ParserRecursionLimit(64),
	)
	if err != nil {
		return nil, err
	}

	e := &Evaluator{programs: map[string]cel.Program{}}

	for _, group := range [][]manifest.Scenario{m.Scenarios, m.Cleanup} {
		for _, s := range group {
			for i, a := range s.Assertions {
				if a.Type != "cel" || e.programs[a.Expression] != nil {
					continue
				}

				program, err := compileCEL(env, a.Expression)
				if err != nil {
					return nil, fmt.Errorf("%s: assertion %d: %w", s.ID, i+1, err)
				}

				e.programs[a.Expression] = program
			}
		}
	}

	return e, nil
}

func compileCEL(env *cel.Env, expression string) (cel.Program, error) {
	ast, issues := env.Compile(expression)
	if issues.Err() != nil || ast.OutputType() != cel.BoolType {
		return nil, ErrInvalid
	}

	program, err := env.Program(ast, cel.CostLimit(10000))
	if err != nil {
		return nil, ErrInvalid
	}

	return program, nil
}

func (e *Evaluator) evaluateCEL(expression string, input map[string]any) (bool, error) {
	program := e.programs[expression]
	if program == nil {
		return false, ErrInvalid
	}

	out, _, err := program.Eval(input)
	if err != nil || types.IsError(out) {
		return false, ErrCEL
	}

	return out == types.True, nil
}
