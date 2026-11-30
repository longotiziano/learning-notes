.data
    len_arreglo: .word 6
    arr: .word 200
    total: .word 0

.text
.global main

main:
    ldr r0, =arr
    ldr r1, =len_arreglo
    ldr r2, [r1]
    push {r0, r2}
    bl procesar_positivos


procesar_positivos:
    @ primero va a desapilar la dirección, después la cantidad
    pop {r3, r4}
    mov r5, #0 @ inicializo en 0 el contador
    push {lr} @ guardo la dirección de memoria de la instrucción a main
    loop procesar
    str r5, [r0]
    b fin

procesar:
    @ sumo si > 0
    ldr r6, [r3]
    cmp r6, #0
    bgt sumar
    @ siguiente pos del arreglo y ciclo
    add r3, #4
    subs r4, r4, #1
    bgt procesar

    pop {lr}
    b lr
sumar:
    add r5, r5, r6
    b lr

fin:
    b fin