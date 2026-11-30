# Procesador

## Registros
Es una unidad de almacenamiento de acceso rápido, ubicada en el propio CPU, utilizada para almacenar datos/direcciones de memoria/instrucciones/flags de manera temporal, para ser procesados en el instante. El tamaño depende de la arquitectura del procesador, pero varía en 8, 16, 32 o 64 bits.

Se conectan a los buses internos del procesador, a la ALU y la unidad de control.

## Read-Only Memory (ROM)
Memoria de solo lectora de muy alta velocidad, ubicada en la unidad de control. Sirve como diccionario para interpretar las instrucciones en microinstrucciones entendibles para el resto del computador. 

Dentro, contiene al microprograma, que es el "diccionario" que dicta qué microinstrucciones corresponden a cada instrucción.

## Cycles per Instruction (CPI), frecuencias, 

### Tiempo de ejecución
Se mide con:
```
T = N x CPI / f clock
```
Con N cantidad de instrucciones, CPI el promedio de ciclos dividida la frecuencia del clock.

### Million Instructions Per Second (MIPS)
```
MIPS = N / T x 10^6
```
Con N cantidades de instrucciones, T el tiempo de ejecución (segundos).

### Qué conviene más: mayor frecuencia, o más instrucciones por segundo
En principio conviene mayor cantidad de instrucciones por segundo (MIPS) antes que mayor frecuencia aislada, ya que los MIPS contemplan cuántos ciclos tarda realmente cada instrucción, mientras que la frecuencia sola ignora la eficiencia interna de ejecución. 

Sin embargo, esto es estrictamente válido al comparar procesadores de igual arquitectura (ISA); si comparamos arquitecturas distintas (como RISC vs. CISC), dependerá también de la cantidad total de instrucciones que requiera el programa para completar la tarea, ya que el rendimiento real se mide por el tiempo total de ejecución.