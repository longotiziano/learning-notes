from grafo import Grafo

COEF_AMORTIGUACION = 0.85
CANT_RANDOM_WALKS = 100
INDICE_CONVERGENCIA = 0.00001

def obtener_entrantes(grafo: Grafo):
    """Construye un diccionario con los vértices entrantes de cada vértice. Complejidad O(V+E)"""
    entrantes = {v: set() for v in grafo} # O(V)
    for v in grafo:
        for w in grafo.adyacentes(v):
            entrantes[w].add(v)
    return entrantes


def obtener_centralidad(grafo: Grafo, cant):
    """
    Devuelve los cant-primeros con más centralidad en el grafo, con el algoritmo de PageRank.
    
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
    return sorted(pagerank_2.items(), key=lambda x: x[1], reverse=True)[:cant] # type: ignore