package di

import (
	"fmt"
	"strings"
)

func resolveModel(model *Model) error {
	for _, node := range model.Nodes {
		for index, key := range node.DepKeys {
			dependency, ok := model.byKey[key]
			if !ok {
				name := key
				if index < len(node.DepTypes) {
					name = displayType(node.DepTypes[index], model.PackagePath)
				}
				return fmt.Errorf("bracket: missing provider for %s (required by %s at %s)",
					name, nodeLabel(node), node.Pos)
			}
			node.Deps = append(node.Deps, dependency)
		}
		for index := range node.Fields {
			node.Fields[index].Dep = model.byKey[node.Fields[index].DepKey]
		}
	}

	state := make(map[*Node]uint8, len(model.Nodes))
	stack := make([]*Node, 0, len(model.Nodes))
	order := make([]*Node, 0, len(model.Nodes))

	var visit func(*Node) error
	visit = func(node *Node) error {
		switch state[node] {
		case 1: // visiting
			start := 0
			for i, item := range stack {
				if item == node {
					start = i
					break
				}
			}
			path := make([]string, 0, len(stack)-start+1)
			for _, item := range stack[start:] {
				path = append(path, nodeType(model, item))
			}
			path = append(path, nodeType(model, node))
			return fmt.Errorf("bracket: dependency cycle: %s", strings.Join(path, " -> "))
		case 2: // done
			return nil
		}

		state[node] = 1
		stack = append(stack, node)
		for _, dependency := range node.Deps {
			if err := visit(dependency); err != nil {
				return err
			}
		}
		stack = stack[:len(stack)-1]
		state[node] = 2
		order = append(order, node)
		return nil
	}

	for _, node := range model.Nodes {
		if err := visit(node); err != nil {
			return err
		}
	}
	model.Order = order
	return nil
}

func nodeLabel(node *Node) string {
	switch node.Kind {
	case KindLogger:
		return "built-in logger"
	case KindConfig:
		return "config " + node.Config.TypeName
	case KindProvider:
		return "provider " + node.Func
	case KindInject:
		return "inject " + node.Named.Obj().Name()
	default:
		return "provider"
	}
}

func nodeType(model *Model, node *Node) string {
	if node.Kind == KindLogger {
		return "*slog.Logger"
	}
	return displayType(node.Type, model.PackagePath)
}
