package rayomicro

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/goccy/go-yaml/ast"
	"github.com/gorutina/rutina/rayo"
	"github.com/gorutina/rutina/rayo/tokens"
)

var reflectToSchemaType = map[reflect.Kind]rayo.SchemaType{
	0:               rayo.NullType,
	reflect.Bool:    rayo.BooleanType,
	reflect.Int:     rayo.IntegerType,
	reflect.Int8:    rayo.IntegerType,
	reflect.Int16:   rayo.IntegerType,
	reflect.Int32:   rayo.IntegerType,
	reflect.Int64:   rayo.IntegerType,
	reflect.Uint:    rayo.IntegerType,
	reflect.Uint8:   rayo.IntegerType,
	reflect.Uint16:  rayo.IntegerType,
	reflect.Uint32:  rayo.IntegerType,
	reflect.Uint64:  rayo.IntegerType,
	reflect.Float32: rayo.FloatType,
	reflect.Float64: rayo.FloatType,
	reflect.String:  rayo.StringType,
	reflect.Array:   rayo.SequenceType,
	reflect.Slice:   rayo.SequenceType,
	reflect.Map:     rayo.MappingType,
	reflect.Struct:  rayo.MappingType,
}

func ReflectToSchemaType(kind reflect.Kind) rayo.SchemaType {
	return reflectToSchemaType[kind]
}

func checkType(s *rayo.State, tk *tokens.Token, nt ast.NodeType, expected, t rayo.SchemaType) bool {
	if !expected.Has(t) {
		s.Emit(&rayo.TypeInterpretationError{
			Range:    tokens.RangeFor(tk, nt),
			Token:    tk,
			Expected: expected,
			Actual:   t,
		})
		return false
	}
	return true
}

func processValue(s *rayo.State, spec *rayo.Specification, n ast.Node, v reflect.Value) {
	if !spec.DidResolve() {
		panic("unresolved schema - cannot rely on state.SchemaOf(a) in b.RayoSchema if a and b share same type")
	}
	if spec.IsUnrestricted() {
		return
	}
	var tk *tokens.Token
	var nt ast.NodeType
	if n != nil {
		tk, nt = n.GetToken(), n.Type()
	}
	if !v.IsValid() {
		checkType(s, tk, nt, spec.GetType(), rayo.NullType)
		return
	}

	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		processValue(s, spec, n, v.Elem())
	default:
		enum := spec.GetEnum()
		if enum != nil && !slices.Contains(enum, fmt.Sprint(v.Interface())) {
			s.Emit(&rayo.EnumError{
				Range: tokens.RangeFor(tk, nt),
				Token: tk,
				Enum:  enum,
			})
		}
		for _, matcher := range spec.GetCustomMatchers() {
			iv := v.Interface()
			if _, matches, err := matcher.Match(fmt.Sprint(iv), iv); !matches {
				if err == nil {
					err = fmt.Errorf("unmet criteria: %s", matcher.Criteria())
				}
				s.Emit(&rayo.ScalarValidationError{
					Range: tokens.RangeFor(tk, nt),
					Token: tk,
					Err:   err,
				})
			}
		}
		checkType(s, tk, nt, spec.GetType(), reflectToSchemaType[v.Kind()])
	case reflect.Array, reflect.Slice:
		if checkType(s, tk, nt, spec.GetType(), rayo.SequenceType) {
			items := spec.GetItems()
			if items == nil {
				return
			}
			for idx := range v.Len() {
				processValue(s, rayo.SpecifyFromSchema(items), n, v.Index(idx))
			}
		}
	case reflect.Map:
		if checkType(s, tk, nt, spec.GetType(), rayo.MappingType) {
			excluded := map[string]struct{}{}
			mapRange := v.MapRange()
			values := map[string]reflect.Value{}
			for mapRange.Next() {
				key := fmt.Sprint(mapRange.Key())
				values[key] = mapRange.Value()
				if dependent, ok := spec.GetDependent(key); ok {
					spec = rayo.SpecifyFromSchema((*rayo.Schema)(spec).Which(rayo.HasMappingOptions(dependent)))
				}
			}
			requiredLeft := map[string]struct{}{}
			for key := range spec.GetDisjunctUnions() {
				requiredLeft[key] = struct{}{}
			}
			for key, rv := range values {
				union, ok := spec.GetDisjunctUnion(key)
				if !ok {
					continue
				}
				delete(requiredLeft, key)
				delete(values, key)
				excluded[key] = struct{}{}
				value := fmt.Sprint(rv.Interface())
				choices, ok := union[value]
				if !ok {
					s.Emit(&rayo.InvalidUnionTagError{
						Range:  tokens.RangeFor(tk, nt),
						Token:  tk,
						Actual: &value,
					})
					continue
				}
				c := rayo.NewMappingConfig()
				choices(c, rayo.MappingOptionInput{})
				spec = rayo.SpecifyFromSchema((*rayo.Schema)(spec).Which(rayo.HasMappingOptions(choices)))
			}
			for key, p := range spec.GetProps() {
				if !p.IsRequired() {
					continue
				}
				_, shouldExclude := excluded[key]
				if !shouldExclude {
					requiredLeft[key] = struct{}{}
				}
			}
			mutexIDs := map[any]string{}
			handleProp := func(rv reflect.Value, key string) bool {
				if prop, isStatic := spec.GetProp(key); isStatic {
					delete(requiredLeft, key)
					processValue(s, rayo.SpecifyFromSchema(prop.GetValue()), n, rv)
					for id := range prop.GetMutexIDs() {
						if existing, ok := mutexIDs[id]; ok {
							s.Emit(&rayo.MutuallyExclusivePropertiesError{
								Range:  tokens.RangeFor(tk, nt),
								Token:  tk,
								First:  existing,
								Second: key,
							})
							return true
						}
						mutexIDs[id] = key
					}
					return true
				}
				var dynamicPropMatched bool
				spec.GetDynamicPropsFunc(func(props *rayo.DynamicPropertySpecification) bool {
					if _, matches, err := props.GetMatcher().Match(key, key); matches {
						dynamicPropMatched = true
						if err != nil {
							s.Emit(&rayo.ScalarValidationError{
								Range: tokens.RangeFor(tk, nt),
								Token: tk,
								Err:   err,
							})
							return false
						}
						processValue(s, rayo.SpecifyFromSchema(props.GetValue()), n, rv)
						return false
					}
					return true
				})
				if dynamicPropMatched {
					return true
				}
				if extraProps := spec.GetExtraProps(); extraProps != nil {
					processValue(s, rayo.SpecifyFromSchema(extraProps), n, rv)
					return true
				}
				return false
			}
			for key, rv := range values {
				ok := handleProp(rv, key)
				if !ok {
					s.Emit(&rayo.InvalidPropertyNameError{
						Range: tokens.RangeFor(tk, nt),
						Token: tk,
						Name:  key,
					})
					continue
				}
			}
			handleMissingProp := func(name string) {
				if prop, isStatic := spec.GetProp(name); isStatic {
					for id := range prop.GetMutexIDs() {
						if _, ok := mutexIDs[id]; ok {
							return
						}
					}
				}
				s.Emit(&rayo.MissingPropertyError{
					Range: tokens.RangeFor(tk, nt),
					Token: tk,
					Names: []string{name},
				})
			}
			for _, name := range slices.Sorted(maps.Keys(requiredLeft)) {
				handleMissingProp(name)
			}
		}
	}
}

func Validate(validator *rayo.Validator, n ast.Node, value any) bool {
	processValue(rayo.NewState(validator), validator.Specification(), n, reflect.ValueOf(value))
	return validator.OK()
}
