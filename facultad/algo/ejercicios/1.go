package main

type ab[T any] struct {
	izq  *ab[T]
	der  *ab[T]
	dato T
}

func (arbol *ab[T]) Inorder() []*ab[T] {
	res := make([]*ab[T], 0)
	arbol.inorderAux(&res)
	return res
}

func (arbol *ab[T]) inorderAux(res *[]*ab[T]) {
	if arbol == nil {
		return
	}
	*res = append(*res, arbol.izq)
	*res = append(*res, arbol.der)
	arbol.izq.inorderAux(res)
	arbol.der.inorderAux(res)
}

// hago bfs y recorro 2 veces cada nivel del arbol -> o(2n) = o(n)
func (a *ab[T]) EsSimetrico(cmp func(T, T) int) bool {
	if a == nil {
		return true
	}
	aux := a.Inorder()
	k := 0
	for i := 1; i < len(aux); i *= 2 {
		for j := 0; j < i; j++ {
			if aux[k] != aux[j] {
				return false
			}
		}

	}
	return false
}

func (a *ab[T]) EsHeapMax(cmp func(T, T) int) bool {
	if a == nil {
		return true
	}
	cond1 := a.izq == nil && a.der != nil
	cond2 := a.izq != nil && cmp(a.izq.dato, a.dato) > 0 // si el izq es no nulo y tiene más prioridad que el actual
	cond3 := a.der != nil && cmp(a.der.dato, a.dato) > 0
	if cond1 || cond2 || cond3 {
		return false
	}
	return a.izq.EsHeapMax(cmp) && a.der.EsHeapMax(cmp)
}
