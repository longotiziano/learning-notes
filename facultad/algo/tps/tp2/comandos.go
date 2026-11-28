package main

import (
	"bufio"
	"fmt"
	"os"
	TDADic "tdas/diccionario"
)

const COMM_AGREGAR = "agregar_archivo"
const COMM_VISITANTES = "ver_visitantes"
const COMM_VISITADOS = "ver_mas_visitados"
const ERROR_COMM_INVALIDO = "Error en comando"
const ERROR_ENTRADA_INVALIDA = "Error en entrada estándar"

func iniciarDeteccionDoS() {
	visitantes := TDADic.CrearABB[*ip, int](cmpIps)
	sitios := TDADic.CrearHash[string, int]()
	escucharComandos(visitantes, sitios)
}

/*
Consulta la entrada estándar y procesa el comando según corresponda, devolviendo OK en caso de comando válido.
En caso de no encontrar el comando, se imprime "Error en comando <comando>" por stderr y se finaliza la ejecución.
*/
func escucharComandos(visitantes TDADic.DiccionarioOrdenado[*ip, int], sitios TDADic.Diccionario[string, int]) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lineaComm := scanner.Text()
		comando, params, ok := procesarLineaComando(lineaComm)
		if !ok {
			mostrarErrorComm(comando)
			return
		}
		if !validarCantParams(comando, params) {
			mostrarErrorComm(comando)
			return
		}
		switch comando {
		case COMM_AGREGAR:
			if !agregarArchivo(params[0], visitantes, sitios) {
				mostrarErrorComm(comando)
				return
			}
		case COMM_VISITANTES:
			limInf, okIp1 := crearIp(params[0])
			limSup, okIp2 := crearIp(params[1])
			if okIp1 && okIp2 {
				verVisitantes(limInf, limSup, visitantes)
			} else {
				mostrarErrorComm(comando)
				return
			}
		case COMM_VISITADOS:
			cant, ok := convertirParamInt(comando, params[0])
			if !ok {
				mostrarErrorComm(comando)
				return
			}
			sitiosMasVisitados(cant, sitios)
		default:
			mostrarErrorComm(comando)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, ERROR_ENTRADA_INVALIDA)
	}
}

/*
Procesa un archivo de log completo. En caso de encontrar amenazas DoS, las devuelve por salida estándar.
En todos los casos donde la función finaliza, se limpian las requests guardadas en memoria (no son utilizadas en otros comandos),
en tiempo O(n), con n cantidad de registros.

Complejidad resultante: O(n log v), con n la cantidad de registros del archivo y v la cantidad de visitantes distintos.
*/
func agregarArchivo(archivo string, visitantes TDADic.DiccionarioOrdenado[*ip, int], sitios TDADic.Diccionario[string, int]) bool {
	arch, err := os.Open(archivo)
	if err != nil {
		return false
	}
	defer arch.Close()
	ips := TDADic.CrearHash[string, *ip]()
	scanner := bufio.NewScanner(arch)
	for scanner.Scan() {
		log := scanner.Text()
		ok := procesarRegistro(log, ips, visitantes, sitios)
		if !ok {
			limpiarRequests(ips)
			return false
		}
	}
	if scanner.Err() != nil {
		return false
	}
	mostrarDoS(ips)
	limpiarRequests(ips)
	return true
}

/*
Dado un rango de ips, imprime por salida estándar los visitantes que se encuentran en ese rango.
Complejidad: O(v) en el peor caso, y O(log v) en promedio para pocos visitantes, con v la cantidad de visitantes distintos.
*/
func verVisitantes(limInf, limSup *ip, visitantes TDADic.DiccionarioOrdenado[*ip, int]) {
	fmt.Println("Visitantes:")
	for iter := visitantes.IteradorRango(&limInf, &limSup); iter.HayAlgoMas(); iter.Avanzar() {
		visitante, _ := iter.VerActual()
		fmt.Println("\t" + visitante.verIp())
	}
	fmt.Println("OK")
}

/*
Dada una cantidad y un diccionario de sitios, imprime por salida estándar los sitios más visitados.
Complejidad: O(s + k log s), con s la cantidad de sitios distintos y k la cantidad de sitios a mostrar.
*/
func sitiosMasVisitados(cant int, sitios TDADic.Diccionario[string, int]) {
	masVisitados := crearHeapSitios(sitios) // O(s)
	i := 0
	fmt.Println("Sitios más visitados:")
	for !masVisitados.EstaVacia() && i < cant { // O(k log s) (heap de tamaño s k veces)
		sitio := masVisitados.Desencolar()
		fmt.Printf("\t%s - %d\n", sitio.nombre, sitio.visitas)
		i++
	}
	fmt.Println("OK")
}
