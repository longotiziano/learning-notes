package main

/*
En este módulo desarrollo el tipo de dato de ip y demás funciones auxiliares
*/

import (
	"strconv"
	"strings"
	TDADic "tdas/diccionario"
	"time"
)

const RANGO_IP = 256

type ipRequest struct {
	fecha time.Time
	sitio string
}

type ip struct {
	parteA   int
	parteB   int
	parteC   int
	parteD   int
	requests []ipRequest
}

// Agrega una request y su información para una IP
func (i *ip) agregarRequest(fecha time.Time, sitio string) {
	info := ipRequest{fecha, sitio}
	i.requests = append(i.requests, info)
}

// elimina las requests de una ip
func (i *ip) limpiarRequests() {
	i.requests = nil
}

// devuelve la ip en formato string
func (i *ip) verIp() string {
	return strconv.Itoa(i.parteA) + "." + strconv.Itoa(i.parteB) + "." + strconv.Itoa(i.parteC) + "." + strconv.Itoa(i.parteD)
}

// dado un diccionario con punteros a ips, se limpian las requests de cada una de ellas
// complejidad: O(n), con n cantidad de elementos de requests en el diccionario.
func limpiarRequests(ips TDADic.Diccionario[string, *ip]) {
	for iter := ips.Iterador(); iter.HayAlgoMas(); iter.Avanzar() {
		_, ipAct := iter.VerActual()
		ipAct.limpiarRequests()
	}
}

/*
compara ips numéricamente, devolviendo un número positivo si ip1 > ip2, 0 si son iguales y un número negativo si ip1 < ip2
*/
func cmpIps(ip1, ip2 *ip) int {
	if ip1.parteA != ip2.parteA {
		return ip1.parteA - ip2.parteA
	}
	if ip1.parteB != ip2.parteB {
		return ip1.parteB - ip2.parteB
	}
	if ip1.parteC != ip2.parteC {
		return ip1.parteC - ip2.parteC
	}
	return ip1.parteD - ip2.parteD
}

// valida que haya 4 strings distintas en el array.
func validarTamIp(ipStrArr []string) bool {
	return len(ipStrArr) == 4
}

// valida que la IP se encuentre en rango de 0 a 255
func validarRango(nIp int) bool {
	return nIp >= 0 && nIp < RANGO_IP
}

// intenta convertir los 4 strings del ip a int positivo hasta el valor límite. Devuelve true en caso de éxito.
func convertirStrInt(ipStrArr []string) ([]int, bool) {
	numsIp := make([]int, 4)
	for i, numIp := range ipStrArr {
		n, err := strconv.Atoi(numIp)
		if err != nil {
			return nil, false
		}
		numsIp[i] = n
	}
	return numsIp, true
}

// valida el formato de la string recibida y devuelve un puntero a una IP en caso de éxito.
func crearIp(ipStr string) (*ip, bool) {
	requests := make([]ipRequest, 0)
	numsIpStr := strings.Split(ipStr, ".")
	tamOk := validarTamIp(numsIpStr)
	if !tamOk {
		return nil, false
	}
	numsIp, intOk := convertirStrInt(numsIpStr)
	if !intOk {
		return nil, false
	}
	for _, n := range numsIp {
		if !validarRango(n) {
			return nil, false
		}
	}
	return &ip{numsIp[0], numsIp[1], numsIp[2], numsIp[3], requests}, true
}

// uso radix sort con counting sort como auxiliar, lo que me da una complejidad de O(4(v + k)) = O(v) con v la cantidad de ips y k = 256
func ordenarIps(ips []*ip) []*ip {
	ipsOrdenadas := countingSortIps(ips, func(ip *ip) int { return ip.parteD })
	ipsOrdenadas = countingSortIps(ipsOrdenadas, func(ip *ip) int { return ip.parteC })
	ipsOrdenadas = countingSortIps(ipsOrdenadas, func(ip *ip) int { return ip.parteB })
	ipsOrdenadas = countingSortIps(ipsOrdenadas, func(ip *ip) int { return ip.parteA })
	return ipsOrdenadas
}

// counting sort para ordenar ips según una parte de la ip (A, B, C o D) que se pasa como parámetro
func countingSortIps(ips []*ip, selecParte func(*ip) int) []*ip {
	k := RANGO_IP
	frecuencias := make([]int, k)
	for _, ip := range ips {
		parte := selecParte(ip)
		frecuencias[parte]++
	}
	posiciones := make([]int, k)
	for i := 1; i < k; i++ {
		posiciones[i] = posiciones[i-1] + frecuencias[i-1]
	}
	salida := make([]*ip, len(ips))
	for _, ip := range ips {
		parte := selecParte(ip)
		salida[posiciones[parte]] = ip
		posiciones[parte]++
	}
	return salida
}
