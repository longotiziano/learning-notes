package main

import (
	TDADic "tdas/diccionario"
	TDAHeap "tdas/heap"
)

/*
En este módulo desarrollo el tipo de dato de sitio y demás funciones auxiliares
*/

type sitio struct {
	nombre  string
	visitas int
}

// si sitio1.visitas < sitio2.visitas devuelve < 0
func cmpSitios(sitio1, sitio2 sitio) int {
	return sitio1.visitas - sitio2.visitas
}

func crearSitio(nombre string, visitas int) sitio {
	return sitio{nombre, visitas}
}

func crearHeapSitios(sitios TDADic.Diccionario[string, int]) TDAHeap.ColaPrioridad[sitio] {
	arrSitios := make([]sitio, 0)
	for iter := sitios.Iterador(); iter.HayAlgoMas(); iter.Avanzar() {
		sitio, visitas := iter.VerActual()
		arrSitios = append(arrSitios, crearSitio(sitio, visitas))
	}
	return TDAHeap.CrearHeapArr(arrSitios, cmpSitios)
}

// Agrega un sitio al diccionario de sitios, incrementando su contador de solicitudes si ya existía, o agregándolo con contador 1 si no existía.
func agregarSitio(sitio string, sitios TDADic.Diccionario[string, int]) {
	if sitios.Pertenece(sitio) {
		cant := sitios.Obtener(sitio)
		sitios.Guardar(sitio, cant+1)
	} else {
		sitios.Guardar(sitio, 1)
	}
}
