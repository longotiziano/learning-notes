package diccionario

import (
	TDACola "tdas/cola"
	TDAPila "tdas/pila"
)

const _ERROR_CLAVE_INEXISTENTE = "La clave no pertenece al diccionario"
const _ERROR_ITERADOR_TERMINO = "El iterador termino de iterar"

// si 1era clave < 2da, devuelve < 0
type funcCmp[K comparable] func(K, K) int

type abb[K comparable, V any] struct {
	raiz     *nodoAbb[K, V]
	cantidad int
	cmp      funcCmp[K]
}

type nodoAbb[K comparable, V any] struct {
	izquierdo *nodoAbb[K, V]
	derecho   *nodoAbb[K, V]
	clave     K
	dato      V
}

type iteradorAbb[K comparable, V any] struct {
	pila  TDAPila.Pila[*nodoAbb[K, V]]
	desde *K
	hasta *K
	cmp   funcCmp[K]
}

func CrearABB[K comparable, V any](funcion_cmp funcCmp[K]) DiccionarioOrdenado[K, V] {
	return &abb[K, V]{nil, 0, funcion_cmp}
}

func crearNodoABB[K comparable, V any](clave K, dato V) *nodoAbb[K, V] {
	return &nodoAbb[K, V]{nil, nil, clave, dato}
}

// devuelve un puntero al puntero del nodo que contiene la clave,
// o un puntero al puntero donde debería estar el nodo con la clave
func (abb *abb[K, V]) obtenerEnlace(nodo **nodoAbb[K, V], clave K) **nodoAbb[K, V] {
	if *nodo == nil || abb.cmp(clave, (*nodo).clave) == 0 {
		return nodo
	}
	if abb.cmp(clave, (*nodo).clave) < 0 {
		return abb.obtenerEnlace(&((*nodo).izquierdo), clave)
	}
	return abb.obtenerEnlace(&((*nodo).derecho), clave)
}

func (abb *abb[K, V]) Guardar(clave K, dato V) {
	nodo := abb.obtenerEnlace(&abb.raiz, clave)
	if *nodo == nil {
		abb.cantidad++
		*nodo = crearNodoABB(clave, dato)
	} else {
		(*nodo).dato = dato
	}
}

func (abb *abb[K, V]) Pertenece(clave K) bool {
	return *abb.obtenerEnlace(&abb.raiz, clave) != nil
}

func (abb *abb[K, V]) Obtener(clave K) V {
	nodo := abb.obtenerEnlace(&abb.raiz, clave)
	if *nodo != nil {
		return (*nodo).dato
	}
	panic(_ERROR_CLAVE_INEXISTENTE)
}

// borra el nodo con la clave y devuelve el dato que contenía. Si no existe, lanza un panic.
// maneja los 3 casos: nodo hoja, nodo con un hijo, nodo con dos hijos
func (abb *abb[K, V]) Borrar(clave K) V {
	nodo := abb.obtenerEnlace(&abb.raiz, clave)
	if *nodo == nil {
		panic(_ERROR_CLAVE_INEXISTENTE)
	}
	dato := (*nodo).dato

	if (*nodo).derecho == nil && (*nodo).izquierdo == nil {
		*nodo = nil

	} else if (*nodo).derecho != nil && (*nodo).izquierdo != nil {
		izquierdo := (*nodo).izquierdo
		derecho := (*nodo).derecho

		enlace := &izquierdo
		for (*enlace).derecho != nil {
			enlace = &(*enlace).derecho
		}

		nodoARemplazar := *enlace
		subarbolIzquierdo := nodoARemplazar.izquierdo

		*enlace = subarbolIzquierdo

		if nodoARemplazar == izquierdo {
			nodoARemplazar.izquierdo = subarbolIzquierdo
		} else {
			nodoARemplazar.izquierdo = izquierdo
		}

		nodoARemplazar.derecho = derecho
		*nodo = nodoARemplazar

	} else if (*nodo).derecho != nil {
		*nodo = (*nodo).derecho
	} else {
		*nodo = (*nodo).izquierdo
	}

	abb.cantidad--
	return dato
}

func (abb *abb[K, V]) Cantidad() int {
	return abb.cantidad
}

func (abb *abb[K, V]) Iterar(visitar func(K, V) bool) {
	abb.raiz.iterarRango(nil, nil, visitar, abb.cmp)
}

// iterador interno
func (abb *abb[K, V]) IterarRango(desde *K, hasta *K, visitar func(K, V) bool) {
	abb.raiz.iterarRango(desde, hasta, visitar, abb.cmp)
}

func (nodo *nodoAbb[K, V]) iterarRango(desde *K, hasta *K, visitar func(K, V) bool, cmp funcCmp[K]) bool {
	if nodo == nil {
		return true
	}

	if desde == nil || cmp(nodo.clave, *desde) > 0 {
		if !nodo.izquierdo.iterarRango(desde, hasta, visitar, cmp) {
			return false
		}
	}

	enRangoDesde := desde == nil || cmp(nodo.clave, *desde) >= 0
	enRangoHasta := hasta == nil || cmp(nodo.clave, *hasta) <= 0

	if enRangoDesde && enRangoHasta {
		if !visitar(nodo.clave, nodo.dato) {
			return false
		}
	}

	if hasta == nil || cmp(nodo.clave, *hasta) < 0 {
		if !nodo.derecho.iterarRango(desde, hasta, visitar, cmp) {
			return false
		}
	}

	return true
}

// iterador externo

func (iter *iteradorAbb[K, V]) apilarIzquierdos(nodo *nodoAbb[K, V]) {
	for nodo != nil {
		if iter.desde != nil && iter.cmp(nodo.clave, *iter.desde) < 0 {
			nodo = nodo.derecho
		} else {
			iter.pila.Apilar(nodo)
			nodo = nodo.izquierdo
		}
	}
}

func (abb *abb[K, V]) Iterador() IterDiccionario[K, V] {
	return abb.IteradorRango(nil, nil)
}

func (abb *abb[K, V]) IteradorRango(desde *K, hasta *K) IterDiccionario[K, V] {
	iter := &iteradorAbb[K, V]{
		pila:  TDAPila.CrearPilaDinamica[*nodoAbb[K, V]](),
		desde: desde,
		hasta: hasta,
		cmp:   abb.cmp,
	}
	iter.apilarIzquierdos(abb.raiz)
	return iter
}

func (iter *iteradorAbb[K, V]) HayAlgoMas() bool {
	if iter.pila.EstaVacia() {
		return false
	}
	if iter.hasta != nil && iter.cmp(iter.pila.VerTope().clave, *iter.hasta) > 0 {
		return false
	}
	return true
}

func (iter *iteradorAbb[K, V]) VerActual() (K, V) {
	if !iter.HayAlgoMas() {
		panic(_ERROR_ITERADOR_TERMINO)
	}
	nodo := iter.pila.VerTope()
	return nodo.clave, nodo.dato
}

func (iter *iteradorAbb[K, V]) Avanzar() {
	if !iter.HayAlgoMas() {
		panic(_ERROR_ITERADOR_TERMINO)
	}
	desapilado := iter.pila.Desapilar()
	iter.apilarIzquierdos(desapilado.derecho)
}

// la idea es intentar es que donde se tenga que insertar la raiz de b, entonces ahí hay una propiedad de abb:
// si estoy en a y voy al hijo derecho b, entonces sabemos que en b hay una cota minima a
// si de b voy al hijo izquierdo c, entonecs sabemos que hay una cota maxima b
// esto es: c pertenece al rango de (a, b)
// entonces, si agarramos el minimo y el maximo de b, tienen que estar contenidos en el rango (a, b) previamente dicho
func (a *abb[K, V]) Injertar(b *abb[K, V]) bool {
	if b == nil || b.raiz == nil {
		return true
	}
	bMax := b.raiz.buscarMax().clave
	bMin := b.raiz.buscarMin().clave                         // log m
	cotaInf, cotaSup, nodo := a.encontrarCotas(b.raiz.clave) // log n
	if (cotaInf != nil && a.cmp(*cotaInf, bMin) > 0) || (cotaSup != nil && a.cmp(bMax, *cotaSup) > 0) {
		return false
	}
	(*nodo) = b.raiz
	a.cantidad += b.cantidad
	b.raiz = nil
	b.cantidad = 0
	return true
}

// dada una clave, devuelve la cota inferior y superior de su ubicación
func (a *abb[K, V]) encontrarCotas(clave K) (*K, *K, **nodoAbb[K, V]) {
	actual := &a.raiz
	var cotaInf, cotaSup *K
	for *actual != nil {
		if a.cmp((*actual).clave, clave) < 0 {
			cotaInf = &(*actual).clave
			actual = &(*actual).derecho
		} else {
			cotaSup = &(*actual).clave
			actual = &(*actual).izquierdo
		}
	}
	return cotaInf, cotaSup, actual
}

func (a *nodoAbb[K, V]) buscarMax() *nodoAbb[K, V] {
	if a.derecho == nil {
		return a
	}
	return a.derecho.buscarMax()
}

func (a *nodoAbb[K, V]) buscarMin() *nodoAbb[K, V] {
	if a.izquierdo == nil {
		return a
	}
	return a.izquierdo.buscarMin()
}

func (a *abb[K, V]) IterarNivelesInverso(visitar func(K, V) bool) {
	if a.raiz == nil {
		return
	}
	cola := TDACola.CrearColaEnlazada[*nodoAbb[K, V]]()
	pila := TDAPila.CrearPilaDinamica[*nodoAbb[K, V]]()
	cola.Encolar(a.raiz)
	for !cola.EstaVacia() {
		nodo := cola.Desencolar()
		pila.Apilar(nodo)
		if nodo.izquierdo != nil {
			cola.Encolar(nodo.izquierdo)
		}
		if nodo.derecho != nil {
			cola.Encolar(nodo.derecho)
		}
	}
	for !pila.EstaVacia() {
		nodo := pila.Desapilar()
		if !visitar(nodo.clave, nodo.dato) {
			return
		}
	}
}

type helperBin struct {
	inicio int
	final  int
}

// mi idea es recorrer el arreglo con una búsqueda binaria, e ir seleccionando cada "medio" como un nodo, y la parte
// izquierda de ese nodo corresponde a la parte izquierda del medio en el arreglo. Lo mismo con la parte derecha.
// esto asegura que el arreglo esté balanceado, ya que siempre estoy dejando cantidades casi iguales en la izquierda
// y la derecha de cada nodo
func modArregloABB(arr []int) []int {
	if len(arr) == 0 {
		return []int{}
	}

	arrABB := make([]int, len(arr))
	pos := 0
	cola := TDACola.CrearColaEnlazada[helperBin]()
	cola.Encolar(helperBin{0, len(arr) - 1})

	for !cola.EstaVacia() {
		auxIndex := cola.Desencolar()
		i := auxIndex.inicio
		f := auxIndex.final
		if i > f {
			continue
		}
		medio := i + (f-i)/2
		arrABB[pos] = arr[medio]
		pos++
		cola.Encolar(helperBin{i, medio - 1})
		cola.Encolar(helperBin{medio + 1, f})
	}
	return arrABB
}
