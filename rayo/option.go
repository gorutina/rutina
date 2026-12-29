package rayo

type Option[C, I any] func(C, I)

func Group[C, I any](opts ...Option[C, I]) Option[C, I] {
	return func(c C, input I) {
		for _, opt := range opts {
			opt(c, input)
		}
	}
}
