package rayo

type Specification Schema

func (s *Specification) DidResolve() bool {
	return s.resolved
}

func (s *Specification) IsUnrestricted() bool {
	return s.unrestricted
}

func (s *Specification) GetName() string {
	return s.name
}

func (s *Specification) GetType() SchemaType {
	return s.typ
}

func (s *Specification) GetEnum() []string {
	return s.enum
}

func (s *Specification) GetItems() *Schema {
	return s.items
}

func (s *Specification) GetProp(name string) (*PropertySpecification, bool) {
	p, ok := s.props[name]
	if !ok {
		return nil, false
	}
	return (*PropertySpecification)(p), true
}

func (s *Specification) GetProps() map[string]*PropertySpecification {
	m := map[string]*PropertySpecification{}
	s.GetPropsFunc(func(name string, prop *PropertySpecification) bool {
		m[name] = prop
		return true
	})
	return m
}

func (s *Specification) GetPropsFunc(callback func(name string, prop *PropertySpecification) bool) {
	for name, prop := range s.props {
		if !callback(name, (*PropertySpecification)(prop)) {
			return
		}
	}
}

func (s *Specification) GetInline() []*Schema {
	return s.inline
}

func (s *Specification) GetDependent(key string) (MappingOption, bool) {
	d, ok := s.dependents[key]
	return d, ok
}

func (s *Specification) GetDynamicPropsFunc(callback func(props *DynamicPropertySpecification) bool) {
	if s.dynamicProps == nil {
		return
	}
	for _, props := range s.dynamicProps {
		if !callback((*DynamicPropertySpecification)(props)) {
			return
		}
	}
}

func (s *Specification) GetExtraProps() *Schema {
	return s.extraProps
}

func (s *Specification) GetCustomMatchers() []ScalarMatcher {
	return s.customMatchers
}

func (s *Specification) GetDisjunctUnion(tag string) (Choices, bool) {
	c, ok := s.disjunctUnions[tag]
	return c, ok
}

func (s *Specification) GetDisjunctUnions() map[string]Choices {
	return s.disjunctUnions
}

func (s *Specification) GetMetadata() *Metadata {
	return s.metadata
}

type PropertySpecification Property

func (p *PropertySpecification) GetValue() *Schema {
	return p.value
}

func (p *PropertySpecification) IsRequired() bool {
	return p.optional == nil || !*p.optional
}

func (p *PropertySpecification) IsMutuallyExclusiveWith(other *PropertySpecification) bool {
	for id := range p.mutexIDs {
		if _, ok := other.mutexIDs[id]; ok {
			return true
		}
	}
	return false
}

func (p *PropertySpecification) GetMutexIDs() map[uint32]struct{} {
	return p.mutexIDs
}

type DynamicPropertySpecification dynamicProperties

func (p *DynamicPropertySpecification) GetMatcher() ScalarMatcher {
	return p.matcher
}

func (p *DynamicPropertySpecification) GetValue() *Schema {
	return p.value
}

func (p *DynamicPropertySpecification) GetMutexIDs() map[uint32]struct{} {
	return p.mutexIDs
}
