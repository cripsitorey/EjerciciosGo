package main

import "fmt"

func maximo(numeros []int, canal chan int) {
	mayor := numeros[0]
	for _, n := range numeros {
		if n > mayor {
			mayor = n
		}
	}
	canal <- mayor
}

func producto(numeros []int, canal chan int) {
	total := 1
	for _, n := range numeros {
		total = total * n
	}
	canal <- total
}

func contarPares(numeros []int, canal chan int) {
	contador := 0
	for _, n := range numeros {
		if n%2 == 0 {
			contador++
		}
	}
	canal <- contador
}

func main() {
	var cantidad int
	fmt.Print("¿Cuántos números vas a ingresar? ")
	fmt.Scan(&cantidad)

	numeros := make([]int, cantidad)
	for i := 0; i < cantidad; i++ {
		fmt.Printf("Número %d: ", i+1)
		fmt.Scan(&numeros[i])
	}

	canalMaximo := make(chan int)
	canalProducto := make(chan int)
	canalPares := make(chan int)

	go maximo(numeros, canalMaximo)
	go producto(numeros, canalProducto)
	go contarPares(numeros, canalPares)

	resultadoMaximo := <-canalMaximo
	resultadoProducto := <-canalProducto
	resultadoPares := <-canalPares

	fmt.Println("Lista:", numeros)
	fmt.Println("Máximo:", resultadoMaximo)
	fmt.Println("Producto:", resultadoProducto)
	fmt.Println("Cantidad de pares:", resultadoPares)
}
