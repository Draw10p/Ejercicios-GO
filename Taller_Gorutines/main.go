package main

import "fmt"

func maximo(nums []int, canal chan int) {
	max := nums[0]
	for _, n := range nums {
		if n > max {
			max = n
		}
	}
	canal <- max
}

func producto(nums []int, canal chan int) {
	prod := 1
	for _, n := range nums {
		prod *= n
	}
	canal <- prod
}

func contarPares(nums []int, canal chan int) {
	pares := 0
	for _, n := range nums {
		if n%2 == 0 {
			pares++
		}
	}
	canal <- pares
}

func main() {
	var cant int

	fmt.Print("¿Cuántos números va a ingresar?: ")
	fmt.Scan(&cant)

	if cant <= 0 {
		fmt.Println("Error: debe ingresar al menos un número.")
		return
	}

	nums := []int{}
	for i := 1; i <= cant; i++ {
		var n int
		fmt.Print("Número ", i, ": ")
		fmt.Scan(&n)
		nums = append(nums, n)
	}

	canalMax := make(chan int)
	canalProd := make(chan int)
	canalPares := make(chan int)

	go maximo(nums, canalMax)
	go producto(nums, canalProd)
	go contarPares(nums, canalPares)

	resMax := <-canalMax
	resProd := <-canalProd
	resPares := <-canalPares

	fmt.Println("\n----- RESULTADOS -----")
	fmt.Println("Lista ingresada:", nums)
	fmt.Println("Número máximo:", resMax)
	fmt.Println("Producto de los elementos:", resProd)
	fmt.Println("Cantidad de números pares:", resPares)
	fmt.Println("----------------------")
}
