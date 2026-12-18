package planner

import (
	"errors"
	"fmt"
	"maps"

	"flowspec/internal/manifest"
)

const maxScenarios = 500

var (
	ErrCycle      = errors.New("dependências cíclicas")
	ErrDependency = errors.New("dependência inválida")
	ErrLimit      = errors.New("limite de 500 cenários excedido")
)

type graph struct {
	index    map[string]int
	pending  []int
	children [][]int
}

func buildGraph(scenarios []manifest.Scenario) (*graph, error) {
	n := len(scenarios)
	if n > maxScenarios {
		return nil, ErrLimit
	}

	g := &graph{index: make(map[string]int), pending: make([]int, n), children: make([][]int, n)}

	for i, s := range scenarios {
		if _, ok := g.index[s.ID]; ok {
			return nil, fmt.Errorf("%s: %w", s.ID, ErrDependency)
		}

		g.index[s.ID] = i
	}

	for i, s := range scenarios {
		seen := map[string]bool{}

		for _, id := range s.DependsOn {
			parent, ok := g.index[id]
			if !ok || seen[id] {
				return nil, fmt.Errorf("%s -> %s: %w", s.ID, id, ErrDependency)
			}

			seen[id] = true
			g.children[parent] = append(g.children[parent], i)
			g.pending[i]++
		}
	}

	return g, nil
}

func (g *graph) next() int {
	for i, count := range g.pending {
		if count == 0 {
			g.pending[i] = -1

			for _, child := range g.children[i] {
				g.pending[child]--
			}

			return i
		}
	}

	return -1
}

func order(scenarios []manifest.Scenario) ([]manifest.Scenario, map[string]map[string]bool, error) {
	g, err := buildGraph(scenarios)
	if err != nil {
		return nil, nil, err
	}

	ancestors := map[string]map[string]bool{}
	sorted := make([]manifest.Scenario, 0, len(scenarios))

	for len(sorted) < len(scenarios) {
		i := g.next()
		if i < 0 {
			return nil, nil, ErrCycle
		}

		s := scenarios[i]
		parents := map[string]bool{}

		for _, id := range s.DependsOn {
			parents[id] = true
			maps.Copy(parents, ancestors[id])
		}

		ancestors[s.ID] = parents
		sorted = append(sorted, s)
	}

	return sorted, ancestors, nil
}
