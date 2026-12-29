package rayo

import (
	"maps"
	"slices"

	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo/tokens"
)

type keyData struct {
	key  string
	node ast.MapKeyNode
}

func (s *State) decodeMappingKey(node ast.Node) (string, bool) {
	if mappingKeyNode, isMappingKeyNode := node.(*ast.MappingKeyNode); isMappingKeyNode {
		return s.decodeMappingKey(mappingKeyNode.Value)
	}
	ok := s.checkType(ScalarType, astToScalarType[node.Type()], node)
	if !ok {
		return "", false
	}
	return node.GetToken().Value, true
}

func (s *State) processMappingValues(values []*ast.MappingValueNode, handleProp func(*ast.MappingValueNode, string) bool) {
	for _, item := range values {
		key, ok := s.decodeMappingKey(item.Key)
		if !ok {
			continue
		}
		ok = handleProp(item, key)
		// TODO: false positives for null as YAML value
		if !ok {
			s.Emit(&InvalidPropertyNameError{
				Range: tokens.RangeForNode(item.Key),
				Token: item.Key.GetToken(),
				Name:  key,
			})
			continue
		}
	}
}

func (s *State) populateMappingValues(node ast.Node, isMerge bool, values *[]*ast.MappingValueNode, seen map[string]bool) bool {
	switch node := node.(type) {
	case *ast.MappingNode:
		for _, n := range node.Values {
			ok := s.populateMappingValues(n, isMerge, values, seen)
			if !ok {
				return false
			}
		}
		return true
	case *ast.MappingValueNode:
		if node.Key.IsMergeKey() {
			return s.populateMappingValues(node.Value, true, values, seen)
		}
		key, ok := s.decodeMappingKey(node.Key)
		if !ok {
			return true
		}
		if seen[key] {
			s.Emit(&DuplicateKeyError{
				Range: tokens.RangeForNode(node.Key),
				Token: node.Key.GetToken(),
				Name:  key,
			})
		}
		*values = append(*values, node)
		seen[key] = true
		return true
	case *ast.AliasNode:
		aliasName := node.Value.GetToken().Value
		n, ok := s.anchorNodeMap[aliasName]
		if !ok {
			s.Emit(&AliasNotFoundError{
				Range: tokens.RangeForNode(node.Value),
				Token: node.Value.GetToken(),
				Name:  aliasName,
			})
			return true
		}
		return s.populateMappingValues(n, isMerge, values, seen)
	case *ast.SequenceNode:
		if !isMerge {
			// TODO: emit unexpected type
			return false
		}
		for _, value := range node.Values {
			ok := s.populateMappingValues(value, false, values, seen)
			if !ok {
				return false
			}
		}
		return true
	}
	return false
}

func (s *State) processMapping(schema *Schema, node ast.Node) {
	values := []*ast.MappingValueNode{}
	ok := s.populateMappingValues(node, false, &values, map[string]bool{})
	if !ok {
		return
	}
	excluded := map[string]struct{}{}
	decodedKeys := map[ast.MapKeyNode]string{}
	for _, item := range values {
		key, ok := s.decodeMappingKey(item.Key)
		if !ok {
			continue
		}
		decodedKeys[item.Key] = key
		s.forMappingCandidates(schema, func(current *Schema) bool {
			if dependent, ok := current.dependents[key]; ok {
				schema = schema.Which(HasMappingOptions(dependent))
			}
			return true
		})
	}
	requiredLeft := map[string]struct{}{}
	s.forMappingCandidates(schema, func(current *Schema) bool {
		for key := range current.disjunctUnions {
			requiredLeft[key] = struct{}{}
		}
		for idx, item := range values {
			key, ok := decodedKeys[item.Key]
			if !ok {
				continue
			}
			union, ok := current.disjunctUnions[key]
			if !ok {
				continue
			}
			delete(requiredLeft, key)
			values = append(values[:idx], values[idx+1:]...)
			excluded[key] = struct{}{}
			value := item.Value.GetToken().Value
			choices, ok := union[value]
			if !ok {
				s.Emit(&InvalidUnionTagError{
					Range:  tokens.RangeForNode(item.Value),
					Token:  item.Value.GetToken(),
					Actual: &value,
				})
				continue
			}
			c := NewMappingConfig()
			choices(c, MappingOptionInput{})
			schema = schema.Which(HasMappingOptions(choices))
		}
		return true
	})
	s.forMappingCandidates(schema, func(current *Schema) bool {
		for key, p := range current.props {
			if p.optional != nil && *p.optional {
				continue
			}
			_, shouldExclude := excluded[key]
			if !shouldExclude {
				requiredLeft[key] = struct{}{}
			}
		}
		return true
	})
	mutexKeyData := map[any]*keyData{}
	s.processMappingValues(values, func(item *ast.MappingValueNode, key string) bool {
		checkMutexIDs := func(mutexIDs map[uint32]struct{}) {
			for id := range mutexIDs {
				if existing, ok := mutexKeyData[id]; ok {
					s.Emit(&MutuallyExclusivePropertiesError{
						Range:  tokens.RangeForNode(existing.node),
						Token:  existing.node.GetToken(),
						First:  existing.key,
						Second: key,
					})
					s.Emit(&MutuallyExclusivePropertiesError{
						Range:  tokens.RangeForNode(item.Key),
						Token:  item.Key.GetToken(),
						First:  existing.key,
						Second: key,
					})
					return
				}
				mutexKeyData[id] = &keyData{key: key, node: item.Key}
			}
		}
		completed := s.forMappingCandidates(schema, func(current *Schema) bool {
			if prop, isStatic := current.props[key]; isStatic {
				delete(requiredLeft, key)
				s.processNodeByType(prop.value, item.Value)
				checkMutexIDs(prop.mutexIDs)
				return false
			}
			for _, props := range current.dynamicProps {
				if _, matches, err := props.matcher.Match(key, item.Key); matches {
					if err != nil {
						s.Emit(&ScalarValidationError{
							Range: tokens.RangeForNode(item.Key),
							Token: item.Key.GetToken(),
							Err:   err,
						})
						return false
					}
					s.processNodeByType(props.value, item.Value)
					checkMutexIDs(props.mutexIDs)
					return false
				}
			}
			if current.extraProps != nil {
				s.processNodeByType(current.extraProps, item.Value)
				checkMutexIDs(current.extraPropsMutexIDs)
				return false
			}
			return true
		})
		return !completed
	})
	handleMissingProp := func(name string) {
		completed := s.forMappingCandidates(schema, func(current *Schema) bool {
			if prop, isStatic := current.props[name]; isStatic {
				for id := range prop.mutexIDs {
					if _, ok := mutexKeyData[id]; ok {
						return false
					}
				}
			}
			return true
		})
		if !completed {
			delete(requiredLeft, name)
			return
		}
		completed = s.forMappingCandidates(schema, func(current *Schema) bool {
			if prop, isStatic := current.props[name]; isStatic {
				for id := range prop.mutexIDs {
					if _, ok := mutexKeyData[id]; ok {
						return false
					}
				}
			}
			return true
		})
		if !completed {
			delete(requiredLeft, name)
			return
		}
	}
	for name := range requiredLeft {
		handleMissingProp(name)
	}
	if len(requiredLeft) != 0 {
		s.Emit(&MissingPropertyError{
			Range: tokens.RangeForNode(node),
			Token: node.GetToken(),
			Names: slices.Sorted(maps.Keys(requiredLeft)),
		})
	}
}

func (s *State) forMappingCandidates(schema *Schema, cb func(*Schema) bool) bool {
	if !cb(schema) {
		return false
	}
	for _, inline := range schema.inline {
		if !s.forMappingCandidates(inline, cb) {
			return false
		}
	}
	return true
}
