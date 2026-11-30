package main

type Arbol struct {
	izq  *Arbol
	der  *Arbol
	dato int
}

// voy poniendo de raiz en raiz, según corresponde
/*
5 [2 [1] [3 4]] [7 9]
[[1] 2 [[3] 4]] 5 [[7] 9]

Tenemos 2 llamados recursivos, el problema se divide en 2 cada llamado, y resto de operaciones o(n)
por lo tanto, por teorema maestro:

A = 2
B = 2
n^C = n -> C = 1

log_B(A) = 1 = C -> O(n^C log n) -> O(n log n)
*/
func (a *Arbol) CrearArbol(preorder []int, inorder []int) *Arbol {
	if len(preorder) == 0 || len(inorder) == 0 {
		return nil
	}
	raiz := preorder[0]
	if len(preorder) == 1 || len(inorder) == 1 {
		return &Arbol{nil, nil, raiz}
	}
	indexRaiz := 0
	for i, n := range inorder { // o(n) en el peor caso (arbol hacia la izquierda)
		if n == raiz {
			indexRaiz = i
			break
		}
	}
	auxPreIzq := preorder[1 : indexRaiz+1]
	auxPreDer := preorder[indexRaiz+1:]
	auxInIzq := inorder[:indexRaiz]
	auxInDer := inorder[indexRaiz+1:]
	b := &Arbol{nil, nil, raiz}
	b.izq = b.izq.CrearArbol(auxPreIzq, auxInIzq)
	b.der = b.der.CrearArbol(auxPreDer, auxInDer)
	return b
}

func (a *Arbol) Quiebres() int {
	if a == nil {
		return 0
	}
	return a.izq._quiebres(false) + a.der._quiebres(true)
}

func (a *Arbol) _quiebres(esDerecho bool) int {
	if a == nil {
		return 0
	}
	derNil := a.der == nil
	izqNil := a.izq == nil
	if esDerecho {
		if derNil && !izqNil {
			return 1 + a.izq._quiebres(false)
		}
	} else {
		if !derNil && izqNil {
			return 1 + a.der._quiebres(true)
		}
	}
	return a.izq._quiebres(false) + a.der._quiebres(true)
}
