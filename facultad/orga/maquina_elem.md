Si el bit 4 de [C5] = 0 -> intercambiar los bits 0 y 1 del mismo valor en [C6]. Caso contrario, forzar a 1 el bit 2 y a 0 el bit 3 sin modificar demas bits. El programa comienza en la direccion 70

Para intercambiar -> XOR con 1
Forzar a 0 -> AND con todo 1 excepto el 0
Forzar a 1 -> OR con todo 0 excepto el 1

Máscara: 0001 0000 ->  si el resultado con AND es 00h, entonces bit 4 de [C5] = 0

70 11C5 cargo en R1 el valor de C5
72 2210 máscara
74 2300 valor a comparar con la máscara
76 8012 AND en R0 de R1 y R2
78 B382
7A 2604 -> 0000 0100 + OR
7C 2708 -> 0000 1000 + AND
7E 7561 -> R1 OR R6 = R5
80 8575 -> R5 OR R7 = R5
82 B088

Intercambio de bits -> reviso si ambos son 11 o 00, caso contrario hago XOR
84 2000
86 2203
88 8312 -> Comparo el número original AND 0000 0011. Si R3 == R0, entonces los 2 son 0s
8A B3XX

8C 20FF
8E 22FC -> 1111 1100 OR nro original -> son los 2 1s?
88 7312
90 B3XX

92 2203 -> 0000 0011 para XOR 
94 9512
35C6 -> Guardo R5 en [C6]
C000