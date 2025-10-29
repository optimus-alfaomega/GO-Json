package main

import (
	"encoding/json"
	"fmt"
)

type Persona struct {
	Nombre string `json:"nombre"`
	Edad   int    `json:"edad"`
}

func main() {

	p := Persona{Nombre: "Ana", Edad: 30}
	datos, err := json.Marshal(p)

	if err != nil {
		fmt.Println("Error al serializar:", err)
		return
	}

	fmt.Println("JSON serializado:", string(datos))

	texto := `{"nombre":"Juan","edad":25}`
	var p2 Persona
	err = json.Unmarshal([]byte(texto), &p2)
	if err != nil {
		fmt.Println("Error al deserializar:", err)
		return
	}

	fmt.Println("JSON deserializado:", p2)
}
