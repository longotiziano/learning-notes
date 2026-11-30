package main

type cmpABB func(string, string) int

type campo struct {
	clave string
	dato  int
}

type abb struct {
	cmp   cmpABB
	izq   *abb
	der   *abb
	campo campo
}

// funcion auxiliar que, recibido un dato, devuelve un nodo
func (abb *abb) buscarNodo(n string) *abb {
	if abb == nil {
		return nil
	}
	comp := abb.cmp(n, abb.campo.clave)
	if comp == 0 {
		return abb
	}
	if comp < 0 {
		return abb.izq.buscarNodo(n)
	}
	return abb.der.buscarNodo(n)
}

// intenta concatenar de manera directa 2 árboles. Devuelve true si se pudo hacer, además de dejar b vacío.
// Caso contrario devuelve false y los deja como vinieron
func (a *abb) Injertar(b *abb) bool {
	esInjertable := true
	if b == nil {
		return esInjertable
	}
	iterB := b.Iterador()
	clave, dato := iterB.VerActual()
	a.Guardar(clave, dato)
	iterB.Avanzar()
	nodoRaiz := a.buscarNodo(clave)
	for iterB; iterB.HayAlgoMas() && esInjertable; iterB.Avanzar() {
		clave, dato := iterB.VerActual()
		a.Guardar(clave, dato)
		if !nodoRaiz.Pertenece(clave) {
			esInjertable = false
		}
	}
	if esInjertable {
		b = nil
	} else {
		for iterB2 := b.Iterador(); iterB2.HayAlgoMas(); iterB2.Avanzar() {
			k, _ := iterB2.VerActual()
			if a.Pertenece(k) {
				a.Borrar(k)
			}
		}
	}
	return esInjertable
}
