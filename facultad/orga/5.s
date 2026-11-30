@ Escribir un programa que utilice una función que calcula la suma de dos números. El
@ programa principal le pasa los parámetros a la función mediante la pila.

.data
res: .word 0
.text
.global main

main:
push {r0, r1}
bl sumar
str r4, =res
b fin
sumar:
pop {r2, r3}
add r4, r2, r3
str r4, rl

fin: ret