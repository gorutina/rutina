package rayo

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

type Schema struct {
	resolved     bool
	unrestricted bool
	name         string
	typ          SchemaType
	enum         []string
	items        *Schema
	MappingConfig
	customMatchers []ScalarMatcher
	metadata       *Metadata
}

type MappingConfig struct {
	props              map[string]*Property
	dynamicProps       []*dynamicProperties
	disjunctUnions     map[string]Choices
	dependents         map[string]MappingOption
	extraProps         *Schema
	extraPropsMutexIDs map[uint32]struct{}
	inline             []*Schema
}

func NewMappingConfig() *MappingConfig {
	return &MappingConfig{
		props:          map[string]*Property{},
		disjunctUnions: map[string]Choices{},
		dependents:     map[string]MappingOption{},
	}
}

type SchemaState struct {
	cache map[reflect.Type]*Schema
}

func NewSchemaState() *SchemaState {
	return &SchemaState{
		cache: map[reflect.Type]*Schema{},
	}
}

func SpecifyFromSchema(s *Schema) *Specification {
	return (*Specification)(s)
}

func SpecifyFromValue(v any) *Specification {
	if v == nil {
		return nil
	}
	return SpecifyFromSchema(SchemaOf(v, NewSchemaState()))
}

func SpecifyFromType[T any]() *Specification {
	var zero T
	return SpecifyFromValue(&zero)
}

func (dst *Schema) derefAssign(src *Schema) *Schema {
	*dst = *src
	return src
}

var (
	timeType         = reflect.TypeFor[time.Time]()
	customSchemaType = reflect.TypeFor[CustomSchemaType]()
)

func (s *SchemaState) schemaOfImpl(t reflect.Type) *Schema {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if cached, ok := s.cache[t]; ok {
		return cached
	}
	schema := newSchema(false)
	s.cache[t] = schema
	switch {
	case t.AssignableTo(timeType):
		return schema.derefAssign(Timestamp())
	case t.AssignableTo(customSchemaType):
		rv := reflect.Zero(t)
		schema.derefAssign(rv.Interface().(CustomSchemaType).RayoSchema(s))
		if schema.name == "" {
			schema.name = strings.SplitN(t.Name(), "[", 2)[0]
		}
		return schema
	default:
		schema.derefAssign(Which(s.reflectsImpl(t)))
		schema.name = strings.SplitN(t.Name(), "[", 2)[0]
		return schema
	}
}

func SchemaOf(v any, s *SchemaState) *Schema {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer {
		panic("won't base schema on non-pointer value")
	}
	return s.schemaOfImpl(rv.Type())
}

func SchemaOfType[T any](s *SchemaState) *Schema {
	var zero T
	return SchemaOf(&zero, s)
}

type Property struct {
	name      string
	value     *Schema
	optional  *bool
	mutexIDs  map[uint32]struct{}
	dependent MappingOption
}

type dynamicProperties struct {
	matcher  ScalarMatcher
	value    *Schema
	mutexIDs map[uint32]struct{}
}

func Inlined(schema *Schema) MappingOption {
	return func(m *MappingConfig, _ MappingOptionInput) {
		m.inline = append(m.inline, schema)
	}
}

func HasProp(name string, value *Schema, opts ...PropOption) MappingOption {
	opt := Group(opts...)
	return func(m *MappingConfig, input MappingOptionInput) {
		p, ok := m.props[name]
		if !ok {
			p = &Property{name: name, value: value, mutexIDs: map[uint32]struct{}{}}
			m.props[name] = p
		}
		opt(p, PropOptionInput{})
		for _, id := range input.mutexIDs {
			p.mutexIDs[id] = struct{}{}
		}
		if p.dependent != nil {
			m.dependents[name] = p.dependent
		}
	}
}

func ConfiguresProp(name string, opts ...PropOption) MappingOption {
	return func(c *MappingConfig, input MappingOptionInput) {
		prop, ok := c.props[name]
		if !ok {
			panic(fmt.Sprintf("property %q not registered before ConfiguresProp()", name))
		}
		HasProp(name, prop.value, opts...)(c, input)
	}
}

func ReferencesProps(names ...string) MappingOption {
	return func(c *MappingConfig, input MappingOptionInput) {
		for _, name := range names {
			prop, ok := c.props[name]
			if !ok {
				panic(fmt.Sprintf("property %q not registered before ReferencesProps()", name))
			}
			HasProp(name, prop.value)(c, input)
		}
	}
}

type ScalarMatcher interface {
	Criteria() string
	Match(key string, nodeOrValue any) (string, bool, error)
}

func HasDynamicProps(matcher ScalarMatcher, s *Schema, opts ...PropOption) MappingOption {
	props := &dynamicProperties{matcher, s, map[uint32]struct{}{}}
	return func(m *MappingConfig, input MappingOptionInput) {
		for _, id := range input.mutexIDs {
			props.mutexIDs[id] = struct{}{}
		}
		m.dynamicProps = append(m.dynamicProps, props)
	}
}

type builtinScalarMatcher struct {
	criteria string
	match    func(scalar string, nodeOrValue any) (string, bool, error)
}

func (m *builtinScalarMatcher) Criteria() string {
	return m.criteria
}

func (m *builtinScalarMatcher) Match(scalar string, nodeOrValue any) (string, bool, error) {
	return m.match(scalar, nodeOrValue)
}

func NewScalarMatchFunc(criteria string, match func(scalar string, nodeOrValue any) (string, bool, error)) ScalarMatcher {
	return &builtinScalarMatcher{criteria, match}
}

func reref[T any](ptr *T) *T {
	if ptr == nil {
		return nil
	}
	v := *ptr
	return &v
}

func (s Schema) clone() *Schema {
	return &Schema{
		s.resolved,
		s.unrestricted,
		s.name,
		s.typ,
		slices.Clone(s.enum),
		reref(s.items),
		*s.MappingConfig.clone(),
		slices.Clone(s.customMatchers),
		reref(s.metadata),
	}
}

func (m MappingConfig) clone() *MappingConfig {
	return &MappingConfig{
		maps.Clone(m.props),
		slices.Clone(m.dynamicProps),
		maps.Clone(m.disjunctUnions),
		maps.Clone(m.dependents),
		m.extraProps,
		maps.Clone(m.extraPropsMutexIDs),
		m.inline,
	}
}

func (s Schema) Which(opts ...SchemaOption) *Schema {
	dst := s.clone()
	Group(opts...)(dst, struct{}{})
	return dst
}

func newSchema(resolved bool) *Schema {
	return &Schema{
		resolved:      resolved,
		typ:           AnyType,
		MappingConfig: *NewMappingConfig(),
	}
}

var Any = &Schema{resolved: true, unrestricted: true}

func Which(opts ...SchemaOption) *Schema {
	s := newSchema(true)
	Group(opts...)(s, struct{}{})
	return s
}

func Type(t SchemaType) *Schema {
	return Which(HasType(t))
}

func Null() *Schema {
	return Type(NullType)
}

func Boolean() *Schema {
	return Type(BooleanType)
}

func Integer() *Schema {
	return Type(IntegerType)
}

func Float() *Schema {
	return Type(FloatType)
}

func Number() *Schema {
	return Type(NumberType)
}

func String() *Schema {
	return Type(StringType)
}

func Timestamp() *Schema {
	return Type(TimestampType)
}

func Binary() *Schema {
	return Type(BinaryType)
}

func AnySequence() *Schema {
	return Type(SequenceType)
}

func Mapping(opts ...MappingOption) *Schema {
	return Which(HasType(MappingType), HasMappingOptions(opts...))
}

func Enum(values ...string) *Schema {
	return Which(IsEnum(values...))
}

func Const(value string) *Schema {
	return Enum(value)
}

func SequenceOf(items *Schema) *Schema {
	return Which(HasType(SequenceType), HasItems(items))
}

func Circular(schemaFunc func(self *Schema) *Schema) *Schema {
	var schema Schema
	schema = *schemaFunc(&schema)
	return &schema
}

type (
	SchemaOptionInput  struct{}
	MappingOptionInput struct {
		mutexIDs []uint32
	}
	PropOptionInput    struct{}
	ChoicesOptionInput struct{}
)

type (
	SchemaOption  = Option[*Schema, SchemaOptionInput]
	MappingOption = Option[*MappingConfig, MappingOptionInput]
	PropOption    = Option[*Property, PropOptionInput]
	ChoicesOption = Option[Choices, ChoicesOptionInput]
)

func HasName(name string) SchemaOption {
	return func(s *Schema, _ SchemaOptionInput) {
		s.name = name
	}
}

func UpdatesName(fn func(prev string) string) SchemaOption {
	return func(s *Schema, _ SchemaOptionInput) {
		s.name = fn(s.name)
	}
}

func HasType(t SchemaType) SchemaOption {
	return func(s *Schema, _ SchemaOptionInput) {
		s.typ = t
	}
}

func UpdatesType(fn func(prev SchemaType) SchemaType) SchemaOption {
	return func(s *Schema, _ SchemaOptionInput) {
		s.typ = fn(s.typ)
	}
}

func IsEnum(values ...string) SchemaOption {
	return func(s *Schema, _ SchemaOptionInput) {
		s.enum = values
	}
}

func IsConst(value string) SchemaOption {
	return func(s *Schema, _ SchemaOptionInput) {
		s.enum = []string{value}
	}
}

func HasItems(items *Schema) SchemaOption {
	return func(s *Schema, _ SchemaOptionInput) {
		s.items = items
	}
}

func HasMappingOptions(opts ...MappingOption) SchemaOption {
	opt := Group(opts...)
	return func(s *Schema, _ SchemaOptionInput) {
		opt(&s.MappingConfig, MappingOptionInput{})
	}
}

type Choices map[string]MappingOption

func HasDisjunctUnion(tag string, choices ...ChoicesOption) MappingOption {
	c := Choices{}
	Group(choices...)(c, struct{}{})
	return func(m *MappingConfig, _ MappingOptionInput) {
		delete(m.props, tag)
		m.disjunctUnions[tag] = c
	}
}

func HasChoice(name string, opts ...MappingOption) ChoicesOption {
	opt := Group(opts...)
	return func(c Choices, _ ChoicesOptionInput) {
		c[name] = opt
	}
}

var mutexIDCounter atomic.Uint32

func HasMutexGroup(opts ...MappingOption) MappingOption {
	id := mutexIDCounter.Load()
	mutexIDCounter.Add(1)
	opt := Group(opts...)
	return func(c *MappingConfig, input MappingOptionInput) {
		opt(c, MappingOptionInput{
			mutexIDs: append(input.mutexIDs, id),
		})
	}
}

func HasExtraProps(schema *Schema) MappingOption {
	return func(m *MappingConfig, input MappingOptionInput) {
		m.extraProps = schema
		m.extraPropsMutexIDs = map[uint32]struct{}{}
		for _, id := range input.mutexIDs {
			m.extraPropsMutexIDs[id] = struct{}{}
		}
	}
}

func Required(p *Property, _ PropOptionInput) {
	optional := false
	p.optional = &optional
}

func Optional(p *Property, _ PropOptionInput) {
	optional := true
	p.optional = &optional
}

func WithDependent(opts ...MappingOption) PropOption {
	opt := Group(opts...)
	return func(p *Property, _ PropOptionInput) {
		p.dependent = opt
	}
}

func HasScalarMatchers(matchers ...ScalarMatcher) SchemaOption {
	return func(s *Schema, _ SchemaOptionInput) {
		s.customMatchers = matchers
	}
}

func HasMetadata(metadata *Metadata) SchemaOption {
	return func(s *Schema, _ SchemaOptionInput) {
		s.metadata = metadata
	}
}
