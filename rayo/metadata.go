package rayo

type Metadata struct {
	title        string
	description  string
	defaultValue string
	deprecated   bool
	examples     []string
}

func (m Metadata) NewVariant(opts ...MetadataOption) *Metadata {
	dst := &m
	Group(opts...)(dst, struct{}{})
	return dst
}

func NewMetadata(opts ...MetadataOption) *Metadata {
	var m Metadata
	return m.NewVariant(opts...)
}

type MetadataOption = Option[*Metadata, struct{}]

func WithTitle(title string) MetadataOption {
	return func(m *Metadata, _ struct{}) {
		m.title = title
	}
}

func WithDescription(description string) MetadataOption {
	return func(m *Metadata, _ struct{}) {
		m.description = description
	}
}

func WithDefault(value string) MetadataOption {
	return func(m *Metadata, _ struct{}) {
		m.defaultValue = value
	}
}

func WithDeprecatedFlag(deprecated bool) MetadataOption {
	return func(m *Metadata, _ struct{}) {
		m.deprecated = deprecated
	}
}

func WithExamples(examples ...string) MetadataOption {
	return func(m *Metadata, _ struct{}) {
		m.examples = examples
	}
}
