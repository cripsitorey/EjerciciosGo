package main

import (
	"fmt"
	"net/http"
)

func inicio(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hola, mundo desde Go!")
}

func bye(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Cierre de sesión exitoso. ¡Hasta pronto!")
}

func main() {
	http.HandleFunc("/", inicio)
	http.HandleFunc("/bye", bye)

	fmt.Println("Servidor en el puerto 6767")
	http.ListenAndServe(":6767", nil)
}
