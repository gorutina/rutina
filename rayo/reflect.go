package rayo

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

func (s *SchemaState) reflectsImpl(t reflect.Type) SchemaOption {
	switch t.Kind() {
	case reflect.Invalid:
		panic("invalid reflect value")
	case reflect.Pointer:
		return s.reflectsImpl(t.Elem())
	case reflect.Map:
		return Group(
			HasType(MappingType),
			HasMappingOptions(HasExtraProps(s.schemaOfImpl(t.Elem()))),
		)
	case reflect.Array, reflect.Slice:
		return Group(HasType(SequenceType), HasItems(s.schemaOfImpl(t.Elem())))
	case reflect.Struct:
		return Group(HasType(MappingType), HasMappingOptions(s.reflectStructFields(t)))
	case reflect.Bool:
		return HasType(BooleanType)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return HasType(IntegerType)
	case reflect.Float32, reflect.Float64:
		return HasType(FloatType)
	case reflect.String:
		return HasType(StringType)
	default:
		return func(s *Schema, _ SchemaOptionInput) {
			s.unrestricted = true
		}
	}
}

func Reflects(v any, s *SchemaState) SchemaOption {
	rv := reflect.TypeOf(v)
	if rv.Kind() != reflect.Pointer {
		panic("won't reflect a non-pointer value")
	}
	return s.reflectsImpl(rv)
}

func ReflectsType[T any](s *SchemaState) SchemaOption {
	var zero T
	return Reflects(&zero, s)
}

type structReflector struct {
	*SchemaState
	names       map[string]struct{}
	only        []string
	mappingOpts []MappingOption
}

func (r *structReflector) assertName(name string) {
	if _, exists := r.names[name]; exists {
		panic(fmt.Errorf("duplicated struct field name %s", name))
	}
}

func (r *structReflector) reflect(t reflect.Type) {
	for idx := range t.NumField() {
		prop := r.reflectField(t, idx)
		if prop != nil {
			r.mappingOpts = append(r.mappingOpts, prop)
		}
	}
}

func (r *structReflector) reflectInline(ft reflect.Type) MappingOption {
	for ft.Kind() == reflect.Pointer {
		ft = ft.Elem()
	}
	return Inlined(r.schemaOfImpl(ft))
}

func (r *structReflector) reflectField(t reflect.Type, idx int) MappingOption {
	field := t.Field(idx)
	if !field.IsExported() && !field.Anonymous {
		return nil
	}
	rayoTag, yamlTag := field.Tag.Get("rayo"), getYAMLTag(field)
	if rayoTag == "-" || yamlTag == "-" {
		return nil
	}
	fieldName, rayoOptions := getTagOptions(rayoTag)
	yamlFieldName, yamlOptions := getTagOptions(yamlTag)
	if fieldName == "" {
		fieldName = yamlFieldName
	}
	var inline bool
	if fieldName == "" {
		fieldName = strings.ToLower(field.Name)
	}
	propOpts := []PropOption{Required}
	for _, opt := range append(yamlOptions, rayoOptions...) {
		switch opt {
		case "inline":
			inline = true
		case "required":
			propOpts = append(propOpts, Required)
		case "optional":
			propOpts = append(propOpts, Optional)
		}
	}
	r.assertName(fieldName)
	if inline {
		return r.reflectInline(t.Field(idx).Type)
	}
	if r.only != nil && !slices.Contains(r.only, fieldName) {
		return nil
	}
	r.names[fieldName] = struct{}{}
	propSchema := r.schemaOfImpl(t.Field(idx).Type)
	return HasProp(fieldName, propSchema, propOpts...)
}

func (s *SchemaState) reflectStructFields(t reflect.Type, only ...string) MappingOption {
	r := &structReflector{
		SchemaState: s,
		names:       map[string]struct{}{},
		only:        only,
	}
	r.reflect(t)
	return Group(r.mappingOpts...)
}

func ReflectsFieldsOn(v any, s *SchemaState, only ...string) MappingOption {
	rv := reflect.TypeOf(v)
	for rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		panic("not a struct")
	}
	return s.reflectStructFields(rv, only...)
}

func ReflectsFieldsOnType[T any](s *SchemaState, only ...string) MappingOption {
	var zero T
	return ReflectsFieldsOn(zero, s)
}

func getYAMLTag(field reflect.StructField) string {
	tag := field.Tag.Get("yaml")
	if tag == "" {
		tag = field.Tag.Get("json")
	}
	return tag
}

func getTagOptions(tag string) (string, []string) {
	options := strings.Split(tag, ",")
	if len(options) > 0 {
		return options[0], options[1:]
	}
	return "", nil
}
