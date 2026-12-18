package manifest

import (
	"strconv"

	"go.yaml.in/yaml/v3"
)

func sourceLine(node *yaml.Node, path []string) int {
	for _, part := range path {
		switch node.Kind {
		case yaml.SequenceNode:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(node.Content) {
				return node.Line
			}

			node = node.Content[i]
		case yaml.MappingNode:
			var child *yaml.Node

			for i := 0; i < len(node.Content); i += 2 {
				if node.Content[i].Value == part {
					child = node.Content[i+1]
					break
				}
			}

			if child == nil {
				return node.Line
			}

			node = child
		default:
			return node.Line
		}
	}

	return node.Line
}
