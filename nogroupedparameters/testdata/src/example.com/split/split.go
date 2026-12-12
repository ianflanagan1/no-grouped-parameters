// Package split holds what passes: each name with its own type, unnamed
// parameters, struct fields and a generic type's receiver.
package split

func Params(a int, b int) {}

func Results() (x error, y error) { return nil, nil }

func TypeParams[V any, R any](v V) R { var r R; return r }

func Unnamed(int, string) {}

type Point struct {
	X, Y int
}

type Pair[A any, B any] struct {
	First  A
	Second B
}

func (p Pair[A, B]) Swap() Pair[B, A] { return Pair[B, A]{First: p.Second, Second: p.First} }
