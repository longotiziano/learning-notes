
; 8. Mostrar en la pantalla la suma de 10 datos.

org 100h


mov ax, 0       ; acumulador
mov di, 0       ; desplazamiento
mov cx, 10      ; cantidad de datos

sum_loop:
    add ax, [datos + di] ; sumar numero actual
    add di, 2            ; sumo 2 para ir al siguiente numero 
                         ; xq es dw cada dato y son (2 bytes)
    loop sum_loop

;-------------------------------------
; Mostrar resultado en decimal
;-------------------------------------

mov bx, 10      ; divisor para obtener dígitos
mov cx, 0       ; contador de dígitos
mov dx, 0

convertir:
    mov dx, 0
    div bx          ; AX / 10  cociente en AX, resto en DX(cada digito)
    push dx         ; guardo el resto (un digito)
    inc cx          ; aumento contador de digitos
    cmp ax, 0
    jne convertir   ; (jump not equal)sigo mientras queden digitos

mostrar:
    pop dx          ; recupero un digito
    add dl, '0'     ; convierto a ASCII
    mov ah, 02h
    int 21h
    loop mostrar

ret

;-------------------------------------
; Datos
;-------------------------------------
datos dw 56, 125, 63, 78, 10, 17, 196, 123, 974, 1




