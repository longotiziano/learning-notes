@Programar en ARM un subprograma que reciba como parámetros tres números a1, a2 y a3 almacenados en el área .data con la directiva .word. 
@Este subprograma debe realizar las siguientes operaciones:
@a. Calcular la media ponderada(a1 . p1 + a2 . p2 + a3 . p3), considerando los pesos p1 = 2, p2 = 3 y p3 = 5 para los números, 
@respectivamente.
@b. Indicar cómo hacer que este subprograma pueda ser invocado desde otros módulos.
@c. Mostrar el contenido de los registros al finalizar la ejecución del subprograma.
@(Resolverlo con iteraciones y documentar cada sección del código).
@ Simulador https://cpulator.01xz.net/?sys=arm-de1soc

.data 
a1: .word 
a2: .word 
a3: .word 

.text
.global main @ b. gracias a esto puede ser invocada desde otros módulos

main:
    ldr 