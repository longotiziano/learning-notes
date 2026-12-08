from collections import deque

def crear_grafo(actores):
    vistos = set()
    grafo = Grafo(es_dirigido=False, vertices_init=[]) # type: ignore
    # o(E), con E la cantidad total de relaciones entre actores y peliculas ingresadas en la lista
    for actor, pelicula in actores:
        if actor not in vistos:
            grafo.agregar_vertice(actor) # o(1) promedio
            vistos.add(actor)
        if pelicula not in vistos:
            grafo.agregar_vertice(pelicula) # o(1) promedio
            vistos.add(pelicula)
        if not grafo.estan_unidos(actor, pelicula): # o(1) promedio
            grafo.agregar_arista(actor, pelicula) # o(1) promedio
    return grafo

def separacion(grafo, a1, a2):
    if a1 == a2:
        return 0
    q = deque()
    dis = {}
    dis[a1] = 0
    q.append(a1)
    while q:
        v = q.popleft()
        for w in grafo.adyacentes(v):
            if w not in dis:
                dis[w] = 1 + dis[v]
                q.append(w)
            if w == a2:
                return dis[w] // 2
    return float("inf")