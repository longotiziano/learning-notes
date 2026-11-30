# Advanced RISC Machine (ARM)
Mucho más simple que ISA 8086. No opera de manera directa con memoria, todos sus registros (16) son de propósito
general, diferencias leves de sintáxis y orden.

La manera de escribirlo es muy similar a los ejercicios ya vistos de maquina elemental de Brookshear.

## Registros
Si bien se dijo que los registros son de propósito general, hay algunas convenciones que los programadores usan:
- R0 al R12 propósito general
- R13 orientado como puntero a pila
- R14 o LR (link register) es el registro de enlace que almacena una dirección de retorno de una subrutina
- R15 o PC (program counter) contiene el contador del programa
- CPSR es el registro especial que muestra el estado del programa.

## Operadores
- `ADD R0, R1, R2`: guarda en R0.

## Sutilezas
- Las constantes llevan `#`. Ej: `MOV R0, #5`.