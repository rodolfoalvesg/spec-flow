package report

type Failure struct {
	ID        string   `json:"scenario_id"`
	Ancestors []string `json:"ancestors"`
	Fixture   string   `json:"fixture"`
}

func (r *Run) Organize(steps map[string]*Step) {
	r.Scenarios = []Step{}
	r.Cleanup = []Step{}
	parents := map[string][]string{}

	for _, node := range r.Plan {
		parents[node.ID] = node.DependsOn
		step, exists := steps[node.ID]
		if !exists {
			continue
		}

		if node.Cleanup {
			r.Cleanup = append(r.Cleanup, *step)
		} else {
			r.Scenarios = append(r.Scenarios, *step)
		}

		if step.Status == "FAILED" || step.Status == "ERROR" {
			failure := Failure{ID: node.ID, Ancestors: r.ancestors(node.ID, parents), Fixture: "Use uma fixture nova e execute as dependências na ordem listada."}
			if node.Cleanup {
				failure.Fixture = "Confira os recursos criados e as capturas antes de repetir a limpeza."
			}

			r.Failures = append(r.Failures, failure)
		}
	}
}

func (r Run) ancestors(id string, parents map[string][]string) []string {
	required := map[string]bool{id: true}

	for i := len(r.Plan) - 1; i >= 0; i-- {
		node := r.Plan[i]
		if required[node.ID] {
			for _, parent := range parents[node.ID] {
				required[parent] = true
			}
		}
	}

	ordered := []string{}
	for _, node := range r.Plan {
		if node.ID != id && required[node.ID] {
			ordered = append(ordered, node.ID)
		}
	}

	return ordered
}
