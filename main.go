//main.go
package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv" //para convertir un texto a numero
    "strings" // para limpiar la entrada

)

func main(){
    fmt.Println("¡Hola, Mundo Concurrente")

	mensaje := "Este el taller 0"

	imprimirMensaje(mensaje)

	fmt.Println("Contando hasta 3:")

	for i := 1; i <= 3; i++ {
   	 fmt.Printf("Numero %d/n",i)
    
	}
	  reader := bufio.NewReader(os.Stdin)
    fmt.Print("Por favor, ingrese un numero para calcular su doble: ")
    entrada, _ := reader.ReadString('\n')
    entrada = strings.TrimSpace(entrada)
    numero,  err := strconv.Atoi(entrada)

    if err != nil { 
        fmt.Println("Error: Debes ingresar un numero valido." , err)
        return
    }
	//numero :=7
    resultado := calcularDoble(numero)
    fmt.Printf("El doble de %d es %d\n", numero, resultado)

	   
}
func imprimirMensaje(texto string){
    fmt.Println("Mensake de la funcion" , texto)
}

 func calcularDoble(num int) int {
        return num * 2 
}



  



