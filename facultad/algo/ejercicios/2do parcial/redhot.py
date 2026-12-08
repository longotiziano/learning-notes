from collections import deque

def grados_entrada(grafo):
    grados = {}
    for v in grafo:
        grados[v] = 0
    for v in grafo:
        for w in grafo.adyacentes(v):
            grados[w] += 1
    return grados

def orden_red_hot(grafo):
    """Siendo los vértices del grafo """
    grados = grados_entrada(grafo)
    orden = []
    q = deque()
    for v in grafo:
        if grados[v] == 0:
            q.append(v)
    while q:
        v = q.popleft()
        orden.append(v)
        for w in grafo.adyacentes(v):
            grados[w] -= 1
            if grados[w] == 0:
                q.append(w)
    return orden

import heapq

def dijsktra(grafo, p):
    distancias = {}
    for v in grafo:
        distancias[v] = float("inf")
    distancias[p] = 0
    heap = [(0, p)]
    while heap:
        dis_v, v = heapq.heappop(heap)
        if dis_v > distancias[v]:
            continue
        for w in grafo.adyacentes(v):
            dis_w = distancias[w] + 
