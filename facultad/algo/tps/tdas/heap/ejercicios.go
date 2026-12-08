package cola_prioridad

type racimo struct {
	azucar int
	planta string
}

func cmpUvas(r1, r2 racimo) int {
	return r2.azucar - r1.azucar
}

// devuelve en orden decreciente de azúcar
func racimosMasDulces(racimos []racimo, k, minAzucar int) []racimo {
	aceptables := make([]racimo, 0)
	if k <= 0 {
		return aceptables
	}
	// o(n)
	for _, racimo := range racimos {
		if racimo.azucar >= minAzucar { // todo o(1)
			aceptables = append(aceptables, racimo)
		}
	}
	var masDulces ColaPrioridad[racimo]
	if len(aceptables) > k {
		// o(k)
		masDulces = CrearHeapArr(aceptables[:k], cmpUvas)
		// o((n - k)log k)
		for i := k; i < len(aceptables); i++ {
			if aceptables[i].azucar > masDulces.VerMax().azucar { // o(1)
				masDulces.Desencolar()           // log k
				masDulces.Encolar(aceptables[i]) // log k
			}
		}
	} else {
		// o(k)
		masDulces = CrearHeapArr(aceptables, cmpUvas)
	}
	cant := masDulces.Cantidad()
	racimosOrdenados := make([]racimo, cant)
	for i := cant - 1; i >= 0; i-- {
		racimosOrdenados[i] = masDulces.Desencolar()
	}
	return racimosOrdenados
}

type pj struct {
	nombre     string
	iniciativa int
}

func cmpCombatientes(a, b pj) int {
	return b.iniciativa - a.iniciativa
}

func determinarOrdenDeAtaque(combatientes []pj, t int) []string {
	var hMin ColaPrioridad[pj]
	if t <= 0 {
		return []string{}
	}
	if len(combatientes) > t {
		hMin = CrearHeapArr(combatientes[:t], cmpCombatientes)
		for i := t; i < len(combatientes); i++ {
			if cmpCombatientes(combatientes[i], hMin.VerMax()) > 0 {
				hMin.Desencolar()
				hMin.Encolar(combatientes[i])
			}
		}
	} else {
		hMin = CrearHeapArr(combatientes, cmpCombatientes)
	}
	cant := hMin.Cantidad()
	atacantes := make([]string, cant)
	for i := cant - 1; i >= 0; i-- {
		atacantes[i] = hMin.Desencolar().nombre
	}
	return atacantes
}

/*
t(n) = o(n) + o(k) + o((n - k) log k) + o(k log k)
t(n) = o(n + k + n log k - k log k + k log k)
t(n) = o(n + k + n log k) = o(n log k), ya que n + k es redundante en comparación a n log k
*/

// llamamos n a la cantidad del 1er heap y m del 2do
// elementos que esten en el primero y no en el segundo
/*
func (h *heap[T]) Diferencia(heap2 *heap[T]) ColaPrioridad[T] {
	hashHeap2 := d.CrearHash[string, int]()
	for _,  := range heap2.datos { // o(m)
		hashHeap2.Guardar("", 0) // o(1) prom
	}
	res := make([]T, 0)
	for _, dato := range h.datos { // o(n)
		if !hashHeap2.Pertenece(dato) { // o(1) prom
			res = append(res, dato)
		}
	}
	return CrearHeapArr(res, h.cmp) // o(n)
}
*/
// o(n + m)
