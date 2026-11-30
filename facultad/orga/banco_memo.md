# Banco de memoria
Se trata de organizar la memoria para que el CPU pueda comunicarse con todos los chips de memoria sin que hayan cortocircuitos lógicos. Esto mediante la asignación de rangos de memoria e índices para cada uno de los chip (Chip Select)

## Chip Select
Es un pin físico de habilita las órdenes de lectura/escritura en un chip particular. Esto lo hace leyendo los últimos n bits más altos de la orden, dejando los otros bits para la dirección particular de memoria. 

Para saber el n, es:
```
Bits del Chip Select = Total de líneas del sistema - Líneas internas de ese chip
```

## Capacidad
Cantidad de posiciones de memoria en un chip:
```
Capacidad = 2^cantidad de líneas de dirección
```
Con capacidad en bytes.

## Tamaños
- 1MB = 2^20 bytes
- 1KB = 2^10 bytes