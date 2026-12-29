package rutinalib

import (
	"iter"
	"maps"
)

type Matrix[T any] = []*MatrixRow[T]

type MatrixRow[T any] struct {
	Name    string
	Columns T
}

func CartesianProduct[T ~[]any](matrix Matrix[T]) iter.Seq[map[string]any] {
	return func(yield func(map[string]any) bool) {
		if len(matrix) == 0 {
			return
		}
		var level func(int, map[string]any) bool
		level = func(index int, current map[string]any) bool {
			if index == len(matrix) {
				return yield(maps.Clone(current))
			}
			row := matrix[index]
			for _, val := range row.Columns {
				current[row.Name] = val
				if !level(index+1, current) {
					return false
				}
			}
			return true
		}
		_ = level(0, map[string]any{})
	}
}
