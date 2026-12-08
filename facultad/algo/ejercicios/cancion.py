import heapq

def k_canciones(grafo, k) -> list:
    if k == 0:
        return []
    h = []
    for i, v in enumerate(grafo):
        if esCancion(v): # type: ignore
            oyentes = len(grafo.adyacentes(v))
            if len(h) < k:
                heapq.heappush(h, (oyentes, i, v))
            elif oyentes > h[0][0]:
                heapq.heapreplace(h, (oyentes, i, v))
    return [v for _, _, v in h]