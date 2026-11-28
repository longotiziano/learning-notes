package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	TDADic "tdas/diccionario"
	"time"
)

const CANT_PARAMS_VISITADOS = 1
const CANT_PARAMS_AGREGAR = 1
const CANT_PARAMS_VISITANTES = 2

// muestra el error de comando inválido por stderr.
func mostrarErrorComm(comando string) {
	fmt.Fprintf(os.Stderr, "%s %s\n", ERROR_COMM_INVALIDO, comando)
}

// convierte el parámetro del comando introducido a entero. En caso de fallar, muestra error de comando inválido.
func convertirParamInt(comando, param string) (int, bool) {
	n, err := strconv.Atoi(param)
	if err != nil {
		mostrarErrorComm(comando)
		return 0, false
	}
	return n, true
}

// recibido una línea de comando, devuelve el comando, sus parámetros y un booleano indicando éxito.
func procesarLineaComando(linea string) (string, []string, bool) {
	comandos := strings.Fields(linea)
	if len(comandos) == 1 {
		return comandos[0], nil, false
	}
	if len(comandos) < 2 {
		return "", nil, false
	}
	return comandos[0], comandos[1:], true
}

// recibe un comando una lista con parámetros y devuelve un booleano si la cantidad es correcta (según el comando)
func validarCantParams(comando string, params []string) bool {
	largo := len(params)
	switch comando {
	case COMM_AGREGAR:
		return largo == CANT_PARAMS_AGREGAR
	case COMM_VISITADOS:
		return largo == CANT_PARAMS_VISITADOS
	case COMM_VISITANTES:
		return largo == CANT_PARAMS_VISITANTES
	}
	return false
}

/*
procesa una línea de log y actualiza la información de la ip correspondiente en el diccionario de ips, visitantes y sitios.
- en el diccionario de visitantes guarda en tiempo logaritmico O(log v), con v la cantidad de visitantes distintos.
- guarda los sitios en O(1) promedio.
*/
func procesarRegistro(log string, ips TDADic.Diccionario[string, *ip], visitantes TDADic.DiccionarioOrdenado[*ip, int], sitios TDADic.Diccionario[string, int]) bool {
	campos := strings.Split(log, "\t")
	claveIp := campos[0]
	fecha, err := time.Parse(time.RFC3339, campos[1])
	if err != nil {
		limpiarRequests(ips)
		return false
	}
	sitio := campos[3]

	var ipActual *ip
	if ips.Pertenece(claveIp) {
		ipActual = ips.Obtener(claveIp)
	} else {
		var ok bool
		ipActual, ok = crearIp(claveIp)
		if !ok {
			return false
		}
		ips.Guardar(claveIp, ipActual)
		visitantes.Guardar(ipActual, 0)
	}
	ipActual.agregarRequest(fecha, sitio)
	agregarSitio(sitio, sitios)
	return true
}
