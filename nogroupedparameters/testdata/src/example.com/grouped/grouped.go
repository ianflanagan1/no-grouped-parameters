package grouped

func Params(a, b int) {} // want `a, b share one written type; write it after each name: a int, b int`

func Results() (x, y error) { return nil, nil } // want `x, y share one written type`

func TypeParams[V, R any](v V) R { var r R; return r } // want `V, R share one written type; write it after each name: V any, R any`

func Mixed[K comparable, V, R any](k K, v V) R { var r R; return r } // want `V, R share one written type`

func Three(a, b, c string, n int) {} // want `a, b, c share one written type; write it after each name: a string, b string, c string`

func Commented(a /* first */, b int) {} // want `a, b share one written type`

func Constraint[A, B interface{ ~int | ~string }]() {} // want `A, B share one written type`

type Pair[A, B any] struct { // want `A, B share one written type`
	First  A
	Second B
}

type Handler func(a, b int) // want `a, b share one written type`

type Shape interface {
	Scale(x, y float64) // want `x, y share one written type`
}

type T struct{}

func (T) Method(a, b int) {} // want `a, b share one written type`

var literal = func(a, b int) {} // want `a, b share one written type`
