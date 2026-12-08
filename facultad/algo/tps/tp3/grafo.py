
import random

VERTICE_INEXISTENTE = "El vértice no existe"
ARISTA_INEXISTENTE = "La arista no existe"
GRAFO_VACIO = "El grafo está vacío"
VERTICES_INEXISTENTES = "Alguno de los vértices no existe"

class Grafo:
    def __init__(self, es_dirigido=False, vertices_init=[]):
        self.dirigido = es_dirigido
        self.grafo: dict[str, dict[str, int]] = {}

        for v in vertices_init:
            self.agregar_vertice(v)

    def _existen_vertices(self, v, w):
        "Auxiliar para chequear existencia de v y w."
        if v not in self.grafo or w not in self.grafo:
            raise KeyError(VERTICES_INEXISTENTES)

    def agregar_vertice(self, v):
        "O(1)"
        if v not in self.grafo:
            self.grafo[v] = {}

    def borrar_vertice(self, v):
        "Para el vértice borrado, borra cada una de sus apariciones. Complejidad: O(V)"
        if v not in self.grafo:
            raise KeyError(VERTICE_INEXISTENTE)

        for w in self.grafo.values():
            w.pop(v, None)

        del self.grafo[v]

    def agregar_arista(self, v, w, peso=1):
        "O(1)"
        self._existen_vertices(v, w)
        
        if w not in self.grafo[v]:
            self.grafo[v][w] = peso
            if not self.dirigido:
                self.grafo[w][v] = peso

    def borrar_arista(self, v, w):
        "Borra v -> w y w -> v. Complejidad: O(1)"
        self._existen_vertices(v, w)

        if w not in self.grafo[v]:
            raise KeyError(ARISTA_INEXISTENTE)

        del self.grafo[v][w]

        if not self.dirigido:
            del self.grafo[w][v]

    def estan_unidos(self, v, w):
        "Devuelve en O(1) si W está en adyacentes de V"
        self._existen_vertices(v, w)

        return w in self.grafo[v]

    def peso_arista(self, v, w):
        self._existen_vertices(v, w)

        if w not in self.grafo[v]:
            raise KeyError(ARISTA_INEXISTENTE)

        return self.grafo[v][w]

    def obtener_vertices(self) -> list[str]:
        "O(1)"
        return list(self.grafo.keys())

    def vertice_aleatorio(self):
        if not self.grafo:
            raise ValueError(GRAFO_VACIO)

        return random.choice(self.obtener_vertices())

    def adyacentes(self, v):
        if v not in self.grafo:
            raise KeyError(VERTICE_INEXISTENTE)

        return list(self.grafo[v].keys())

    def __iter__(self):
        return iter(self.grafo)