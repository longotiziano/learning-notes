@ Este programa lee los switches y enciende los LEDs correspondientes
@ Espera aproximadamente 3 segundos y vuelve a repetir.
@ Simulador https://cpulator.01xz.net/?sys=arm-de1soc

.equ SWITCH, 0xFF200040
.equ LED,    0xFF200000

.global _start

_start:

inicio:
        ldr r0, =SWITCH
        ldr r1, [r0]      @ leer switches

        ldr r0, =LED
        str r1, [r0]      @ escribir en LEDs

        @ Retardo 
        ldr r2, =3000000

espera:
        subs r2, r2, #1
        bne espera

        b inicio          @ volver a comenzar

.end