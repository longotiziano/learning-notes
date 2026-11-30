
;20. El caracter ASCII de control de retorno de carro CR es, en decimal, el 13.
;Este caracter se encuentra al final de una cadena que comienza en la
;dirección 201h. Ubicar en la posicion de memoria 200h el último caracter antes del CR.


            org 100h

            MOV SI, 201h
X:          MOV AL, [SI]
            CMP AL, 0dh ;AL vs ´CR´
            JE Almacena
            INC SI
            JMP X
               
ALMACENA:   DEC SI
            MOV AL, [SI]
			MOV [200h],AL
            END

ret




