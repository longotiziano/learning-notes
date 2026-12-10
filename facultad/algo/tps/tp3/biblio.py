from grafo import Grafo
from collections import deque

COEF_AMORTIGUACION = 0.85
CANT_RANDOM_WALKS = 100
INDICE_CONVERGENCIA = 0.00001

def calcular_distancias(grafo, origen):
    return calcular_distancias_multiples(grafo, {origen})

def calcular_distancias_multiples(grafo: Grafo, origenes: set):
    """
    Calcula las distancias de un grafo no pesado respecto a vértices de origen, en complejidad O(V+E),
    ya que se recorren todos los vértices y sus aristas una vez.
    """
    q = deque(origenes)
    distancias = {v: 0 for v in origenes}
    padres = {v: None for v in origenes}
    while q:
        v = q.popleft()
        for w in grafo.adyacentes(v):
            if w not in distancias:
                distancias[w] = distancias[v] + 1
                padres[w] = v
                q.append(w)
    return distancias, padres


def reconstruir_camino(padres, destino) -> list:
    """
    Dado un diccionario de padres y un destino, devuelve una lista del camino en complejidad O(n), 
    con n cantidad de elementos del diccionario de padres
    """
    actual = destino
    camino = [destino]
    while actual != None: # O(n)
        actual = padres[actual]
    camino.reverse()
    return camino # O(n)


def obtener_entrantes(grafo: Grafo):
    """Construye un diccionario con los vértices entrantes de cada vértice. Complejidad O(V+E)"""
    entrantes = {v: set() for v in grafo} # O(V)
    for v in grafo:
        for w in grafo.adyacentes(v):
            entrantes[w].add(v)
    return entrantes 


def obtener_centralidad(grafo: Grafo):
    """
    Devuelve los cant-primeros ordenados de mayor a menor con más centralidad en el grafo, con el algoritmo de PageRank.
    
    Complejidad: creo el diccionario inverso en O(V+E), realizo I iteraciones, donde dentro 
    hago operaciones constantes V+E veces, más el final donde ordeno el resultado, 
    con complejidad O(V log V).
    
    Resultado: O((I+1)(V+E) + V log V)
    """
    vertices = grafo.obtener_vertices()
    n = len(vertices)
    if n == 0:
        return []
    entrantes = obtener_entrantes(grafo) # O(V+E)
    pagerank_1 = {v: 1 / n for v in vertices}
    dif = 0
    while dif < INDICE_CONVERGENCIA:
        pagerank_2 = {}
        for x in vertices:
            sumatoria = 0
            for v in entrantes[x]:
                grado = len(grafo.adyacentes(v))
                sumatoria += pagerank_1[v] / grado

            pr = (1 - COEF_AMORTIGUACION) / n + COEF_AMORTIGUACION * sumatoria
            pagerank_2[x] = pr
            dif = max(dif, abs(pagerank_1[x] - pr))
        pagerank_1 = pagerank_2

    # Aplico sorted(), de complejidad O(V log V), para devolver los n primeros
    return sorted(pagerank_2.items(), key=lambda x: x[1], reverse=True) # type: ignore