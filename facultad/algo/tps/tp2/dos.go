package main

import (
	"fmt"
	TDADic "tdas/diccionario"
	"time"
)

const CANTIDAD_REQUESTS_DOS = 5
const PERIODO_REQUESTS_DOS = 2

// Devuelve true si la diferencia entre las fechas de los requests es menor al periodo establecido para DoS
func rompePeriodoDoS(request1, request2 ipRequest) bool {
	return request2.fecha.Sub(request1.fecha) < PERIODO_REQUESTS_DOS*time.Second
}

/*
Recorre las requests de una ip y determina si es un atacante DoS, es decir, si tiene 5 requests en un periodo de 2 segundos.
Complejidad: O(r) con r la cantidad de requests de la ip.
*/
func esAtacante(ip *ip) bool {
	reqs := ip.requests
	if len(reqs) < CANTIDAD_REQUESTS_DOS {
		return false
	}
	for i := 0; i <= len(reqs)-CANTIDAD_REQUESTS_DOS; i++ {
		limInf := reqs[i]
		limSup := reqs[i+CANTIDAD_REQUESTS_DOS-1]
		if rompePeriodoDoS(limInf, limSup) {
			return true
		}
	}
	return false
}

/*
Recorro todo el diccionario O(n) (n cantidad de registros), y dado que el archivo de log está ordenado cronológicamente,
intento acumular 5 requests en un plazo de 2 segundos a medida que recorro el diccionario de IPs.

Complejidad: O(n) con n la cantidad de registros en el archivo de log.
*/
func obtenerAtacantes(ips TDADic.Diccionario[string, *ip]) []*ip {
	atacantes := make([]*ip, 0)
	for iterIps := ips.Iterador(); iterIps.HayAlgoMas(); iterIps.Avanzar() {
		_, ip := iterIps.VerActual()
		if esAtacante(ip) {
			atacantes = append(atacantes, ip)
		}
	}
	return atacantes
}

/*
Recibe un diccionario con todas las IPs y sus requests, y muestra por salida estándar las IPs que son atacantes DoS.
Complejidad: O(n) con n la cantidad de registros en el archivo de log.
*/
func mostrarDoS(ips TDADic.Diccionario[string, *ip]) {
	atacantes := obtenerAtacantes(ips)
	atacantes = ordenarIps(atacantes)
	for _, ip := range atacantes {
		fmt.Println("DoS: " + ip.verIp())
	}
	fmt.Println("OK")
}
