package main

import (
	"fmt"
	"net/http"
)

func inicio(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hola, mundo desde Go!")
}

func salir(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Cierre de sesión exitoso. ¡Hasta pronto!")
}

func main() {
	http.HandleFunc("/", inicio)
	http.HandleFunc("/bye", salir)
	fmt.Println("Servidor iniciado en http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("ERROR:", err)
	}
}

// Trabajo Realizado por: Jose Velasco, Joselyn Laguna y Darwin Román
