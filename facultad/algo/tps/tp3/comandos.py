"""
Hay delincuentes menores, los cuales se contactan con los peces gordos. Se quiere la mínima cantidad
de pasos para poder contactar A y B -> Dijsktra? BFS?
"""

"""
Algoritmo rápido para encontrar a los delicuentes más buscados
"""

"""
Dada una lista de delicuentes, determinar mínimo camino para encontrar a alguno de ellos
"""

"""
Determinar comunidades -> Componentes con puntos de articulación? Tarján? Puntos de articulación?
"""

"""
Determinar si un vértice, con un camino de determinado largo, empiece y termine en sí mismo
"""

"""
Obtener conjuntos que se conocen todos entre todos
"""

"""
Datos:
Los delincuentes vienen en forma de <v1\tv2\n...>, donde v1 le mandó un mail a v2, pero
no necesariamente v2 a v1.

Los vértices pueden ser autoreferenciados.

No hay registros duplicados en el set de datos.
"""

COMM_MIN_SEGUIMIENTO = "min_seguimientos"
COMM_MAS_IMP = "mas_imp"
COMM_PERSECUCION = "persecucion"
COMM_COMUNIDADES = "comunidades"
COMM_DIVULGAR = "divulgar"
COMM_DIVULGAR_CICLO = "divulgar_ciclo"
COMM_CFC = "cfc"

ERROR_SEGUIMIENTO = "Seguimiento imposible"
ERROR_CICLO = "No se encontro recorrido"


def min_seguimiento(origen, destino):
    "Imprime una lista con los códigos de delincuentes del camino más corto entre origen y destino. En caso de error, imprime 'Seguimiento imposible'."


def mas_imp(cant):
    "Imprime, de mayor a menor importancia, los cant delincuentes más importantes según PageRank."


def persecucion(delincuentes, k):
    "Imprime el camino más corto desde alguno de los delincuentes pasados por parámetro hasta alguno de los k delincuentes más importantes. En caso de empate, prioriza el delincuente más importante."


def comunidades(n):
    "Imprime las comunidades detectadas mediante Label Propagation que tengan al menos n integrantes."


def divulgar(delincuente, n):
    "Imprime todos los delincuentes que reciben el rumor iniciado en delincuente, realizando a lo sumo n saltos."


def divulgar_ciclo(delincuente):
    "Imprime el ciclo simple más corto que comienza y termina en delincuente. En caso de no existir, imprime No se encontro recorrido."


def cfc():
    "Imprime todas las componentes fuertemente conexas del grafo."