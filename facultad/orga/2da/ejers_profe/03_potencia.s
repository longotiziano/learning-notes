@ Este programa halla el cuadrado de un número
			.data
			numero:			.word 7 
			resultado:		.word 0
.text	
			.global main
	
main: 		
			ldr r0, =numero
			ldr r1, [r0]
			bl potencia
			
			ldr r0, =resultado
			str r2,[r0]
			
			b fin
		
potencia:   mul r2,r1,r1
			bx lr
			
fin:		.end
