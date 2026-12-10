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

from biblio import calcular_distancias, calcular_distancias_multiples, reconstruir_camino

COMM_MIN_SEGUIMIENTO = "min_seguimientos"
COMM_MAS_IMP = "mas_imp"
COMM_PERSECUCION = "persecucion"
COMM_COMUNIDADES = "comunidades"
COMM_DIVULGAR = "divulgar"
COMM_DIVULGAR_CICLO = "divulgar_ciclo"
COMM_CFC = "cfc"

ERROR_SEGUIMIENTO = "Seguimiento imposible"
ERROR_CICLO = "No se encontro recorrido"


def min_seguimiento(grafo, origen, destino):
    "Imprime una lista con los códigos de delincuentes del camino más corto entre origen y destino. En caso de error, imprime 'Seguimiento imposible'."
    _, padres = calcular_distancias(grafo, origen)
    if not padres.get(destino, None):
        print(ERROR_SEGUIMIENTO)
    camino = reconstruir_camino(padres, destino)
    print(" -> ".join(camino))

def mas_imp(importantes, cant):
    "Recibida una lista de delicuentes ordenados de mayor a menor importancia, imprime los cant delincuentes más importantes según PageRank."
    res = ", ".join(importantes[:cant])
    print(res)

def persecucion(grafo, delincuentes: list, importantes, k):
    """
    Imprime el camino más corto desde alguno de los delincuentes pasados por parámetro hasta alguno de los k delincuentes más importantes. 
    En caso de empate, prioriza el delincuente más importante.

    Si ninguno de los delicuentes tiene camino posible, imprime 'No se encontro recorrido'. 
    """
    if k <= 0:
        return
    distancias, padres = calcular_distancias_multiples(grafo, set(delincuentes))
    importantes = importantes[:k]
    impo_cercano = None
    impo_cercania = float("inf")
    for impo in importantes:
        # como es mayor estricto, primero respeta el orden de la lista (más importantes) y después la cercanía
        if impo in distancias and distancias[impo] < impo_cercania:
            impo_cercano = impo
            impo_cercania = distancias[impo]
    if impo_cercano:
        camino = reconstruir_camino(padres, impo_cercano)
        print(" -> ".join(camino))
        return
    print(ERROR_CICLO)
    return

def comunidades(grafo, n):
    "Imprime las comunidades detectadas mediante Label Propagation que tengan al menos n integrantes."


def divulgar(grafo, delincuente, n):
    "Imprime todos los delincuentes que reciben el rumor iniciado en delincuente, realizando a lo sumo n saltos."


def divulgar_ciclo(grafo, delincuente):
    "Imprime el ciclo simple más corto que comienza y termina en delincuente. En caso de no existir, imprime No se encontro recorrido."


def cfc(grafo):
    "Imprime todas las componentes fuertemente conexas del grafo."